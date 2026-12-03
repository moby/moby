package snapshot

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"

	"github.com/containerd/containerd/v2/core/leases"
	"github.com/containerd/containerd/v2/core/snapshots"
	bksnapshot "github.com/moby/buildkit/snapshot"
	"github.com/moby/moby/v2/daemon/graphdriver"
	_ "github.com/moby/moby/v2/daemon/graphdriver/vfs"
	"github.com/moby/moby/v2/daemon/internal/layer"
	"github.com/moby/sys/user"
	"github.com/opencontainers/go-digest"
	bolt "go.etcd.io/bbolt"
	berrors "go.etcd.io/bbolt/errors"
	"gotest.tools/v3/assert"
)

func TestChainID(t *testing.T) {
	chainID := digest.FromString("layer")
	s := &snapshotter{}

	for _, key := range []string{
		chainID.String(),
		bksnapshot.LayerSnapshotID(chainID),
	} {
		got, ok := s.chainID(key)
		assert.Assert(t, ok)
		assert.Equal(t, got, chainID)
	}

	for _, key := range []string{
		"not-a-snapshot",
		"buildkit-layer-snapshot-v1-sha256-invalid",
		"buildkit-layer-snapshot-v2-sha256-" + chainID.Encoded(),
	} {
		_, ok := s.chainID(key)
		assert.Assert(t, !ok)
	}
}

func TestLayerParentSnapshotID(t *testing.T) {
	chainID := digest.FromString("parent")
	assert.Equal(t, layerParentSnapshotID("sha256:"+digest.FromString("child").Encoded(), chainID), chainID.String())
	assert.Equal(t, layerParentSnapshotID(bksnapshot.LayerSnapshotID(digest.FromString("child")), chainID), bksnapshot.LayerSnapshotID(chainID))
}

// TestGetLayerDBUpdateError verifies that a failure to persist the snapshot
// metadata does not leak the layer reference acquired from the layer store,
// nor leave a stale entry in the in-memory cache.
func TestGetLayerDBUpdateError(t *testing.T) {
	// TODO Windows: the VFS layer store cannot rename the write-set into
	// layerdb on Windows test runners.
	if runtime.GOOS == "windows" {
		t.Skip("VFS layer store is not supported on Windows test runners")
	}
	root := t.TempDir()

	store, err := layer.NewStoreFromOptions(layer.StoreOptions{
		Root:        root,
		GraphDriver: "vfs",
		IDMapping: user.IdentityMapping{
			UIDMaps: []user.IDMap{{ID: 0, ParentID: int64(os.Getuid()), Count: 1}},
			GIDMaps: []user.IDMap{{ID: 0, ParentID: int64(os.Getgid()), Count: 1}},
		},
	})
	assert.NilError(t, err)

	driver := store.(interface{ Driver() graphdriver.Driver }).Driver()

	const graphID = "test-target"
	assert.NilError(t, driver.Create(graphID, "", nil))
	dir, err := driver.Get(graphID, "")
	assert.NilError(t, err)
	assert.NilError(t, os.WriteFile(filepath.Join(dir, "payload"), []byte("hello"), 0o644))
	assert.NilError(t, driver.Put(graphID))

	reg := store.(graphIDRegistrar)
	metadataPath := filepath.Join(root, "metadata.tar")
	diffID, size, err := reg.ChecksumForGraphID(graphID, "", metadataPath)
	assert.NilError(t, err)
	original, err := reg.RegisterByGraphID(graphID, "", diffID, metadataPath, size)
	assert.NilError(t, err)

	// A closed database makes the next Update fail deterministically.
	db, err := bolt.Open(filepath.Join(root, "snapshots.db"), 0o600, nil)
	assert.NilError(t, err)
	assert.NilError(t, db.Close())

	s := &snapshotter{
		opt:  Opt{LayerStore: store},
		db:   db,
		refs: map[string]layer.Layer{},
		reg:  reg,
	}

	l, err := s.GetLayer(original.ChainID().String())
	assert.Assert(t, l == nil)
	assert.Assert(t, errors.Is(err, berrors.ErrDatabaseNotOpen))

	// The leaked reference would keep the layer alive after the owner
	// releases it, leaving the graphdriver directory behind.
	removed, err := store.Release(original)
	assert.NilError(t, err)
	assert.Equal(t, len(removed), 1)
	assert.Equal(t, len(s.refs), 0)

	_, err = os.Stat(dir)
	assert.Assert(t, errors.Is(err, os.ErrNotExist))
}

