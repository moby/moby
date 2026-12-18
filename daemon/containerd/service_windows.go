package containerd

import (
	"context"
	"fmt"

	"github.com/moby/moby/v2/daemon/container"
	"github.com/moby/moby/v2/daemon/internal/image"
	"github.com/pkg/errors"
)

// GetLayerFolders returns the layer folders from an image RootFS.
func (i *ImageService) GetLayerFolders(img *image.Image, layer container.RWLayer, containerID string) ([]string, error) {
	if layer == nil {
		return nil, errors.New("RWLayer is unexpectedly nil")
	}

	c8dLayer, ok := layer.(*rwLayer)
	if !ok {
		return nil, fmt.Errorf("unexpected layer type: %T", layer)
	}

	mounts, err := c8dLayer.mounts(context.TODO())
	if err != nil {
		return nil, errors.Wrapf(err, "snapshotter.Mounts failed: container %s", containerID)
	}

	// The "windows" snapshotter returns a single "windows-layer" mount. Its
	// Source is the scratch layer, and the "parentLayerPaths=" option lists the
	// read-only layers, top-most first. Windows.LayerFolders uses the same order,
	// with the scratch layer last. This matches how hcsshim parses a
	// "windows-layer" rootfs mount; see ParseWCOWLayers in
	// https://github.com/microsoft/hcsshim/blob/v0.15.0/internal/layers/wcow_parse.go
	//
	// Other mount types, such as "CimFS" or "BlockCIM" from the cimfs and
	// blockcim snapshotters, cannot be expressed as layer folders.
	if len(mounts) != 1 {
		return nil, fmt.Errorf("expected a single mount for container %s, got %d", containerID, len(mounts))
	}
	if mounts[0].Type != "windows-layer" {
		return nil, fmt.Errorf("unsupported mount type %q for container %s: only the windows snapshotter is supported", mounts[0].Type, containerID)
	}
	parentPaths, err := mounts[0].GetParentPaths()
	if err != nil {
		return nil, errors.Wrapf(err, "GetParentPaths failed: container %s", containerID)
	}
	return append(parentPaths, mounts[0].Source), nil
}
