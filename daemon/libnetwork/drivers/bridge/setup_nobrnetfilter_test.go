//go:build linux

package bridge

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/moby/moby/v2/daemon/internal/netiputil"
	"github.com/moby/moby/v2/daemon/libnetwork/drivers/bridge/internal/firewaller"
	"github.com/moby/moby/v2/daemon/libnetwork/drvregistry"
	"github.com/moby/moby/v2/daemon/libnetwork/netlabel"
	"github.com/moby/moby/v2/daemon/libnetwork/ns"
	"github.com/moby/moby/v2/internal/testutil/netnsutils"
	"github.com/moby/moby/v2/internal/testutil/storeutils"
	"github.com/vishvananda/netlink"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
)

// TestNoBrNetfilterForwardingSysctls checks that traffic between containers is
// only routed via the host if the kernel will forward it. For IPv4, that depends
// on the bridge's own sysctl (inherited from "default" when it's created). For
// IPv6, it depends on the global sysctl.
func TestNoBrNetfilterForwardingSysctls(t *testing.T) {
	for _, tc := range []struct {
		global, bridge string
		expGw4, expGw6 bool
	}{
		{global: "0", bridge: "0"},
		{global: "0", bridge: "1", expGw4: true},
		{global: "1", bridge: "0", expGw6: true},
		{global: "1", bridge: "1", expGw4: true, expGw6: true},
	} {
		t.Run("global="+tc.global+",bridge="+tc.bridge, func(t *testing.T) {
			defer netnsutils.SetupTestOSContext(t)()
			useStubFirewaller(t)

			// Changing a global setting also changes "default", so set "default" last.
			for _, s := range []struct{ path, val string }{
				{"/proc/sys/net/ipv4/ip_forward", tc.global},
				{"/proc/sys/net/ipv4/conf/default/forwarding", tc.bridge},
				{"/proc/sys/net/ipv6/conf/all/forwarding", tc.global},
				{"/proc/sys/net/ipv6/conf/default/forwarding", tc.bridge},
			} {
				assert.NilError(t, os.WriteFile(s.path, []byte(s.val), 0o644))
			}

			d, err := newDriver(storeutils.NewTempStore(t), Configuration{
				EnableIPTables:  true,
				EnableIP6Tables: true,
				EnableProxy:     true,
				ProxyPath:       "/dummy/path/to/proxy",
				NoBrNetfilter:   true,
			}, &drvregistry.PortMappers{})
			assert.NilError(t, err)

			ipd4, ipd6 := getIPv4Data(t), getIPv6Data(t)
			err = d.CreateNetwork(t.Context(), "net1", map[string]any{
				netlabel.GenericData: &networkConfiguration{
					BridgeName: "br-fwd",
					EnableIPv4: true,
					EnableIPv6: true,
				},
			}, nil, ipd4, ipd6)
			assert.NilError(t, err)

			te := newTestEndpoint46(ipd4[0].Pool, ipd6[0].Pool, 11)
			err = d.CreateEndpoint(t.Context(), "net1", "ep1", te.Interface(), nil)
			assert.NilError(t, err)
			assert.Check(t, is.Equal(te.iface.prefixGw4.IsValid(), tc.expGw4))
			assert.Check(t, is.Equal(te.iface.prefixGw6.IsValid(), tc.expGw6))
		})
	}
}

