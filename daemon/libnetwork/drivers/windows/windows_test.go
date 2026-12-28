//go:build windows

package windows

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/Microsoft/hcsshim"
	"github.com/Microsoft/hcsshim/hcn"
	"github.com/moby/moby/v2/daemon/libnetwork/driverapi"
	"github.com/moby/moby/v2/daemon/libnetwork/netlabel"
	"github.com/moby/moby/v2/daemon/libnetwork/types"
	"github.com/moby/moby/v2/internal/testutil/storeutils"
	winapi "golang.org/x/sys/windows"
	"gotest.tools/v3/assert"
)

func testNetwork(networkType string, t *testing.T) {
	d, err := newDriver(networkType, storeutils.NewTempStore(t), newContainerNamespaceCache(), false)
	assert.NilError(t, err)
	bnw, _ := types.ParseCIDR("172.16.0.0/24")
	br, _ := types.ParseCIDR("172.16.0.1/16")

	netOption := make(map[string]any)
	networkOptions := map[string]string{
		NetworkName: "TestNetwork",
	}

	netOption[netlabel.GenericData] = networkOptions
	ipdList := []driverapi.IPAMData{
		{
			Pool:    bnw,
			Gateway: br,
		},
	}

	err = d.CreateNetwork(context.Background(), "dummy", netOption, nil, ipdList, nil)
	if err != nil {
		t.Fatalf("Failed to create bridge: %v", err)
	}
	defer func() {
		err = d.DeleteNetwork("dummy")
		if err != nil {
			t.Fatalf("Failed to create bridge: %v", err)
		}
	}()

	epOptions := make(map[string]any)
	te := &testEndpoint{}
	err = d.CreateEndpoint(t.Context(), "dummy", "ep1", te.Interface(), epOptions)
	if err != nil {
		t.Fatalf("Failed to create an endpoint : %s", err.Error())
	}

	err = d.DeleteEndpoint("dummy", "ep1")
	if err != nil {
		t.Fatalf("Failed to delete an endpoint : %s", err.Error())
	}
}

func TestNAT(t *testing.T) {
	t.Skip("Test does not work on CI and was never running to begin with")
	testNetwork("nat", t)
}

func TestTransparent(t *testing.T) {
	t.Skip("Test does not work on CI and was never running to begin with")
	testNetwork("transparent", t)
}

func TestFindContainerNamespaceID(t *testing.T) {
	tests := []struct {
		name          string
		containerID   string
		endpoints     []hcsshim.HNSEndpoint
		expected      string
		expectedError string
	}{
		{
			name:        "find namespace",
			containerID: "container",
			endpoints: []hcsshim.HNSEndpoint{
				{
					Namespace:        &hcsshim.Namespace{ID: "unrelated"},
					SharedContainers: []string{"other-container"},
				},
				{
					SharedContainers: []string{"container"},
				},
				{
					Namespace:        &hcsshim.Namespace{},
					SharedContainers: []string{"container"},
				},
				{
					Namespace:        &hcsshim.Namespace{ID: "namespace"},
					SharedContainers: []string{"container"},
				},
			},
			expected: "namespace",
		},
		{
			name:        "same namespace on multiple endpoints",
			containerID: "container",
			endpoints: []hcsshim.HNSEndpoint{
				{
					Namespace:        &hcsshim.Namespace{ID: "namespace"},
					SharedContainers: []string{"container"},
				},
				{
					Namespace:        &hcsshim.Namespace{ID: "namespace"},
					SharedContainers: []string{"container"},
				},
			},
			expected: "namespace",
		},
		{
			name:        "different namespaces",
			containerID: "container",
			endpoints: []hcsshim.HNSEndpoint{
				{
					Namespace:        &hcsshim.Namespace{ID: "namespace-1"},
					SharedContainers: []string{"container"},
				},
				{
					Namespace:        &hcsshim.Namespace{ID: "namespace-2"},
					SharedContainers: []string{"container"},
				},
			},
			expectedError: "multiple network namespaces found",
		},
		{
			name:        "missing container",
			containerID: "missing",
			endpoints: []hcsshim.HNSEndpoint{
				{
					Namespace:        &hcsshim.Namespace{ID: "namespace"},
					SharedContainers: []string{"container"},
				},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			namespaceID, err := findContainerNamespaceID(tc.endpoints, tc.containerID)
			if tc.expectedError != "" {
				assert.ErrorContains(t, err, tc.expectedError)
				return
			}
			assert.NilError(t, err)
			assert.Equal(t, namespaceID, tc.expected)
		})
	}
}

