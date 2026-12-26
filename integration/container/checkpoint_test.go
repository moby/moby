package container

import (
	"cmp"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"testing"

	"github.com/containerd/continuity/fs"
	"github.com/moby/moby/api/types/checkpoint"
	"github.com/moby/moby/api/types/common"

	containertypes "github.com/moby/moby/api/types/container"
	mounttypes "github.com/moby/moby/api/types/mount"
	"github.com/moby/moby/client"
	"github.com/moby/moby/v2/integration/internal/container"
	"github.com/moby/moby/v2/internal/testutil"
	"github.com/moby/moby/v2/internal/testutil/request"
	"golang.org/x/sync/errgroup"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
	"gotest.tools/v3/poll"
	"gotest.tools/v3/skip"
)

func TestCheckpointInvalidID(t *testing.T) {
	ctx := setupTest(t)
	query := url.Values{"checkpoint": {"../outside"}}
	res, body, err := request.Post(ctx, "/containers/missing/start?"+query.Encode())
	assert.NilError(t, err)
	defer body.Close()
	assert.Equal(t, res.StatusCode, http.StatusBadRequest)

	var errorResponse common.ErrorResponse
	assert.NilError(t, json.NewDecoder(body).Decode(&errorResponse))
	assert.Check(t, is.ErrorContains(errorResponse, `invalid checkpoint ID "../outside"`))
}

func TestCheckpointDirectoryWithoutID(t *testing.T) {
	ctx := setupTest(t)
	query := url.Values{"checkpoint-dir": {t.TempDir()}}
	res, body, err := request.Post(ctx, "/containers/missing/start?"+query.Encode())
	assert.NilError(t, err)
	defer body.Close()
	assert.Equal(t, res.StatusCode, http.StatusBadRequest)

	var errorResponse common.ErrorResponse
	assert.NilError(t, json.NewDecoder(body).Decode(&errorResponse))
	assert.Check(t, is.ErrorContains(errorResponse, "checkpoint-dir requires a checkpoint ID"))
}

func TestCheckpointCustomDirectoryNotDir(t *testing.T) {
	skip.If(t, testEnv.DaemonInfo.OSType != "linux")
	skip.If(t, !testEnv.DaemonInfo.ExperimentalBuild)
	skip.If(t, testEnv.IsRemoteDaemon, "the daemon must have access to the test directory")

	ctx := setupTest(t)
	apiClient := testEnv.APIClient()
	dir := testutil.TempDir(t)
	// A file in the custom directory lets us verify the lookup without CRIU.
	path := filepath.Join(dir, "saved")
	assert.NilError(t, os.WriteFile(path, nil, 0o600))
	id := container.Create(ctx, t, apiClient, container.WithNetworkMode("none"))
	_, err := apiClient.ContainerStart(ctx, id, client.ContainerStartOptions{
		CheckpointID:  "saved",
		CheckpointDir: dir,
	})
	assert.Check(t, is.ErrorContains(err, path+" exists and is not a directory"))

	_, err = apiClient.ContainerStart(ctx, id, client.ContainerStartOptions{})
	assert.NilError(t, err)
}

func TestCheckpointCustomDirectory(t *testing.T) {
	skip.If(t, testEnv.DaemonInfo.OSType != "linux")
	skip.If(t, !testEnv.DaemonInfo.ExperimentalBuild)
	skip.If(t, testEnv.IsRemoteDaemon, "the daemon must have access to the test directory")
	skip.If(t, testEnv.IsRootless, "checkpoint requires a rootful daemon")
	skip.If(t, testEnv.IsNonRootClient, "requires access to the daemon-owned checkpoint files")
	skip.If(t, testEnv.IsUserNamespace, "host networking is incompatible with user namespace remapping")
	if _, err := exec.LookPath("criu"); err != nil {
		t.Skip("criu is not installed")
	}

	ctx := setupTest(t)
	apiClient := testEnv.APIClient()
	dir := t.TempDir()
	src := container.Run(ctx, t, apiClient, container.WithNetworkMode("host"), container.WithCmd("sleep", "300"))
	_, err := apiClient.CheckpointCreate(ctx, src, client.CheckpointCreateOptions{
		CheckpointID:  "saved",
		CheckpointDir: dir,
		Exit:          true,
	})
	assert.NilError(t, err)
	poll.WaitOn(t, container.IsInState(ctx, apiClient, src, containertypes.StateExited))

	defaults, err := apiClient.CheckpointList(ctx, src, client.CheckpointListOptions{})
	assert.NilError(t, err)
	assert.Check(t, is.Len(defaults.Items, 0))
	custom, err := apiClient.CheckpointList(ctx, src, client.CheckpointListOptions{CheckpointDir: dir})
	assert.NilError(t, err)
	assert.Assert(t, is.Len(custom.Items, 1))
	assert.Check(t, is.Equal(custom.Items[0].Name, "saved"))

	restore := func(t *testing.T, otherDir string) {
		t.Helper()
		// A normal start would run false instead of restoring the saved sleep process.
		var destinations [2]string
		for i := range destinations {
			destinations[i] = container.Create(ctx, t, apiClient, container.WithNetworkMode("host"), container.WithCmd("false"))
		}
		var group errgroup.Group
		for i, root := range []string{dir, otherDir} {
			group.Go(func() error {
				_, err := apiClient.ContainerStart(ctx, destinations[i], client.ContainerStartOptions{
					CheckpointID:  "saved",
					CheckpointDir: root,
				})
				return err
			})
		}
		assert.NilError(t, group.Wait())
		for _, dst := range destinations {
			result, err := container.Exec(ctx, apiClient, dst, []string{"cat", "/proc/1/cmdline"})
			assert.NilError(t, err)
			result.AssertSuccess(t)
			assert.Check(t, is.Equal(result.Stdout(), "sleep\x00300\x00"))
		}
	}

	t.Run("same directory", func(t *testing.T) {
		restore(t, dir)
	})
	t.Run("copied directory", func(t *testing.T) {
		copyDir := t.TempDir()
		assert.NilError(t, fs.CopyDir(filepath.Join(copyDir, "saved"), filepath.Join(dir, "saved")))
		restore(t, copyDir)
	})
}

