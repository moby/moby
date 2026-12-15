//go:build windows && go1.26

package sequential

import "os"

// windows_O_FILE_FLAG_SEQUENTIAL_SCAN matches [golang.org/x/sys/windows.O_FILE_FLAG_SEQUENTIAL_SCAN].
// Starting in Go 1.26, os.OpenFile supports passing this flag through.
// Define it locally to avoid a dependency on golang.org/x/sys/windows.
const windows_O_FILE_FLAG_SEQUENTIAL_SCAN = 0x08000000

func openFileSequential(name string, flag int, perm os.FileMode) (*os.File, error) {
	return os.OpenFile(name, flag|windows_O_FILE_FLAG_SEQUENTIAL_SCAN, perm)
}
