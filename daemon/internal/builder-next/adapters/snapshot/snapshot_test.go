package snapshot

import (
	"sync"
	"testing"

	"github.com/containerd/containerd/v2/core/mount"
	bksnapshot "github.com/moby/buildkit/snapshot"
	"github.com/opencontainers/go-digest"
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

func newTestMountable(acquired *int) *mountable {
	return &mountable{
		acquire: func() ([]mount.Mount, func() error, error) {
			*acquired++
			return []mount.Mount{{
				Type:    "bind",
				Source:  "/rootfs",
				Options: []string{"rbind"},
			}}, func() error { return nil }, nil
		},
	}
}

func originalMounts() []mount.Mount {
	return []mount.Mount{{Type: "bind", Source: "/rootfs", Options: []string{"rbind"}}}
}

// Callers of a refcounted mountable must not be able to change the mounts
// that other callers get, e.g. when BuildKit rewrites options for a
// read-only mount.
func TestMountableMountReturnsIndependentMounts(t *testing.T) {
	var acquired int
	m := newTestMountable(&acquired)

	first, release1, err := m.Mount()
	assert.NilError(t, err)
	second, release2, err := m.Mount()
	assert.NilError(t, err)
	assert.Equal(t, acquired, 1)

	first[0].Options[0] = "changed"
	first[0].Source = "/changed"

	assert.DeepEqual(t, second, originalMounts())

	third, release3, err := m.Mount()
	assert.NilError(t, err)
	assert.DeepEqual(t, third, originalMounts())
	assert.Equal(t, acquired, 1)

	assert.NilError(t, release1())
	assert.NilError(t, release2())
	assert.NilError(t, release3())
}

// Concurrent callers holding the same mountable must not see each other's
// writes. Run with -race to also catch the data race itself.
func TestMountableConcurrentMounts(t *testing.T) {
	var acquired int
	m := newTestMountable(&acquired)

	// Hold a reference for the whole test, so the mounts are not released
	// and acquired again between callers.
	_, release, err := m.Mount()
	assert.NilError(t, err)
	defer release()

	const callers = 8
	var mounted, done sync.WaitGroup
	mounted.Add(callers)
	done.Add(callers)
	for i := range callers {
		go func() {
			defer done.Done()
			mounts, release, err := m.Mount()
			mounted.Done()
			if err != nil {
				t.Error(err)
				return
			}
			defer release()
			// Wait until every caller holds a reference.
			mounted.Wait()
			if i%2 == 0 {
				mounts[0].Options = []string{"rbind", "ro"}
			} else {
				for _, o := range mounts[0].Options {
					_ = len(o)
				}
			}
		}()
	}
	done.Wait()

	mounts, release2, err := m.Mount()
	assert.NilError(t, err)
	defer release2()
	assert.DeepEqual(t, mounts, originalMounts())
	assert.Equal(t, acquired, 1)
}
