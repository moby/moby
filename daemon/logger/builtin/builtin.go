package builtin

// Register the logging drivers and cache options that are
// unconditionally included in all builds.
import (
	_ "github.com/moby/moby/v2/daemon/logger/jsonfilelog"
	_ "github.com/moby/moby/v2/daemon/logger/local"
	_ "github.com/moby/moby/v2/daemon/logger/loggerutils/cache"
)
