package daemon

import (
	"testing"

	containertypes "github.com/moby/moby/api/types/container"
	mounttypes "github.com/moby/moby/api/types/mount"
	"github.com/moby/moby/v2/daemon/container"
	volumemounts "github.com/moby/moby/v2/daemon/volume/mounts"
)

func TestParseVolumesFrom(t *testing.T) {
	cases := []struct {
		spec    string
		expID   string
		expMode string
		fail    bool
	}{
		{"", "", "", true},
		{"foobar", "foobar", "rw", false},
		{"foobar:rw", "foobar", "rw", false},
		{"foobar:ro", "foobar", "ro", false},
		{"foobar:baz", "", "", true},
	}

	parser := volumemounts.NewParser()

	for _, c := range cases {
		id, mode, err := parser.ParseVolumesFrom(c.spec)
		if c.fail {
			if err == nil {
				t.Fatalf("Expected error, was nil, for spec %s\n", c.spec)
			}
			continue
		}

		if id != c.expID {
			t.Fatalf("Expected id %s, was %s, for spec %s\n", c.expID, id, c.spec)
		}
		if mode != c.expMode {
			t.Fatalf("Expected mode %s, was %s for spec %s\n", c.expMode, mode, c.spec)
		}
	}
}

func TestRegisterMountPointsVolumesFromKeepsSkipMountpointCreation(t *testing.T) {
	src := &container.Container{
		ID: "vf-repro-a",
		MountPoints: map[string]*volumemounts.MountPoint{
			"/data": {
				Type:                   mounttypes.TypeBind,
				Source:                 "/tmp/vf-repro/src",
				Destination:            "/data",
				RW:                     true,
				SkipMountpointCreation: true,
			},
			"/legacy": {
				Type:        mounttypes.TypeBind,
				Source:      "/tmp/vf-repro/legacy",
				Destination: "/legacy",
				RW:          true,
			},
		},
	}

	store := container.NewMemoryStore()
	store.Add(src.ID, src)
	daemon := &Daemon{containers: store}

	ctr := &container.Container{
		ID:    "vf-repro-b",
		State: &container.State{},
		HostConfig: &containertypes.HostConfig{
			VolumesFrom: []string{"vf-repro-a"},
		},
	}
	if err := daemon.registerMountPoints(ctr, false); err != nil {
		t.Fatalf("registerMountPoints failed: %v", err)
	}

	mp := ctr.MountPoints["/data"]
	if mp == nil {
		t.Fatal("expected inherited mount point /data")
	}
	if !mp.SkipMountpointCreation {
		t.Fatal("inherited bind mount lost SkipMountpointCreation: Setup would create the missing source")
	}

	legacy := ctr.MountPoints["/legacy"]
	if legacy == nil {
		t.Fatal("expected inherited mount point /legacy")
	}
	if legacy.SkipMountpointCreation {
		t.Fatal("inherited bind mount gained SkipMountpointCreation: legacy auto-create behavior changed")
	}
}
