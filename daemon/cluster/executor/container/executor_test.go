package container

import (
	"net"
	"testing"

	executorpkg "github.com/moby/moby/v2/daemon/cluster/executor"
	clustertypes "github.com/moby/moby/v2/daemon/cluster/provider"
	"github.com/moby/moby/v2/daemon/libnetwork"
	networkSettings "github.com/moby/moby/v2/daemon/network"
	"github.com/moby/swarmkit/v2/api"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
)

// fakeNetwork is a managed network on the node: its load-balancer IP, and the
// number of (container) endpoints attached to it, not counting the
// load-balancer endpoint.
type fakeNetwork struct {
	lbIP      net.IP
	endpoints int
}

// lbBackend is a fake executor backend that models the managed networks on
// a node, and how libnetwork refuses to remove a network that still has
// endpoints attached.
type lbBackend struct {
	executorpkg.Backend

	attachments networkSettings.AttachmentStore
	networks    map[string]*fakeNetwork
	deletes     map[string]int
}

func newLBBackend() *lbBackend {
	return &lbBackend{
		networks: map[string]*fakeNetwork{},
		deletes:  map[string]int{},
	}
}

func (b *lbBackend) GetAttachmentStore() *networkSettings.AttachmentStore {
	return &b.attachments
}

func (b *lbBackend) ReleaseIngress() (<-chan struct{}, error) {
	done := make(chan struct{})
	close(done)
	return done, nil
}

// CreateManagedNetwork creates the network with the load-balancer IP from the
// attachment store, as the daemon does.
func (b *lbBackend) CreateManagedNetwork(req clustertypes.NetworkCreateRequest) error {
	if _, ok := b.networks[req.ID]; ok {
		return libnetwork.NetworkNameError(req.Name)
	}
	ip, ok := b.attachments.GetIPForNetwork(req.ID)
	if !ok {
		return libnetwork.ErrNoSuchNetwork(req.ID)
	}
	b.networks[req.ID] = &fakeNetwork{lbIP: ip}
	return nil
}

func (b *lbBackend) DeleteManagedNetwork(networkID string) error {
	b.deletes[networkID]++
	n, ok := b.networks[networkID]
	if !ok {
		return libnetwork.ErrNoSuchNetwork(networkID)
	}
	if n.endpoints > 0 {
		return &libnetwork.ActiveEndpointsError{}
	}
	delete(b.networks, networkID)
	return nil
}

// join attaches a container to the network, creating the network if needed.
func (b *lbBackend) join(t *testing.T, networkID string) {
	t.Helper()
	err := b.CreateManagedNetwork(clustertypes.NetworkCreateRequest{ID: networkID})
	if _, ok := err.(libnetwork.NetworkNameError); !ok {
		assert.NilError(t, err)
	}
	b.networks[networkID].endpoints++
}

// leave detaches a container from the network, without removing the
// network: for example, when the container exits on its own.
func (b *lbBackend) leave(networkID string) {
	b.networks[networkID].endpoints--
}

func (b *lbBackend) lbIP(networkID string) string {
	n, ok := b.networks[networkID]
	if !ok {
		return ""
	}
	return n.lbIP.String()
}

func nodeWithLBs(lbs map[string]string) *api.Node {
	node := &api.Node{ID: "node1"}
	for id, addr := range lbs {
		node.Attachments = append(node.Attachments, &api.NetworkAttachment{
			Network: &api.Network{
				ID:          id,
				Spec:        api.NetworkSpec{Annotations: api.Annotations{Name: id}},
				DriverState: &api.Driver{Name: "overlay"},
			},
			Addresses: []string{addr},
		})
	}
	return node
}

func newTestExecutor(b executorpkg.Backend) *executor {
	return &executor{backend: b, staleLBs: newStaleLBNetworks()}
}

// TestConfigureRetriesStaleLBRemoval is a regression test for
// https://github.com/moby/moby/issues/54343: the manager releases the node's
// load-balancer IP for a network while a container on the node is still
// attached to it, so the network (and its load-balancer endpoint with the
// released IP) cannot be removed. The node must not keep the released IP
// once the container has left.
func TestConfigureRetriesStaleLBRemoval(t *testing.T) {
	ctx := t.Context()
	b := newLBBackend()
	e := newTestExecutor(b)

	assert.NilError(t, e.Configure(ctx, nodeWithLBs(map[string]string{"net1": "10.0.0.113/24"})))
	b.join(t, "net1")
	assert.Check(t, is.Equal(b.lbIP("net1"), "10.0.0.113"))

	// The manager releases the attachment, while the container is attached.
	assert.NilError(t, e.Configure(ctx, nodeWithLBs(nil)))
	assert.Check(t, is.Equal(b.lbIP("net1"), "10.0.0.113"))

	// The manager allocates a new attachment, with a new IP, for a new task
	// on this node. The container is still attached.
	assert.NilError(t, e.Configure(ctx, nodeWithLBs(map[string]string{"net1": "10.0.0.200/24"})))
	assert.Check(t, is.Equal(b.lbIP("net1"), "10.0.0.113"))

	// The container exits, without the network being removed.
	b.leave("net1")

	// The next update of the node must remove the stale network.
	assert.NilError(t, e.Configure(ctx, nodeWithLBs(map[string]string{
		"net1": "10.0.0.200/24",
		"net2": "10.0.1.5/24",
	})))
	assert.Check(t, is.Equal(b.lbIP("net1"), ""), "network with released LB IP was not removed")

	// The next container to use the network re-creates it with the IP the
	// manager has assigned.
	b.join(t, "net1")
	assert.Check(t, is.Equal(b.lbIP("net1"), "10.0.0.200"))
}