type localDriverRegisterer struct {
	drivers map[string]*driver
}

func (r *localDriverRegisterer) RegisterDriver(name string, drv driverapi.Driver, _ driverapi.Capability) error {
	r.drivers[name] = drv.(*driver)
	return nil
}

func (*localDriverRegisterer) RegisterNetworkAllocator(string, driverapi.NetworkAllocator) error {
	return nil
}

func TestBuiltinDriversShareContainerNamespaceCache(t *testing.T) {
	registerer := &localDriverRegisterer{drivers: map[string]*driver{}}
	err := RegisterBuiltinLocalDrivers(registerer, storeutils.NewTempStore(t), true)
	assert.NilError(t, err)
	assert.Equal(t, len(registerer.drivers), len(builtinLocalDrivers))

	registerer.drivers["nat"].containerNamespaces.set("container", "namespace")
	assert.Equal(t, registerer.drivers["transparent"].containerNamespaces.get("container"), "namespace")
	assert.Check(t, registerer.drivers["nat"].useHCN)
	assert.Check(t, registerer.drivers["transparent"].useHCN)
}

func TestLiveContainerNamespaceIDReplacesCachedNamespace(t *testing.T) {
	d := &driver{containerNamespaces: newContainerNamespaceCache()}
	d.containerNamespaces.set("container", "cached-namespace")

	namespaceID, err := d.liveContainerNamespaceID([]hcsshim.HNSEndpoint{
		{
			Namespace:        &hcsshim.Namespace{ID: "live-namespace"},
			SharedContainers: []string{"container"},
		},
	}, "container")
	assert.NilError(t, err)
	assert.Equal(t, namespaceID, "live-namespace")
	assert.Equal(t, d.containerNamespaces.get("container"), "live-namespace")
}

func TestCachedContainerNamespaceID(t *testing.T) {
	t.Run("cache miss", func(t *testing.T) {
		d := &driver{containerNamespaces: newContainerNamespaceCache()}
		_, err := d.cachedContainerNamespaceID("container", func(string) (*hcn.HostComputeNamespace, error) {
			t.Fatal("namespace lookup called for empty cache")
			return nil, nil
		})
		assert.ErrorContains(t, err, "failed to find network namespace")
	})

	t.Run("valid namespace", func(t *testing.T) {
		d := &driver{containerNamespaces: newContainerNamespaceCache()}
		d.containerNamespaces.set("container", "namespace")

		namespaceID, err := d.cachedContainerNamespaceID("container", func(id string) (*hcn.HostComputeNamespace, error) {
			assert.Equal(t, id, "namespace")
			return &hcn.HostComputeNamespace{}, nil
		})
		assert.NilError(t, err)
		assert.Equal(t, namespaceID, "namespace")
	})

	t.Run("namespace not found", func(t *testing.T) {
		d := &driver{containerNamespaces: newContainerNamespaceCache()}
		d.containerNamespaces.set("container", "namespace")

		_, err := d.cachedContainerNamespaceID("container", func(string) (*hcn.HostComputeNamespace, error) {
			return nil, hcn.NamespaceNotFoundError{NamespaceID: "namespace"}
		})
		assert.ErrorContains(t, err, "is no longer valid")
		assert.Equal(t, d.containerNamespaces.get("container"), "")
	})

	t.Run("transient error retains namespace for retry", func(t *testing.T) {
		d := &driver{containerNamespaces: newContainerNamespaceCache()}
		d.containerNamespaces.set("container", "namespace")

		_, err := d.cachedContainerNamespaceID("container", func(string) (*hcn.HostComputeNamespace, error) {
			return nil, errors.New("HCN service unavailable")
		})
		assert.ErrorContains(t, err, "failed to query cached network namespace")
		assert.Equal(t, d.containerNamespaces.get("container"), "namespace")

		namespaceID, err := d.cachedContainerNamespaceID("container", func(string) (*hcn.HostComputeNamespace, error) {
			return &hcn.HostComputeNamespace{}, nil
		})
		assert.NilError(t, err)
		assert.Equal(t, namespaceID, "namespace")
	})
}

