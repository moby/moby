//go:build linux

package snapshotter

import (
	"fmt"

	"github.com/moby/moby/v2/daemon/graphdriver/overlayutils"
	"github.com/moby/sys/userns"
)

// These are variables so that tests can stub the mount probe and user
// namespace lookups.
var (
	supportsOverlay = overlayutils.SupportsOverlay
	runningInUserNS = userns.RunningInUserNS
	needsUserXAttr  = overlayutils.NeedsUserXAttr
)

// CheckOverlaySupport verifies that the filesystem at root supports the
// snapshotter's requirements. For the overlayfs snapshotter, it performs an
// actual overlay mount using the snapshotter's root directory, and returns a
// clear error if the backing filesystem does not support overlayfs. It is a
// no-op for other snapshotters and when root is empty.
func CheckOverlaySupport(snapshotterName, root string) error {
	if snapshotterName != "overlayfs" || root == "" {
		return nil
	}
	var mountOpts []string
	if runningInUserNS() {
		userxattr, err := needsUserXAttr(root)
		if err != nil {
			return fmt.Errorf("failed to determine whether overlayfs requires the userxattr option for %q: %w", root, err)
		}
		if userxattr {
			mountOpts = append(mountOpts, "userxattr")
		}
	}
	if err := supportsOverlay(root, true, mountOpts...); err != nil {
		return fmt.Errorf("the overlayfs snapshotter is not supported on the filesystem at %q: %w; "+
			"the containerd snapshotter requires a filesystem that supports overlay mounts (for example ext4 or XFS)", root, err)
	}
	return nil
}
