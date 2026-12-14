package container

import (
	"testing"
	"time"

	"github.com/moby/moby/client"
	"github.com/moby/moby/v2/integration/internal/container"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
	"gotest.tools/v3/poll"
	"gotest.tools/v3/skip"
)

func TestTop(t *testing.T) {
	skip.If(t, testEnv.DaemonInfo.OSType == "windows", "Linux-specific ps output")
	// The container's PIDs are read from its cgroup. Without cgroups (rootless
	// without systemd), this fails with "runc did not terminate successfully:
	// exit status 1: unable to get all container pids: lstat : no such file or
	// directory".
	skip.If(t, testEnv.DaemonInfo.CgroupDriver == "none", "top requires cgroups")

	ctx := setupTest(t)
	apiClient := testEnv.APIClient()

	cID := container.Run(ctx, t, apiClient, container.WithCmd("/bin/sh", "-c", "top && true"))

	// The shell starts "top" as a child process after the container starts,
	// so a single query right after start may only see the shell. Poll until
	// both processes show up.
	var top client.ContainerTopResult
	poll.WaitOn(t, func(poll.LogT) poll.Result {
		var err error
		// sort by comm[andline] to make sure order stays the same in case of PID rollover
		top, err = apiClient.ContainerTop(ctx, cID, client.ContainerTopOptions{Arguments: []string{"aux", "--sort=comm"}})
		if err != nil {
			return poll.Error(err)
		}
		if len(top.Processes) != 2 {
			return poll.Continue("expected 2 processes, found %d: %v", len(top.Processes), top.Processes)
		}
		return poll.Success()
	}, poll.WithTimeout(10*time.Second))

	assert.Assert(t, is.Len(top.Titles, 11), "unexpected titles: %v", top.Titles)
	assert.Check(t, is.Equal(top.Titles[0], "USER"))
	assert.Check(t, is.Equal(top.Titles[10], "COMMAND"))

	// Make sure every row has a COMMAND column before indexing into it.
	for i, p := range top.Processes {
		assert.Assert(t, is.Len(p, len(top.Titles)), "process %d: %v", i, p)
	}
	assert.Check(t, is.Equal(top.Processes[0][10], "/bin/sh -c top && true"))
	assert.Check(t, is.Equal(top.Processes[1][10], "top"))
}

func TestTopWindows(t *testing.T) {
	skip.If(t, testEnv.DaemonInfo.OSType != "windows", "Windows-specific top output")

	ctx := setupTest(t)
	apiClient := testEnv.APIClient()

	// Set the command explicitly: the default test config picks its command
	// from the client's OS, not the daemon's. On Windows, busybox runs
	// "sleep" as busybox.exe, which is the process asserted below.
	cID := container.Run(ctx, t, apiClient, container.WithCmd("sleep", "240"))

	top, err := apiClient.ContainerTop(ctx, cID, client.ContainerTopOptions{})
	assert.NilError(t, err)

	assert.Assert(t, is.Len(top.Titles, 4), "unexpected titles: %v", top.Titles)
	assert.Check(t, is.Equal(top.Titles[0], "Name"))
	assert.Check(t, is.Equal(top.Titles[3], "Private Working Set"))

	assert.Assert(t, len(top.Processes) >= 2, "expected at least 2 processes, found %d: %v", len(top.Processes), top.Processes)
	var names []string
	for _, p := range top.Processes {
		names = append(names, p[0])
	}
	assert.Check(t, is.Contains(names, "busybox.exe"), "processes: %v", top.Processes)
}
