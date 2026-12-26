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

// TestValidateInvalidPort verifies that port "0" is rejected.
//
// Regression test for https://github.com/moby/moby/pull/51684
func TestValidateInvalidPort(t *testing.T) {
	d := Daemon{}

	hc := containertypes.HostConfig{
		Runtime: "io.containerd.example.v2",
		PortBindings: map[network.Port][]network.PortBinding{
			network.MustParsePort("0/tcp"): {},
		},
	}
	_, err := d.validateContainerSettings(&configStore{}, &hc, nil, false)
	assert.Error(t, err, `invalid port specification: "0/tcp"`)
}

func TestValidateIsolation(t *testing.T) {
	tests := []struct {
		doc       string
		isolation containertypes.Isolation
		invalid   bool
	}{
		{
			doc:       "empty",
			isolation: containertypes.IsolationEmpty,
		},
		{
			doc:       "default",
			isolation: containertypes.IsolationDefault,
		},
		{
			doc:       "process",
			isolation: containertypes.IsolationProcess,
			invalid:   runtime.GOOS != "windows",
		},
		{
			doc:       "hyperv",
			isolation: containertypes.IsolationHyperV,
			invalid:   runtime.GOOS != "windows",
		},
		{
			doc:       "invalid",
			isolation: "invalid",
			invalid:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.doc, func(t *testing.T) {
			d := Daemon{}
			_, err := d.validateContainerSettings(&configStore{}, &containertypes.HostConfig{
				Runtime:   "io.containerd.example.v2",
				Isolation: tc.isolation,
			}, nil, false)

			if tc.invalid {
				assert.Error(t, err, "invalid isolation '"+string(tc.isolation)+"' on "+runtime.GOOS)
			} else {
				assert.NilError(t, err)
			}
		})
	}
}