// TestConfigureLBIPChangedWhileAttached checks that a change of the node's
// load-balancer IP for a network that cannot be removed yet is retried on
// later calls to Configure, until the network can be removed.
func TestConfigureLBIPChangedWhileAttached(t *testing.T) {
	ctx := t.Context()
	b := newLBBackend()
	e := newTestExecutor(b)

	assert.NilError(t, e.Configure(ctx, nodeWithLBs(map[string]string{"net1": "10.0.0.113/24"})))
	b.join(t, "net1")

	assert.NilError(t, e.Configure(ctx, nodeWithLBs(map[string]string{"net1": "10.0.0.200/24"})))
	assert.Check(t, is.Equal(b.deletes["net1"], 1))
	assert.Check(t, is.Equal(b.lbIP("net1"), "10.0.0.113"))

	// Still attached: retried, and still not removed.
	assert.NilError(t, e.Configure(ctx, nodeWithLBs(map[string]string{
		"net1": "10.0.0.200/24",
		"net2": "10.0.1.5/24",
	})))
	assert.Check(t, is.Equal(b.deletes["net1"], 2))
	assert.Check(t, is.Equal(b.lbIP("net1"), "10.0.0.113"))

	b.leave("net1")
	assert.NilError(t, e.Configure(ctx, nodeWithLBs(map[string]string{"net1": "10.0.0.200/24"})))
	assert.Check(t, is.Equal(b.lbIP("net1"), ""))

	// Removed: no more retries.
	b.join(t, "net1")
	assert.Check(t, is.Equal(b.lbIP("net1"), "10.0.0.200"))
	deletes := b.deletes["net1"]
	assert.NilError(t, e.Configure(ctx, nodeWithLBs(map[string]string{
		"net1": "10.0.0.200/24",
		"net2": "10.0.1.6/24",
	})))
	assert.Check(t, is.Equal(b.deletes["net1"], deletes))
	assert.Check(t, is.Equal(b.lbIP("net1"), "10.0.0.200"))
}

// TestConfigureStaleLBReassigned checks that a network is no longer considered
// stale once the manager assigns its load-balancer IP to the node again.
func TestConfigureStaleLBReassigned(t *testing.T) {
	ctx := t.Context()
	b := newLBBackend()
	e := newTestExecutor(b)

	assert.NilError(t, e.Configure(ctx, nodeWithLBs(map[string]string{"net1": "10.0.0.113/24"})))
	b.join(t, "net1")
	assert.NilError(t, e.Configure(ctx, nodeWithLBs(nil)))
	assert.Check(t, is.Equal(b.deletes["net1"], 1))

	// The manager assigns the same IP again: the network is up to date.
	assert.NilError(t, e.Configure(ctx, nodeWithLBs(map[string]string{"net1": "10.0.0.113/24"})))
	b.leave("net1")
	assert.NilError(t, e.Configure(ctx, nodeWithLBs(map[string]string{
		"net1": "10.0.0.113/24",
		"net2": "10.0.1.5/24",
	})))
	assert.Check(t, is.Equal(b.deletes["net1"], 1))
	assert.Check(t, is.Equal(b.lbIP("net1"), "10.0.0.113"))
}

// TestCreateNetworksReplacesStaleLBNetwork checks that a task does not join a
// network whose load-balancer IP was released by the manager, if the network
// can be removed and re-created with the current IP.
func TestCreateNetworksReplacesStaleLBNetwork(t *testing.T) {
	ctx := t.Context()
	b := newLBBackend()
	e := newTestExecutor(b)

	assert.NilError(t, e.Configure(ctx, nodeWithLBs(map[string]string{"net1": "10.0.0.113/24"})))
	b.join(t, "net1")
	assert.NilError(t, e.Configure(ctx, nodeWithLBs(map[string]string{"net1": "10.0.0.200/24"})))
	assert.Check(t, is.Equal(b.lbIP("net1"), "10.0.0.113"))
	b.leave("net1")

	// A new task on net1 is prepared before the node is updated again.
	adapter := &containerAdapter{
		backend:  b,
		staleLBs: e.staleLBs,
		container: &containerConfig{
			networks: map[string]*api.Network{
				"net1": {
					ID:          "net1",
					Spec:        api.NetworkSpec{Annotations: api.Annotations{Name: "net1"}},
					DriverState: &api.Driver{Name: "overlay"},
				},
			},
		},
	}
	assert.NilError(t, adapter.createNetworks(ctx))
	assert.Check(t, is.Equal(b.lbIP("net1"), "10.0.0.200"))

	// It's no longer stale.
	deletes := b.deletes["net1"]
	assert.NilError(t, e.Configure(ctx, nodeWithLBs(map[string]string{
		"net1": "10.0.0.200/24",
		"net2": "10.0.1.5/24",
	})))
	assert.Check(t, is.Equal(b.deletes["net1"], deletes))
}
