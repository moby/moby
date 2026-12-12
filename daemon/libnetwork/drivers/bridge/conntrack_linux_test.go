//go:build linux

package bridge

import (
	"context"
	"errors"
	"fmt"
	"net"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/moby/moby/v2/daemon/libnetwork/drivers/bridge/internal/firewaller"
	"github.com/moby/moby/v2/daemon/libnetwork/drvregistry"
	"github.com/moby/moby/v2/daemon/libnetwork/nlwrap"
	"github.com/moby/moby/v2/daemon/libnetwork/portmapperapi"
	"github.com/moby/moby/v2/daemon/libnetwork/types"
	"github.com/moby/moby/v2/internal/testutil/storeutils"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
)

type conntrackTestEnv struct {
	d   *driver
	n   *bridgeNetwork
	pm  *failingStubPortMapper
	nid string
}

type failingStubPortMapper struct {
	stubPortMapper
	mapErr   error
	unmapErr error
}

func (pm *failingStubPortMapper) MapPorts(ctx context.Context, reqs []portmapperapi.PortBindingReq) ([]portmapperapi.PortBinding, error) {
	if pm.mapErr != nil {
		return nil, pm.mapErr
	}
	return pm.stubPortMapper.MapPorts(ctx, reqs)
}

func (pm *failingStubPortMapper) UnmapPorts(ctx context.Context, reqs []portmapperapi.PortBinding) error {
	err := pm.stubPortMapper.UnmapPorts(ctx, reqs)
	if pm.unmapErr != nil {
		return errors.Join(err, pm.unmapErr)
	}
	return err
}

func newConntrackTestEnv(t *testing.T, endpoints ...*bridgeEndpoint) *conntrackTestEnv {
	t.Helper()

	pms := &drvregistry.PortMappers{}
	pm := &failingStubPortMapper{}
	assert.NilError(t, pms.Register("nat", pm))
	assert.NilError(t, pms.Register("routed", &stubPortMapper{}))

	fw := firewaller.NewStubFirewaller(firewaller.Config{IPv4: true, IPv6: true})
	d := &driver{
		store:       storeutils.NewTempStore(t),
		config:      Configuration{EnableIPTables: true, EnableIP6Tables: true},
		networks:    map[string]*bridgeNetwork{},
		firewaller:  fw,
		portmappers: pms,
	}

	const nid = "ct-net"
	fwn, err := fw.NewNetwork(t.Context(), firewaller.NetworkConfig{IfName: "br-ct"})
	assert.NilError(t, err)

	n := &bridgeNetwork{
		id: nid,
		config: &networkConfiguration{
			ID:               nid,
			BridgeName:       "br-ct",
			EnableIPv4:       true,
			EnableIPv6:       true,
			DefaultBindingIP: net.ParseIP("127.0.0.1"),
		},
		bridge:            &bridgeInterface{},
		driver:            d,
		endpoints:         map[string]*bridgeEndpoint{},
		firewallerNetwork: fwn,
	}
	for i, ep := range endpoints {
		ep.nid = nid
		if ep.macAddress == nil {
			ep.macAddress = net.HardwareAddr{0x02, 0x42, 0xac, 0x11, 0x00, byte(i + 2)}
		}
		n.endpoints[ep.id] = ep
	}
	d.networks[nid] = n

	return &conntrackTestEnv{d: d, n: n, pm: pm, nid: nid}
}

func hookConntrack(
	t *testing.T,
	onEntries func(nlwrap.Handle, []net.IP, []net.IP) error,
	onPorts func(nlwrap.Handle, types.Protocol, []types.PortBinding) error,
) {
	t.Helper()
	origEntries := deleteConntrackEntries
	origPorts := deleteConntrackEntriesByPort
	if onEntries != nil {
		deleteConntrackEntries = onEntries
	} else {
		deleteConntrackEntries = func(nlwrap.Handle, []net.IP, []net.IP) error { return nil }
	}
	if onPorts != nil {
		deleteConntrackEntriesByPort = onPorts
	} else {
		deleteConntrackEntriesByPort = func(nlwrap.Handle, types.Protocol, []types.PortBinding) error { return nil }
	}
	t.Cleanup(func() {
		deleteConntrackEntries = origEntries
		deleteConntrackEntriesByPort = origPorts
	})
}

