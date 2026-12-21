//go:build linux

package bridge

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strings"

	"github.com/containerd/log"
	"github.com/moby/moby/v2/daemon/libnetwork/driverapi"
	"github.com/moby/moby/v2/daemon/libnetwork/nlwrap"
	"github.com/moby/moby/v2/pkg/parsers/kernel"
	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"
)

// noBrNfConfig describes how a network routes traffic between its containers
// through the host, instead of relying on br_netfilter to send bridged packets
// through the IP stack's netfilter hooks.
//
// Without br_netfilter, packets bridged between two containers on the same network
// aren't seen by iptables/nftables rules or conntrack. So, the ICC drop rule has no
// effect, and when the userland proxy is disabled, replies to DNATed packets from a
// container that addressed another container on the same network via a published
// port are bridged straight back to the client without being un-DNATed.
//
// Instead:
//   - Container addresses are configured without on-link prefix routes, with the
//     prefix routed via the bridge's address. So, containers send unicast IP for
//     other containers on the network to the host, which routes it. That means the
//     existing ICC rules and conntrack see it.
//   - When ICC is disabled, container ports on the bridge are isolated, so
//     containers can't reach each other at layer 2 (no broadcast, multicast,
//     non-IP protocols, or bypassing the routing by adding an on-link route).
type noBrNfConfig struct {
	// isolatePorts is true if container ports must be isolated (icc=false).
	isolatePorts bool
	// gw4 and gw6 are the addresses containers route their network's prefix
	// through. If not valid, containers have the usual on-link route for that
	// address family.
	gw4 netip.Addr
	gw6 netip.Addr
	// checkGw4 is true if gw4 is only usable when it's assigned to the bridge.
	// When the network is configured with InhibitIPv4, the daemon doesn't
	// assign the gateway address to the bridge, that's left to the user.
	checkGw4 bool
	// onLinkHosts are addresses in the network that containers must still reach
	// directly. That's the default gateway, if it's not the host's address on
	// the bridge (it's an aux-address, or the daemon's --default-gateway).
	onLinkHosts []netip.Addr
}

// brNetfilterMode returns whether the network needs br_netfilter (useBrNf), or
// routes traffic between its containers via the host instead (useNoBrNf).
// Neither is needed unless ICC is disabled or the userland proxy is disabled.
//
// It returns an error if the network needs one of them, but neither can be used.
func (n *bridgeNetwork) brNetfilterMode() (useBrNf, useNoBrNf bool, _ error) {
	// Module br_netfilter needs to be loaded with net.bridge.bridge-nf-call-ip[6]tables
	// enabled to implement icc=false, or DNAT when the userland-proxy is disabled.
	// Unless traffic between containers is routed through the host instead.
	needBrNf := !n.config.EnableICC || !n.driver.config.EnableProxy
	if !needBrNf {
		return false, false, nil
	}
	noBrNf, err := n.driver.noBrNetfilter()
	if err != nil {
		return false, false, err
	}
	return !noBrNf, noBrNf, nil
}

// brNetfilterProbe is used to check whether br_netfilter is usable, it can be
// replaced by tests.
var brNetfilterProbe = brNetfilterUsable

// noBrNetfilterSupported returns true if the kernel supports routing traffic
// between containers via the host. That needs bridge port isolation (kernel
// 4.18), and noprefixroute for IPv4 addresses (4.4). It can be replaced by tests.
var noBrNetfilterSupported = func() bool {
	return kernel.CheckKernelVersion(4, 18, 0)
}