func TestCheckpoint(t *testing.T) {
	t.Skip("TestCheckpoint is broken; see https://github.com/moby/moby/issues/38963")
	skip.If(t, testEnv.DaemonInfo.OSType == "windows")
	skip.If(t, !testEnv.DaemonInfo.ExperimentalBuild)

	ctx := setupTest(t)

	stdoutStderr, err := exec.Command("criu", "check").CombinedOutput()
	t.Logf("%s", stdoutStderr)
	assert.NilError(t, err)

	apiClient := request.NewAPIClient(t)

	t.Log("Start a container")
	cID := container.Run(ctx, t, apiClient, container.WithMount(mounttypes.Mount{
		Type:   mounttypes.TypeTmpfs,
		Target: "/tmp",
	}))

	// FIXME: ipv6 iptables modules are not uploaded in the test environment
	stdoutStderr, err = exec.Command("bash", "-c", "set -x; "+
		"mount --bind $(type -P true) $(type -P ip6tables-restore) && "+
		"mount --bind $(type -P true) $(type -P ip6tables-save)",
	).CombinedOutput()
	t.Logf("%s", stdoutStderr)
	assert.NilError(t, err)

	defer func() {
		stdoutStderr, err = exec.Command("bash", "-c", "set -x; "+
			"umount -c -i -l $(type -P ip6tables-restore); "+
			"umount -c -i -l $(type -P ip6tables-save)",
		).CombinedOutput()
		t.Logf("%s", stdoutStderr)
		assert.NilError(t, err)
	}()

	t.Log("Do a checkpoint and leave the container running")
	_, err = apiClient.CheckpointCreate(ctx, cID, client.CheckpointCreateOptions{
		Exit:         false,
		CheckpointID: "test",
	})
	if err != nil {
		// An error can contain a path to a dump file
		t.Log(err)
		re := regexp.MustCompile("path= (.*): ")
		m := re.FindStringSubmatch(err.Error())
		if len(m) >= 2 {
			dumpLog := m[1]
			t.Logf("%s", dumpLog)
			cmd := exec.Command("cat", dumpLog)
			stdoutStderr, err = cmd.CombinedOutput()
			t.Logf("%s", stdoutStderr)
		}
	}
	assert.NilError(t, err)

	inspect, err := apiClient.ContainerInspect(ctx, cID, client.ContainerInspectOptions{})
	assert.NilError(t, err)
	assert.Check(t, is.Equal(true, inspect.Container.State.Running))

	res, err := apiClient.CheckpointList(ctx, cID, client.CheckpointListOptions{})
	assert.NilError(t, err)
	assert.Equal(t, len(res.Items), 1)
	assert.Equal(t, res.Items[0].Name, "test")

	// Create a test file on a tmpfs mount.
	cmd := []string{"touch", "/tmp/test-file"}
	r, err := container.Exec(ctx, apiClient, cID, cmd)
	assert.NilError(t, err, "failed to exec command:", cmd)
	r.AssertSuccess(t)

	// Do a second checkpoint
	t.Log("Do a checkpoint and stop the container")
	_, err = apiClient.CheckpointCreate(ctx, cID, client.CheckpointCreateOptions{
		Exit:         true,
		CheckpointID: "test2",
	})
	assert.NilError(t, err)

	poll.WaitOn(t, container.IsInState(ctx, apiClient, cID, containertypes.StateExited))

	inspect, err = apiClient.ContainerInspect(ctx, cID, client.ContainerInspectOptions{})
	assert.NilError(t, err)
	assert.Check(t, is.Equal(false, inspect.Container.State.Running))

	// Check that both checkpoints are listed.
	res, err = apiClient.CheckpointList(ctx, cID, client.CheckpointListOptions{})
	assert.NilError(t, err)
	assert.Equal(t, len(res.Items), 2)
	slices.SortFunc(res.Items, func(a, b checkpoint.Summary) int {
		return cmp.Compare(a.Name, b.Name)
	})
	assert.Equal(t, res.Items[0].Name, "test")
	assert.Equal(t, res.Items[1].Name, "test2")

	// Restore the container from a second checkpoint.
	t.Log("Restore the container")
	_, err = apiClient.ContainerStart(ctx, cID, client.ContainerStartOptions{
		CheckpointID: "test2",
	})
	assert.NilError(t, err)

	inspect, err = apiClient.ContainerInspect(ctx, cID, client.ContainerInspectOptions{})
	assert.NilError(t, err)
	assert.Check(t, is.Equal(true, inspect.Container.State.Running))

	// Check that the test file has been restored.
	cmd = []string{"test", "-f", "/tmp/test-file"}
	r, err = container.Exec(ctx, apiClient, cID, cmd)
	assert.NilError(t, err, "failed to exec command:", cmd)
	r.AssertSuccess(t)

	for _, id := range []string{"test", "test2"} {
		_, err = apiClient.CheckpointRemove(ctx, cID, client.CheckpointRemoveOptions{
			CheckpointID: id,
		})
		assert.NilError(t, err)
	}
}