// fakeLeaseManager is a minimal in-memory leases.Manager used by the lease
// tests, so they do not depend on containerd's metadata database.
type fakeLeaseManager struct {
	leases              map[string]leases.Lease
	resources           map[string][]leases.Resource
	deleteResourceError error
}

func newFakeLeaseManager() *fakeLeaseManager {
	return &fakeLeaseManager{
		leases:    map[string]leases.Lease{},
		resources: map[string][]leases.Resource{},
	}
}

func (m *fakeLeaseManager) Create(_ context.Context, opts ...leases.Opt) (leases.Lease, error) {
	var l leases.Lease
	for _, o := range opts {
		if err := o(&l); err != nil {
			return leases.Lease{}, err
		}
	}
	if l.ID == "" {
		l.ID = fmt.Sprintf("lease-%d", len(m.leases)+1)
	}
	m.leases[l.ID] = l
	return l, nil
}

func (m *fakeLeaseManager) Delete(_ context.Context, l leases.Lease, _ ...leases.DeleteOpt) error {
	delete(m.leases, l.ID)
	delete(m.resources, l.ID)
	return nil
}

func (m *fakeLeaseManager) List(context.Context, ...string) ([]leases.Lease, error) {
	out := make([]leases.Lease, 0, len(m.leases))
	for _, l := range m.leases {
		out = append(out, l)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ID == "" {
			return false
		}
		if out[j].ID == "" {
			return true
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (m *fakeLeaseManager) AddResource(_ context.Context, l leases.Lease, r leases.Resource) error {
	for _, existing := range m.resources[l.ID] {
		if existing == r {
			return nil
		}
	}
	m.resources[l.ID] = append(m.resources[l.ID], r)
	return nil
}

func (m *fakeLeaseManager) DeleteResource(_ context.Context, l leases.Lease, r leases.Resource) error {
	if m.deleteResourceError != nil {
		return m.deleteResourceError
	}
	res := m.resources[l.ID]
	out := res[:0]
	for _, e := range res {
		if e != r {
			out = append(out, e)
		}
	}
	m.resources[l.ID] = out
	return nil
}

func (m *fakeLeaseManager) ListResources(_ context.Context, l leases.Lease) ([]leases.Resource, error) {
	return m.resources[l.ID], nil
}

// newLeaseTestStore returns a real VFS-backed layer store and its driver.
func newLeaseTestStore(t *testing.T) (layer.Store, graphdriver.Driver) {
	return newLeaseTestStoreAt(t, t.TempDir())
}

func newLeaseTestStoreAt(t *testing.T, root string) (layer.Store, graphdriver.Driver) {
	t.Helper()
	store, err := layer.NewStoreFromOptions(layer.StoreOptions{
		Root:        root,
		GraphDriver: "vfs",
		IDMapping: user.IdentityMapping{
			UIDMaps: []user.IDMap{{ID: 0, ParentID: int64(os.Getuid()), Count: 1}},
			GIDMaps: []user.IDMap{{ID: 0, ParentID: int64(os.Getgid()), Count: 1}},
		},
	})
	assert.NilError(t, err)
	return store, store.(interface{ Driver() graphdriver.Driver }).Driver()
}

// createTestLayer creates and registers a layer, returning it together with
// its graphdriver directory. The returned layer holds one reference owned by
// the caller.
func createTestLayer(t *testing.T, store layer.Store, driver graphdriver.Driver) (layer.Layer, string) {
	t.Helper()
	const graphID = "test-target"
	assert.NilError(t, driver.Create(graphID, "", nil))
	dir, err := driver.Get(graphID, "")
	assert.NilError(t, err)
	assert.NilError(t, os.WriteFile(filepath.Join(dir, "payload"), []byte("hello"), 0o644))
	assert.NilError(t, driver.Put(graphID))

	reg := store.(graphIDRegistrar)
	metadataPath := filepath.Join(t.TempDir(), "metadata.tar")
	diffID, size, err := reg.ChecksumForGraphID(graphID, "", metadataPath)
	assert.NilError(t, err)
	l, err := reg.RegisterByGraphID(graphID, "", diffID, metadataPath, size)
	assert.NilError(t, err)
	return l, dir
}

// TestLeaseAddResourceError verifies that a lease is not reported as acquired
// when the snapshot metadata write fails: the durable resource is rolled back,
// no layer reference is retained, and releasing the owner still removes the
// layer.
func TestLeaseAddResourceError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("VFS layer store is not supported on Windows test runners")
	}

	store, driver := newLeaseTestStore(t)
	original, graphDir := createTestLayer(t, store, driver)

	// A closed database makes the metadata write fail deterministically.
	db, err := bolt.Open(filepath.Join(t.TempDir(), "snapshots.db"), 0o600, nil)
	assert.NilError(t, err)
	assert.NilError(t, db.Close())

	s := &snapshotter{
		opt:  Opt{LayerStore: store},
		db:   db,
		refs: map[string]layer.Layer{},
	}
	fake := newFakeLeaseManager()
	slm := newLeaseManager(s, fake)

	ctx := t.Context()
	lease := leases.Lease{ID: "lease-1"}
	resource := leases.Resource{ID: original.ChainID().String(), Type: "snapshots/default"}

	err = slm.AddResource(ctx, lease, resource)
	assert.Assert(t, errors.Is(err, berrors.ErrDatabaseNotOpen))

	// The durable resource must have been rolled back so a retry can work.
	got, err := fake.ListResources(ctx, lease)
	assert.NilError(t, err)
	assert.Equal(t, len(got), 0)
	assert.Equal(t, len(s.refs), 0)

	// The failed acquisition must not retain the layer.
	removed, err := store.Release(original)
	assert.NilError(t, err)
	assert.Equal(t, len(removed), 1)

	_, err = os.Stat(graphDir)
	assert.Assert(t, errors.Is(err, os.ErrNotExist))
}

// TestLeaseAddResourceBucketError verifies that when getLayer succeeds but the
// lease bucket write fails, the cached layer reference is released so the
// layer can still be removed by its original owner.
func TestLeaseAddResourceBucketError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("VFS layer store is not supported on Windows test runners")
	}

	store, driver := newLeaseTestStore(t)
	original, graphDir := createTestLayer(t, store, driver)

	fake := newFakeLeaseManager()
	opt := Opt{GraphDriver: driver, LayerStore: store, Root: t.TempDir()}
	snap, lm, err := NewSnapshotter(opt, fake, "test")
	assert.NilError(t, err)
	s := snap.(*snapshotter)
	t.Cleanup(func() { _ = s.db.Close() })

	ctx := t.Context()
	// An empty lease ID makes the lease bucket write fail with
	// bbolt's ErrBucketNameRequired.
	lease := leases.Lease{ID: ""}
	resource := leases.Resource{ID: original.ChainID().String(), Type: "snapshots/default"}

	err = lm.AddResource(ctx, lease, resource)
	assert.Assert(t, errors.Is(err, berrors.ErrBucketNameRequired))
	assert.Equal(t, len(s.refs), 0)

	// The failed acquisition must not retain the layer.
	removed, err := store.Release(original)
	assert.NilError(t, err)
	assert.Equal(t, len(removed), 1)

	_, err = os.Stat(graphDir)
	assert.Assert(t, errors.Is(err, os.ErrNotExist))
}