func TestNoBrNetfilter(t *testing.T) {
	testcases := []struct {
		name         string
		icc          bool
		proxy        bool
		noForwarding bool
		auxDefaultGw bool
		expIsolated  bool
		expPrefixGws bool
	}{
		{
			name:         "icc=false",
			proxy:        true,
			expIsolated:  true,
			expPrefixGws: true,
		},
		{
			name:         "icc=true, no proxy",
			icc:          true,
			expPrefixGws: true,
		},
		{
			name:  "icc=true, proxy",
			icc:   true,
			proxy: true,
		},
		{
			name:         "icc=false, aux default gateway",
			proxy:        true,
			auxDefaultGw: true,
			expIsolated:  true,
			expPrefixGws: true,
		},
		{
			name:         "icc=true, no proxy, aux default gateway",
			icc:          true,
			auxDefaultGw: true,
			expPrefixGws: true,
		},
		{
			name:         "icc=false, no forwarding",
			proxy:        true,
			noForwarding: true,
			expIsolated:  true,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			defer netnsutils.SetupTestOSContext(t)()
			useStubFirewaller(t)

			fwd := "1"
			if tc.noForwarding {
				fwd = "0"
			}
			// Set "all" before creating the bridge, so the bridge inherits it for IPv6.
			for _, f := range []string{"/proc/sys/net/ipv4/ip_forward", "/proc/sys/net/ipv6/conf/all/forwarding"} {
				assert.NilError(t, os.WriteFile(f, []byte(fwd), 0o644))
			}

			d, err := newDriver(storeutils.NewTempStore(t), Configuration{
				EnableIPTables:  true,
				EnableIP6Tables: true,
				EnableProxy:     tc.proxy,
				ProxyPath:       "/dummy/path/to/proxy",
				NoBrNetfilter:   true,
			}, &drvregistry.PortMappers{})
			assert.NilError(t, err)

			const brName = "br-nobrnf"
			ipd4, ipd6 := getIPv4Data(t), getIPv6Data(t)
			// A default gateway that isn't the bridge's address, as set by
			// "--aux-address DefaultGatewayIPv4=..." or the daemon's --default-gateway.
			var auxGw4, auxGw6 netip.Addr
			if tc.auxDefaultGw {
				pool4, _ := netiputil.ToPrefix(ipd4[0].Pool)
				pool6, _ := netiputil.ToPrefix(ipd6[0].Pool)
				auxGw4 = netiputil.LastAddr(pool4).Prev()
				auxGw6 = netiputil.LastAddr(pool6).Prev()
				ipd4[0].AuxAddresses = map[string]*net.IPNet{
					DefaultGatewayV4AuxKey: {IP: auxGw4.AsSlice(), Mask: ipd4[0].Pool.Mask},
				}
				ipd6[0].AuxAddresses = map[string]*net.IPNet{
					DefaultGatewayV6AuxKey: {IP: auxGw6.AsSlice(), Mask: ipd6[0].Pool.Mask},
				}
			}
			err = d.CreateNetwork(t.Context(), "net1", map[string]any{
				netlabel.GenericData: &networkConfiguration{
					BridgeName: brName,
					EnableIPv4: true,
					EnableIPv6: true,
					EnableICC:  tc.icc,
				},
			}, nil, ipd4, ipd6)
			assert.NilError(t, err)

			te := newTestEndpoint46(ipd4[0].Pool, ipd6[0].Pool, 11)
			err = d.CreateEndpoint(t.Context(), "net1", "ep1", te.Interface(), nil)
			assert.NilError(t, err)

			if tc.expPrefixGws {
				gw4, _ := netiputil.ToPrefix(ipd4[0].Gateway)
				gw6, _ := netiputil.ToPrefix(ipd6[0].Gateway)
				assert.Check(t, is.Equal(te.iface.prefixGw4, gw4.Addr()))
				assert.Check(t, is.Equal(te.iface.prefixGw6, gw6.Addr()))
				if tc.auxDefaultGw {
					assert.Check(t, is.DeepEqual(te.iface.onLinkHosts, []netip.Addr{auxGw4, auxGw6}, cmpopts.EquateComparable(netip.Addr{})))
				} else {
					assert.Check(t, is.Len(te.iface.onLinkHosts, 0))
				}
			} else {
				assert.Check(t, is.Equal(te.iface.prefixGw4, netip.Addr{}))
				assert.Check(t, is.Equal(te.iface.prefixGw6, netip.Addr{}))
			}

			// Find the endpoint's port on the bridge, and check whether it's isolated.
			nlh := ns.NlHandle()
			br, err := nlh.LinkByName(brName)
			assert.NilError(t, err)
			links, err := nlh.LinkList()
			assert.NilError(t, err)
			var nPorts int
			for _, l := range links {
				if l.Attrs().MasterIndex != br.Attrs().Index {
					continue
				}
				nPorts++
				pi, err := nlh.LinkGetProtinfo(l)
				assert.NilError(t, err)
				assert.Check(t, is.Equal(pi.Isolated, tc.expIsolated), "port %s", l.Attrs().Name)
				// Hairpin mode is only needed with br_netfilter.
				assert.Check(t, !pi.Hairpin, "port %s has hairpin mode", l.Attrs().Name)
			}
			assert.Check(t, is.Equal(nPorts, 1))

			// ICMP redirects must be dropped if traffic is routed via the host.
			fw := d.firewaller.(*firewaller.StubFirewaller)
			fwn := fw.Networks[brName]
			assert.Assert(t, fwn != nil)
			assert.Check(t, is.Equal(fwn.Config4.DropRedirects, tc.expPrefixGws))
			assert.Check(t, is.Equal(fwn.Config6.DropRedirects, tc.expPrefixGws))
			// Conntrack sees packets within the network if they're routed via the host.
			assert.Check(t, is.Equal(fwn.Config4.ConntrackIntraNetwork, tc.expPrefixGws))
			assert.Check(t, is.Equal(fwn.Config6.ConntrackIntraNetwork, tc.expPrefixGws))
		})
	}
}