// TestProgramExternalConnectivityUnlocksBeforeConntrackFlush is a regression test
// for https://github.com/moby/moby/issues/54267: a slow conntrack table dump in
// ProgramExternalConnectivity for one endpoint must not hold driver.configNetwork
// and stall concurrent operations (such as container removal) on another endpoint.
func TestProgramExternalConnectivityUnlocksBeforeConntrackFlush(t *testing.T) {
	ep1 := &bridgeEndpoint{
		id:     "ep1",
		addr:   newIPNet(t, "192.168.70.2/24"),
		addrv6: newIPNet(t, "2001:db8:70::2/64"),
		extConnConfig: &connectivityConfiguration{
			PortBindings: []portmapperapi.PortBindingReq{
				{PortBinding: types.PortBinding{Proto: types.UDP, Port: 5353, HostPort: 5353}},
				{PortBinding: types.PortBinding{Proto: types.TCP, Port: 8080, HostPort: 8080}},
			},
		},
	}
	ep2 := &bridgeEndpoint{
		id:               "ep2",
		addr:             newIPNet(t, "192.168.70.3/24"),
		portBindingState: portBindingMode{routed: true, ipv4: true, ipv6: true},
	}
	env := newConntrackTestEnv(t, ep1, ep2)

	ep1InFlush := make(chan struct{})
	releaseEP1 := make(chan struct{})
	var (
		mu              sync.Mutex
		flushedV4       []string
		flushedV6       []string
		flushedUDPPorts []uint16
	)
	hookConntrack(t,
		func(_ nlwrap.Handle, ipv4List, ipv6List []net.IP) error {
			mu.Lock()
			for _, ip := range ipv4List {
				flushedV4 = append(flushedV4, ip.String())
			}
			for _, ip := range ipv6List {
				flushedV6 = append(flushedV6, ip.String())
			}
			mu.Unlock()
			if len(ipv4List) > 0 && ipv4List[0].Equal(net.ParseIP("192.168.70.2")) {
				close(ep1InFlush)
				<-releaseEP1
			}
			return nil
		},
		func(_ nlwrap.Handle, proto types.Protocol, ports []types.PortBinding) error {
			assert.Check(t, is.Equal(proto, types.UDP))
			mu.Lock()
			for _, p := range ports {
				flushedUDPPorts = append(flushedUDPPorts, p.Port)
			}
			mu.Unlock()
			return nil
		},
	)

	ep1Done := make(chan error, 1)
	go func() {
		ep1Done <- env.d.ProgramExternalConnectivity(t.Context(), env.nid, ep1.id, ep1.id, ep1.id)
	}()

	select {
	case <-ep1InFlush:
	case err := <-ep1Done:
		t.Fatalf("ep1 ProgramExternalConnectivity exited before conntrack flush: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for ep1 to enter conntrack flush")
	}

	// While ep1 is blocked in conntrack cleanup, a concurrent revocation on ep2
	// (as triggered by docker rm -f -> sbLeave) must acquire configNetwork and
	// finish without waiting for ep1.
	ep2Done := make(chan error, 1)
	go func() {
		ep2Done <- env.d.ProgramExternalConnectivity(t.Context(), env.nid, ep2.id, "", "")
	}()

	select {
	case err := <-ep2Done:
		assert.NilError(t, err)
	case <-time.After(5 * time.Second):
		close(releaseEP1)
		t.Fatal("ep2 ProgramExternalConnectivity blocked while ep1 was flushing conntrack")
	}

	close(releaseEP1)
	select {
	case err := <-ep1Done:
		assert.NilError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for ep1 ProgramExternalConnectivity to finish")
	}

	mu.Lock()
	defer mu.Unlock()
	assert.Check(t, is.Contains(flushedV4, "192.168.70.2"))
	assert.Check(t, is.Contains(flushedV4, "192.168.70.3"))
	assert.Check(t, is.DeepEqual(flushedV6, []string{"2001:db8:70::2"}))
	assert.Check(t, is.DeepEqual(flushedUDPPorts, []uint16{5353}))
}