func TestAddHCNEndpointBeforeContainerStart(t *testing.T) {
	d := &driver{containerNamespaces: newContainerNamespaceCache()}

	err := d.addHCNEndpoint(
		"container",
		"endpoint",
		func(string) (string, error) {
			return "", errors.New("namespace not found")
		},
		func(string) (bool, error) {
			return false, nil
		},
		func(string, string) error {
			t.Fatal("endpoint added before container start")
			return nil
		},
		func(string, string) error {
			t.Fatal("endpoint rollback called before container start")
			return nil
		},
		func(string) error {
			t.Fatal("namespace queried before container start")
			return nil
		},
	)
	assert.NilError(t, err)
}

func TestAddHCNEndpoint(t *testing.T) {
	d := &driver{containerNamespaces: newContainerNamespaceCache()}
	var endpointAdded, namespaceSynced bool

	err := d.addHCNEndpoint(
		"container",
		"endpoint",
		func(string) (string, error) {
			return "namespace", nil
		},
		func(string) (bool, error) {
			t.Fatal("container existence checked with a known namespace")
			return false, nil
		},
		func(namespaceID, endpointID string) error {
			assert.Equal(t, namespaceID, "namespace")
			assert.Equal(t, endpointID, "endpoint")
			endpointAdded = true
			return nil
		},
		func(string, string) error {
			t.Fatal("successful endpoint addition rolled back")
			return nil
		},
		func(namespaceID string) error {
			assert.Equal(t, namespaceID, "namespace")
			namespaceSynced = true
			return nil
		},
	)
	assert.NilError(t, err)
	assert.Check(t, endpointAdded)
	assert.Check(t, namespaceSynced)
}

func TestAddHCNEndpointRollsBackSyncFailure(t *testing.T) {
	d := &driver{containerNamespaces: newContainerNamespaceCache()}
	syncErr := errors.New("sync failed")
	rollbackErr := errors.New("rollback failed")
	var rolledBack bool

	err := d.addHCNEndpoint(
		"container",
		"endpoint",
		func(string) (string, error) {
			return "namespace", nil
		},
		func(string) (bool, error) {
			t.Fatal("container existence checked with a known namespace")
			return false, nil
		},
		func(string, string) error {
			return nil
		},
		func(namespaceID, endpointID string) error {
			assert.Equal(t, namespaceID, "namespace")
			assert.Equal(t, endpointID, "endpoint")
			rolledBack = true
			return rollbackErr
		},
		func(string) error {
			return syncErr
		},
	)
	assert.ErrorIs(t, err, syncErr)
	assert.ErrorIs(t, err, rollbackErr)
	assert.Check(t, rolledBack)
}

func TestContainerOrUtilityVMExists(t *testing.T) {
	var probed []string
	exists, err := containerOrUtilityVMExists("container", func(id string) (bool, error) {
		probed = append(probed, id)
		return id == "container@vm", nil
	})
	assert.NilError(t, err)
	assert.Check(t, exists)
	assert.DeepEqual(t, probed, []string{"container", "container@vm"})
}

func TestRemoveHCNEndpointAfterContainerExit(t *testing.T) {
	d := &driver{containerNamespaces: newContainerNamespaceCache()}
	d.containerNamespaces.set("container", "stale-namespace")

	err := d.removeHCNEndpoint(
		"container",
		"endpoint",
		func(string) (*hcsshim.HNSEndpoint, error) {
			return &hcsshim.HNSEndpoint{}, nil
		},
		func(string, string) error {
			t.Fatal("endpoint removed after namespace teardown")
			return nil
		},
		func(id string) (*hcn.HostComputeNamespace, error) {
			assert.Equal(t, id, "stale-namespace")
			return nil, hcn.NamespaceNotFoundError{NamespaceID: id}
		},
		func(string) error {
			t.Fatal("missing namespace synced")
			return nil
		},
	)
	assert.NilError(t, err)
	assert.Equal(t, d.containerNamespaces.get("container"), "")
}

