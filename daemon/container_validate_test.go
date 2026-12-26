package daemon

import (
	"runtime"
	"testing"

	containertypes "github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"gotest.tools/v3/assert"
	"gotest.tools/v3/skip"
)

// TestValidateNetworkHostAndPublishPorts that a warning is returned when setting
// network mode to host and specifying published ports.
func TestValidateNetworkHostAndPublishPorts(t *testing.T) {
	skip.If(t, runtime.GOOS == "windows", "host network mode is not supported on Windows")

	testCases := []struct {
		doc        string
		hostConfig *containertypes.HostConfig
		warnings   []string
	}{
		{
			doc: "ports mapped",
			hostConfig: &containertypes.HostConfig{
				Runtime: "io.containerd.example.v2",
				PortBindings: network.PortMap{
					network.MustParsePort("8080"): []network.PortBinding{{HostPort: "8989"}},
				},
			},
		},
		{
			doc: "host-mode networking without ports mapped",
			hostConfig: &containertypes.HostConfig{
				Runtime:      "io.containerd.example.v2",
				NetworkMode:  "host",
				PortBindings: network.PortMap{},
			},
		},
		{
			doc: "host-mode networking with ports mapped",
			hostConfig: &containertypes.HostConfig{
				Runtime:     "io.containerd.example.v2",
				NetworkMode: "host",
				PortBindings: network.PortMap{
					network.MustParsePort("8080"): []network.PortBinding{{HostPort: "8989"}},
				},
			},
			warnings: []string{"Published ports are discarded when using host network mode"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.doc, func(t *testing.T) {
			d := &Daemon{}
			wrns, err := d.validateContainerSettings(&configStore{}, tc.hostConfig, &containertypes.Config{}, false)
			assert.NilError(t, err)
			assert.DeepEqual(t, tc.warnings, wrns)
		})
	}
}