func TestEphemeralPortsUnlockBeforeConntrackFlush(t *testing.T) {
	t.Run("AddEphemeralPorts", func(t *testing.T) {
		ep1 := &bridgeEndpoint{
			id:               "ep1",
			addr:             newIPNet(t, "192.168.71.2/24"),
			portBindingState: portBindingMode{routed: true, ipv4: true},
		}
		ep2 := &bridgeEndpoint{
			id:               "ep2",
			addr:             newIPNet(t, "192.168.71.3/24"),
			portBindingState: portBindingMode{routed: true, ipv4: true, ipv6: true},
		}
		env := newConntrackTestEnv(t, ep1, ep2)

		inFlush := make(chan struct{})
		release := make(chan struct{})
		var gotPorts []types.PortBinding
		hookConntrack(t, nil, func(_ nlwrap.Handle, proto types.Protocol, ports []types.PortBinding) error {
			assert.Check(t, is.Equal(proto, types.UDP))
			gotPorts = slices.Clone(ports)
			close(inFlush)
			<-release
			return nil
		})

		addDone := make(chan error, 1)
		go func() {
			addDone <- env.d.AddEphemeralPorts(t.Context(), env.nid, ep1.id, []types.PublishedPort{
				{Proto: types.UDP, Port: 6000, HostPort: 6000},
				{Proto: types.TCP, Port: 6001, HostPort: 6001},
			})
		}()

		select {
		case <-inFlush:
		case err := <-addDone:
			t.Fatalf("AddEphemeralPorts exited before conntrack flush: %v", err)
		case <-time.After(5 * time.Second):
			t.Fatal("timed out waiting for AddEphemeralPorts to enter conntrack flush")
		}

		// Concurrent ProgramExternalConnectivity on ep2 must not block.
		ep2Done := make(chan error, 1)
		go func() {
			ep2Done <- env.d.ProgramExternalConnectivity(t.Context(), env.nid, ep2.id, "", "")
		}()
		select {
		case err := <-ep2Done:
			assert.NilError(t, err)
		case <-time.After(5 * time.Second):
			close(release)
			t.Fatal("ProgramExternalConnectivity blocked while AddEphemeralPorts was flushing conntrack")
		}

		close(release)
		assert.NilError(t, <-addDone)
		assert.Assert(t, is.Len(gotPorts, 1))
		assert.Check(t, is.Equal(gotPorts[0].Proto, types.UDP))
		assert.Check(t, is.Equal(gotPorts[0].Port, uint16(6000)))
	})

	t.Run("DelEphemeralPorts", func(t *testing.T) {
		ep1 := &bridgeEndpoint{
			id:               "ep1",
			addr:             newIPNet(t, "192.168.72.2/24"),
			portBindingState: portBindingMode{routed: true, ipv4: true},
		}
		ep2 := &bridgeEndpoint{
			id:               "ep2",
			addr:             newIPNet(t, "192.168.72.3/24"),
			portBindingState: portBindingMode{routed: true, ipv4: true, ipv6: true},
		}
		env := newConntrackTestEnv(t, ep1, ep2)

		hookConntrack(t, nil, nil)
		assert.NilError(t, env.d.AddEphemeralPorts(t.Context(), env.nid, ep1.id, []types.PublishedPort{
			{Proto: types.UDP, Port: 6100, HostPort: 6100},
		}))

		inFlush := make(chan struct{})
		release := make(chan struct{})
		var gotPorts []types.PortBinding
		hookConntrack(t, nil, func(_ nlwrap.Handle, proto types.Protocol, ports []types.PortBinding) error {
			assert.Check(t, is.Equal(proto, types.UDP))
			gotPorts = slices.Clone(ports)
			close(inFlush)
			<-release
			return nil
		})

		delDone := make(chan error, 1)
		go func() {
			delDone <- env.d.DelEphemeralPorts(t.Context(), env.nid, ep1.id, []types.PublishedPort{
				{Proto: types.UDP, Port: 6100, HostPort: 6100},
			})
		}()

		select {
		case <-inFlush:
		case err := <-delDone:
			t.Fatalf("DelEphemeralPorts exited before conntrack flush: %v", err)
		case <-time.After(5 * time.Second):
			t.Fatal("timed out waiting for DelEphemeralPorts to enter conntrack flush")
		}

		// Endpoint tracking state must already be committed under configNetwork
		// before releasing the lock for conntrack cleanup.
		env.d.configNetwork.Lock()
		remaining := len(ep1.ephemeralPortMapping)
		env.d.configNetwork.Unlock()
		assert.Check(t, is.Equal(remaining, 0))

		// Concurrent ProgramExternalConnectivity on ep2 must not block.
		ep2Done := make(chan error, 1)
		go func() {
			ep2Done <- env.d.ProgramExternalConnectivity(t.Context(), env.nid, ep2.id, "", "")
		}()
		select {
		case err := <-ep2Done:
			assert.NilError(t, err)
		case <-time.After(5 * time.Second):
			close(release)
			t.Fatal("ProgramExternalConnectivity blocked while DelEphemeralPorts was flushing conntrack")
		}

		close(release)
		assert.NilError(t, <-delDone)
		assert.Assert(t, is.Len(gotPorts, 1))
		assert.Check(t, is.Equal(gotPorts[0].Port, uint16(6100)))
	})

	t.Run("DelEphemeralPortsFlushesOnUnmapError", func(t *testing.T) {
		ep1 := &bridgeEndpoint{
			id:               "ep1",
			addr:             newIPNet(t, "192.168.73.2/24"),
			portBindingState: portBindingMode{routed: true, ipv4: true},
		}
		env := newConntrackTestEnv(t, ep1)

		var flushed []types.PortBinding
		hookConntrack(t, nil, func(_ nlwrap.Handle, _ types.Protocol, ports []types.PortBinding) error {
			flushed = append(flushed, ports...)
			return nil
		})
		assert.NilError(t, env.d.AddEphemeralPorts(t.Context(), env.nid, ep1.id, []types.PublishedPort{
			{Proto: types.UDP, Port: 6200, HostPort: 6200},
		}))
		flushed = nil

		unmapErr := errors.New("simulated unmap failure")
		env.pm.unmapErr = unmapErr

		err := env.d.DelEphemeralPorts(t.Context(), env.nid, ep1.id, []types.PublishedPort{
			{Proto: types.UDP, Port: 6200, HostPort: 6200},
		})
		assert.Check(t, errors.Is(err, unmapErr))
		assert.Check(t, is.Len(ep1.ephemeralPortMapping, 0))
		assert.Assert(t, is.Len(flushed, 1))
		assert.Check(t, is.Equal(flushed[0].Port, uint16(6200)))
	})
}