// noBrNetfilter returns true if networks that need br_netfilter must route
// traffic between containers through the host instead. That's if the driver is
// configured with NoBrNetfilter, or br_netfilter is not usable. It returns an
// error if routing via the host is needed, but the kernel doesn't support it.
//
// The check is only made once, when it's first needed (so the br_netfilter
// module isn't loaded unless a network needs it).
func (d *driver) noBrNetfilter() (bool, error) {
	d.brNfOnce.Do(func() {
		if !d.config.NoBrNetfilter {
			d.brNfErr = brNetfilterProbe(d.config.EnableIPTables, d.config.EnableIP6Tables)
			if d.brNfErr == nil {
				return
			}
		}
		if !noBrNetfilterSupported() {
			if d.config.NoBrNetfilter {
				d.noBrNfErr = errors.New("DOCKER_BRIDGE_NO_BR_NETFILTER is set, but routing traffic between containers via the host needs kernel 4.18 or later")
			} else {
				d.noBrNfErr = fmt.Errorf("br_netfilter is not usable (%v), and routing traffic between containers via the host instead needs kernel 4.18 or later", d.brNfErr)
			}
			return
		}
		d.useNoBrNf = true
		if d.brNfErr != nil {
			log.G(context.TODO()).WithError(d.brNfErr).Info("br_netfilter is not usable, routing traffic between containers via the host instead")
		}
	})
	return d.useNoBrNf, d.noBrNfErr
}

// setupNoBrNetfilter is a bridge setup step, used in place of the br_netfilter
// setup steps when the driver is configured with NoBrNetfilter. It works out
// how the network will route traffic between containers through the host.
//
// Routing through the host is only possible for an address family if the host
// has an address on the bridge, and forwarding is enabled. If the network's
// default gateway is not the host's address, containers route the network's
// prefix via the host's address, but still reach the default gateway directly.
//
// When the network is configured with InhibitIPv4, the gateway address is not
// assigned to the bridge by the daemon. Containers still use it as their default
// gateway, so it's expected to be assigned by the user. If it is, when an
// endpoint is created, the endpoint routes the network's IPv4 prefix via that
// address. Otherwise, it gets the usual on-link route. But, if the network is
// also internal, no gateway address is allocated (see GetSkipGwAlloc), so there's
// nothing to route via.
func (n *bridgeNetwork) setupNoBrNetfilter(config *networkConfiguration, i *bridgeInterface, bridgeExisted bool) error {
	d := n.driver
	var nc noBrNfConfig
	nc.isolatePorts = !config.EnableICC

	if d.config.EnableIPTables && config.EnableIPv4 &&
		!config.GwModeIPv4.isolated() && (!config.InhibitIPv4 || !config.Internal) && i.bridgeIPv4 != nil {
		// For IPv4, the kernel checks the setting for the interface a packet arrives on.
		if enabled, err := getKernelBoolParam("/proc/sys/net/ipv4/conf/" + config.BridgeName + "/forwarding"); err != nil {
			return fmt.Errorf("checking IPv4 forwarding: %w", err)
		} else if enabled {
			gw, ok := netip.AddrFromSlice(i.bridgeIPv4.IP)
			if !ok {
				return fmt.Errorf("invalid bridge address %s", i.bridgeIPv4)
			}
			nc.gw4 = gw.Unmap()
			nc.checkGw4 = config.InhibitIPv4
			if err := nc.addOnLinkHost(config.DefaultGatewayIPv4, nc.gw4); err != nil {
				return err
			}
		}
	}

	if d.config.EnableIP6Tables && config.EnableIPv6 &&
		!config.GwModeIPv6.isolated() && i.bridgeIPv6 != nil {
		// For IPv6, the kernel only checks the global setting.
		if enabled, err := getKernelBoolParam(ipv6ForwardConfAll); err != nil {
			return fmt.Errorf("checking IPv6 forwarding: %w", err)
		} else if enabled {
			gw, ok := netip.AddrFromSlice(i.bridgeIPv6.IP)
			if !ok {
				return fmt.Errorf("invalid bridge address %s", i.bridgeIPv6)
			}
			nc.gw6 = gw
			if err := nc.addOnLinkHost(config.DefaultGatewayIPv6, nc.gw6); err != nil {
				return err
			}
		}
	}

	if nc.isolatePorts {
		// A new bridge has no ports yet.
		if bridgeExisted {
			if err := isolateExistingPorts(i); err != nil {
				return err
			}
		}
		warnIfNotRouted(config, nc)
	}

	log.G(context.TODO()).WithFields(log.Fields{
		"bridge":       config.BridgeName,
		"isolatePorts": nc.isolatePorts,
		"gw4":          nc.gw4,
		"gw6":          nc.gw6,
		"onLinkHosts":  nc.onLinkHosts,
	}).Info("Routing traffic between containers via the host, not using br_netfilter")

	n.Lock()
	n.noBrNf = nc
	n.Unlock()
	n.warnIfBrNetfilterActive(nc)
	return nil
}

