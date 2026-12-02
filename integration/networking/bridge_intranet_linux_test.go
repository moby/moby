package networking

import (
	"context"
	"net"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"

	networktypes "github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"
	"github.com/moby/moby/v2/daemon/libnetwork/drivers/bridge"
	"github.com/moby/moby/v2/integration/internal/container"
	"github.com/moby/moby/v2/integration/internal/network"
	"github.com/moby/moby/v2/internal/testutil/daemon"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
	"gotest.tools/v3/skip"
)

// The tests in this file check connectivity between containers on the same
// bridge network, for container configurations that need different routes in
// the container when the bridge driver routes traffic between containers via
// the host (because br_netfilter isn't usable), rather than relying on
// br_netfilter. The daemon runs without the userland proxy, so every network
// needs one or the other. The tests should pass in both cases.

// pingT pings addr from container id, and returns true if it got a reply.
func pingT(ctx context.Context, t *testing.T, c client.APIClient, id string, addr netip.Addr) bool {
	t.Helper()
	execCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := []string{"ping", "-c1", "-W3", addr.String()}
	if addr.Is6() {
		cmd = []string{"ping", "-6", "-c1", "-W3", addr.String()}
	}
	return container.ExecT(execCtx, t, c, id, cmd).ExitCode == 0
}