// TestConntrackSnapshotIsolation verifies that conntrack cleanup after unlocking
// operates solely on deep-copied snapshots and never reads shared endpoint state.
func TestConntrackSnapshotIsolation(t *testing.T) {
	ep1 := &bridgeEndpoint{
		id:     "ep1",
		addr:   newIPNet(t, "192.168.74.2/24"),
		addrv6: newIPNet(t, "2001:db8:74::2/64"),
		extConnConfig: &connectivityConfiguration{
			PortBindings: []portmapperapi.PortBindingReq{
				{PortBinding: types.PortBinding{Proto: types.UDP, Port: 7000, HostPort: 7000}},
			},
		},
	}
	env := newConntrackTestEnv(t, ep1)

	inFlush := make(chan struct{})
	release := make(chan struct{})
	var (
		seenV4   string
		seenV6   string
		seenPort types.PortBinding
	)
	hookConntrack(t,
		func(_ nlwrap.Handle, ipv4List, ipv6List []net.IP) error {
			close(inFlush)
			<-release
			seenV4 = ipv4List[0].String()
			seenV6 = ipv6List[0].String()
			return nil
		},
		func(_ nlwrap.Handle, _ types.Protocol, ports []types.PortBinding) error {
			seenPort = ports[0]
			return nil
		},
	)

	done := make(chan error, 1)
	go func() {
		done <- env.d.ProgramExternalConnectivity(t.Context(), env.nid, ep1.id, ep1.id, ep1.id)
	}()

	select {
	case <-inFlush:
	case err := <-done:
		t.Fatalf("ProgramExternalConnectivity exited before conntrack flush: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for conntrack flush")
	}

	// Mutate every backing slice/field on ep1 under configNetwork while the
	// unlocked conntrack flush is still pending. Under -race this catches any
	// shared reference escaping the critical section.
	env.d.configNetwork.Lock()
	ep1.addr.IP[len(ep1.addr.IP)-1] = 99
	ep1.addrv6.IP[len(ep1.addrv6.IP)-1] = 0x99
	ep1.portMapping[0].IP[len(ep1.portMapping[0].IP)-1] = 99
	ep1.portMapping[0].HostIP[len(ep1.portMapping[0].HostIP)-1] = 99
	ep1.portMapping = nil
	env.d.configNetwork.Unlock()

	close(release)
	assert.NilError(t, <-done)

	assert.Check(t, is.Equal(seenV4, "192.168.74.2"))
	assert.Check(t, is.Equal(seenV6, "2001:db8:74::2"))
	assert.Check(t, is.Equal(seenPort.IP.String(), "192.168.74.2"))
	assert.Check(t, is.Equal(seenPort.HostIP.String(), "127.0.0.1"))
	assert.Check(t, is.Equal(seenPort.Port, uint16(7000)))
}

