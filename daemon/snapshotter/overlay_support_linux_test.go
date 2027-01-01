//go:build linux

package snapshotter

import (
	"errors"
	"testing"

	"gotest.tools/v3/assert"
)

func TestCheckOverlaySupport(t *testing.T) {
	origSupportsOverlay := supportsOverlay
	origRunningInUserNS := runningInUserNS
	origNeedsUserXAttr := needsUserXAttr
	t.Cleanup(func() {
		supportsOverlay = origSupportsOverlay
		runningInUserNS = origRunningInUserNS
		needsUserXAttr = origNeedsUserXAttr
	})

	reset := func() {
		runningInUserNS = func() bool { return false }
		needsUserXAttr = func(string) (bool, error) {
			t.Fatal("needsUserXAttr should not be called outside a user namespace")
			return false, nil
		}
	}

	t.Run("skips other snapshotters", func(t *testing.T) {
		reset()
		called := false
		supportsOverlay = func(string, bool, ...string) error {
			called = true
			return nil
		}
		for _, name := range []string{"", "native", "fuse-overlayfs", "windows"} {
			assert.NilError(t, CheckOverlaySupport(name, "/some/root"))
		}
		assert.Check(t, !called, "mount probe should not be called for other snapshotters")
	})

	t.Run("skips empty root", func(t *testing.T) {
		reset()
		called := false
		supportsOverlay = func(string, bool, ...string) error {
			called = true
			return nil
		}
		assert.NilError(t, CheckOverlaySupport("overlayfs", ""))
		assert.Check(t, !called, "mount probe should not be called without a root")
	})

	t.Run("runs overlay mount check on root", func(t *testing.T) {
		reset()
		var gotRoot string
		var gotMultipleLowers bool
		supportsOverlay = func(root string, checkMultipleLowers bool, _ ...string) error {
			gotRoot = root
			gotMultipleLowers = checkMultipleLowers
			return nil
		}
		assert.NilError(t, CheckOverlaySupport("overlayfs", "/var/lib/containerd/root"))
		assert.Equal(t, gotRoot, "/var/lib/containerd/root")
		assert.Check(t, gotMultipleLowers, "overlayfs snapshotter requires multiple lowerdirs support")
	})

	t.Run("wraps mount failure with actionable error", func(t *testing.T) {
		reset()
		mountErr := errors.New("failed to mount overlay: invalid argument")
		supportsOverlay = func(string, bool, ...string) error {
			return mountErr
		}
		err := CheckOverlaySupport("overlayfs", "/some/root")
		assert.ErrorContains(t, err, "the overlayfs snapshotter is not supported on the filesystem at \"/some/root\"")
		assert.ErrorContains(t, err, "ext4 or XFS")
		assert.Check(t, errors.Is(err, mountErr), "underlying error should be wrapped")
	})

	t.Run("passes userxattr in a user namespace", func(t *testing.T) {
		reset()
		runningInUserNS = func() bool { return true }
		needsUserXAttr = func(string) (bool, error) { return true, nil }
		var gotOpts []string
		supportsOverlay = func(_ string, _ bool, mountOpts ...string) error {
			gotOpts = mountOpts
			return nil
		}
		assert.NilError(t, CheckOverlaySupport("overlayfs", "/some/root"))
		assert.DeepEqual(t, gotOpts, []string{"userxattr"})
	})

	t.Run("does not pass userxattr when not needed", func(t *testing.T) {
		reset()
		runningInUserNS = func() bool { return true }
		needsUserXAttr = func(string) (bool, error) { return false, nil }
		var gotOpts []string
		supportsOverlay = func(_ string, _ bool, mountOpts ...string) error {
			gotOpts = mountOpts
			return nil
		}
		assert.NilError(t, CheckOverlaySupport("overlayfs", "/some/root"))
		assert.Equal(t, len(gotOpts), 0)
	})

	t.Run("wraps userxattr detection failure", func(t *testing.T) {
		reset()
		runningInUserNS = func() bool { return true }
		detectErr := errors.New("stat failed")
		needsUserXAttr = func(string) (bool, error) { return false, detectErr }
		err := CheckOverlaySupport("overlayfs", "/some/root")
		assert.ErrorContains(t, err, "/some/root")
		assert.Check(t, errors.Is(err, detectErr), "underlying error should be wrapped")
	})
}