// TestNoBrNetfilterInhibitIPv4 checks that, when a network has InhibitIPv4 set,
// endpoints only route the network's IPv4 prefix via the gateway address if
// it's been assigned to the bridge.
func TestNoBrNetfilterInhibitIPv4(t *testing.T) {
	for _, assignGw := range []bool{false, true} {
		t.Run(fmt.Sprintf("assignGw=%v", assignGw), func(t *testing.T) {
			defer netnsutils.SetupTestOSContext(t)()
			useStubFirewaller(t)
			for _, f := range []string{"/proc/sys/net/ipv4/ip_forward", "/proc/sys/net/ipv6/conf/all/forwarding"} {
				assert.NilError(t, os.WriteFile(f, []byte("1"), 0o644))
			}

			d, err := newDriver(storeutils.NewTempStore(t), Configuration{
				EnableIPTables:  true,
				EnableIP6Tables: true,
				EnableProxy:     true,
				ProxyPath:       "/dummy/path/to/proxy",
				NoBrNetfilter:   true,
			}, &drvregistry.PortMappers{})
			assert.NilError(t, err)

			const brName = "br-inhibit"
			ipd4, ipd6 := getIPv4Data(t), getIPv6Data(t)
			err = d.CreateNetwork(t.Context(), "net1", map[string]any{
				netlabel.GenericData: &networkConfiguration{
					BridgeName:  brName,
					EnableIPv4:  true,
					EnableIPv6:  true,
					InhibitIPv4: true,
				},
			}, nil, ipd4, ipd6)
			assert.NilError(t, err)

			nlh := ns.NlHandle()
			br, err := nlh.LinkByName(brName)
			assert.NilError(t, err)
			addrs, err := nlh.AddrList(br, netlink.FAMILY_V4)
			assert.NilError(t, err)
			assert.Assert(t, is.Len(addrs, 0), "the daemon must not assign an IPv4 address to the bridge")
			if assignGw {
				assert.NilError(t, nlh.AddrAdd(br, &netlink.Addr{IPNet: ipd4[0].Gateway}))
			}

			te := newTestEndpoint46(ipd4[0].Pool, ipd6[0].Pool, 11)
			err = d.CreateEndpoint(t.Context(), "net1", "ep1", te.Interface(), nil)
			assert.NilError(t, err)

			gw6, _ := netiputil.ToPrefix(ipd6[0].Gateway)
			assert.Check(t, is.Equal(te.iface.prefixGw6, gw6.Addr()))
			if assignGw {
				gw4, _ := netiputil.ToPrefix(ipd4[0].Gateway)
				assert.Check(t, is.Equal(te.iface.prefixGw4, gw4.Addr()))
			} else {
				assert.Check(t, is.Equal(te.iface.prefixGw4, netip.Addr{}))
			}

			// Endpoints may not route IPv4 via the host, so the firewaller mustn't
			// assume conntrack sees IPv4 packets between containers.
			fwn := d.firewaller.(*firewaller.StubFirewaller).Networks[brName]
			assert.Assert(t, fwn != nil)
			assert.Check(t, !fwn.Config4.ConntrackIntraNetwork)
			assert.Check(t, fwn.Config6.ConntrackIntraNetwork)
		})
	}
}

// TestNoBrNetfilterInhibitIPv4Internal checks that an internal network with
// InhibitIPv4 set doesn't route IPv4 via the host, because no IPv4 gateway address
// is allocated.
func TestNoBrNetfilterInhibitIPv4Internal(t *testing.T) {
	defer netnsutils.SetupTestOSContext(t)()
	useStubFirewaller(t)
	assert.NilError(t, os.WriteFile("/proc/sys/net/ipv4/ip_forward", []byte("1"), 0o644))

	d, err := newDriver(storeutils.NewTempStore(t), Configuration{
		EnableIPTables: true,
		EnableProxy:    true,
		ProxyPath:      "/dummy/path/to/proxy",
		NoBrNetfilter:  true,
	}, &drvregistry.PortMappers{})
	assert.NilError(t, err)

	const brName = "br-inhibit"
	err = d.CreateNetwork(t.Context(), "net1", map[string]any{
		netlabel.GenericData: &networkConfiguration{
			BridgeName:  brName,
			EnableIPv4:  true,
			InhibitIPv4: true,
			Internal:    true,
		},
	}, nil, getIPv4Data(t), nil)
	assert.NilError(t, err)

	assert.Check(t, !d.networks["net1"].noBrNf.gw4.IsValid())
	fwn := d.firewaller.(*firewaller.StubFirewaller).Networks[brName]
	assert.Assert(t, fwn != nil)
	assert.Check(t, !fwn.Config4.DropRedirects)
}

