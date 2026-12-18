package daemon

import (
	"testing"

	containertypes "github.com/moby/moby/api/types/container"
	networktypes "github.com/moby/moby/api/types/network"
	"github.com/moby/moby/v2/daemon/container"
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
