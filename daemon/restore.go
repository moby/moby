package daemon

import (
	"context"

	containerd "github.com/containerd/containerd/v2/client"
	cerrdefs "github.com/containerd/errdefs"
	"github.com/moby/moby/v2/daemon/container"
	libcontainerdtypes "github.com/moby/moby/v2/daemon/internal/libcontainerd/types"
)

// deleteCreatedRestartingTask removes a task that was created but never
// started when the daemon was interrupted while restarting the container.
// Such a task is not running, so treating it as live would leave the container
// stuck in the restarting state.
func deleteCreatedRestartingTask(ctx context.Context, ctr *container.Container, tsk libcontainerdtypes.Task, status containerd.ProcessStatus) (bool, error) {
	if status != containerd.Created || !ctr.State.IsRestarting() || ctr.State.GetPID() != 0 {
		return false, nil
	}

	if err := tsk.ForceDelete(ctx); err != nil && !cerrdefs.IsNotFound(err) {
		return false, err
	}
	return true, nil
}