func TestLeaseAddResourceBucketErrorWithCachedRef(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("VFS layer store is not supported on Windows test runners")
	}

	store, driver := newLeaseTestStore(t)
	original, graphDir := createTestLayer(t, store, driver)
	fake := newFakeLeaseManager()
	opt := Opt{GraphDriver: driver, LayerStore: store, Root: t.TempDir()}
	snap, lm, err := NewSnapshotter(opt, fake, "test")
	assert.NilError(t, err)
	s := snap.(*snapshotter)
	t.Cleanup(func() { _ = s.db.Close() })

	chainID := original.ChainID().String()
	_, err = s.getLayer(chainID, true)
	assert.NilError(t, err)
	assert.Equal(t, len(s.refs), 1)

	err = lm.AddResource(t.Context(), leases.Lease{}, leases.Resource{ID: chainID, Type: "snapshots/default"})
	assert.Assert(t, errors.Is(err, berrors.ErrBucketNameRequired))
	assert.Equal(t, len(s.refs), 1)

	removed, err := store.Release(original)
	assert.NilError(t, err)
	assert.Equal(t, len(removed), 0)
	_, err = os.Stat(graphDir)
	assert.NilError(t, err)

	assert.NilError(t, s.remove(t.Context(), chainID))
	_, err = os.Stat(graphDir)
	assert.Assert(t, errors.Is(err, os.ErrNotExist))
}

