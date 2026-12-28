package daemon

import (
	"context"
	"errors"
	"syscall"
	"testing"

	containerd "github.com/containerd/containerd/v2/client"
	cerrdefs "github.com/containerd/errdefs"
	containertypes "github.com/moby/moby/api/types/container"
	"github.com/moby/moby/v2/daemon/container"
	libcontainerdtypes "github.com/moby/moby/v2/daemon/internal/libcontainerd/types"
	"github.com/moby/moby/v2/daemon/network"
	"gotest.tools/v3/assert"
)

type restoreTestClient struct {
	libcontainerdtypes.Client
	ctr libcontainerdtypes.Container
}

func (c *restoreTestClient) LoadContainer(context.Context, string) (libcontainerdtypes.Container, error) {
	return c.ctr, nil
}

type restoreTestContainer struct {
	libcontainerdtypes.Container
	task libcontainerdtypes.Task
}

func (c *restoreTestContainer) AttachTask(context.Context, libcontainerdtypes.StdioCallback) (libcontainerdtypes.Task, error) {
	return c.task, nil
}

type restoreTestTask struct {
	libcontainerdtypes.Task
	pid              uint32
	status           containerd.ProcessStatus
	forceDeleteErr   error
	forceDeleteCalls int
	killCalls        int
}

func (t *restoreTestTask) Pid() uint32 {
	return t.pid
}

func (t *restoreTestTask) Status(context.Context) (containerd.Status, error) {
	return containerd.Status{Status: t.status}, nil
}

func (t *restoreTestTask) ForceDelete(context.Context) error {
	t.forceDeleteCalls++
	return t.forceDeleteErr
}

func (t *restoreTestTask) Kill(context.Context, syscall.Signal) error {
	t.killCalls++
	return nil
}

func attachRestoredTask(t *testing.T, ctr *container.Container, task libcontainerdtypes.Task) libcontainerdtypes.Task {
	t.Helper()

	restoreContainer := &restoreTestContainer{task: task}
	err := ctr.RestoreTask(t.Context(), &restoreTestClient{ctr: restoreContainer})
	assert.NilError(t, err)

	restoredTask, ok := ctr.State.Task()
	assert.Assert(t, ok)
	return restoredTask
}

func newRestartingContainer(t *testing.T) *container.Container {
	t.Helper()

	ctr := container.NewBaseContainer(t.Name(), t.TempDir())
	ctr.State.SetRestarting(&container.ExitStatus{ExitCode: 2})
	return ctr
}

func TestDeleteCreatedRestartingTaskDeletesTask(t *testing.T) {
	ctr := newRestartingContainer(t)
	task := &restoreTestTask{pid: 1234, status: containerd.Created}
	restoredTask := attachRestoredTask(t, ctr, task)

	status, err := restoredTask.Status(t.Context())
	assert.NilError(t, err)
	assert.Equal(t, status.Status, containerd.Created)
	assert.Equal(t, ctr.State.GetPID(), 0)
	assert.Assert(t, ctr.State.IsRestarting())

	deleted, err := deleteCreatedRestartingTask(t.Context(), ctr, restoredTask, status.Status)
	assert.NilError(t, err)
	assert.Assert(t, deleted)
	assert.Equal(t, task.forceDeleteCalls, 1)
	assert.Equal(t, task.killCalls, 0)
}

func TestDeleteCreatedRestartingTaskDeletesTaskWithPIDZero(t *testing.T) {
	ctr := newRestartingContainer(t)
	task := &restoreTestTask{status: containerd.Created}
	restoredTask := attachRestoredTask(t, ctr, task)

	deleted, err := deleteCreatedRestartingTask(t.Context(), ctr, restoredTask, containerd.Created)
	assert.NilError(t, err)
	assert.Assert(t, deleted)
	assert.Equal(t, task.forceDeleteCalls, 1)
}

func TestDeleteCreatedRestartingTaskIgnoresCreatedTaskWhenNotRestarting(t *testing.T) {
	ctr := container.NewBaseContainer(t.Name(), t.TempDir())
	task := &restoreTestTask{pid: 1234, status: containerd.Created}
	restoredTask := attachRestoredTask(t, ctr, task)

	deleted, err := deleteCreatedRestartingTask(t.Context(), ctr, restoredTask, containerd.Created)
	assert.NilError(t, err)
	assert.Assert(t, !deleted)
	assert.Equal(t, task.forceDeleteCalls, 0)
}