// warnIfNotRouted logs a warning for each IP version that's enabled on a
// network with ICC disabled, but can't be routed via the host. Because the
// network's bridge ports are isolated, traffic of that IP version between
// containers on the network is blocked. Even traffic that would be allowed
// with br_netfilter, such as traffic over legacy links.
//
// No warning is needed for an IP version with gateway mode "isolated", there's
// no gateway. And, when an IPv4 gateway address is only usable if it's assigned
// to the bridge (inhibit_ipv4), endpoints check that when they're created.
//
// It returns the IP versions it warned about.
func warnIfNotRouted(config *networkConfiguration, nc noBrNfConfig) (blocked []string) {
	for _, f := range []struct {
		name    string
		enabled bool
		routed  bool
		needs   string
	}{
		{
			name:    "IPv4",
			enabled: config.EnableIPv4 && !config.GwModeIPv4.isolated(),
			routed:  nc.gw4.IsValid(),
			needs:   "the daemon option iptables, and IPv4 forwarding on the bridge",
		},
		{
			name:    "IPv6",
			enabled: config.EnableIPv6 && !config.GwModeIPv6.isolated(),
			routed:  nc.gw6.IsValid(),
			needs:   "the daemon option ip6tables, and IPv6 forwarding",
		},
	} {
		if f.name == "IPv4" && config.InhibitIPv4 && config.Internal {
			f.needs = "a gateway address, but the network is internal and has inhibit_ipv4 set"
		}
		if f.enabled && !f.routed {
			log.G(context.TODO()).WithField("bridge", config.BridgeName).Warnf(
				"Inter-container communication is disabled, and %[1]s traffic between containers on the network can't be routed via the host, so it's blocked. Routing %[1]s via the host needs %[2]s", f.name, f.needs)
			blocked = append(blocked, f.name)
		}
	}
	return blocked
}

// isolateExistingPorts isolates veth ports that are already attached to the
// bridge, when a network is restored.
//
// If containers kept running while the daemon restarted (live-restore), and the
// network didn't route traffic via the host before the restart, the containers
// still have on-link routes to the network's prefix, and their ports aren't
// isolated. So, without br_netfilter, they could reach other containers on the
// network directly, ignoring icc=false. Isolating their ports means they can't.
// But, because replies are sent directly too, they can't communicate with other
// containers on the network at all (except via the userland proxy) until they're
// restarted, and get new endpoints.
func isolateExistingPorts(i *bridgeInterface) error {
	ports, err := existingDaemonPorts(i)
	if err != nil {
		return err
	}
	var isolated []string
	for _, l := range ports {
		if pi, err := i.nlh.LinkGetProtinfo(l); err == nil && pi.Isolated {
			continue
		}
		if err := i.nlh.LinkSetIsolated(l, true); err != nil {
			// The container may have exited since the links were listed.
			if errors.Is(err, unix.ENODEV) {
				continue
			}
			return fmt.Errorf("setting bridge port %s isolated: %w", l.Attrs().Name, err)
		}
		isolated = append(isolated, l.Attrs().Name)
	}
	if len(isolated) > 0 {
		log.G(context.TODO()).WithFields(log.Fields{
			"bridge": i.Link.Attrs().Name,
			"ports":  isolated,
		}).Warn("Isolated bridge ports of containers that were running before the daemon restarted, because inter-container communication is disabled and the network now routes traffic between containers via the host. Restart those containers to restore communication with other containers on the network")
	}
	return nil
}

