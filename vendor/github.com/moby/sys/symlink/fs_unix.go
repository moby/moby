//go:build !windows

package symlink

import (
	"os"
	"path/filepath"
)

func scopedLinkTarget(target string) (string, error) {
	return target, nil
}

func evalSymlinks(path string) (string, error) {
	return filepath.EvalSymlinks(path)
}

func isDriveOrRoot(p string) bool {
	return p == string(filepath.Separator)
}

// isLink reports whether fi, as returned by os.Lstat(path), describes a symbolic link.
func isLink(_ string, fi os.FileInfo) (bool, error) {
	return fi.Mode()&os.ModeSymlink != 0, nil
}

var isAbs = filepath.IsAbs