// TestIntraNetworkMultiNetwork checks that a container connected to several
// bridge networks, including an internal network, can reach containers on each
// of them - and that containers on different networks can't reach each other.
func TestIntraNetworkMultiNetwork(t *testing.T) {
	ctx := setupTest(t)

	d := daemon.New(t)
	d.StartWithBusybox(ctx, t, "--userland-proxy=false")
	defer d.Stop(t)
	c := d.NewClientT(t)
	defer c.Close()

	nets := []struct {
		name                 string
		internal             bool
		subnet4, gw4         string
		subnet6, gw6         string
		addrA4, addrA6       string // addresses of the multi-homed container
		addrPeer4, addrPeer6 string // addresses of the container only on this network
	}{
		{
			name: "tnmn1", subnet4: "192.168.141.0/24", gw4: "192.168.141.1",
			subnet6: "fd3c:ab:41::/64", gw6: "fd3c:ab:41::1",
			addrA4: "192.168.141.10", addrA6: "fd3c:ab:41::10",
			addrPeer4: "192.168.141.11", addrPeer6: "fd3c:ab:41::11",
		},
		{
			name: "tnmn2", subnet4: "192.168.142.0/24", gw4: "192.168.142.1",
			subnet6: "fd3c:ab:42::/64", gw6: "fd3c:ab:42::1",
			addrA4: "192.168.142.10", addrA6: "fd3c:ab:42::10",
			addrPeer4: "192.168.142.11", addrPeer6: "fd3c:ab:42::11",
		},
		{
			// No default route via an internal network.
			name: "tnmnint", internal: true, subnet4: "192.168.143.0/24", gw4: "192.168.143.1",
			subnet6: "fd3c:ab:43::/64", gw6: "fd3c:ab:43::1",
			addrA4: "192.168.143.10", addrA6: "fd3c:ab:43::10",
			addrPeer4: "192.168.143.11", addrPeer6: "fd3c:ab:43::11",
		},
	}

	ctrAOpts := []func(*container.TestContainerConfig){
		container.WithName("tnmna"),
		container.WithNetworkMode(nets[0].name),
	}
	peers := map[string]string{}
	for _, nw := range nets {
		opts := []func(*client.NetworkCreateOptions){
			network.WithDriver("bridge"),
			network.WithIPv6(),
			network.WithIPAM(nw.subnet4, nw.gw4),
			network.WithIPAM(nw.subnet6, nw.gw6),
		}
		if nw.internal {
			opts = append(opts, network.WithInternal())
		}
		network.CreateNoError(ctx, t, c, nw.name, opts...)
		defer network.RemoveNoError(ctx, t, c, nw.name)

		ctrAOpts = append(ctrAOpts,
			container.WithIPv4(nw.name, nw.addrA4),
			container.WithIPv6(nw.name, nw.addrA6),
		)
		id := container.Run(ctx, t, c,
			container.WithName(nw.name+"-peer"),
			container.WithNetworkMode(nw.name),
			container.WithIPv4(nw.name, nw.addrPeer4),
			container.WithIPv6(nw.name, nw.addrPeer6),
		)
		defer c.ContainerRemove(ctx, id, client.ContainerRemoveOptions{Force: true})
		peers[nw.name] = id
	}
	idA := container.Run(ctx, t, c, ctrAOpts...)
	defer c.ContainerRemove(ctx, idA, client.ContainerRemoveOptions{Force: true})

	for _, nw := range nets {
		for _, fam := range []struct {
			name         string
			addrA, peerA string
		}{
			{name: "ipv4", addrA: nw.addrA4, peerA: nw.addrPeer4},
			{name: "ipv6", addrA: nw.addrA6, peerA: nw.addrPeer6},
		} {
			t.Run(nw.name+"/"+fam.name, func(t *testing.T) {
				assert.Check(t, pingT(ctx, t, c, idA, netip.MustParseAddr(fam.peerA)),
					"multi-homed container should reach %s on %s", fam.peerA, nw.name)
				assert.Check(t, pingT(ctx, t, c, peers[nw.name], netip.MustParseAddr(fam.addrA)),
					"%s's peer should reach the multi-homed container at %s", nw.name, fam.addrA)
			})
		}
	}

	// When br_netfilter is known not to be usable (CI modes "no-brnf"), or the
	// daemon is told not to use it, check that the daemon is really routing
	// traffic between containers via the host. Otherwise, the tests above
	// would pass just as well using br_netfilter.
	if os.Getenv("DOCKER_TEST_NO_BR_NETFILTER") != "" || os.Getenv("DOCKER_BRIDGE_NO_BR_NETFILTER") == "1" {
		t.Run("routes", func(t *testing.T) {
			for _, nw := range nets {
				for _, r := range []struct{ subnet, gw, fam string }{
					{nw.subnet4, nw.gw4, "-4"},
					{nw.subnet6, nw.gw6, "-6"},
				} {
					res := container.ExecT(ctx, t, c, idA, []string{"ip", r.fam, "route", "show", r.subnet})
					assert.Check(t, is.Equal(res.ExitCode, 0))
					assert.Check(t, is.Contains(res.Stdout(), r.subnet+" via "+r.gw+" "),
						"%s should be routed via the gateway", r.subnet)
				}
			}
		})
	}

	// Containers on different networks must not be able to reach each other.
	t.Run("isolation", func(t *testing.T) {
		assert.Check(t, !pingT(ctx, t, c, peers[nets[0].name], netip.MustParseAddr(nets[1].addrPeer4)))
		assert.Check(t, !pingT(ctx, t, c, peers[nets[0].name], netip.MustParseAddr(nets[1].addrPeer6)))
		assert.Check(t, !pingT(ctx, t, c, peers[nets[1].name], netip.MustParseAddr(nets[2].addrPeer4)))
		assert.Check(t, !pingT(ctx, t, c, peers[nets[1].name], netip.MustParseAddr(nets[2].addrPeer6)))
	})
}