func TestDeleteCreatedRestartingTaskIgnoresCreatedTaskWithPersistedPID(t *testing.T) {
	ctr := newRestartingContainer(t)
	ctr.State.Pid = 1234
	task := &restoreTestTask{pid: 1234, status: containerd.Created}
	restoredTask := attachRestoredTask(t, ctr, task)

	deleted, err := deleteCreatedRestartingTask(t.Context(), ctr, restoredTask, containerd.Created)
	assert.NilError(t, err)
	assert.Assert(t, !deleted)
	assert.Equal(t, task.forceDeleteCalls, 0)
}

func TestDeleteCreatedRestartingTaskIgnoresOtherStatuses(t *testing.T) {
	for _, status := range []containerd.ProcessStatus{
		containerd.Running,
		containerd.Paused,
		containerd.Pausing,
		containerd.Stopped,
		containerd.Unknown,
		"",
	} {
		t.Run(string(status), func(t *testing.T) {
			ctr := newRestartingContainer(t)
			task := &restoreTestTask{pid: 1234, status: status}
			restoredTask := attachRestoredTask(t, ctr, task)

			deleted, err := deleteCreatedRestartingTask(t.Context(), ctr, restoredTask, status)
			assert.NilError(t, err)
			assert.Assert(t, !deleted)
			assert.Equal(t, task.forceDeleteCalls, 0)
		})
	}
}

func TestDeleteCreatedRestartingTaskPropagatesForceDeleteError(t *testing.T) {
	forceDeleteErr := errors.New("force delete failed")
	ctr := newRestartingContainer(t)
	task := &restoreTestTask{pid: 1234, status: containerd.Created, forceDeleteErr: forceDeleteErr}
	restoredTask := attachRestoredTask(t, ctr, task)

	deleted, err := deleteCreatedRestartingTask(t.Context(), ctr, restoredTask, containerd.Created)
	assert.ErrorIs(t, err, forceDeleteErr)
	assert.Assert(t, !deleted)
	assert.Equal(t, task.forceDeleteCalls, 1)
}

func TestDeleteCreatedRestartingTaskTreatsMissingTaskAsDeleted(t *testing.T) {
	ctr := newRestartingContainer(t)
	task := &restoreTestTask{pid: 1234, status: containerd.Created, forceDeleteErr: cerrdefs.ErrNotFound}
	restoredTask := attachRestoredTask(t, ctr, task)

	deleted, err := deleteCreatedRestartingTask(t.Context(), ctr, restoredTask, containerd.Created)
	assert.NilError(t, err)
	assert.Assert(t, deleted)
	assert.Equal(t, task.forceDeleteCalls, 1)
}

func TestRestoreCreatedRestartPolicy(t *testing.T) {
	for _, tc := range []struct {
		name     string
		policy   containertypes.RestartPolicyMode
		exitCode int
		restart  bool
	}{
		{"failed", containertypes.RestartPolicyOnFailure, 2, true},
		{"successful", containertypes.RestartPolicyOnFailure, 0, false},
		{"always", containertypes.RestartPolicyAlways, 0, true},
		{"disabled", containertypes.RestartPolicyDisabled, 2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := newRestartingContainer(t)
			c.HostConfig = &containertypes.HostConfig{RestartPolicy: containertypes.RestartPolicy{Name: tc.policy}}
			c.NetworkSettings = &network.Settings{}
			c.HasBeenStartedBefore = true
			c.State.ExitCode = tc.exitCode
			finished := c.State.FinishedAt
			task := attachRestoredTask(t, c, &restoreTestTask{status: containerd.Created})
			status, err := task.Status(t.Context())
			assert.NilError(t, err)
			deleted, err := deleteCreatedRestartingTask(t.Context(), c, task, status.Status)
			assert.NilError(t, err)
			assert.Assert(t, deleted)
			c.RestartManager().Cancel()
			c.Lock()
			setRestoredStopped(c, nil, deleted)
			c.Unlock()
			c.ResetRestartManager(false)
			assert.Assert(t, !c.State.IsRestarting())
			assert.Assert(t, !c.State.IsRunning())
			assert.Equal(t, c.State.ExitCode, tc.exitCode)
			assert.Equal(t, c.State.FinishedAt, finished)
			assert.Equal(t, shouldRestartAfterRestore(c, true), tc.restart)
		})
	}
}