func TestRemoveHCNEndpointCachesBeforeRemove(t *testing.T) {
	d := &driver{containerNamespaces: newContainerNamespaceCache()}
	removeErr := errors.New("transient remove error")

	err := d.removeHCNEndpoint(
		"container",
		"endpoint",
		func(string) (*hcsshim.HNSEndpoint, error) {
			return &hcsshim.HNSEndpoint{
				Namespace: &hcsshim.Namespace{ID: "namespace"},
			}, nil
		},
		func(namespaceID, endpointID string) error {
			assert.Equal(t, namespaceID, "namespace")
			assert.Equal(t, endpointID, "endpoint")
			assert.Equal(t, d.containerNamespaces.get("container"), "namespace")
			return removeErr
		},
		func(string) (*hcn.HostComputeNamespace, error) {
			t.Fatal("namespace queried after endpoint removal failed")
			return nil, nil
		},
		func(string) error {
			t.Fatal("namespace synced after endpoint removal failed")
			return nil
		},
	)
	assert.ErrorIs(t, err, removeErr)
	assert.Equal(t, d.containerNamespaces.get("container"), "namespace")
}

func TestRemoveHCNEndpointWithoutNamespaceRetainsLiveCache(t *testing.T) {
	d := &driver{containerNamespaces: newContainerNamespaceCache()}
	d.containerNamespaces.set("container", "namespace")
	var namespaceSynced bool

	err := d.removeHCNEndpoint(
		"container",
		"endpoint",
		func(string) (*hcsshim.HNSEndpoint, error) {
			return &hcsshim.HNSEndpoint{}, nil
		},
		func(string, string) error {
			t.Fatal("unattached endpoint removed")
			return nil
		},
		func(id string) (*hcn.HostComputeNamespace, error) {
			assert.Equal(t, id, "namespace")
			return &hcn.HostComputeNamespace{}, nil
		},
		func(id string) error {
			assert.Equal(t, id, "namespace")
			namespaceSynced = true
			return nil
		},
	)
	assert.NilError(t, err)
	assert.Check(t, namespaceSynced)
	assert.Equal(t, d.containerNamespaces.get("container"), "namespace")
}

func TestRemoveHCNEndpointNotFoundRetainsLiveCache(t *testing.T) {
	d := &driver{containerNamespaces: newContainerNamespaceCache()}
	d.containerNamespaces.set("container", "namespace")
	var namespaceSynced bool

	err := d.removeHCNEndpoint(
		"container",
		"endpoint",
		func(string) (*hcsshim.HNSEndpoint, error) {
			return nil, errors.New(errNotFound)
		},
		func(string, string) error {
			t.Fatal("missing endpoint removed")
			return nil
		},
		func(id string) (*hcn.HostComputeNamespace, error) {
			assert.Equal(t, id, "namespace")
			return &hcn.HostComputeNamespace{}, nil
		},
		func(id string) error {
			assert.Equal(t, id, "namespace")
			namespaceSynced = true
			return nil
		},
	)
	assert.NilError(t, err)
	assert.Check(t, namespaceSynced)
	assert.Equal(t, d.containerNamespaces.get("container"), "namespace")
}

func TestRemoveHCNEndpointWrappedNotFoundSyncsCachedNamespace(t *testing.T) {
	d := &driver{containerNamespaces: newContainerNamespaceCache()}
	d.containerNamespaces.set("container", "namespace")
	var namespaceSynced bool

	hnsErr := fmt.Errorf(
		"failed during hnsCallRawResponse: %w",
		&hcsshim.HcsError{Err: winapi.Errno(winapi.HCN_E_ENDPOINT_NOT_FOUND)},
	)
	err := d.removeHCNEndpoint(
		"container",
		"endpoint",
		func(string) (*hcsshim.HNSEndpoint, error) {
			return nil, hnsErr
		},
		func(string, string) error {
			t.Fatal("missing endpoint removed")
			return nil
		},
		func(id string) (*hcn.HostComputeNamespace, error) {
			assert.Equal(t, id, "namespace")
			return &hcn.HostComputeNamespace{}, nil
		},
		func(id string) error {
			assert.Equal(t, id, "namespace")
			namespaceSynced = true
			return nil
		},
	)
	assert.NilError(t, err)
	assert.Check(t, namespaceSynced)
	assert.Equal(t, d.containerNamespaces.get("container"), "namespace")
}