// TestLeaseRestorationError verifies that a metadata failure during startup
// restoration is reported to the caller.
func TestLeaseRestorationError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("VFS layer store is not supported on Windows test runners")
	}

	store, driver := newLeaseTestStore(t)
	original, _ := createTestLayer(t, store, driver)

	fake := newFakeLeaseManager()
	// An empty lease ID makes the metadata bucket write fail with
	// bbolt's ErrBucketNameRequired.
	fake.leases[""] = leases.Lease{ID: ""}
	fake.resources[""] = []leases.Resource{{
		ID:   original.ChainID().String(),
		Type: "snapshots/default",
	}}

	opt := Opt{GraphDriver: driver, LayerStore: store, Root: t.TempDir()}
	_, _, err := NewSnapshotter(opt, fake, "test")
	assert.Assert(t, errors.Is(err, berrors.ErrBucketNameRequired))
}

func TestLeaseRestorationLayerStoreUpdateError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("VFS layer store is not supported on Windows test runners")
	}

	store, driver := newLeaseTestStore(t)
	original, graphDir := createTestLayer(t, store, driver)
	fake := newFakeLeaseManager()
	fake.leases["lease-1"] = leases.Lease{ID: "lease-1"}
	fake.resources["lease-1"] = []leases.Resource{{ID: original.ChainID().String(), Type: "snapshots/default"}}

	dbPath := filepath.Join(t.TempDir(), "snapshots.db")
	db, err := bolt.Open(dbPath, 0o600, nil)
	assert.NilError(t, err)
	assert.NilError(t, db.Close())
	db, err = bolt.Open(dbPath, 0o600, &bolt.Options{ReadOnly: true})
	assert.NilError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	s := &snapshotter{opt: Opt{LayerStore: store}, db: db, refs: map[string]layer.Layer{}}
	slm := newLeaseManager(s, fake)

	err = s.restoreLeases(fake, slm, "test")
	assert.Assert(t, err != nil)
	assert.Equal(t, len(s.refs), 0)
	_, err = os.Stat(graphDir)
	assert.NilError(t, err)
	removed, err := store.Release(original)
	assert.NilError(t, err)
	assert.Equal(t, len(removed), 0)
}

func TestLeasePendingSnapshot(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("VFS layer store is not supported on Windows test runners")
	}

	store, driver := newLeaseTestStore(t)
	first, _ := createTestLayer(t, store, driver)
	chainID := first.ChainID()
	removed, err := store.Release(first)
	assert.NilError(t, err)
	assert.Equal(t, len(removed), 1)

	db, err := bolt.Open(filepath.Join(t.TempDir(), "snapshots.db"), 0o600, nil)
	assert.NilError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	s := &snapshotter{opt: Opt{LayerStore: store}, db: db, refs: map[string]layer.Layer{}}
	fake := newFakeLeaseManager()
	slm := newLeaseManager(s, fake)
	resources := []leases.Resource{
		{ID: bksnapshot.LayerSnapshotID(chainID), Type: "snapshots/default"},
		{ID: bksnapshot.LayerSnapshotID(chainID), Type: "snapshots/default"},
		{ID: "lease-snapshot-pending", Type: "snapshots/default"},
	}
	type pendingLeaseResource struct {
		lease    leases.Lease
		resource leases.Resource
	}
	var pending []pendingLeaseResource
	for i, resource := range resources {
		lease := leases.Lease{ID: fmt.Sprintf("lease-pending-%d", i)}
		pending = append(pending, pendingLeaseResource{lease: lease, resource: resource})
		assert.NilError(t, slm.AddResource(t.Context(), lease, resource))
		assert.Equal(t, slm.byLease[lease.ID][resource.ID], "")
	}
	assert.Equal(t, len(s.refs), 0)

	registered, graphDir := createTestLayer(t, store, driver)
	assert.Equal(t, registered.ChainID(), chainID)
	assert.NilError(t, s.db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists([]byte("lease-snapshot-pending"))
		if err != nil {
			return err
		}
		return b.Put(keyChainID, []byte(chainID.String()))
	}))
	assert.NilError(t, slm.DeleteResource(t.Context(), pending[0].lease, pending[0].resource))
	assert.Equal(t, len(s.refs), 1)
	assert.NilError(t, slm.DeleteResource(t.Context(), pending[1].lease, pending[1].resource))
	assert.NilError(t, slm.DeleteResource(t.Context(), pending[2].lease, pending[2].resource))
	assert.Equal(t, len(s.refs), 0)
	removed, err = store.Release(registered)
	assert.NilError(t, err)
	assert.Equal(t, len(removed), 1)
	_, err = os.Stat(graphDir)
	assert.Assert(t, errors.Is(err, os.ErrNotExist))
}

