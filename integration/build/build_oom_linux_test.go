package build

import (
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/containerd/containerd/v2/pkg/protobuf/proto"
	controlapi "github.com/moby/buildkit/api/services/control"
	buildtypes "github.com/moby/moby/api/types/build"
	"github.com/moby/moby/api/types/jsonstream"
	"github.com/moby/moby/client"
	"github.com/moby/moby/v2/internal/testutil"
	"github.com/moby/moby/v2/internal/testutil/daemon"
	"github.com/moby/moby/v2/internal/testutil/fakecontext"
	"gotest.tools/v3/assert"
	"gotest.tools/v3/skip"
)

func TestBuildOOMScoreAdj(t *testing.T) {
	skip.If(t, testEnv.DaemonInfo.OSType != "linux")
	skip.If(t, testEnv.IsRemoteDaemon())

	ctx := testutil.StartSpan(baseContext, t)

	if err := exec.Command("sh", "-c", "echo -500 > /proc/self/oom_score_adj").Run(); err != nil {
		t.Skipf("test requires permission to lower oom_score_adj: %v", err)
	}

	dockerdPath, err := exec.LookPath("dockerd")
	assert.NilError(t, err)

	wrapperPath := filepath.Join(t.TempDir(), "dockerd-oom-score-adjust")
	wrapper := `#!/bin/sh
set -eu
echo -500 > /proc/self/oom_score_adj
exec "$DOCKERD_BINARY" "$@"
`
	err = os.WriteFile(wrapperPath, []byte(wrapper), 0o755)
	assert.NilError(t, err)

	d := daemon.New(t,
		daemon.WithDockerdBinary(wrapperPath),
		daemon.WithEnvVars("DOCKERD_BINARY="+dockerdPath),
	)
	d.StartWithBusybox(ctx, t, "--iptables=false", "--ip6tables=false")
	defer d.Stop(t)

	dockerdPID := d.DockerdPid(t)
	daemonOOMScoreAdj, err := os.ReadFile("/proc/" + strconv.Itoa(dockerdPID) + "/oom_score_adj")
	assert.NilError(t, err)
	assert.Equal(t, strings.TrimSpace(string(daemonOOMScoreAdj)), "-500")

	dockerfile := `
		FROM busybox
		RUN cat /proc/self/oom_score_adj
	`
	source := fakecontext.New(t, "", fakecontext.WithDockerfile(dockerfile))
	defer source.Close()

	apiClient := d.NewClientT(t)
	resp, err := apiClient.ImageBuild(ctx, source.AsTarReader(t), client.ImageBuildOptions{
		NoCache:     true,
		Remove:      true,
		ForceRemove: true,
		NetworkMode: "none",
		Version:     buildtypes.BuilderBuildKit,
	})
	assert.NilError(t, err)
	defer resp.Body.Close()

	buildOutput := buildKitLogOutput(t, resp.Body)
	assert.Equal(t, strings.TrimSpace(buildOutput), "0")
}

func buildKitLogOutput(t *testing.T, buildOutput io.Reader) string {
	t.Helper()

	var out strings.Builder
	dec := json.NewDecoder(buildOutput)
	for {
		var msg jsonstream.Message
		err := dec.Decode(&msg)
		if err == io.EOF {
			return out.String()
		}
		assert.NilError(t, err)
		if msg.Error != nil {
			t.Fatalf("build failed: %v", msg.Error)
		}
		if msg.ID != "moby.buildkit.trace" || msg.Aux == nil {
			continue
		}

		var data []byte
		assert.NilError(t, json.Unmarshal(*msg.Aux, &data))

		var status controlapi.StatusResponse
		assert.NilError(t, proto.Unmarshal(data, &status))
		for _, log := range status.GetLogs() {
			out.Write(log.Msg)
		}
	}
}