// restoreBrNetfilterPorts is a bridge setup step for a network that uses
// br_netfilter, when the bridge already exists. It updates veth ports that are
// already attached to the bridge, in case the network routed traffic between
// containers via the host before the daemon restarted.
//
// If containers kept running while the daemon restarted (live-restore), their
// ports may be isolated, and they won't have hairpin mode. With br_netfilter,
// packets DNATed to another container on the network are bridged to it, so they'd
// be dropped by isolated ports. And, without the userland proxy, a container
// needs hairpin mode to reach its own published port. So, on a network with ICC
// disabled (the daemon only isolates ports on those networks), clear isolation.
// And, set hairpin mode if the proxy is disabled.
//
// The containers still route the network's prefix via the host, and the host
// no longer drops ICMP redirects. That's fine, br_netfilter applies the ICC
// rules to packets they send directly to each other after a redirect.
//
// This step must run after br_netfilter is enabled and the network's firewall
// rules have been created (nftables rules are flushed when the daemon starts), so
// the ICC rules apply to bridged packets before ports are no longer isolated.
func restoreBrNetfilterPorts(config *networkConfiguration, i *bridgeInterface, hairpin bool) error {
	ports, err := existingDaemonPorts(i)
	if err != nil {
		return err
	}
	return setBrNetfilterPortFlags(i.nlh, ports, !config.EnableICC, hairpin)
}

// setBrNetfilterPortFlags clears isolation and/or sets hairpin mode on ports. The
// current settings aren't checked first, because each check would dump the
// settings of all bridge ports on the host.
func setBrNetfilterPortFlags(nlh nlwrap.Handle, ports []netlink.Link, clearIsolation, hairpin bool) error {
	for _, l := range ports {
		// The container may have exited since the links were listed, ignore ENODEV.
		if clearIsolation {
			if err := nlh.LinkSetIsolated(l, false); err != nil && !errors.Is(err, unix.ENODEV) {
				return fmt.Errorf("clearing isolation on bridge port %s: %w", l.Attrs().Name, err)
			}
		}
		if hairpin {
			if err := nlh.LinkSetHairpin(l, true); err != nil && !errors.Is(err, unix.ENODEV) {
				return fmt.Errorf("setting hairpin mode on bridge port %s: %w", l.Attrs().Name, err)
			}
		}
	}
	return nil
}

// existingDaemonPorts returns veth interfaces attached to the bridge that look
// like they were created by the daemon. Other interfaces may have been attached
// to a user-managed bridge, they're left alone.
func existingDaemonPorts(i *bridgeInterface) ([]netlink.Link, error) {
	if i.Link == nil {
		return nil, nil
	}
	links, err := i.nlh.LinkList()
	if err != nil {
		return nil, fmt.Errorf("listing links attached to bridge %s: %w", i.Link.Attrs().Name, err)
	}
	var ports []netlink.Link
	for _, l := range links {
		name := l.Attrs().Name
		if l.Attrs().MasterIndex == i.Link.Attrs().Index && l.Type() == "veth" &&
			len(name) == vethLen && strings.HasPrefix(name, vethPrefix) {
			ports = append(ports, l)
		}
	}
	return ports, nil
}

// brNetfilterActiveCheck is used to check whether br_netfilter is active, it can
// be replaced by tests.
var brNetfilterActiveCheck = brNetfilterActive

// warnIfBrNetfilterActive logs a warning if the network routes traffic between
// its containers via the host, but br_netfilter is active.
//
// br_netfilter can become active after the daemon decided not to use it - for
// example, if the daemon couldn't load the module, but something else loaded it
// later. Then, packets DNATed from one container to another on the same network
// are bridged between them, rather than routed via the host. On a network with
// ICC disabled, the bridge ports are isolated, so those packets are dropped. And,
// packets from a container to its own published port need hairpin mode, which
// isn't set. So, some traffic between containers on the network will be blocked,
// until the daemon is restarted and finds that br_netfilter is usable.
//
// It's called when the network is set up, and again for each new endpoint, not
// just once per network. That's deliberate: br_netfilter becoming active after
// the network was set up is noticed. And, because this is a misconfiguration
// that breaks some traffic, the warning appears in the log next to each
// affected container's start - where it's likely to be seen, and included in
// log snippets in bug reports. It's a warning rather than an error because most
// traffic still works. Failing to set up the network, or to start containers,
// would break all of it.
//
// It returns true if it logged a warning.
func (n *bridgeNetwork) warnIfBrNetfilterActive(nc noBrNfConfig) bool {
	if !nc.isolatePorts && !nc.gw4.IsValid() && !nc.gw6.IsValid() {
		return false
	}
	d := n.driver
	if !brNetfilterActiveCheck(d.config.EnableIPTables && n.config.EnableIPv4, d.config.EnableIP6Tables && n.config.EnableIPv6) {
		return false
	}
	l := log.G(context.TODO()).WithField("bridge", n.config.BridgeName)
	if d.config.NoBrNetfilter {
		l.Warn("DOCKER_BRIDGE_NO_BR_NETFILTER is set, but br_netfilter is enabled. Some traffic between containers on the network may be blocked. Disable net.bridge.bridge-nf-call-iptables and net.bridge.bridge-nf-call-ip6tables, or unset DOCKER_BRIDGE_NO_BR_NETFILTER")
	} else {
		l.Warn("br_netfilter was not usable when the daemon started, so this network routes traffic between containers via the host, but br_netfilter is now enabled. Some traffic between containers on the network may be blocked. Restart the daemon to use br_netfilter")
	}
	return true
}

