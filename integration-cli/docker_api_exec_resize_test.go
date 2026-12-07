package main

import (
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/moby/moby/client"
	"github.com/moby/moby/v2/integration-cli/cli"
	"github.com/moby/moby/v2/internal/testutil"
	"github.com/moby/moby/v2/internal/testutil/request"
	"github.com/pkg/errors"
	"gotest.tools/v3/assert"
)

func (s *DockerAPISuite) TestExecResizeAPIHeightWidthNoInt(c *testing.T) {
	testRequires(c, DaemonIsLinux)
	out := cli.DockerCmd(c, "run", "-d", "busybox", "top").Stdout()
	cleanedContainerID := strings.TrimSpace(out)

	endpoint := "/exec/" + cleanedContainerID + "/resize?h=foo&w=bar"
	res, _, err := request.Post(testutil.GetContext(c), endpoint)
	assert.NilError(c, err)
	assert.Equal(c, res.StatusCode, http.StatusBadRequest)
}

// Part of #14845
func (s *DockerAPISuite) TestExecResizeImmediatelyAfterExecStart(c *testing.T) {
	ctx := testutil.GetContext(c)
	apiClient := testEnv.APIClient()

	name := "exec_resize_test"
	cli.DockerCmd(c, "run", "-d", "-i", "-t", "--name", name, "--restart", "always", "busybox", "/bin/sh")

	testExecResize := func() error {
		exec, err := apiClient.ExecCreate(ctx, name, client.ExecCreateOptions{
			AttachStdin: true,
			TTY:         true,
			Cmd:         []string{"/bin/sh"},
		})
		if err != nil {
			return err
		}
		if exec.ID == "" {
			return errors.New("ExecCreate got invalid execID")
		}

		resp, err := apiClient.ExecAttach(ctx, exec.ID, client.ExecAttachOptions{
			TTY: true,
		})
		if err != nil {
			return errors.Wrap(err, "failed to start the exec")
		}
		defer resp.Close()

		_, err = apiClient.ExecResize(ctx, exec.ID, client.ExecResizeOptions{
			Height: 24,
			Width:  80,
		})
		if err != nil {
			// It's probably a panic of the daemon if io.ErrUnexpectedEOF is returned.
			if errors.Is(err, io.ErrUnexpectedEOF) {
				return errors.New("the daemon might have crashed")
			}
			// Other error happened, should be reported.
			return errors.Wrap(err, "failed to exec resize immediately after start")
		}

		return nil
	}

	// The panic happens when daemon.ContainerExecStart is called but the
	// container.Exec is not called.
	// Because the panic is not 100% reproducible, we send the requests concurrently
	// to increase the probability that the problem is triggered.
	var (
		n  = 10
		ch = make(chan error, n)
		wg sync.WaitGroup
	)
	for range n {
		wg.Go(func() {
			if err := testExecResize(); err != nil {
				ch <- err
			}
		})
	}

	wg.Wait()
	select {
	case err := <-ch:
		c.Fatal(err.Error())
	default:
	}
}
