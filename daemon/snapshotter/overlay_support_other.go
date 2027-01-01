//go:build !linux

package snapshotter

// CheckOverlaySupport is a no-op on non-Linux platforms.
func CheckOverlaySupport(string, string) error {
	return nil
}