// addOnLinkHost adds defGw to nc.onLinkHosts, if it's set and it's not the
// prefix gateway.
func (nc *noBrNfConfig) addOnLinkHost(defGw net.IP, prefixGw netip.Addr) error {
	if defGw == nil {
		return nil
	}
	addr, ok := netip.AddrFromSlice(defGw)
	if !ok {
		return fmt.Errorf("invalid default gateway address %s", defGw)
	}
	if addr = addr.Unmap(); addr != prefixGw {
		nc.onLinkHosts = append(nc.onLinkHosts, addr)
	}
	return nil
}

// setupEndpointNoBrNetfilter configures a new endpoint for routing through the
// host, if the network needs it. host is the host side of the endpoint's veth,
// which must already be attached to the bridge.
func (n *bridgeNetwork) setupEndpointNoBrNetfilter(nlh nlwrap.Handle, host netlink.Link, ifInfo driverapi.InterfaceInfo) error {
	n.Lock()
	nc := n.noBrNf
	n.Unlock()

	// Warn for each endpoint, not just once per network, see the function's comment.
	n.warnIfBrNetfilterActive(nc)

	if nc.isolatePorts {
		if err := nlh.LinkSetIsolated(host, true); err != nil {
			return fmt.Errorf("setting bridge port %s isolated: %w", host.Attrs().Name, err)
		}
	}
	if nc.checkGw4 && nc.gw4.IsValid() {
		if ok, err := n.bridgeHasAddr(nlh, nc.gw4); err != nil {
			return err
		} else if !ok {
			// The gateway may be on another device attached to the bridge, that's
			// a supported configuration. So, say what won't work rather than
			// suggesting a fix.
			msg := "Network has inhibit_ipv4 set, and its gateway address is not assigned to the bridge, so IPv4 traffic between containers on the network can't be routed via the host. "
			if nc.isolatePorts {
				msg += "Inter-container communication is disabled, so the container can't communicate with other containers on the network using IPv4"
			} else {
				msg += "Without br_netfilter, the container can't reach ports published by other containers on the network using IPv4"
			}
			log.G(context.TODO()).WithFields(log.Fields{
				"bridge":  n.config.BridgeName,
				"gateway": nc.gw4,
			}).Warn(msg)
			nc.gw4 = netip.Addr{}
		}
	}
	if nc.gw4.IsValid() || nc.gw6.IsValid() {
		ifInfo.SetPrefixGateways(nc.gw4, nc.gw6)
		if len(nc.onLinkHosts) > 0 {
			ifInfo.SetOnLinkHosts(nc.onLinkHosts...)
		}
	}
	return nil
}

// bridgeHasAddr returns true if addr is assigned to the network's bridge.
func (n *bridgeNetwork) bridgeHasAddr(nlh nlwrap.Handle, addr netip.Addr) (bool, error) {
	link, err := nlh.LinkByName(n.config.BridgeName)
	if err != nil {
		return false, fmt.Errorf("finding bridge %s: %w", n.config.BridgeName, err)
	}
	family := netlink.FAMILY_V4
	if addr.Is6() {
		family = netlink.FAMILY_V6
	}
	addrs, err := nlh.AddrList(link, family)
	if err != nil {
		return false, fmt.Errorf("listing addresses on bridge %s: %w", n.config.BridgeName, err)
	}
	for _, a := range addrs {
		if ba, ok := netip.AddrFromSlice(a.IP); ok && ba.Unmap() == addr {
			return true, nil
		}
	}
	return false, nil
}
