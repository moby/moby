package container

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	cerrdefs "github.com/containerd/errdefs"
	"github.com/moby/moby/api/types"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"
	testContainer "github.com/moby/moby/v2/integration/internal/container"
	systemutil "github.com/moby/moby/v2/integration/internal/system"
	"github.com/moby/moby/v2/internal/testutil"
	"github.com/moby/moby/v2/internal/testutil/daemon"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
	"gotest.tools/v3/poll"
	"gotest.tools/v3/skip"
)

func TestAttach(t *testing.T) {
	ctx := setupTest(t)
	apiClient := testEnv.APIClient()

	tests := []struct {
		doc               string
		tty               bool
		expectedMediaType string
	}{
		{
			doc:               "without TTY",
			expectedMediaType: types.MediaTypeMultiplexedStream,
		},
		{
			doc:               "with TTY",
			tty:               true,
			expectedMediaType: types.MediaTypeRawStream,
		},
	}
	for _, tc := range tests {
		t.Run(tc.doc, func(t *testing.T) {
			t.Parallel()

			ctx := testutil.StartSpan(ctx, t)
			resp, err := apiClient.ContainerCreate(ctx, client.ContainerCreateOptions{
				Config: &container.Config{
					Image: "busybox",
					Cmd:   []string{"echo", "hello"},
					Tty:   tc.tty,
				},
				HostConfig:       &container.HostConfig{},
				NetworkingConfig: &network.NetworkingConfig{},
			})
			assert.NilError(t, err)
			attach, err := apiClient.ContainerAttach(ctx, resp.ID, client.ContainerAttachOptions{
				Stdout: true,
				Stderr: true,
			})
			assert.NilError(t, err)
			mediaType, ok := attach.MediaType()
			assert.Check(t, ok)
			assert.Check(t, is.Equal(mediaType, tc.expectedMediaType))
		})
	}
}

func TestAttachRejectsInvalidDetachKeys(t *testing.T) {
	ctx := setupTest(t)
	apiClient := testEnv.APIClient()

	resp, err := apiClient.ContainerCreate(ctx, client.ContainerCreateOptions{
		Config: &container.Config{
			Image: "busybox",
			Cmd:   []string{"top"},
			Tty:   true,
		},
		HostConfig:       &container.HostConfig{},
		NetworkingConfig: &network.NetworkingConfig{},
	})
	assert.NilError(t, err)

	_, err = apiClient.ContainerAttach(ctx, resp.ID, client.ContainerAttachOptions{
		DetachKeys: "ctrl-A,a",
	})
	assert.Check(t, is.ErrorType(err, cerrdefs.IsInvalidArgument))
	assert.Check(t, is.ErrorContains(err, "Invalid detach keys"))
}

// TestAttachPausedContainer verifies that the daemon refuses to attach to a
// paused container, and reports a conflict with an explanatory message.
//
// The CLI has its own client-side guard for this with a different message, so
// the equivalent integration-cli test never exercised the daemon's check.
func TestAttachPausedContainer(t *testing.T) {
	skip.If(t, !testEnv.IsPausable(), "daemon does not support pausing containers")

	ctx := setupTest(t)
	apiClient := testEnv.APIClient()

	cID := testContainer.Run(ctx, t, apiClient)

	_, err := apiClient.ContainerPause(ctx, cID, client.ContainerPauseOptions{})
	assert.NilError(t, err)

	_, err = apiClient.ContainerAttach(ctx, cID, client.ContainerAttachOptions{
		Stdout: true,
		Stderr: true,
	})
	assert.Check(t, is.ErrorType(err, cerrdefs.IsConflict))
	assert.Check(t, is.ErrorContains(err, "is paused, unpause the container before attach"))
}

