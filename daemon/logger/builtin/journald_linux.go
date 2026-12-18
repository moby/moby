//go:build !exclude_logdriver_journald

package builtin

import (
	// register the journald logging driver
	_ "github.com/moby/moby/v2/daemon/logger/journald"
)
