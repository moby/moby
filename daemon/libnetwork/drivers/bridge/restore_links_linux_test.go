//go:build linux

package bridge

import (
	"net/netip"
	"testing"

	"github.com/moby/moby/v2/daemon/libnetwork/drivers/bridge/internal/firewaller"
	"github.com/moby/moby/v2/daemon/libnetwork/drvregistry"
	"github.com/moby/moby/v2/daemon/libnetwork/netlabel"
	"github.com/moby/moby/v2/daemon/libnetwork/options"
	"github.com/moby/moby/v2/internal/testutil/netnsutils"
	"github.com/moby/moby/v2/internal/testutil/storeutils"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
)

// TestRestoreLegacyLinks checks that legacy links between endpoints are
// re-created when the bridge driver restores its endpoints from the store, as
// happens after a daemon restart with live-restore. Without the link rules,
// traffic between linked containers is dropped on a network with icc=false.
func TestRestoreLegacyLinks(t *testing.T) {
	defer netnsutils.SetupTestOSContext(t)()
	useStubFirewaller(t)

	store := storeutils.NewTempStore(t)
	config := Configuration{EnableIPTables: true}

	d, err := newDriver(store, config, &drvregistry.PortMappers{})
	assert.NilError(t, err)

	ipdList := getIPv4Data(t)
	err = d.CreateNetwork(t.Context(), "net1", map[string]any{
		netlabel.GenericData: &networkConfiguration{
			BridgeName: DefaultBridgeName,
			EnableIPv4: true,
			EnableICC:  false,
		},
	}, nil, ipdList, nil)
	assert.NilError(t, err)

	// ep1 is the linked (child) container, ep2 and ep3 are linking to it.
	exposedPorts := getExposedPorts()
	te1 := newTestEndpoint(ipdList[0].Pool, 11)
	te2 := newTestEndpoint(ipdList[0].Pool, 22)
	te3 := newTestEndpoint(ipdList[0].Pool, 33)
	for eid, te := range map[string]*testEndpoint{"ep1": te1, "ep2": te2, "ep3": te3} {
		assert.NilError(t, d.CreateEndpoint(t.Context(), "net1", eid, te.Interface(), nil))
	}

	join := func(d *driver, eid string, te *testEndpoint, sbOptions map[string]any) {
		t.Helper()
		assert.NilError(t, d.Join(t.Context(), "net1", eid, "sbox-"+eid, te, nil, sbOptions))
		assert.NilError(t, d.ProgramExternalConnectivity(t.Context(), "net1", eid, eid, ""))
	}
	join(d, "ep1", te1, map[string]any{netlabel.ExposedPorts: exposedPorts})
	// ep2 links to ep1, so ep2 records ep1 as a parent and the link allows ep2 to
	// reach ep1's exposed ports.
	join(d, "ep2", te2, map[string]any{
		netlabel.ExposedPorts: exposedPorts,
		netlabel.GenericData:  options.Generic{"ParentEndpoints": []string{"ep1"}},
	})
	join(d, "ep3", te3, map[string]any{
		netlabel.GenericData: options.Generic{"ChildEndpoints": []string{"ep1"}},
	})

	addr := func(te *testEndpoint) netip.Addr {
		a, ok := netip.AddrFromSlice(te.iface.addr.IP)
		assert.Assert(t, ok)
		return a
	}
	linksExist := func(d *driver) (parentOfEp2, childOfEp3 bool) {
		t.Helper()
		dnw, ok := d.networks["net1"]
		assert.Assert(t, ok)
		fnw := dnw.firewallerNetwork.(*firewaller.StubFirewallerNetwork)
		return fnw.LinkExists(addr(te1), addr(te2), exposedPorts),
			fnw.LinkExists(addr(te3), addr(te1), exposedPorts)
	}

	p2, c3 := linksExist(d)
	assert.Check(t, p2, "link from ep2 to ep1 should exist before restore")
	assert.Check(t, c3, "link from ep3 to ep1 should exist before restore")

	// Simulate a daemon restart with live-restore: a new driver reads the same store.
	d, err = newDriver(store, config, &drvregistry.PortMappers{})
	assert.NilError(t, err)

	p2, c3 = linksExist(d)
	assert.Check(t, p2, "link from ep2 to ep1 should be restored")
	assert.Check(t, c3, "link from ep3 to ep1 should be restored")

	// Links restored from the store must still be removable when the endpoint leaves.
	assert.NilError(t, d.ProgramExternalConnectivity(t.Context(), "net1", "ep2", "", ""))
	assert.NilError(t, d.Leave("net1", "ep2"))
	p2, _ = linksExist(d)
	assert.Check(t, is.Equal(p2, false), "link from ep2 to ep1 should be removed on leave")
}

