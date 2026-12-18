//go:build !exclude_logdriver_syslog

package builtin

import (
	// register the syslog logging driver
	_ "github.com/moby/moby/v2/daemon/logger/syslog"
)
