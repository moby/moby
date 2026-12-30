package daemon

import (
	"context"
	"syscall"
	"testing"
	"time"

	containerd "github.com/containerd/containerd/v2/client"
	cerrdefs "github.com/containerd/errdefs"
	containertypes "github.com/moby/moby/api/types/container"
	"github.com/moby/moby/v2/daemon/container"
	"github.com/moby/moby/v2/daemon/events"
	libcontainerdtypes "github.com/moby/moby/v2/daemon/internal/libcontainerd/types"
	"github.com/moby/moby/v2/daemon/server/backend"
	"gotest.tools/v3/assert"
)

type notFoundKillTask struct {
	libcontainerdtypes.Task
	deleteCalled chan struct{}
}

type killContextKey struct{}

type contextKillTask struct {
	libcontainerdtypes.Task
	killContext chan context.Context
}

func (t *contextKillTask) Pid() uint32 {
	return 1
}

func (t *contextKillTask) Kill(ctx context.Context, _ syscall.Signal) error {
	t.killContext <- ctx
	return nil
}

func (t *notFoundKillTask) Pid() uint32 {
	return 1
}

func (t *notFoundKillTask) Kill(context.Context, syscall.Signal) error {
	return cerrdefs.ErrNotFound
}

func (t *notFoundKillTask) Delete(ctx context.Context) (*containerd.ExitStatus, error) {
	close(t.deleteCalled)
	<-ctx.Done()
	return nil, ctx.Err()
}

func TestKillWithSignalWaitsIndefinitelyForDelayedExit(t *testing.T) {
	task := &notFoundKillTask{deleteCalled: make(chan struct{})}
	ctr := container.NewBaseContainer(t.Name(), t.TempDir())
	stopTimeout := -1
	ctr.Config = &containertypes.Config{StopTimeout: &stopTimeout}
	ctr.HostConfig = &containertypes.HostConfig{}
	ctr.Lock()
	ctr.State.SetRunning(nil, task, time.Now())
	ctr.Unlock()

	daemon := &Daemon{
		EventsService: events.New(),
		shutdown:      true,
	}

	err := daemon.killWithSignal(t.Context(), ctr, syscall.SIGKILL, true)
	assert.NilError(t, err)

	select {
	case <-task.deleteCalled:
		t.Fatal("fallback exit handling ran before the delayed exit event")
	case <-time.After(100 * time.Millisecond):
	}

	ctr.Lock()
	ctr.State.SetStopped(&container.ExitStatus{})
	ctr.Unlock()
}

func TestKillWithSignalDetachesContext(t *testing.T) {
	task := &contextKillTask{killContext: make(chan context.Context, 1)}
	ctr := container.NewBaseContainer(t.Name(), t.TempDir())
	ctr.Config = &containertypes.Config{}
	ctr.HostConfig = &containertypes.HostConfig{}
	ctr.Lock()
	ctr.State.SetRunning(nil, task, time.Now())
	ctr.Unlock()

	daemon := &Daemon{
		EventsService: events.New(),
		shutdown:      true,
	}

	const contextValue = "value"
	ctx := context.WithValue(t.Context(), killContextKey{}, contextValue)
	ctx, cancel := context.WithCancel(ctx)
	cancel()

	err := daemon.killWithSignal(ctx, ctr, syscall.SIGKILL, true)
	assert.NilError(t, err)

	killCtx := <-task.killContext
	assert.NilError(t, killCtx.Err())
	assert.Equal(t, killCtx.Value(killContextKey{}), contextValue)
}

type exitOnSignalTask struct {
	libcontainerdtypes.Task
	state  *container.State
	signal syscall.Signal
}

func (t *exitOnSignalTask) Pid() uint32 { return 1 }

func (t *exitOnSignalTask) Kill(_ context.Context, sig syscall.Signal) error {
	t.signal = sig
	if !t.state.Paused {
		t.state.SetStopped(&container.ExitStatus{})
	}
	return nil
}