// TestNoBrNetfilterIsolateExistingPorts checks that, when an ICC-disabled
// network that routes via the host is created on a bridge that already has
// container ports (restored after a live-restore), those ports are isolated.
func TestNoBrNetfilterIsolateExistingPorts(t *testing.T) {
	defer netnsutils.SetupTestOSContext(t)()
	useStubFirewaller(t)
	assert.NilError(t, os.WriteFile("/proc/sys/net/ipv4/ip_forward", []byte("1"), 0o644))

	nlh := ns.NlHandle()
	const brName = "br-restored"
	assert.NilError(t, nlh.LinkAdd(&netlink.Bridge{LinkAttrs: netlink.LinkAttrs{Name: brName}}))
	br, err := nlh.LinkByName(brName)
	assert.NilError(t, err)

	// A port that looks like it was created by the daemon, and one that doesn't.
	ports := map[string]bool{"veth1234567": true, "other0": false}
	for name := range ports {
		assert.NilError(t, nlh.LinkAdd(&netlink.Veth{
			LinkAttrs: netlink.LinkAttrs{Name: name, MasterIndex: br.Attrs().Index},
			PeerName:  name + "p",
		}))
	}

	d, err := newDriver(storeutils.NewTempStore(t), Configuration{
		EnableIPTables: true,
		EnableProxy:    true,
		ProxyPath:      "/dummy/path/to/proxy",
		NoBrNetfilter:  true,
	}, &drvregistry.PortMappers{})
	assert.NilError(t, err)

	err = d.CreateNetwork(t.Context(), "net1", map[string]any{
		netlabel.GenericData: &networkConfiguration{
			BridgeName: brName,
			EnableIPv4: true,
		},
	}, nil, getIPv4Data(t), nil)
	assert.NilError(t, err)

	for name, expIsolated := range ports {
		l, err := nlh.LinkByName(name)
		assert.NilError(t, err)
		pi, err := nlh.LinkGetProtinfo(l)
		assert.NilError(t, err)
		assert.Check(t, is.Equal(pi.Isolated, expIsolated), "port %s", name)
	}
}

// TestBrNetfilterRestorePorts checks that, when a network that uses br_netfilter
// is created on a bridge that already has container ports (restored after a
// live-restore, when the network routed traffic via the host before the restart),
// isolation is cleared if ICC is disabled, and hairpin mode is set if the proxy
// is disabled.
func TestBrNetfilterRestorePorts(t *testing.T) {
	testcases := []struct {
		name       string
		icc, proxy bool
	}{
		{name: "icc=false, proxy", proxy: true},
		{name: "icc=false, no proxy"},
		{name: "icc=true, no proxy", icc: true},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			defer netnsutils.SetupTestOSContext(t)()
			useStubFirewaller(t)
			origProbe := brNetfilterProbe
			brNetfilterProbe = func(bool, bool) error { return nil }
			defer func() { brNetfilterProbe = origProbe }()

			nlh := ns.NlHandle()
			const brName = "br-restored"
			assert.NilError(t, nlh.LinkAdd(&netlink.Bridge{LinkAttrs: netlink.LinkAttrs{Name: brName}}))
			br, err := nlh.LinkByName(brName)
			assert.NilError(t, err)

			// Ports that look like they were created by the daemon, isolated and not
			// isolated. And, an isolated port that wasn't created by the daemon.
			ports := []struct {
				name       string
				daemonPort bool
				isolated   bool
			}{
				{name: "veth1234567", daemonPort: true, isolated: true},
				{name: "vethabcdefg", daemonPort: true},
				{name: "other0", isolated: true},
			}
			for _, p := range ports {
				assert.NilError(t, nlh.LinkAdd(&netlink.Veth{
					LinkAttrs: netlink.LinkAttrs{Name: p.name, MasterIndex: br.Attrs().Index},
					PeerName:  p.name + "p",
				}))
				if p.isolated {
					l, err := nlh.LinkByName(p.name)
					assert.NilError(t, err)
					assert.NilError(t, nlh.LinkSetIsolated(l, true))
				}
			}

			d, err := newDriver(storeutils.NewTempStore(t), Configuration{
				EnableIPTables: true,
				EnableProxy:    tc.proxy,
				ProxyPath:      "/dummy/path/to/proxy",
			}, &drvregistry.PortMappers{})
			assert.NilError(t, err)

			err = d.CreateNetwork(t.Context(), "net1", map[string]any{
				netlabel.GenericData: &networkConfiguration{
					BridgeName: brName,
					EnableIPv4: true,
					EnableICC:  tc.icc,
				},
			}, nil, getIPv4Data(t), nil)
			assert.NilError(t, err)

			for _, p := range ports {
				l, err := nlh.LinkByName(p.name)
				assert.NilError(t, err)
				pi, err := nlh.LinkGetProtinfo(l)
				assert.NilError(t, err)
				expIsolated := p.isolated && (!p.daemonPort || tc.icc)
				assert.Check(t, is.Equal(pi.Isolated, expIsolated), "port %s isolated", p.name)
				assert.Check(t, is.Equal(pi.Hairpin, p.daemonPort && !tc.proxy), "port %s hairpin", p.name)
			}
		})
	}
}

