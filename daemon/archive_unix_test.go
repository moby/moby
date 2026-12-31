//go:build !windows

package daemon

import (
	"testing"

	cerrdefs "github.com/containerd/errdefs"
	containertypes "github.com/moby/moby/api/types/container"
	mounttypes "github.com/moby/moby/api/types/mount"
	"github.com/moby/moby/v2/daemon/container"
	volumemounts "github.com/moby/moby/v2/daemon/volume/mounts"
	"gotest.tools/v3/assert"
)

func TestCheckWritablePath(t *testing.T) {
	tests := []struct {
		name    string
		ctr     *container.Container
		absPath string
		wantErr string
	}{
		{
			name:    "writable rootfs",
			ctr:     &container.Container{HostConfig: &containertypes.HostConfig{}},
			absPath: "/data",
		},
		{
			name:    "read-only rootfs",
			ctr:     &container.Container{HostConfig: &containertypes.HostConfig{ReadonlyRootfs: true}},
			absPath: "/data",
			wantErr: "container rootfs is marked read-only",
		},
		{
			name: "tmpfs via HostConfig.Tmpfs",
			ctr: &container.Container{
				HostConfig: &containertypes.HostConfig{
					Tmpfs: map[string]string{"/ram": ""},
				},
			},
			absPath: "/ram",
			wantErr: "cannot copy to a tmpfs mount",
		},
		{
			name: "subdirectory inside HostConfig.Tmpfs",
			ctr: &container.Container{
				HostConfig: &containertypes.HostConfig{
					Tmpfs: map[string]string{"/ram": ""},
				},
			},
			absPath: "/ram/sub/dir",
			wantErr: "cannot copy to a tmpfs mount",
		},
		{
			name: "prefix-sharing sibling path is not tmpfs",
			ctr: &container.Container{
				HostConfig: &containertypes.HostConfig{
					Tmpfs: map[string]string{"/ram": ""},
				},
			},
			absPath: "/ramdisk",
		},
		{
			name: "tmpfs via MountPoints",
			ctr: &container.Container{
				HostConfig: &containertypes.HostConfig{},
				MountPoints: map[string]*volumemounts.MountPoint{
					"/ram": {
						Type:        mounttypes.TypeTmpfs,
						Destination: "/ram",
						RW:          true,
					},
				},
			},
			absPath: "/ram/file",
			wantErr: "cannot copy to a tmpfs mount",
		},
		{
			name: "tmpfs nested inside writable volume uses deepest mount",
			ctr: &container.Container{
				HostConfig: &containertypes.HostConfig{},
				MountPoints: map[string]*volumemounts.MountPoint{
					"/data": {
						Type:        mounttypes.TypeVolume,
						Destination: "/data",
						RW:          true,
					},
					"/data/ram": {
						Type:        mounttypes.TypeTmpfs,
						Destination: "/data/ram",
						RW:          true,
					},
				},
			},
			absPath: "/data/ram/secret",
			wantErr: "cannot copy to a tmpfs mount",
		},
		{
			name: "writable volume nested inside tmpfs uses deepest mount",
			ctr: &container.Container{
				HostConfig: &containertypes.HostConfig{
					Tmpfs: map[string]string{"/ram": ""},
				},
				MountPoints: map[string]*volumemounts.MountPoint{
					"/ram/persist": {
						Type:        mounttypes.TypeBind,
						Destination: "/ram/persist",
						RW:          true,
					},
				},
			},
			absPath: "/ram/persist/file",
		},
		{
			name: "read-only volume",
			ctr: &container.Container{
				HostConfig: &containertypes.HostConfig{},
				MountPoints: map[string]*volumemounts.MountPoint{
					"/ro": {
						Type:        mounttypes.TypeVolume,
						Destination: "/ro",
						RW:          false,
					},
				},
			},
			absPath: "/ro/file",
			wantErr: "mounted volume is marked read-only",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := checkWritablePath(tc.ctr, tc.absPath)
			if tc.wantErr == "" {
				assert.NilError(t, err)
				return
			}
			assert.ErrorContains(t, err, tc.wantErr)
			assert.Assert(t, cerrdefs.IsInvalidArgument(err), "expected InvalidArgument error, got %T: %v", err, err)
		})
	}
}