func TestLeaseDeletePreservesCommittedSnapshotMetadata(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("VFS layer store is not supported on Windows test runners")
	}

	store, driver := newLeaseTestStore(t)
	fake := newFakeLeaseManager()
	opt := Opt{GraphDriver: driver, LayerStore: store, Root: t.TempDir()}
	snap, lm, err := NewSnapshotter(opt, fake, "test")
	assert.NilError(t, err)
	s := snap.(*snapshotter)
	t.Cleanup(func() { _ = s.db.Close() })

	ctx := t.Context()
	const key = "snapshot-lease-key"
	const committed = "snapshot-committed-name"
	assert.NilError(t, s.Prepare(ctx, key, ""))
	assert.NilError(t, s.Commit(ctx, committed, key))
	lease := leases.Lease{ID: key}
	resource := leases.Resource{ID: key, Type: "snapshots/default"}
	assert.NilError(t, lm.AddResource(ctx, lease, resource))
	assert.NilError(t, lm.Delete(ctx, lease))

	info, err := s.Stat(ctx, committed)
	assert.NilError(t, err)
	assert.Equal(t, info.Kind, snapshots.KindCommitted)
}

func TestLeaseRestorationStaleDeleteError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("VFS layer store is not supported on Windows test runners")
	}

	store, driver := newLeaseTestStore(t)
	deleteErr := errors.New("durable delete failed")
	fake := newFakeLeaseManager()
	fake.leases["lease-stale"] = leases.Lease{ID: "lease-stale"}
	fake.resources["lease-stale"] = []leases.Resource{{ID: digest.FromString("missing-layer").String(), Type: "snapshots/default"}}
	fake.deleteResourceError = deleteErr
	opt := Opt{GraphDriver: driver, LayerStore: store, Root: t.TempDir()}
	_, _, err := NewSnapshotter(opt, fake, "test")
	assert.Assert(t, errors.Is(err, deleteErr))
	resources, err := fake.ListResources(t.Context(), leases.Lease{ID: "lease-stale"})
	assert.NilError(t, err)
	assert.Equal(t, len(resources), 1)
}

// TestLeaseRestorationMissingLayer verifies that a stale lease resource
// referencing a missing layer does not fail startup, and leaves no stale
// references behind.
func TestLeaseRestorationMissingLayer(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("VFS layer store is not supported on Windows test runners")
	}

	store, driver := newLeaseTestStore(t)

	fake := newFakeLeaseManager()
	fake.leases["lease-1"] = leases.Lease{ID: "lease-1"}
	fake.resources["lease-1"] = []leases.Resource{{
		ID:   digest.FromString("missing-layer").String(),
		Type: "snapshots/default",
	}}

	opt := Opt{GraphDriver: driver, LayerStore: store, Root: t.TempDir()}
	snap, _, err := NewSnapshotter(opt, fake, "test")
	assert.NilError(t, err)
	s := snap.(*snapshotter)
	t.Cleanup(func() { _ = s.db.Close() })

	assert.Equal(t, len(s.refs), 0)
}

// TestLeaseRestorationUnwind verifies that a failed startup does not release a
// layer still owned by a durable lease.
func TestLeaseRestorationUnwind(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("VFS layer store is not supported on Windows test runners")
	}

	store, driver := newLeaseTestStore(t)
	original, graphDir := createTestLayer(t, store, driver)

	fake := newFakeLeaseManager()
	fake.leases["lease-1"] = leases.Lease{ID: "lease-1"}
	fake.resources["lease-1"] = []leases.Resource{{
		ID:   original.ChainID().String(),
		Type: "snapshots/default",
	}}
	// A second lease with an empty ID fails the metadata write after the
	// first layer has already been restored.
	fake.leases[""] = leases.Lease{ID: ""}
	fake.resources[""] = []leases.Resource{{
		ID:   original.ChainID().String(),
		Type: "snapshots/default",
	}}

	db, err := bolt.Open(filepath.Join(t.TempDir(), "snapshots.db"), 0o600, nil)
	assert.NilError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	s := &snapshotter{opt: Opt{LayerStore: store}, db: db, refs: map[string]layer.Layer{}}
	slm := newLeaseManager(s, fake)
	err = s.restoreLeases(fake, slm, "test")
	assert.Assert(t, errors.Is(err, berrors.ErrBucketNameRequired))
	assert.Equal(t, len(s.refs), 0)

	removed, err := store.Release(original)
	assert.NilError(t, err)
	assert.Equal(t, len(removed), 0)

	_, err = os.Stat(graphDir)
	assert.NilError(t, err)
}