// newNetworkHookFirewaller calls onNewNetwork before creating a network.
type newNetworkHookFirewaller struct {
	firewaller.Firewaller
	onNewNetwork func()
}

func (fw newNetworkHookFirewaller) NewNetwork(ctx context.Context, nc firewaller.NetworkConfig) (firewaller.Network, error) {
	fw.onNewNetwork()
	return fw.Firewaller.NewNetwork(ctx, nc)
}

// TestBrNetfilterRestorePortsOrder checks that, when an icc=false network that
// uses br_netfilter is restored, existing ports stay isolated until the network's
// firewall rules are in place. When the daemon starts, nftables rules are flushed,
// so there's nothing else to block traffic between running containers.
func TestBrNetfilterRestorePortsOrder(t *testing.T) {
	defer netnsutils.SetupTestOSContext(t)()
	useStubFirewaller(t)
	origProbe := brNetfilterProbe
	brNetfilterProbe = func(bool, bool) error { return nil }
	defer func() { brNetfilterProbe = origProbe }()

	nlh := ns.NlHandle()
	const brName = "br-restored"
	const portName = "veth1234567"
	assert.NilError(t, nlh.LinkAdd(&netlink.Bridge{LinkAttrs: netlink.LinkAttrs{Name: brName}}))
	br, err := nlh.LinkByName(brName)
	assert.NilError(t, err)
	assert.NilError(t, nlh.LinkAdd(&netlink.Veth{
		LinkAttrs: netlink.LinkAttrs{Name: portName, MasterIndex: br.Attrs().Index},
		PeerName:  portName + "p",
	}))
	port, err := nlh.LinkByName(portName)
	assert.NilError(t, err)
	assert.NilError(t, nlh.LinkSetIsolated(port, true))
	isIsolated := func() bool {
		t.Helper()
		pi, err := nlh.LinkGetProtinfo(port)
		assert.NilError(t, err)
		return pi.Isolated
	}

	d, err := newDriver(storeutils.NewTempStore(t), Configuration{EnableIPTables: true}, &drvregistry.PortMappers{})
	assert.NilError(t, err)
	var hookCalled bool
	d.firewaller = newNetworkHookFirewaller{
		Firewaller: d.firewaller,
		onNewNetwork: func() {
			hookCalled = true
			assert.Check(t, isIsolated(), "isolation cleared before firewall rules were created")
		},
	}

	err = d.CreateNetwork(t.Context(), "net1", map[string]any{
		netlabel.GenericData: &networkConfiguration{BridgeName: brName, EnableIPv4: true},
	}, nil, getIPv4Data(t), nil)
	assert.NilError(t, err)
	assert.Check(t, hookCalled)
	assert.Check(t, !isIsolated())
}

// TestBrNetfilterPortFlagsDeletedPort checks that it's not an error if a port is
// deleted after ports are listed, because its container exited.
func TestBrNetfilterPortFlagsDeletedPort(t *testing.T) {
	defer netnsutils.SetupTestOSContext(t)()
	nlh := ns.NlHandle()
	assert.NilError(t, nlh.LinkAdd(&netlink.Bridge{LinkAttrs: netlink.LinkAttrs{Name: "br-test"}}))
	br, err := nlh.LinkByName("br-test")
	assert.NilError(t, err)
	assert.NilError(t, nlh.LinkAdd(&netlink.Veth{
		LinkAttrs: netlink.LinkAttrs{Name: "veth1234567", MasterIndex: br.Attrs().Index},
		PeerName:  "peer0",
	}))
	port, err := nlh.LinkByName("veth1234567")
	assert.NilError(t, err)
	assert.NilError(t, nlh.LinkDel(port))
	assert.Check(t, setBrNetfilterPortFlags(nlh, []netlink.Link{port}, true, true))
}

