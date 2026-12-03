//go:build !windows

package daemon

import (
	"fmt"

	"github.com/moby/go-archive"
	"github.com/moby/moby/v2/daemon/container"
	"github.com/moby/moby/v2/errdefs"
	"github.com/moby/sys/user"
)

// applyTarCopyUserOptions sets the ownership of copied files to the
// container's user. It resolves Config.User in the same way as container
// start (see getUser), so it must run inside the container's filesystem.
func (daemon *Daemon) applyTarCopyUserOptions(ctr *container.Container, opts *archive.TarOptions) error {
	if ctr.Config.User == "" {
		return nil
	}

	passwdPath, err := user.GetPasswdPath()
	if err != nil {
		return err
	}
	groupPath, err := user.GetGroupPath()
	if err != nil {
		return err
	}
	execUser, err := user.GetExecUserPath(ctr.Config.User, nil, passwdPath, groupPath)
	if err != nil {
		return errdefs.InvalidParameter(fmt.Errorf("failed to resolve user %q in container: %w", ctr.Config.User, err))
	}
	uid, gid, err := daemon.idMapping.ToHost(execUser.Uid, execUser.Gid)
	if err != nil {
		return errdefs.InvalidParameter(err)
	}

	// ChownOpts overrides archive ownership, so avoid remapping header IDs.
	opts.IDMap = user.IdentityMapping{}
	opts.ChownOpts = &archive.ChownOpts{UID: uid, GID: gid}
	return nil
}
