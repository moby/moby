package snapshot

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/containerd/containerd/v2/core/leases"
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
	leases    map[string]leases.Lease
	resources map[string][]leases.Resource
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
	return out, nil
}

func (m *fakeLeaseManager) AddResource(_ context.Context, l leases.Lease, r leases.Resource) error {
	m.resources[l.ID] = append(m.resources[l.ID], r)
	return nil
}

func (m *fakeLeaseManager) DeleteResource(_ context.Context, l leases.Lease, r leases.Resource) error {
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
	t.Helper()
	store, err := layer.NewStoreFromOptions(layer.StoreOptions{
		Root:        t.TempDir(),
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

// TestLeaseRestorationUnwind verifies that when startup restoration fails
// after acquiring a reference to a valid layer, that reference is released so
// the layer can still be removed by its original owner.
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

	opt := Opt{GraphDriver: driver, LayerStore: store, Root: t.TempDir()}
	_, _, err := NewSnapshotter(opt, fake, "test")
	assert.Assert(t, errors.Is(err, berrors.ErrBucketNameRequired))

	removed, err := store.Release(original)
	assert.NilError(t, err)
	assert.Equal(t, len(removed), 1)

	_, err = os.Stat(graphDir)
	assert.Assert(t, errors.Is(err, os.ErrNotExist))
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
	_, err = os.Stat(graphDir)
	assert.NilError(t, err)

	// Deleting the last lease must remove the layer.
	assert.NilError(t, lm.Delete(ctx, lease2))
	_, err = os.Stat(graphDir)
	assert.Assert(t, errors.Is(err, os.ErrNotExist))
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