func TestRemoveHCNEndpointRecoversContainerFromHNS(t *testing.T) {
	d := &driver{containerNamespaces: newContainerNamespaceCache()}

	err := d.removeHCNEndpoint(
		"",
		"endpoint",
		func(string) (*hcsshim.HNSEndpoint, error) {
			return &hcsshim.HNSEndpoint{
				Namespace:        &hcsshim.Namespace{ID: "namespace"},
				SharedContainers: []string{"container"},
			}, nil
		},
		func(namespaceID, endpointID string) error {
			assert.Equal(t, namespaceID, "namespace")
			assert.Equal(t, endpointID, "endpoint")
			return nil
		},
		func(string) (*hcn.HostComputeNamespace, error) {
			t.Fatal("namespace queried during successful removal")
			return nil, nil
		},
		func(namespaceID string) error {
			assert.Equal(t, namespaceID, "namespace")
			return nil
		},
	)
	assert.NilError(t, err)
	assert.Equal(t, d.containerNamespaces.get("container"), "namespace")
	assert.Equal(t, d.containerNamespaces.get(""), "")
}

func TestRemoveHCNEndpointWithoutContainerID(t *testing.T) {
	d := &driver{containerNamespaces: newContainerNamespaceCache()}
	var endpointRemoved, namespaceSynced bool

	err := d.removeHCNEndpoint(
		"",
		"endpoint",
		func(string) (*hcsshim.HNSEndpoint, error) {
			return &hcsshim.HNSEndpoint{
				Namespace: &hcsshim.Namespace{ID: "namespace"},
			}, nil
		},
		func(namespaceID, endpointID string) error {
			assert.Equal(t, namespaceID, "namespace")
			assert.Equal(t, endpointID, "endpoint")
			endpointRemoved = true
			return nil
		},
		func(string) (*hcn.HostComputeNamespace, error) {
			t.Fatal("namespace queried during successful removal")
			return nil, nil
		},
		func(namespaceID string) error {
			assert.Equal(t, namespaceID, "namespace")
			namespaceSynced = true
			return nil
		},
	)
	assert.NilError(t, err)
	assert.Check(t, endpointRemoved)
	assert.Check(t, namespaceSynced)
}

func TestHNSEndpointNotFound(t *testing.T) {
	assert.Check(t, isHNSEndpointNotFound(errors.New(errNotFound)))
	assert.Check(t, isHNSEndpointNotFound(fmt.Errorf(
		"failed during hnsCallRawResponse: %w",
		&hcsshim.HcsError{Err: winapi.Errno(winapi.ERROR_NOT_FOUND)},
	)))
}

func TestHCNEndpointNotFound(t *testing.T) {
	err := &hcn.HcnError{
		HcsError: &hcsshim.HcsError{Err: winapi.Errno(winapi.HCN_E_ENDPOINT_NOT_FOUND)},
	}
	assert.Check(t, isHCNNotFound(err))
}

func TestDetachAndDeleteHCNEndpointDetachesBeforeDelete(t *testing.T) {
	ep := &hnsEndpoint{profileID: "endpoint", sandboxID: "container"}
	var detached bool

	err := detachAndDeleteHCNEndpoint(
		ep,
		func(*hnsEndpoint) error {
			detached = true
			return nil
		},
		func(endpointID string) error {
			assert.Check(t, detached)
			assert.Equal(t, endpointID, ep.profileID)
			return nil
		},
	)
	assert.NilError(t, err)
}

func TestDetachAndDeleteHCNEndpointStopsAfterDetachFailure(t *testing.T) {
	ep := &hnsEndpoint{profileID: "endpoint", sandboxID: "container"}
	detachErr := errors.New("detach failed")

	err := detachAndDeleteHCNEndpoint(
		ep,
		func(*hnsEndpoint) error {
			return detachErr
		},
		func(string) error {
			t.Fatal("endpoint deleted after detach failure")
			return nil
		},
	)
	assert.ErrorIs(t, err, detachErr)
}

func TestContainerNamespaceCacheRejectsEmptyKeys(t *testing.T) {
	cache := newContainerNamespaceCache()
	cache.set("", "namespace")
	cache.set("container", "")
	assert.Equal(t, cache.get(""), "")
	assert.Equal(t, cache.get("container"), "")
}