// TestWarnIfNotRouted checks which IP versions are reported as blocked, on a
// network with ICC disabled, when they can't be routed via the host.
func TestWarnIfNotRouted(t *testing.T) {
	gw4, gw6 := netip.MustParseAddr("192.0.2.1"), netip.MustParseAddr("2001:db8::1")
	testcases := []struct {
		name       string
		config     networkConfiguration
		nc         noBrNfConfig
		expBlocked []string
	}{
		{
			name:   "both routed",
			config: networkConfiguration{EnableIPv4: true, EnableIPv6: true},
			nc:     noBrNfConfig{gw4: gw4, gw6: gw6},
		},
		{
			name:       "ipv6 not routed",
			config:     networkConfiguration{EnableIPv4: true, EnableIPv6: true},
			nc:         noBrNfConfig{gw4: gw4},
			expBlocked: []string{"IPv6"},
		},
		{
			name:       "neither routed",
			config:     networkConfiguration{EnableIPv4: true, EnableIPv6: true},
			expBlocked: []string{"IPv4", "IPv6"},
		},
		{
			name:   "ipv6 disabled",
			config: networkConfiguration{EnableIPv4: true},
			nc:     noBrNfConfig{gw4: gw4},
		},
		{
			name: "gateway mode isolated",
			config: networkConfiguration{
				EnableIPv4: true, EnableIPv6: true,
				GwModeIPv4: gwModeIsolated, GwModeIPv6: gwModeIsolated,
			},
		},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			tc.config.BridgeName = "br-test"
			assert.Check(t, is.DeepEqual(warnIfNotRouted(&tc.config, tc.nc), tc.expBlocked))
		})
	}
}

func TestBrNetfilterMode(t *testing.T) {
	testcases := []struct {
		icc, proxy, noBrNf bool
		probeErr           error
		oldKernel          bool
		expBrNf, expNoBrNf bool
		expProbe           bool
		expErr             string
	}{
		{icc: true, proxy: true},
		{icc: false, proxy: true, expBrNf: true, expProbe: true},
		{icc: true, proxy: false, expBrNf: true, expProbe: true},
		{icc: false, proxy: false, expBrNf: true, expProbe: true},
		{icc: true, proxy: true, noBrNf: true},
		{icc: false, proxy: true, noBrNf: true, expNoBrNf: true},
		{icc: true, proxy: false, noBrNf: true, expNoBrNf: true},
		{icc: false, proxy: false, noBrNf: true, expNoBrNf: true},
		// br_netfilter is not usable, traffic must be routed via the host.
		{icc: true, proxy: true, probeErr: errors.New("no br_netfilter")},
		{icc: false, proxy: true, probeErr: errors.New("no br_netfilter"), expNoBrNf: true, expProbe: true},
		{icc: true, proxy: false, probeErr: errors.New("no br_netfilter"), expNoBrNf: true, expProbe: true},
		// The kernel doesn't support routing via the host. That's fine if br_netfilter
		// is usable, or the network doesn't need it.
		{icc: false, proxy: true, oldKernel: true, expBrNf: true, expProbe: true},
		{icc: true, proxy: true, oldKernel: true, noBrNf: true},
		{
			icc: false, proxy: true, oldKernel: true, probeErr: errors.New("no br_netfilter"), expProbe: true,
			expErr: "br_netfilter is not usable (no br_netfilter), and routing traffic between containers via the host instead needs kernel 4.18 or later",
		},
		{
			icc: false, proxy: true, oldKernel: true, noBrNf: true,
			expErr: "DOCKER_BRIDGE_NO_BR_NETFILTER is set, but routing traffic between containers via the host needs kernel 4.18 or later",
		},
	}
	for _, tc := range testcases {
		name := fmt.Sprintf("icc=%v/proxy=%v/noBrNf=%v/probeErr=%v/oldKernel=%v", tc.icc, tc.proxy, tc.noBrNf, tc.probeErr, tc.oldKernel)
		t.Run(name, func(t *testing.T) {
			var probed int
			origProbe, origSupported := brNetfilterProbe, noBrNetfilterSupported
			brNetfilterProbe = func(bool, bool) error { probed++; return tc.probeErr }
			noBrNetfilterSupported = func() bool { return !tc.oldKernel }
			defer func() { brNetfilterProbe, noBrNetfilterSupported = origProbe, origSupported }()

			n := &bridgeNetwork{
				config: &networkConfiguration{EnableICC: tc.icc},
				driver: &driver{config: Configuration{EnableProxy: tc.proxy, NoBrNetfilter: tc.noBrNf}},
			}
			// Call twice, the result is cached.
			for range 2 {
				brNf, noBrNf, err := n.brNetfilterMode()
				if tc.expErr != "" {
					assert.Check(t, is.Error(err, tc.expErr))
				} else {
					assert.Check(t, err)
				}
				assert.Check(t, is.Equal(brNf, tc.expBrNf))
				assert.Check(t, is.Equal(noBrNf, tc.expNoBrNf))
			}
			if tc.expProbe {
				assert.Check(t, is.Equal(probed, 1))
			} else {
				assert.Check(t, is.Equal(probed, 0))
			}
		})
	}
}