func (t *exitOnSignalTask) Resume(context.Context) error {
	// A paused task only receives the pending signal when resumed.
	t.state.SetStopped(&container.ExitStatus{})
	return nil
}

func TestKillWithSignalRestartPolicy(t *testing.T) {
	for _, tc := range []struct {
		name       string
		stopSignal string
		signal     string
		wantSignal syscall.Signal
		stop       bool
		paused     bool
		shutdown   bool
		wantStop   bool
	}{
		{name: "reload", signal: "HUP", wantSignal: syscall.SIGHUP},
		{name: "reload while paused", paused: true, signal: "HUP", wantSignal: syscall.SIGHUP},
		{name: "interrupt", signal: "INT", wantSignal: syscall.SIGINT},
		{name: "default stop signal", signal: "TERM", wantSignal: syscall.SIGTERM, wantStop: true},
		{name: "reload with custom stop signal", stopSignal: "QUIT", signal: "HUP", wantSignal: syscall.SIGHUP},
		{name: "term with custom stop signal", stopSignal: "QUIT", signal: "TERM", wantSignal: syscall.SIGTERM},
		{name: "custom stop signal", stopSignal: "HUP", signal: "1", wantSignal: syscall.SIGHUP, wantStop: true},
		{name: "force kill", stopSignal: "QUIT", wantSignal: syscall.SIGKILL, wantStop: true},
		{name: "stop override", stop: true, signal: "HUP", wantSignal: syscall.SIGHUP, wantStop: true},
		{name: "override custom stop signal", stop: true, stopSignal: "QUIT", signal: "TERM", wantSignal: syscall.SIGTERM, wantStop: true},
		{name: "stop override while paused", paused: true, stop: true, stopSignal: "QUIT", signal: "HUP", wantSignal: syscall.SIGHUP, wantStop: true},
		{name: "daemon shutdown", stop: true, shutdown: true, wantSignal: syscall.SIGTERM, wantStop: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			db, err := container.NewViewDB()
			assert.NilError(t, err)
			d := &Daemon{
				containers:        container.NewMemoryStore(),
				containersReplica: db,
				EventsService:     events.New(),
				shutdown:          tc.shutdown,
			}
			ctr := container.NewBaseContainer(t.Name(), t.TempDir())
			ctr.Config = &containertypes.Config{StopSignal: tc.stopSignal}
			// The always policy lets us check cancellation independently of the manual-stop flag.
			ctr.HostConfig = &containertypes.HostConfig{
				RestartPolicy: containertypes.RestartPolicy{Name: containertypes.RestartPolicyAlways},
			}
			task := &exitOnSignalTask{state: ctr.State}
			ctr.Lock()
			ctr.State.SetRunning(nil, task, time.Now())
			ctr.State.SetPaused(tc.paused)
			err = ctr.CheckpointTo(ctx, db)
			ctr.Unlock()
			assert.NilError(t, err)
			d.containers.Add(ctr.ID, ctr)

			if tc.stop {
				err = d.ContainerStop(ctx, ctr.ID, backend.ContainerStopOptions{Signal: tc.signal})
			} else {
				err = d.ContainerKill(ctx, ctr.ID, tc.signal)
			}
			assert.NilError(t, err)
			assert.Equal(t, task.signal, tc.wantSignal)
			assert.Equal(t, ctr.State.Paused, tc.paused && !tc.wantStop)
			assert.Equal(t, ctr.HasBeenManuallyStopped, tc.wantStop && !tc.shutdown)
			assert.Equal(t, ctr.ShouldRestart(), !tc.wantStop)

			// The daemon uses the persisted flag to restore unless-stopped containers.
			restored := container.NewBaseContainer(ctr.ID, ctr.Root)
			assert.NilError(t, restored.FromDisk())
			assert.Equal(t, restored.HasBeenManuallyStopped, ctr.HasBeenManuallyStopped)
		})
	}
}
