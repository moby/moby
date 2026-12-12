package containerd

import (
	"context"
	"testing"

	"github.com/containerd/containerd/v2/core/mount"
	"github.com/containerd/containerd/v2/core/snapshots"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
)

// mountsSnapshotter returns fixed mounts from Mounts.
type mountsSnapshotter struct {
	snapshots.Snapshotter
	mounts []mount.Mount
}

func (s *mountsSnapshotter) Mounts(context.Context, string) ([]mount.Mount, error) {
	return s.mounts, nil
}

func TestGetLayerFolders(t *testing.T) {
	tests := []struct {
		name     string
		mounts   []mount.Mount
		expected []string
		expErr   string
	}{
		{
			// Output of the containerd "windows" snapshotter for a container
			// on an image with two layers. Parents are ordered top-most first.
			name: "windows-layer",
			mounts: []mount.Mount{{
				Type:   "windows-layer",
				Source: `C:\snapshots\3`,
				Options: []string{
					"rw",
					`parentLayerPaths=["C:\\snapshots\\2","C:\\snapshots\\1"]`,
				},
			}},
			expected: []string{`C:\snapshots\2`, `C:\snapshots\1`, `C:\snapshots\3`},
		},
		{
			name: "cimfs",
			mounts: []mount.Mount{{
				Type:   "CimFS",
				Source: `C:\snapshots\3`,
				Options: []string{
					"rw",
					`parentLayerPaths=["C:\\snapshots\\2"]`,
					`parentCimPaths=["C:\\cim-layers\\2.cim"]`,
				},
			}},
			expErr: `unsupported mount type "CimFS"`,
		},
		{
			name:   "no mounts",
			expErr: "expected a single mount",
		},
		{
			name: "multiple mounts",
			mounts: []mount.Mount{
				{Type: "windows-layer", Source: `C:\snapshots\1`},
				{Type: "windows-layer", Source: `C:\snapshots\2`},
			},
			expErr: "expected a single mount",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			i := &ImageService{}
			layer := &rwLayer{
				id:          "container-id",
				snapshotter: &mountsSnapshotter{mounts: tc.mounts},
			}
			folders, err := i.GetLayerFolders(nil, layer, "container-id")
			if tc.expErr != "" {
				assert.Check(t, is.ErrorContains(err, tc.expErr))
				return
			}
			assert.NilError(t, err)
			assert.Check(t, is.DeepEqual(folders, tc.expected))
		})
	}
}
