//go:build !windows

package registry

import "syscall"

const errConnectionReset = syscall.ECONNRESET