// TestIntraNetworkAuxDefaultGateway checks connectivity between containers on a
// network with a default gateway that isn't the bridge's address, set using
// aux-addresses "DefaultGatewayIPv4" and "DefaultGatewayIPv6".
func TestIntraNetworkAuxDefaultGateway(t *testing.T) {
	ctx := setupTest(t)

	d := daemon.New(t)
	d.StartWithBusybox(ctx, t, "--userland-proxy=false")
	defer d.Stop(t)
	c := d.NewClientT(t)
	defer c.Close()

	const (
		netName = "tnauxgw"
		gw4     = "192.168.144.1"
		auxGw4  = "192.168.144.254"
		gw6     = "fd3c:ab:44::1"
		auxGw6  = "fd3c:ab:44::fe"
	)
	network.CreateNoError(ctx, t, c, netName,
		network.WithDriver("bridge"),
		network.WithIPv6(),
		network.WithIPAMConfig(networktypes.IPAMConfig{
			Subnet:     netip.MustParsePrefix("192.168.144.0/24"),
			Gateway:    netip.MustParseAddr(gw4),
			AuxAddress: map[string]netip.Addr{bridge.DefaultGatewayV4AuxKey: netip.MustParseAddr(auxGw4)},
		}),
		network.WithIPAMConfig(networktypes.IPAMConfig{
			Subnet:     netip.MustParsePrefix("fd3c:ab:44::/64"),
			Gateway:    netip.MustParseAddr(gw6),
			AuxAddress: map[string]netip.Addr{bridge.DefaultGatewayV6AuxKey: netip.MustParseAddr(auxGw6)},
		}),
	)
	defer network.RemoveNoError(ctx, t, c, netName)

	serverID := container.Run(ctx, t, c,
		container.WithNetworkMode(netName),
		container.WithExposedPorts("80"),
		container.WithPortMap(networktypes.PortMap{networktypes.MustParsePort("80/tcp"): {
			{HostIP: netip.MustParseAddr("0.0.0.0")},
			{HostIP: netip.MustParseAddr("::")},
		}}),
		container.WithCmd("httpd", "-f"),
	)
	defer c.ContainerRemove(ctx, serverID, client.ContainerRemoveOptions{Force: true})
	clientID := container.Run(ctx, t, c, container.WithNetworkMode(netName))
	defer c.ContainerRemove(ctx, clientID, client.ContainerRemoveOptions{Force: true})

	inspect := container.Inspect(ctx, t, c, serverID)
	serverNet := inspect.NetworkSettings.Networks[netName]
	bindings := inspect.NetworkSettings.Ports[networktypes.MustParsePort("80/tcp")]

	for _, fam := range []struct {
		name       string
		ipFlag     string
		hostAddr   string
		auxGw      string
		serverAddr netip.Addr
	}{
		{name: "ipv4", ipFlag: "-4", hostAddr: gw4, auxGw: auxGw4, serverAddr: serverNet.IPAddress},
		{name: "ipv6", ipFlag: "-6", hostAddr: gw6, auxGw: auxGw6, serverAddr: serverNet.GlobalIPv6Address},
	} {
		t.Run(fam.name, func(t *testing.T) {
			// The default route must be via the aux gateway.
			res := container.ExecT(ctx, t, c, clientID, []string{"ip", fam.ipFlag, "route", "show", "default"})
			assert.Check(t, is.Contains(res.Stdout(), "via "+fam.auxGw), "routes: %s", res.Stdout())

			// Containers on the network can reach each other.
			assert.Check(t, pingT(ctx, t, c, clientID, fam.serverAddr), "ping %s", fam.serverAddr)

			// A published port can be reached from a neighbour via the host's address
			// on the bridge. Without the userland proxy, the packets are DNATed back
			// across the bridge, so the server's replies must be un-DNATed.
			t.Run("published-port", func(t *testing.T) {
				skip.If(t, testEnv.IsRootless, "rootlesskit only DNATs published ports for its loopback address")
				var hostPort string
				for _, b := range bindings {
					if b.HostIP.Is4() == fam.serverAddr.Is4() {
						hostPort = b.HostPort
					}
				}
				assert.Assert(t, hostPort != "", "bindings: %v", bindings)
				wgetCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
				defer cancel()
				res := container.ExecT(wgetCtx, t, c, clientID,
					[]string{"wget", "-T", "3", "-O", "/dev/null", "http://" + net.JoinHostPort(fam.hostAddr, hostPort)})
				assert.Check(t, strings.Contains(res.Stderr(), "404 Not Found"),
					"published port should be reachable via the host's address, got: %s", res.Combined())
			})
		})
	}
}