// TestConntrackConcurrentEndpointsRace exercises concurrent ProgramExternalConnectivity,
// AddEphemeralPorts, and DelEphemeralPorts across multiple endpoints on the same
// driver under the race detector.
func TestConntrackConcurrentEndpointsRace(t *testing.T) {
	const numEndpoints = 8
	endpoints := make([]*bridgeEndpoint, numEndpoints)
	for i := range numEndpoints {
		endpoints[i] = &bridgeEndpoint{
			id:     fmt.Sprintf("ep-%d", i),
			addr:   newIPNet(t, fmt.Sprintf("192.168.75.%d/24", i+2)),
			addrv6: newIPNet(t, fmt.Sprintf("2001:db8:75::%x/64", i+2)),
			extConnConfig: &connectivityConfiguration{
				PortBindings: []portmapperapi.PortBindingReq{
					{PortBinding: types.PortBinding{
						Proto:    types.UDP,
						Port:     uint16(10000 + i),
						HostPort: uint16(10000 + i),
					}},
				},
			},
		}
	}
	env := newConntrackTestEnv(t, endpoints...)

	hookConntrack(t,
		func(_ nlwrap.Handle, ipv4List, ipv6List []net.IP) error {
			runtime.Gosched()
			for _, ip := range ipv4List {
				_ = ip.String()
			}
			for _, ip := range ipv6List {
				_ = ip.String()
			}
			return nil
		},
		func(_ nlwrap.Handle, _ types.Protocol, ports []types.PortBinding) error {
			runtime.Gosched()
			for _, pb := range ports {
				_ = pb.IP.String()
				_ = pb.HostIP.String()
				_ = pb.Port
				_ = pb.HostPort
			}
			return nil
		},
	)

	var wg sync.WaitGroup
	errs := make(chan error, numEndpoints*4)
	for i, ep := range endpoints {
		wg.Add(1)
		go func(idx int, eid string) {
			defer wg.Done()
			ctx := t.Context()
			ephPort := types.PublishedPort{
				Proto:    types.UDP,
				Port:     uint16(20000 + idx),
				HostPort: uint16(20000 + idx),
			}
			for range 5 {
				if err := env.d.ProgramExternalConnectivity(ctx, env.nid, eid, eid, eid); err != nil {
					errs <- err
					return
				}
				if err := env.d.AddEphemeralPorts(ctx, env.nid, eid, []types.PublishedPort{ephPort}); err != nil {
					errs <- err
					return
				}
				if err := env.d.DelEphemeralPorts(ctx, env.nid, eid, []types.PublishedPort{ephPort}); err != nil {
					errs <- err
					return
				}
				if err := env.d.ProgramExternalConnectivity(ctx, env.nid, eid, "", ""); err != nil {
					errs <- err
					return
				}
			}
		}(i, ep.id)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		assert.NilError(t, err)
	}
}

// TestProgramExternalConnectivityErrorUnlocksAndSkipsConntrack verifies that an
// error inside the locked critical section releases configNetwork, rolls back
// trimmed bindings while still holding the lock, and skips conntrack cleanup.
func TestProgramExternalConnectivityErrorUnlocksAndSkipsConntrack(t *testing.T) {
	ep := &bridgeEndpoint{
		id:   "ep-err",
		addr: newIPNet(t, "192.168.76.2/24"),
		extConnConfig: &connectivityConfiguration{
			PortBindings: []portmapperapi.PortBindingReq{
				{PortBinding: types.PortBinding{Proto: types.UDP, Port: 7100, HostPort: 7100}},
			},
		},
	}
	env := newConntrackTestEnv(t, ep)

	flushed := false
	hookConntrack(t,
		func(nlwrap.Handle, []net.IP, []net.IP) error {
			flushed = true
			return nil
		},
		func(nlwrap.Handle, types.Protocol, []types.PortBinding) error {
			flushed = true
			return nil
		},
	)

	mapErr := errors.New("simulated map failure")
	env.pm.mapErr = mapErr

	err := env.d.ProgramExternalConnectivity(t.Context(), env.nid, ep.id, ep.id, "")
	assert.Check(t, errors.Is(err, mapErr))
	assert.Check(t, !flushed, "conntrack flush must not run when programming failed")

	// Confirm configNetwork was released cleanly on the error path.
	assert.Check(t, env.d.configNetwork.TryLock(), "configNetwork must not remain locked after error")
	env.d.configNetwork.Unlock()
}
