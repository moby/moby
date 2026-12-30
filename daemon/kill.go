package daemon

import (
	"context"
	"fmt"
	"runtime"
	"strconv"
	"syscall"
	"time"

	cerrdefs "github.com/containerd/errdefs"
	"github.com/containerd/log"
	containertypes "github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/events"
	containerpkg "github.com/moby/moby/v2/daemon/container"
	"github.com/moby/moby/v2/errdefs"
	"github.com/moby/sys/signal"
	"github.com/pkg/errors"
)

type errNoSuchProcess struct {
	pid    int
	signal syscall.Signal
}

func (e errNoSuchProcess) Error() string {
	return fmt.Sprintf("cannot kill process (pid=%d) with signal %d: no such process", e.pid, e.signal)
}

func (errNoSuchProcess) NotFound() {}

// ContainerKill sends signal to the container
// If no signal is given, then Kill with SIGKILL and wait
// for the container to exit.
// If a signal is given, then just send it to the container and return.
func (daemon *Daemon) ContainerKill(ctx context.Context, name, stopSignal string) error {
	var (
		err error
		sig = syscall.SIGKILL
	)
	if stopSignal != "" {
		sig, err = signal.ParseSignal(stopSignal)
		if err != nil {
			return errdefs.InvalidParameter(err)
		}
		if !signal.ValidSignalForPlatform(sig) {
			return errdefs.InvalidParameter(errors.Errorf("the %s daemon does not support signal %d", runtime.GOOS, sig))
		}
	}
	container, err := daemon.GetContainer(name)
	if err != nil {
		return err
	}
	if sig == syscall.SIGKILL {
		// perform regular Kill (SIGKILL + wait())
		return daemon.kill(ctx, container)
	}
	return daemon.killWithSignal(ctx, container, sig, false)
}

// killWithSignal sends sig to the container. An explicit stop can override
// the container's stop signal, so the signal alone doesn't tell us whether
// to disable restarts.
func (daemon *Daemon) killWithSignal(ctx context.Context, container *containerpkg.Container, sig syscall.Signal, explicitStop bool) error {
	ctx = context.WithoutCancel(ctx)
	log.G(ctx).WithFields(log.Fields{
		"signal":    int(sig),
		"container": container.ID,
	}).Debugf("sending signal %[1]d (%[1]s) to container", sig)
	container.Lock()
	defer container.Unlock()

	task, err := container.GetRunningTask()
	if err != nil {
		return err
	}

	stopSignal := syscall.SIGTERM
	if container.Config.StopSignal != "" && sig != syscall.SIGKILL {
		stopSignal, err = signal.ParseSignal(container.Config.StopSignal)
		if err != nil {
			return err
		}
	}

	var unpause bool
	if explicitStop || sig == syscall.SIGKILL || sig == stopSignal {
		container.ExitOnNext()
		unpause = container.State.Paused

		if !daemon.IsShuttingDown() {
			container.HasBeenManuallyStopped = true
			if err := container.CheckpointTo(ctx, daemon.containersReplica); err != nil {
				log.G(ctx).WithFields(log.Fields{
					"error":     err,
					"container": container.ID,
				}).Warn("error checkpointing container state")
			}
		}
	}

	// During restart there is no process to signal. For a stop, canceling
	// the pending restart above is sufficient.
	if container.State.Restarting {
		return nil
	}

	if err := task.Kill(ctx, sig); err != nil {
		if cerrdefs.IsNotFound(err) {
			unpause = false
			log.G(ctx).WithFields(log.Fields{
				"error":     err,
				"container": container.ID,
				"action":    "kill",
			}).Debug("container kill failed because of 'container not found' or 'no such process'")
			go func() {
				// We need to clean up this container but it is possible there is a case where we hit here before the exit event is processed
				// but after it was fired off.
				// So let's wait the container's stop timeout amount of time to see if the event is eventually processed.
				// Doing this has the side effect that if no event was ever going to come we are waiting a longer period of time unnecessarily.
				// But this prevents race conditions in processing the container.
				stopTimeout := daemon.config().DefaultStopTimeout
				if container.Config.StopTimeout != nil {
					stopTimeout = *container.Config.StopTimeout
				}
				var waitCtx context.Context
				var cancel context.CancelFunc
				if stopTimeout >= 0 {
					waitCtx, cancel = context.WithTimeout(ctx, time.Duration(stopTimeout)*time.Second)
				} else {
					waitCtx, cancel = context.WithCancel(ctx)
				}

				defer cancel()
				s := <-container.State.Wait(waitCtx, containertypes.WaitConditionNotRunning)
				if s.Err() != nil {
					if err := daemon.handleContainerExit(container, nil); err != nil {
						log.G(waitCtx).WithFields(log.Fields{
							"error":     err,
							"container": container.ID,
							"action":    "kill",
						}).Warn("error while handling container exit")
					}
				}
			}()
		} else {
			return errors.Wrapf(err, "Cannot kill container %s", container.ID)
		}
	}

	if unpause {
		// above kill signal will be sent once resume is finished
		if err := task.Resume(ctx); err != nil {
			log.G(ctx).WithFields(log.Fields{
				"error":     err,
				"container": container.ID,
				"action":    "kill",
			}).Warn("cannot unpause container")
		}
	}

	daemon.LogContainerEventWithAttributes(container, events.ActionKill, map[string]string{
		"signal": strconv.Itoa(int(sig)),
	})
	return nil
}

func (daemon *Daemon) kill(ctx context.Context, container *containerpkg.Container) error {
	ctx = context.WithoutCancel(ctx)
	if !container.State.IsRunning() {
		return errNotRunning(container.ID)
	}

	// 1. Send SIGKILL
	if err := daemon.killPossiblyDeadProcess(ctx, container, syscall.SIGKILL); err != nil {
		// kill failed, check if process is no longer running.
		if errors.As(err, &errNoSuchProcess{}) {
			return nil
		}
	}

	waitTimeout := 10 * time.Second
	if runtime.GOOS == "windows" {
		waitTimeout = 75 * time.Second // runhcs can be sloooooow.
	}

	waitCtx, cancel := context.WithTimeout(ctx, waitTimeout)
	defer cancel()

	status := <-container.State.Wait(waitCtx, containertypes.WaitConditionNotRunning)
	if status.Err() == nil {
		return nil
	}

	log.G(waitCtx).WithFields(log.Fields{"error": status.Err(), "container": container.ID}).Warnf("Container failed to exit within %v of kill - trying direct SIGKILL", waitTimeout)

	if err := killProcessDirectly(container); err != nil {
		if errors.As(err, &errNoSuchProcess{}) {
			return nil
		}
		return err
	}

	// wait for container to exit one last time, if it doesn't then kill didn't work, so return error
	finalWaitCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if status := <-container.State.Wait(finalWaitCtx, containertypes.WaitConditionNotRunning); status.Err() != nil {
		return errors.New("tried to kill container, but did not receive an exit event")
	}
	return nil
}

// killPossiblyDeadProcess sends a signal to stop the container, which may
// already have exited.
func (daemon *Daemon) killPossiblyDeadProcess(ctx context.Context, container *containerpkg.Container, sig syscall.Signal) error {
	ctx = context.WithoutCancel(ctx)
	err := daemon.killWithSignal(ctx, container, sig, true)
	if cerrdefs.IsNotFound(err) {
		err = errNoSuchProcess{container.State.GetPID(), sig}
		log.G(ctx).Debug(err)
		return err
	}
	return err
}
