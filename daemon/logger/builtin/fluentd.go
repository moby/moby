//go:build !exclude_logdriver_fluentd && (linux || windows)

package builtin

import (
	// register the fluentd logging driver
	_ "github.com/moby/moby/v2/daemon/logger/fluentd"
)