// TestRestoreLegacyLinksMissingPeer checks that restoring endpoints whose legacy
// link refers to an endpoint that's no longer in the store doesn't fail driver
// initialisation, and that links to endpoints that are still present are restored.
func TestRestoreLegacyLinksMissingPeer(t *testing.T) {
	defer netnsutils.SetupTestOSContext(t)()
	useStubFirewaller(t)

	store := storeutils.NewTempStore(t)
	config := Configuration{EnableIPTables: true}

	d, err := newDriver(store, config, &drvregistry.PortMappers{})
	assert.NilError(t, err)

	ipdList := getIPv4Data(t)
	err = d.CreateNetwork(t.Context(), "net1", map[string]any{
		netlabel.GenericData: &networkConfiguration{
			BridgeName: DefaultBridgeName,
			EnableIPv4: true,
			EnableICC:  false,
		},
	}, nil, ipdList, nil)
	assert.NilError(t, err)

	// ep1 is linked to by ep2, ep3 is linked to by ep4. ep3 is then removed from
	// the store, so ep4's link refers to an endpoint that no longer exists.
	exposedPorts := getExposedPorts()
	eps := map[string]*testEndpoint{}
	for eid, ordinal := range map[string]byte{"ep1": 11, "ep2": 22, "ep3": 33, "ep4": 44} {
		eps[eid] = newTestEndpoint(ipdList[0].Pool, ordinal)
		assert.NilError(t, d.CreateEndpoint(t.Context(), "net1", eid, eps[eid].Interface(), nil))
	}
	join := func(eid, parent string) {
		t.Helper()
		sbOptions := map[string]any{netlabel.ExposedPorts: exposedPorts}
		if parent != "" {
			sbOptions[netlabel.GenericData] = options.Generic{"ParentEndpoints": []string{parent}}
		}
		assert.NilError(t, d.Join(t.Context(), "net1", eid, "sbox-"+eid, eps[eid], nil, sbOptions))
		assert.NilError(t, d.ProgramExternalConnectivity(t.Context(), "net1", eid, eid, ""))
	}
	join("ep1", "")
	join("ep2", "ep1")
	join("ep3", "")
	join("ep4", "ep3")

	// Drop ep3 from the store, leaving ep4 with a link to a missing endpoint.
	gone, ok := d.networks["net1"].endpoints["ep3"]
	assert.Assert(t, ok)
	assert.NilError(t, store.DeleteObject(gone))

	// Simulate a daemon restart with live-restore.
	d, err = newDriver(store, config, &drvregistry.PortMappers{})
	assert.NilError(t, err)
	dnw, ok := d.networks["net1"]
	assert.Assert(t, ok)
	_, ok = dnw.endpoints["ep4"]
	assert.Check(t, ok, "ep4 should be restored")
	_, ok = dnw.endpoints["ep3"]
	assert.Check(t, !ok, "ep3 should not be restored")

	addr := func(eid string) netip.Addr {
		a, ok := netip.AddrFromSlice(eps[eid].iface.addr.IP)
		assert.Assert(t, ok)
		return a
	}
	fnw := dnw.firewallerNetwork.(*firewaller.StubFirewallerNetwork)
	assert.Check(t, fnw.LinkExists(addr("ep1"), addr("ep2"), exposedPorts),
		"link from ep2 to ep1 should be restored")
}