func TestLeaseRestorationUnwindReopenedStore(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("VFS layer store is not supported on Windows test runners")
	}

	root := t.TempDir()
	initialStore, driver := newLeaseTestStoreAt(t, root)
	original, graphDir := createTestLayer(t, initialStore, driver)
	reopenedStore, _ := newLeaseTestStoreAt(t, root)

	fake := newFakeLeaseManager()
	chainID := original.ChainID().String()
	fake.leases["lease-1"] = leases.Lease{ID: "lease-1"}
	fake.resources["lease-1"] = []leases.Resource{{ID: chainID, Type: "snapshots/default"}}
	fake.leases[""] = leases.Lease{ID: ""}
	fake.resources[""] = []leases.Resource{{ID: chainID, Type: "snapshots/default"}}

	opt := Opt{GraphDriver: driver, LayerStore: reopenedStore, Root: t.TempDir()}
	_, _, err := NewSnapshotter(opt, fake, "test")
	assert.Assert(t, errors.Is(err, berrors.ErrBucketNameRequired))

	_, err = os.Stat(graphDir)
	assert.NilError(t, err)

	// Reopening starts with no in-memory owner. Releasing this probe must leave
	// the reference restored from the durable lease intact.
	probe, err := reopenedStore.Get(original.ChainID())
	assert.NilError(t, err)
	removed, err := reopenedStore.Release(probe)
	assert.NilError(t, err)
	assert.Equal(t, len(removed), 0)
	_, err = os.Stat(graphDir)
	assert.NilError(t, err)
}

// hasLeaseBucket reports whether the snapshot metadata database contains a
// bucket for the given lease ID.
func hasLeaseBucket(t *testing.T, db *bolt.DB, leaseID string) bool {
	t.Helper()
	var found bool
	err := db.View(func(tx *bolt.Tx) error {
		found = tx.Bucket([]byte(leaseID)) != nil
		return nil
	})
	assert.NilError(t, err)
	return found
}

// TestLeaseReacquire verifies that removing and re-adding the same lease
// resource keeps the layer alive while the lease is active, and that the
// layer is removed once the lease is gone.
func TestLeaseReacquire(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("VFS layer store is not supported on Windows test runners")
	}

	store, driver := newLeaseTestStore(t)
	original, graphDir := createTestLayer(t, store, driver)

	fake := newFakeLeaseManager()
	opt := Opt{GraphDriver: driver, LayerStore: store, Root: t.TempDir()}
	snap, lm, err := NewSnapshotter(opt, fake, "test")
	assert.NilError(t, err)
	s := snap.(*snapshotter)
	t.Cleanup(func() { _ = s.db.Close() })

	ctx := t.Context()
	lease := leases.Lease{ID: "lease-1"}
	resource := leases.Resource{ID: original.ChainID().String(), Type: "snapshots/default"}

	assert.NilError(t, lm.AddResource(ctx, lease, resource))
	assert.NilError(t, lm.DeleteResource(ctx, lease, resource))
	assert.NilError(t, lm.AddResource(ctx, lease, resource))

	// The layer must stay alive while the lease is active.
	removed, err := store.Release(original)
	assert.NilError(t, err)
	assert.Equal(t, len(removed), 0)
	_, err = os.Stat(graphDir)
	assert.NilError(t, err)

	// Once the last lease is gone, the layer must be removed.
	assert.NilError(t, lm.Delete(ctx, lease))
	_, err = os.Stat(graphDir)
	assert.Assert(t, errors.Is(err, os.ErrNotExist))
}