// TestNoBrNetfilterOldKernel checks that network creation fails with a clear
// error if neither br_netfilter nor routing via the host can be used, unless
// DOCKER_IGNORE_BR_NETFILTER_ERROR is set.
func TestNoBrNetfilterOldKernel(t *testing.T) {
	origSupported := noBrNetfilterSupported
	noBrNetfilterSupported = func() bool { return false }
	defer func() { noBrNetfilterSupported = origSupported }()

	for _, ignore := range []bool{false, true} {
		t.Run(fmt.Sprintf("ignore=%v", ignore), func(t *testing.T) {
			defer netnsutils.SetupTestOSContext(t)()
			useStubFirewaller(t)
			if ignore {
				t.Setenv("DOCKER_IGNORE_BR_NETFILTER_ERROR", "1")
			}

			d, err := newDriver(storeutils.NewTempStore(t), Configuration{
				EnableIPTables: true,
				EnableProxy:    true,
				ProxyPath:      "/dummy/path/to/proxy",
				NoBrNetfilter:  true,
			}, &drvregistry.PortMappers{})
			assert.NilError(t, err)
			err = d.CreateNetwork(t.Context(), "net1", map[string]any{
				netlabel.GenericData: &networkConfiguration{
					BridgeName: "br-oldkernel",
					EnableIPv4: true,
					EnableICC:  false,
				},
			}, nil, getIPv4Data(t), nil)
			if ignore {
				assert.Check(t, err)
				return
			}
			assert.Check(t, is.ErrorContains(err, "needs kernel 4.18 or later"))
			assert.Check(t, is.ErrorContains(err, "DOCKER_IGNORE_BR_NETFILTER_ERROR=1"))
			// The network must not have been left behind.
			_, err = ns.NlHandle().LinkByName("br-oldkernel")
			assert.Check(t, err != nil, "bridge br-oldkernel was not deleted")
		})
	}
}

// stubBrNetfilterProbe replaces the module loader, so tests don't load a real
// kernel module, and the check for per-netns sysctls, so they don't depend on
// the kernel version.
func stubBrNetfilterProbe(t *testing.T, perNetns, modLoaded bool) {
	t.Helper()
	origLoad, origPerNetns, origLoaded := brNetfilterLoadModule, brNetfilterSysctlsPerNetns, brNetfilterModuleLoaded
	brNetfilterLoadModule = func(param string) error {
		_, err := os.Stat(param)
		return err
	}
	brNetfilterSysctlsPerNetns = func() bool { return perNetns }
	brNetfilterModuleLoaded = func() bool { return modLoaded }
	t.Cleanup(func() {
		brNetfilterLoadModule, brNetfilterSysctlsPerNetns, brNetfilterModuleLoaded = origLoad, origPerNetns, origLoaded
	})
}

func TestBrNetfilterUsable(t *testing.T) {
	stubBrNetfilterProbe(t, true, false)
	dir := t.TempDir()
	param := func(name, val string) string {
		p := filepath.Join(dir, name)
		assert.NilError(t, os.WriteFile(p, []byte(val), 0o644))
		return p
	}
	enabled4 := param("enabled4", "1\n")
	enabled6 := param("enabled6", "1\n")
	disabled6 := param("disabled6", "0\n")
	missing := filepath.Join(dir, "missing")

	assert.Check(t, brNetfilterUsableAt(missing, missing, false, false))
	assert.Check(t, brNetfilterUsableAt(enabled4, enabled6, true, true))
	assert.Check(t, brNetfilterUsableAt(enabled4, missing, true, false))
	// Disabled, but writable.
	assert.Check(t, brNetfilterUsableAt(enabled4, disabled6, true, true))
	// The sysctls don't exist (for example, in a user namespace from kernel 7.4).
	assert.Check(t, is.ErrorContains(brNetfilterUsableAt(missing, missing, true, true), "missing"))
	// The sysctl for IPv4 is enabled, so br_netfilter is active even though
	// it's not usable for IPv6.
	assert.Check(t, brNetfilterUsableAt(enabled4, missing, true, true))
}

// TestBrNetfilterUsableOldKernel checks that, before kernel 5.3 when the
// br_netfilter sysctls only exist in the host's network namespace, br_netfilter
// is treated as usable if the sysctls are missing but the module is loaded.
func TestBrNetfilterUsableOldKernel(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")

	testcases := []struct {
		name      string
		perNetns  bool
		modLoaded bool
		expErr    bool
	}{
		{name: "per-netns sysctls, module loaded", perNetns: true, modLoaded: true, expErr: true},
		{name: "global sysctls, module loaded", modLoaded: true},
		{name: "global sysctls, module not loaded", expErr: true},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			stubBrNetfilterProbe(t, tc.perNetns, tc.modLoaded)

			err := brNetfilterUsableAt(missing, missing, true, true)
			if tc.expErr {
				assert.Check(t, is.ErrorContains(err, "missing"))
			} else {
				assert.Check(t, err)
			}
		})
	}
}

