package container

import (
	"io"
	"strings"
	"testing"

	"github.com/moby/go-archive"
	"github.com/moby/moby/client"
	"github.com/moby/moby/v2/integration/internal/container"
	"golang.org/x/sys/unix"
	"gotest.tools/v3/assert"
	"gotest.tools/v3/skip"
)

func TestNoOverlayfsWarningsAboutUndefinedBehaviors(t *testing.T) {
	skip.If(t, testEnv.DaemonInfo.OSType != "linux", "overlayfs is only available on linux")
	skip.If(t, testEnv.IsRemoteDaemon(), "local daemon is needed for kernel log access")
	skip.If(t, testEnv.IsRootless(), "root is needed for reading kernel log")

	ctx := setupTest(t)
	apiClient := testEnv.APIClient()

	cID := container.Run(ctx, t, apiClient, container.WithCmd("sh", "-c", `while true; do echo $RANDOM >>/file; sleep 0.1; done`))

	tests := []struct {
		name      string
		operation func(t *testing.T) error
	}{
		{name: "diff", operation: func(*testing.T) error {
			_, err := apiClient.ContainerDiff(ctx, cID, client.ContainerDiffOptions{})
			return err
		}},
		{name: "export", operation: func(*testing.T) error {
			res, err := apiClient.ContainerExport(ctx, cID, client.ContainerExportOptions{})
			if err == nil {
				_, err = io.Copy(io.Discard, res)
				_ = res.Close()
			}
			return err
		}},
		{name: "cp to container", operation: func(t *testing.T) error {
			archiveReader, err := archive.Generate("new-file", "hello-world")
			assert.NilError(t, err, "failed to create a temporary archive")
			_, err = apiClient.CopyToContainer(ctx, cID, client.CopyToContainerOptions{DestinationPath: "/", Content: archiveReader})
			return err
		}},
		{name: "cp from container", operation: func(*testing.T) error {
			res, err := apiClient.CopyFromContainer(ctx, cID, client.CopyFromContainerOptions{SourcePath: "/file"})
			if err == nil {
				_, err = io.Copy(io.Discard, res.Content)
				_ = res.Content.Close()
			}

			return err
		}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			prev := dmesgLines(256)

			err := tc.operation(t)
			assert.NilError(t, err)

			after := dmesgLines(2048)

			assertNoOverlayfsWarnings(t, tc.name, prev, after)
		})
	}
}

// TestNoOverlayfsWarningsOnRepeatedCopy checks that docker cp releases the
// rootfs mount of a stopped container before it returns. Nothing else keeps
// that rootfs mounted, so every copy mounts it again, and a mount left over
// from the previous copy makes the kernel warn about an upperdir in use.
func TestNoOverlayfsWarningsOnRepeatedCopy(t *testing.T) {
	skip.If(t, testEnv.DaemonInfo.OSType != "linux", "overlayfs is only available on linux")
	skip.If(t, testEnv.IsRemoteDaemon(), "local daemon is needed for kernel log access")
	skip.If(t, testEnv.IsRootless(), "root is needed for reading kernel log")

	ctx := setupTest(t)
	apiClient := testEnv.APIClient()

	cID := container.Create(ctx, t, apiClient)

	prev := dmesgLines(256)

	// The overlap depends on timing, so repeat the copy to make it likely.
	for range 1000 {
		res, err := apiClient.CopyFromContainer(ctx, cID, client.CopyFromContainerOptions{SourcePath: "/etc/passwd"})
		assert.NilError(t, err)
		_, err = io.Copy(io.Discard, res.Content)
		_ = res.Content.Close()
		assert.NilError(t, err)
	}

	assertNoOverlayfsWarnings(t, "repeated cp", prev, dmesgLines(64*1024))
}

// assertNoOverlayfsWarnings fails the test if the kernel log has got a warning
// about overlapping overlayfs mounts between prev and after.
func assertNoOverlayfsWarnings(t *testing.T, name string, prev, after []string) {
	t.Helper()
	for _, line := range diffDmesg(prev, after) {
		overlayfs := strings.Contains(line, "overlayfs: ")
		lowerDirInUse := strings.Contains(line, "lowerdir is in-use as ")
		upperDirInUse := strings.Contains(line, "upperdir is in-use as ")
		workDirInuse := strings.Contains(line, "workdir is in-use as ")
		undefinedBehavior := strings.Contains(line, "will result in undefined behavior")

		if overlayfs && (lowerDirInUse || upperDirInUse || workDirInuse) && undefinedBehavior {
			t.Errorf("%s caused overlayfs kernel warning: %s", name, line)
		}
	}
}

// dmesgLines returns last messages from the kernel log, up to size bytes,
// and splits the output by newlines.
func dmesgLines(size int) []string {
	data := make([]byte, size)
	amt, err := unix.Klogctl(unix.SYSLOG_ACTION_READ_ALL, data)
	if err != nil {
		return []string{}
	}
	return strings.Split(strings.TrimSpace(string(data[:amt])), "\n")
}

func diffDmesg(prev, next []string) []string {
	// All lines have a timestamp, so just take the last one from the previous
	// log and find it in the new log.
	lastPrev := prev[len(prev)-1]

	for idx := len(next) - 1; idx >= 0; idx-- {
		line := next[idx]

		if line == lastPrev {
			nextIdx := idx + 1
			if nextIdx < len(next) {
				return next[nextIdx:]
			} else {
				// Found at the last position, log is the same.
				return nil
			}
		}
	}

	return next
}