// TestLeaseSharedSnapshot verifies that a snapshot shared by two leases stays
// alive until both leases are deleted, and that each lease gets its own
// metadata bucket.
func TestLeaseSharedSnapshot(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("VFS layer store is not supported on Windows test runners")
	}

	store, driver := newLeaseTestStore(t)
	original, graphDir := createTestLayer(t, store, driver)

	fake := newFakeLeaseManager()
	opt := Opt{GraphDriver: driver, LayerStore: store, Root: t.TempDir()}
	snap, lm, err := NewSnapshotter(opt, fake, "test")
	assert.NilError(t, err)
	s := snap.(*snapshotter)
	t.Cleanup(func() { _ = s.db.Close() })

	ctx := t.Context()
	lease1 := leases.Lease{ID: "lease-1"}
	lease2 := leases.Lease{ID: "lease-2"}
	resource := leases.Resource{ID: original.ChainID().String(), Type: "snapshots/default"}

	assert.NilError(t, lm.AddResource(ctx, lease1, resource))
	assert.NilError(t, lm.AddResource(ctx, lease2, resource))

	assert.Assert(t, hasLeaseBucket(t, s.db, lease1.ID))
	assert.Assert(t, hasLeaseBucket(t, s.db, lease2.ID))

	// The layer must stay alive while either lease is active.
	removed, err := store.Release(original)
	assert.NilError(t, err)
	assert.Equal(t, len(removed), 0)
	_, err = os.Stat(graphDir)
	assert.NilError(t, err)

	// Deleting the first lease must not remove the layer.
	assert.NilError(t, lm.Delete(ctx, lease1))
	assert.Assert(t, !hasLeaseBucket(t, s.db, lease1.ID))
	_, err = os.Stat(graphDir)
	assert.NilError(t, err)

	// Deleting the last lease must remove the layer.
	assert.NilError(t, lm.Delete(ctx, lease2))
	assert.Assert(t, !hasLeaseBucket(t, s.db, lease2.ID))
	_, err = os.Stat(graphDir)
	assert.Assert(t, errors.Is(err, os.ErrNotExist))
}

func TestLeaseAliasedSnapshotsShareLayerRef(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("VFS layer store is not supported on Windows test runners")
	}

	store, driver := newLeaseTestStore(t)
	original, graphDir := createTestLayer(t, store, driver)
	fake := newFakeLeaseManager()
	opt := Opt{GraphDriver: driver, LayerStore: store, Root: t.TempDir()}
	snap, lm, err := NewSnapshotter(opt, fake, "test")
	assert.NilError(t, err)
	s := snap.(*snapshotter)
	t.Cleanup(func() { _ = s.db.Close() })

	aliases := []string{"alias-one", "alias-two"}
	for _, alias := range aliases {
		assert.NilError(t, s.db.Update(func(tx *bolt.Tx) error {
			b, err := tx.CreateBucketIfNotExists([]byte(alias))
			if err != nil {
				return err
			}
			return b.Put(keyChainID, []byte(original.ChainID()))
		}))
	}

	ctx := t.Context()
	lease1 := leases.Lease{ID: "lease-1"}
	lease2 := leases.Lease{ID: "lease-2"}
	assert.NilError(t, lm.AddResource(ctx, lease1, leases.Resource{ID: aliases[0], Type: "snapshots/default"}))
	assert.NilError(t, lm.AddResource(ctx, lease2, leases.Resource{ID: aliases[1], Type: "snapshots/default"}))

	assert.NilError(t, lm.Delete(ctx, lease1))
	removed, err := store.Release(original)
	assert.NilError(t, err)
	assert.Equal(t, len(removed), 0)
	_, err = os.Stat(graphDir)
	assert.NilError(t, err)

	assert.NilError(t, lm.Delete(ctx, lease2))
	_, err = os.Stat(graphDir)
	assert.Assert(t, errors.Is(err, os.ErrNotExist))
}