// TestRestoreLegacyLinksMixedPeers checks that, when a restored endpoint's legacy
// links refer to both a surviving and a missing endpoint, the link to the
// surviving endpoint is restored regardless of the order of the references.
func TestRestoreLegacyLinksMixedPeers(t *testing.T) {
	for _, missingFirst := range []bool{false, true} {
		name := "healthy-then-missing"
		if missingFirst {
			name = "missing-then-healthy"
		}
		t.Run(name, func(t *testing.T) {
			defer netnsutils.SetupTestOSContext(t)()
			useStubFirewaller(t)

			store := storeutils.NewTempStore(t)
			config := Configuration{EnableIPTables: true}

			d, err := newDriver(store, config, &drvregistry.PortMappers{})
			assert.NilError(t, err)

			ipdList := getIPv4Data(t)
			err = d.CreateNetwork(t.Context(), "net1", map[string]any{
				netlabel.GenericData: &networkConfiguration{
					BridgeName: DefaultBridgeName,
					EnableIPv4: true,
					EnableICC:  false,
				},
			}, nil, ipdList, nil)
			assert.NilError(t, err)

			// child1 and child2 both link to parent. child2 is then removed from the
			// store, so parent's ChildEndpoints refers to one surviving and one
			// missing endpoint.
			exposedPorts := getExposedPorts()
			eps := map[string]*testEndpoint{}
			for eid, ordinal := range map[string]byte{"parent": 11, "child1": 22, "child2": 33} {
				eps[eid] = newTestEndpoint(ipdList[0].Pool, ordinal)
				assert.NilError(t, d.CreateEndpoint(t.Context(), "net1", eid, eps[eid].Interface(), nil))
			}
			join := func(eid string, generic map[string]any) {
				t.Helper()
				sbOptions := map[string]any{netlabel.ExposedPorts: exposedPorts}
				if generic != nil {
					sbOptions[netlabel.GenericData] = options.Generic(generic)
				}
				assert.NilError(t, d.Join(t.Context(), "net1", eid, "sbox-"+eid, eps[eid], nil, sbOptions))
				assert.NilError(t, d.ProgramExternalConnectivity(t.Context(), "net1", eid, eid, ""))
			}
			join("child1", nil)
			join("child2", nil)
			children := []string{"child1", "child2"}
			if missingFirst {
				children = []string{"child2", "child1"}
			}
			join("parent", map[string]any{"ChildEndpoints": children})

			gone, ok := d.networks["net1"].endpoints["child2"]
			assert.Assert(t, ok)
			assert.NilError(t, store.DeleteObject(gone))

			// Simulate a daemon restart with live-restore.
			d, err = newDriver(store, config, &drvregistry.PortMappers{})
			assert.NilError(t, err)
			dnw, ok := d.networks["net1"]
			assert.Assert(t, ok)

			addr := func(eid string) netip.Addr {
				a, ok := netip.AddrFromSlice(eps[eid].iface.addr.IP)
				assert.Assert(t, ok)
				return a
			}
			fnw := dnw.firewallerNetwork.(*firewaller.StubFirewallerNetwork)
			assert.Check(t, fnw.LinkExists(addr("parent"), addr("child1"), exposedPorts),
				"link from parent to child1 should be restored")

			// Join must keep its atomic behaviour: linking to a missing endpoint
			// still fails, and rolls back the link to the surviving endpoint.
			child3 := newTestEndpoint(ipdList[0].Pool, 44)
			eps["child3"] = child3
			assert.NilError(t, d.CreateEndpoint(t.Context(), "net1", "child3", child3.Interface(), nil))
			joinChildren := []string{"child1", "child2"}
			if missingFirst {
				joinChildren = []string{"child2", "child1"}
			}
			err = d.Join(t.Context(), "net1", "child3", "sbox-child3", child3, nil, map[string]any{
				netlabel.ExposedPorts: exposedPorts,
				netlabel.GenericData:  options.Generic{"ChildEndpoints": joinChildren},
			})
			assert.ErrorContains(t, err, "invalid endpoint id: child2")
			fnw = d.networks["net1"].firewallerNetwork.(*firewaller.StubFirewallerNetwork)
			assert.Check(t, !fnw.LinkExists(addr("child3"), addr("child1"), exposedPorts),
				"link from child3 to child1 should be rolled back when child2 is missing")
		})
	}
}
