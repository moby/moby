package daemon

import (
	"context"
	"testing"

	"github.com/moby/moby/v2/daemon/config"
	"github.com/moby/moby/v2/daemon/internal/apisocket"
	"github.com/moby/moby/v2/daemon/pkg/plugin"
	"gotest.tools/v3/assert"
)

func TestShutdownWithIncompleteInitialization(t *testing.T) {
	daemon := &Daemon{
		PluginStore: plugin.NewStore(),
		apiSockets:  apisocket.NewManager(),
	}
	daemon.configStore.Store(&configStore{Config: config.Config{}})

	assert.NilError(t, daemon.Shutdown(context.Background()))
}