func TestBrNetfilterActive(t *testing.T) {
	dir := t.TempDir()
	param := func(name, val string) string {
		p := filepath.Join(dir, name)
		assert.NilError(t, os.WriteFile(p, []byte(val), 0o644))
		return p
	}
	on, off, missing := param("on", "1\n"), param("off", "0\n"), filepath.Join(dir, "missing")

	assert.Check(t, !brNetfilterActiveAt(on, on, false, false))
	assert.Check(t, brNetfilterActiveAt(on, off, true, true))
	assert.Check(t, brNetfilterActiveAt(off, on, true, true))
	assert.Check(t, !brNetfilterActiveAt(off, on, true, false))
	assert.Check(t, !brNetfilterActiveAt(off, off, true, true))
	assert.Check(t, !brNetfilterActiveAt(missing, missing, true, true))
}

// TestHairpinMode checks that bridge ports only get hairpin mode when the userland
// proxy is disabled and the network uses br_netfilter.
func TestHairpinMode(t *testing.T) {
	testcases := []struct {
		name       string
		proxy      bool
		brNfErr    error
		expHairpin bool
	}{
		{name: "proxy", proxy: true},
		{name: "no proxy, br_netfilter", expHairpin: true},
		{name: "no proxy, no br_netfilter", brNfErr: errors.New("no br_netfilter")},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			defer netnsutils.SetupTestOSContext(t)()
			useStubFirewaller(t)
			origProbe := brNetfilterProbe
			brNetfilterProbe = func(bool, bool) error { return tc.brNfErr }
			defer func() { brNetfilterProbe = origProbe }()
			assert.NilError(t, os.WriteFile("/proc/sys/net/ipv4/ip_forward", []byte("1"), 0o644))

			d, err := newDriver(storeutils.NewTempStore(t), Configuration{
				EnableIPTables: true,
				EnableProxy:    tc.proxy,
				ProxyPath:      "/dummy/path/to/proxy",
			}, &drvregistry.PortMappers{})
			assert.NilError(t, err)

			const brName = "br-hairpin"
			ipd4 := getIPv4Data(t)
			err = d.CreateNetwork(t.Context(), "net1", map[string]any{
				netlabel.GenericData: &networkConfiguration{
					BridgeName: brName,
					EnableIPv4: true,
					EnableICC:  true,
				},
			}, nil, ipd4, nil)
			assert.NilError(t, err)
			te := newTestEndpoint(ipd4[0].Pool, 11)
			assert.NilError(t, d.CreateEndpoint(t.Context(), "net1", "ep1", te.Interface(), nil))

			nlh := ns.NlHandle()
			br, err := nlh.LinkByName(brName)
			assert.NilError(t, err)
			links, err := nlh.LinkList()
			assert.NilError(t, err)
			var nPorts int
			for _, l := range links {
				if l.Attrs().MasterIndex != br.Attrs().Index {
					continue
				}
				nPorts++
				pi, err := nlh.LinkGetProtinfo(l)
				assert.NilError(t, err)
				assert.Check(t, is.Equal(pi.Hairpin, tc.expHairpin), "port %s", l.Attrs().Name)
			}
			assert.Check(t, is.Equal(nPorts, 1))
		})
	}
}

func TestWarnIfBrNetfilterActive(t *testing.T) {
	gw4 := netip.MustParseAddr("192.168.1.1")
	testcases := []struct {
		name    string
		nc      noBrNfConfig
		active  bool
		expWarn bool
	}{
		{name: "not routed via host", active: true},
		{name: "routed, br_netfilter inactive", nc: noBrNfConfig{gw4: gw4}},
		{name: "routed, br_netfilter active", nc: noBrNfConfig{gw4: gw4}, active: true, expWarn: true},
		{name: "isolated, br_netfilter active", nc: noBrNfConfig{isolatePorts: true}, active: true, expWarn: true},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			origCheck := brNetfilterActiveCheck
			brNetfilterActiveCheck = func(bool, bool) bool { return tc.active }
			defer func() { brNetfilterActiveCheck = origCheck }()

			n := &bridgeNetwork{
				config: &networkConfiguration{BridgeName: "br-test", EnableIPv4: true},
				driver: &driver{config: Configuration{EnableIPTables: true}},
			}
			assert.Check(t, is.Equal(n.warnIfBrNetfilterActive(tc.nc), tc.expWarn))
			// The warning is repeated (for each endpoint).
			assert.Check(t, is.Equal(n.warnIfBrNetfilterActive(tc.nc), tc.expWarn))
		})
	}
}