func TestEndpointSandboxIDIsPersisted(t *testing.T) {
	endpoint := &hnsEndpoint{
		id:         "endpoint",
		nid:        "network",
		profileID:  "profile",
		Type:       "nat",
		sandboxID:  "container",
		macAddress: net.HardwareAddr{0x02, 0x42, 0xac, 0x11, 0x00, 0x02},
		addr:       &net.IPNet{},
	}
	value, err := json.Marshal(endpoint)
	assert.NilError(t, err)

	var restored hnsEndpoint
	assert.NilError(t, json.Unmarshal(value, &restored))
	assert.Equal(t, restored.sandboxID, "container")
}

func TestStoreJoinedEndpointRollsBackFailure(t *testing.T) {
	endpoint := &hnsEndpoint{id: "endpoint", sandboxID: "container"}
	storeErr := errors.New("store failed")
	rollbackErr := errors.New("rollback failed")
	var rolledBack bool

	err := storeJoinedEndpoint(
		endpoint,
		func() error { return storeErr },
		func() error {
			assert.Equal(t, endpoint.sandboxID, "container")
			rolledBack = true
			return rollbackErr
		},
	)
	assert.ErrorIs(t, err, storeErr)
	assert.ErrorIs(t, err, rollbackErr)
	assert.Check(t, rolledBack)
	assert.Equal(t, endpoint.sandboxID, "container")
}

func TestStoreJoinedEndpointClearsSandboxIDAfterRollback(t *testing.T) {
	endpoint := &hnsEndpoint{id: "endpoint", sandboxID: "container"}
	storeErr := errors.New("store failed")

	err := storeJoinedEndpoint(
		endpoint,
		func() error { return storeErr },
		func() error { return nil },
	)
	assert.ErrorIs(t, err, storeErr)
	assert.Equal(t, endpoint.sandboxID, "")
}

func TestStoreLeftEndpointRestoresSandboxIDOnFailure(t *testing.T) {
	endpoint := &hnsEndpoint{id: "endpoint", sandboxID: "container"}
	storeErr := errors.New("store failed")

	err := storeLeftEndpoint(endpoint, func() error {
		assert.Equal(t, endpoint.sandboxID, "")
		return storeErr
	})
	assert.ErrorIs(t, err, storeErr)
	assert.Equal(t, endpoint.sandboxID, "container")
}

type testEndpoint struct {
	t                     *testing.T
	src                   string
	dst                   string
	address               string
	macAddress            string
	gateway               string
	disableGatewayService bool
}

func (test *testEndpoint) Interface() driverapi.InterfaceInfo {
	return test
}

func (test *testEndpoint) Address() *net.IPNet {
	if test.address == "" {
		return nil
	}
	nw, _ := types.ParseCIDR(test.address)
	return nw
}

func (test *testEndpoint) AddressIPv6() *net.IPNet {
	return nil
}

func (test *testEndpoint) MacAddress() net.HardwareAddr {
	if test.macAddress == "" {
		return nil
	}
	mac, _ := net.ParseMAC(test.macAddress)
	return mac
}

func (test *testEndpoint) SetMacAddress(mac net.HardwareAddr) error {
	if test.macAddress != "" {
		return types.ForbiddenErrorf("endpoint interface MAC address present (%s). Cannot be modified with %s.", test.macAddress, mac)
	}

	if mac == nil {
		return types.InvalidParameterErrorf("tried to set nil MAC address to endpoint interface")
	}
	test.macAddress = mac.String()
	return nil
}

func (test *testEndpoint) SetIPAddress(address *net.IPNet) error {
	if address.IP == nil {
		return types.InvalidParameterErrorf("tried to set nil IP address to endpoint interface")
	}

	test.address = address.String()
	return nil
}

func (test *testEndpoint) InterfaceName() driverapi.InterfaceNameInfo {
	return test
}

func (test *testEndpoint) SetGateway(ipv4 net.IP) error {
	return nil
}

func (test *testEndpoint) SetGatewayIPv6(ipv6 net.IP) error {
	return nil
}

func (test *testEndpoint) ForceGw4() {}
func (test *testEndpoint) ForceGw6() {}

func (test *testEndpoint) SetNames(_, _, _ string) error {
	return nil
}

func (test *testEndpoint) AddStaticRoute(destination *net.IPNet, routeType types.RouteType, nextHop net.IP) error {
	return nil
}

func (test *testEndpoint) DisableGatewayService() {
	test.disableGatewayService = true
}

func (test *testEndpoint) NetnsPath() string {
	return ""
}

func (test *testEndpoint) SetCreatedInContainer(bool) {
}