// TestAttachDisconnect verifies that data written to an attached container's
// stdin reaches the process, and that closing the attach stream's write side
// leaves the container running.
//
// The container sets OpenStdin but not StdinOnce, so the daemon must not
// propagate the EOF to the container's stdin when the client goes away.
func TestAttachDisconnect(t *testing.T) {
	skip.If(t, testEnv.DaemonInfo.OSType == "windows", "the legacy integration-cli test was restricted to Linux daemons")

	ctx := setupTest(t)
	apiClient := testEnv.APIClient()

	cID := testContainer.Run(ctx, t, apiClient,
		testContainer.WithCmd("/bin/cat"),
		func(c *testContainer.TestContainerConfig) {
			c.Config.OpenStdin = true
		},
	)

	attach, err := apiClient.ContainerAttach(ctx, cID, client.ContainerAttachOptions{
		Stream: true,
		Stdin:  true,
		Stdout: true,
	})
	assert.NilError(t, err)
	defer attach.Close()

	_, err = attach.Conn.Write([]byte("hello\n"))
	assert.NilError(t, err)

	// cat echoes stdin back on stdout. The container has no TTY, so the stream is
	// multiplexed: an 8-byte header (stream id, 3 reserved bytes, then a 4-byte
	// big-endian payload length) followed by the payload.
	assert.NilError(t, attach.Conn.SetReadDeadline(time.Now().Add(30*time.Second)))
	var echoed strings.Builder
	for !strings.Contains(echoed.String(), "hello") {
		var hdr [8]byte
		_, err = io.ReadFull(attach.Reader, hdr[:])
		assert.NilError(t, err)
		payload := make([]byte, binary.BigEndian.Uint32(hdr[4:]))
		_, err = io.ReadFull(attach.Reader, payload)
		assert.NilError(t, err)
		echoed.Write(payload)
	}

	assert.NilError(t, attach.CloseWrite())

	// Closing the attach stream must not stop the container. Wait for a short
	// while and fail if it exits, rather than inspecting straight away: an
	// immediate inspect passes even when the daemon does go on to stop the
	// container, because it has not reacted yet.
	waitCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	wait := apiClient.ContainerWait(waitCtx, cID, client.ContainerWaitOptions{Condition: container.WaitConditionNotRunning})
	select {
	case res := <-wait.Result:
		t.Fatalf("container exited with code %d after the attach stdin was closed", res.StatusCode)
	case err := <-wait.Error:
		assert.Check(t, errors.Is(err, context.DeadlineExceeded), "expected the container to keep running, got: %v", err)
	}

	inspect, err := apiClient.ContainerInspect(ctx, cID, client.ContainerInspectOptions{})
	assert.NilError(t, err)
	assert.Check(t, inspect.Container.State.Running, "container should still be running after the attach stdin is closed")
}

// Regression test for #37182
func TestAttachDisconnectLeak(t *testing.T) {
	skip.If(t, testEnv.DaemonInfo.OSType != "linux", "Bug still exists on Windows")
	t.Parallel()

	ctx := testutil.StartSpan(baseContext, t)

	// Use a new daemon to make sure stuff from other tests isn't affecting the
	// goroutine count.
	d := daemon.New(t)
	defer d.Cleanup(t)

	d.StartWithBusybox(ctx, t, "--iptables=false", "--ip6tables=false")
	defer d.Stop(t)

	apiClient := d.NewClientT(t)

	resp, err := apiClient.ContainerCreate(ctx, client.ContainerCreateOptions{
		Config: &container.Config{
			Image: "busybox",
			Cmd:   []string{"/bin/sh", "-c", "while true; usleep 100000; done"},
		},
		HostConfig:       &container.HostConfig{},
		NetworkingConfig: &network.NetworkingConfig{},
	})
	assert.NilError(t, err)
	cID := resp.ID
	defer apiClient.ContainerRemove(ctx, cID, client.ContainerRemoveOptions{
		Force: true,
	})

	nGoroutines := systemutil.WaitForStableGoroutineCount(ctx, t, apiClient)

	attach, err := apiClient.ContainerAttach(ctx, cID, client.ContainerAttachOptions{
		Stdout: true,
	})
	assert.NilError(t, err)
	defer attach.Close()

	poll.WaitOn(t, func(_ poll.LogT) poll.Result {
		count := systemutil.WaitForStableGoroutineCount(ctx, t, apiClient)
		if count > nGoroutines {
			return poll.Success()
		}
		return poll.Continue("waiting for goroutines to increase from %d, current: %d", nGoroutines, count)
	},
		poll.WithTimeout(time.Minute),
	)

	attach.Close()

	poll.WaitOn(t, systemutil.CheckGoroutineCount(ctx, apiClient, nGoroutines), poll.WithTimeout(time.Minute))
}
