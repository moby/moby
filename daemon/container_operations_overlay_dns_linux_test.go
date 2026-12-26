package daemon

import (
	"reflect"
	"testing"

	containertypes "github.com/moby/moby/api/types/container"
	networktypes "github.com/moby/moby/api/types/network"
	"github.com/moby/moby/v2/daemon/config"
	"github.com/moby/moby/v2/daemon/container"
	"github.com/moby/moby/v2/daemon/libnetwork"
	"github.com/moby/moby/v2/daemon/network"
)

func TestSwarmTaskUsesOverlayDNS(t *testing.T) {
	for _, tc := range []struct {
		name              string
		mode              containertypes.NetworkMode
		managed, disabled bool
		endpoints         []string
		want              bool
	}{
		{name: "managed overlay task has bridge mode", mode: "bridge", managed: true, endpoints: []string{"custom-ingress-id", "user-overlay-id"}, want: true},
		{name: "ingress only", mode: "bridge", managed: true, endpoints: []string{"custom-ingress-id"}},
		{name: "bridge only", mode: "bridge", managed: true, endpoints: []string{"bridge-id"}},
		{name: "ordinary bridge container", mode: "bridge", endpoints: []string{"user-overlay-id"}},
		{name: "standalone overlay remains platform default", mode: "user-overlay", endpoints: []string{"user-overlay-id"}},
		{name: "host mode", mode: "host", managed: true, endpoints: []string{"user-overlay-id"}},
		{name: "none mode", mode: "none", managed: true, endpoints: []string{"user-overlay-id"}},
		{name: "disabled networking", mode: "bridge", managed: true, disabled: true, endpoints: []string{"user-overlay-id"}},
		{name: "unresolved endpoints", mode: "bridge", managed: true, endpoints: []string{""}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctr := &container.Container{
				Config:          &containertypes.Config{NetworkDisabled: tc.disabled},
				HostConfig:      &containertypes.HostConfig{NetworkMode: tc.mode},
				Managed:         tc.managed,
				NetworkSettings: &network.Settings{Networks: map[string]*network.EndpointSettings{}},
			}
			for _, id := range tc.endpoints {
				ctr.NetworkSettings.Networks[id] = &network.EndpointSettings{
					EndpointSettings: &networktypes.EndpointSettings{NetworkID: id},
				}
			}
			if got := swarmTaskUsesOverlayDNS(ctr, func(id string) bool { return id == "user-overlay-id" }); got != tc.want {
				t.Fatalf("swarmTaskUsesOverlayDNS = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestBuildSandboxOptionsResolvConf checks the origin path in the options that
// are actually passed to the sandbox, without creating a live network.
func TestBuildSandboxOptionsResolvConf(t *testing.T) {
	const daemonPath = "/run/systemd/resolve/resolv.conf"
	const overridePath = "/test/resolv.conf"
	lookup := func(id string) bool { return id == "user-overlay-id" }
	for _, tc := range []struct {
		name       string
		managed    bool
		endpointID string
		lookup     func(string) bool
		override   string
		want       string
	}{
		{name: "managed named overlay", managed: true, endpointID: "user-overlay-id", lookup: lookup, want: "/etc/resolv.conf"},
		{name: "managed bridge", managed: true, endpointID: "bridge-id", lookup: lookup, want: daemonPath},
		{name: "ordinary bridge", endpointID: "bridge-id", lookup: lookup, want: daemonPath},
		{name: "test override", managed: true, endpointID: "user-overlay-id", lookup: lookup, override: overridePath, want: overridePath},
		{name: "no controller", managed: true, endpointID: "user-overlay-id", want: daemonPath},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(testResolvConfPathEnv, tc.override)
			cfg := &config.Config{ResolvConf: daemonPath}
			ctr := &container.Container{
				Root:       t.TempDir(),
				Config:     &containertypes.Config{},
				HostConfig: &containertypes.HostConfig{NetworkMode: "bridge"},
				Managed:    tc.managed,
				NetworkSettings: &network.Settings{Networks: map[string]*network.EndpointSettings{
					"test-network": {EndpointSettings: &networktypes.EndpointSettings{NetworkID: tc.endpointID}},
				}},
			}
			options, err := buildSandboxOptions(cfg, ctr, tc.lookup)
			if err != nil {
				t.Fatal(err)
			}
			var got, want libnetwork.Sandbox
			for _, opt := range options {
				opt(&got)
				opt(&want)
			}
			// The resolver path option is public; applying the expected option
			// should leave the complete sandbox configuration unchanged.
			libnetwork.OptionOriginResolvConfPath(tc.want)(&want)
			if !reflect.DeepEqual(&got, &want) {
				t.Fatalf("sandbox options do not select origin resolv.conf %q", tc.want)
			}
		})
	}
}
