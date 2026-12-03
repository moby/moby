package snapshot

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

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