func TestLeaseRestorationRemovesStaleResource(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("VFS layer store is not supported on Windows test runners")
	}

	store, driver := newLeaseTestStore(t)
	original, _ := createTestLayer(t, store, driver)
	chainID := original.ChainID().String()
	removed, err := store.Release(original)
	assert.NilError(t, err)
	assert.Equal(t, len(removed), 1)

	fake := newFakeLeaseManager()
	fake.leases["lease-stale"] = leases.Lease{ID: "lease-stale"}
	staleResource := leases.Resource{ID: chainID, Type: "snapshots/default"}
	fake.resources["lease-stale"] = []leases.Resource{staleResource}
	opt := Opt{GraphDriver: driver, LayerStore: store, Root: t.TempDir()}
	snap, lm, err := NewSnapshotter(opt, fake, "test")
	assert.NilError(t, err)
	s := snap.(*snapshotter)
	t.Cleanup(func() { _ = s.db.Close() })

	resources, err := lm.ListResources(t.Context(), leases.Lease{ID: "lease-stale"})
	assert.NilError(t, err)
	assert.Equal(t, len(resources), 0)
	assert.Assert(t, !hasLeaseBucket(t, s.db, "lease-stale"))

	recreated, graphDir := createTestLayer(t, store, driver)
	assert.Equal(t, recreated.ChainID().String(), chainID)
	newLease := leases.Lease{ID: "lease-new"}
	assert.NilError(t, lm.AddResource(t.Context(), newLease, staleResource))
	removed, err = store.Release(recreated)
	assert.NilError(t, err)
	assert.Equal(t, len(removed), 0)
	_, err = os.Stat(graphDir)
	assert.NilError(t, err)

	assert.NilError(t, lm.Delete(t.Context(), newLease))
	_, err = os.Stat(graphDir)
	assert.Assert(t, errors.Is(err, os.ErrNotExist))
}

func TestLeaseAddResourcePreservesPreexistingResourceOnError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("VFS layer store is not supported on Windows test runners")
	}

	store, driver := newLeaseTestStore(t)
	original, _ := createTestLayer(t, store, driver)
	dbPath := filepath.Join(t.TempDir(), "snapshots.db")
	db, err := bolt.Open(dbPath, 0o600, nil)
	assert.NilError(t, err)
	assert.NilError(t, db.Close())

	s := &snapshotter{opt: Opt{LayerStore: store}, db: db, refs: map[string]layer.Layer{}}
	fake := newFakeLeaseManager()
	slm := newLeaseManager(s, fake)
	lease := leases.Lease{ID: "lease-existing"}
	resource := leases.Resource{ID: original.ChainID().String(), Type: "snapshots/default"}
	fake.resources[lease.ID] = []leases.Resource{resource}

	err = slm.AddResource(t.Context(), lease, resource)
	assert.Assert(t, errors.Is(err, berrors.ErrDatabaseNotOpen))
	resources, err := fake.ListResources(t.Context(), lease)
	assert.NilError(t, err)
	assert.Equal(t, len(resources), 1)
	assert.Equal(t, resources[0], resource)
	assert.Equal(t, len(s.refs), 0)
	assert.Equal(t, slm.byLease[lease.ID][resource.ID], "")

	db, err = bolt.Open(dbPath, 0o600, nil)
	assert.NilError(t, err)
	s.db = db
	t.Cleanup(func() { _ = db.Close() })
	assert.NilError(t, slm.AddResource(t.Context(), lease, resource))
	assert.Equal(t, slm.byLease[lease.ID][resource.ID], resource.ID)
	assert.NilError(t, slm.Delete(t.Context(), lease))
	removed, err := store.Release(original)
	assert.NilError(t, err)
	assert.Equal(t, len(removed), 1)
}

// TestLeaseKeepsLayerAlive verifies the positive guarantee: once a lease is
// acquired successfully, releasing the original owner does not remove the
// layer while the lease is still active.
func TestLeaseKeepsLayerAlive(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("VFS layer store is not supported on Windows test runners")
	}

	store, driver := newLeaseTestStore(t)
	original, graphDir := createTestLayer(t, store, driver)

	fake := newFakeLeaseManager()
	opt := Opt{GraphDriver: driver, LayerStore: store, Root: t.TempDir()}
	snap, lm, err := NewSnapshotter(opt, fake, "test")
	assert.NilError(t, err)
	t.Cleanup(func() { _ = snap.(*snapshotter).db.Close() })

	ctx := t.Context()
	lease := leases.Lease{ID: "lease-1"}
	resource := leases.Resource{ID: original.ChainID().String(), Type: "snapshots/default"}
	assert.NilError(t, lm.AddResource(ctx, lease, resource))

	removed, err := store.Release(original)
	assert.NilError(t, err)
	assert.Equal(t, len(removed), 0)

	_, err = os.Stat(graphDir)
	assert.NilError(t, err)
}
