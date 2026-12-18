package service

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	cerrdefs "github.com/containerd/errdefs"
	swarmtypes "github.com/moby/moby/api/types/swarm"
	"github.com/moby/moby/client"
	"github.com/moby/moby/v2/integration/internal/swarm"
	"github.com/moby/moby/v2/internal/testutil/daemon"
	"github.com/moby/moby/v2/internal/testutil/registry"
	"gotest.tools/v3/assert"
	"gotest.tools/v3/poll"
	"gotest.tools/v3/skip"
)

// unauthorizedRegistry returns the address of a registry that rejects every
// request with an UNAUTHORIZED error code. The response deliberately carries no
// WWW-Authenticate challenge: the pull then fails at the manifest request with
// the registry's own error, which is the case this test is about. With a Bearer
// challenge the pull fails while fetching a token instead, and that error is
// reported differently.
func unauthorizedRegistry(t *testing.T, repo string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Docker-Distribution-Api-Version", "registry/2.0")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = fmt.Fprintf(w,
			`{"errors":[{"code":"UNAUTHORIZED","message":"unauthorized to access repository: %s, action: pull"}]}`,
			repo,
		)
	}))
	t.Cleanup(srv.Close)

	// The registry is served over plain HTTP, which the daemon allows without
	// configuration only for loopback addresses; httptest binds to 127.0.0.1.
	return strings.TrimPrefix(srv.URL, "http://")
}

// TestServiceCreateUnauthorizedRegistry verifies how a task whose image cannot
// be pulled is handled: the task runs if the image is already present on the
// node, and is rejected with the registry error if it is not.
//
// A service created without registry credentials (no "--with-registry-auth")
// cannot have its digest resolved and cannot be pulled by the node, so an
// image that is already present locally is the only thing the task can run.
func TestServiceCreateUnauthorizedRegistry(t *testing.T) {
	skip.If(t, testEnv.IsRemoteDaemon, "the test registry is only reachable from the test host")
	skip.If(t, testEnv.DaemonInfo.OSType == "windows", "the test uses a Linux busybox image")
	ctx := setupTest(t)

	// Test daemons are started with DOCKER_SERVICE_PREFER_OFFLINE_IMAGE=1,
	// which makes the executor skip the pull altogether; opt out of it, as the
	// pull is what is being tested here.
	d := swarm.NewSwarm(ctx, t, testEnv, daemon.WithEnvVars("DOCKER_SERVICE_PREFER_OFFLINE_IMAGE=0"))
	defer d.Stop(t)
	apiClient := d.NewClientT(t)
	defer apiClient.Close()

	t.Run("image present locally", func(t *testing.T) {
		const repo = "testing/present"
		img := unauthorizedRegistry(t, repo) + "/" + repo + ":latest"

		// Make the image available on the node under a name that resolves to
		// the unauthorized registry. It is never pushed there: the task has to
		// run from the local image store.
		d.LoadBusybox(ctx, t)
		_, err := apiClient.ImageTag(ctx, client.ImageTagOptions{Source: "busybox:latest", Target: img})
		assert.NilError(t, err)

		serviceID := swarm.CreateService(ctx, t, d,
			swarm.ServiceWithImage(img),
			swarm.ServiceWithCommand([]string{"top"}),
			swarm.ServiceWithReplicas(1),
		)
		poll.WaitOn(t, swarm.RunningTasksCount(ctx, apiClient, serviceID, 1), swarm.ServicePoll)
	})

	t.Run("image missing locally", func(t *testing.T) {
		const repo = "testing/missing"
		img := unauthorizedRegistry(t, repo) + "/" + repo + ":latest"

		serviceID := swarm.CreateService(ctx, t, d,
			swarm.ServiceWithImage(img),
			swarm.ServiceWithCommand([]string{"top"}),
			swarm.ServiceWithReplicas(1),
		)
		// The pull failure is the actual cause of the task not starting, so it
		// is what the task status must report.
		poll.WaitOn(t, taskRejectedWithPullError(ctx, apiClient, serviceID, repo), swarm.ServicePoll)
	})
}

// TestServiceCreatePullRetry verifies that a task retries a timed-out image
// pull and starts once the registry is reachable again.
func TestServiceCreatePullRetry(t *testing.T) {
	skip.If(t, testEnv.IsRemoteDaemon, "the test registry is only reachable from the test host")
	skip.If(t, testEnv.DaemonInfo.OSType == "windows", "the test uses a Linux busybox image")
	ctx := setupTest(t)

	reg := registry.NewV2(t)
	defer reg.Close()
	reg.WaitReady(t)

	d := swarm.NewSwarm(ctx, t, testEnv, daemon.WithEnvVars("DOCKER_SERVICE_PREFER_OFFLINE_IMAGE=0"))
	defer d.Stop(t)
	apiClient := d.NewClientT(t)

	const repo = "testing/retry:latest"
	published := registry.DefaultURL + "/" + repo
	_, err := apiClient.ImageTag(ctx, client.ImageTagOptions{Source: "busybox:latest", Target: published})
	assert.NilError(t, err)
	push, err := apiClient.ImagePush(ctx, published, client.ImagePushOptions{})
	assert.NilError(t, err)
	assert.NilError(t, push.Wait(ctx))

	// Withhold responses until the pull client's own timeout expires. Then
	// forward requests to the registry, using a new address so the image is
	// not already available by that reference on the node.
	var ready atomic.Bool
	proxy := httputil.NewSingleHostReverseProxy(&url.URL{Scheme: "http", Host: registry.DefaultURL})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !ready.Load() {
			select {
			case <-r.Context().Done():
			case <-t.Context().Done():
			}
			return
		}
		proxy.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	image := strings.TrimPrefix(server.URL, "http://") + "/" + repo
	_, err = apiClient.ImageInspect(ctx, image)
	assert.Assert(t, cerrdefs.IsNotFound(err), "image should not exist locally: %v", err)

	serviceID := swarm.CreateService(ctx, t, d, swarm.ServiceWithImage(image))
	var taskID string
	poll.WaitOn(t, func(log poll.LogT) poll.Result {
		tasks, err := apiClient.TaskList(ctx, client.TaskListOptions{
			Filters: make(client.Filters).Add("service", serviceID),
		})
		if err != nil {
			return poll.Error(err)
		}
		for _, task := range tasks.Items {
			if task.Status.State == swarmtypes.TaskStateRejected {
				return poll.Error(fmt.Errorf("task %s rejected: %s", task.ID, task.Status.Err))
			}
			if task.Status.State == swarmtypes.TaskStatePreparing && task.Status.Err != "" {
				pullErr := strings.ToLower(task.Status.Err)
				if !strings.Contains(pullErr, "timeout") && !strings.Contains(pullErr, "timed out") && !strings.Contains(pullErr, "deadline exceeded") {
					return poll.Error(fmt.Errorf("task %s reports unexpected pull error: %s", task.ID, task.Status.Err))
				}
				taskID = task.ID
				return poll.Success()
			}
		}
		return poll.Continue("waiting for pull failure")
	}, swarm.ServicePoll, poll.WithTimeout(90*time.Second))

	ready.Store(true)
	poll.WaitOn(t, func(log poll.LogT) poll.Result {
		task, err := apiClient.TaskInspect(ctx, taskID, client.TaskInspectOptions{})
		if err != nil {
			return poll.Error(err)
		}
		switch task.Task.Status.State {
		case swarmtypes.TaskStateRejected, swarmtypes.TaskStateFailed:
			return poll.Error(fmt.Errorf("task %s failed: %s", taskID, task.Task.Status.Err))
		case swarmtypes.TaskStateRunning:
			return poll.Success()
		default:
			return poll.Continue("task %s still %s: %s", taskID, task.Task.Status.State, task.Task.Status.Err)
		}
	}, swarm.ServicePoll, poll.WithTimeout(90*time.Second))
}

// taskRejectedWithPullError waits for a task of serviceID to be rejected, and
// checks that it reports the failure to pull repo rather than the misleading
// "No such image" from the container create that follows the pull. The wording
// of the pull error itself is left to the image store: the graphdriver reports
// the registry's "unauthorized" error, the containerd store reports a
// reference it could not resolve.
func taskRejectedWithPullError(ctx context.Context, apiClient client.TaskAPIClient, serviceID, repo string) func(poll.LogT) poll.Result {
	return func(log poll.LogT) poll.Result {
		taskList, err := apiClient.TaskList(ctx, client.TaskListOptions{
			Filters: make(client.Filters).Add("service", serviceID),
		})
		if err != nil {
			return poll.Error(err)
		}
		for _, task := range taskList.Items {
			if task.Status.State != swarmtypes.TaskStateRejected {
				continue
			}
			switch {
			case strings.Contains(task.Status.Err, "No such image"):
				return poll.Error(fmt.Errorf("task %s reports the container create failure %q instead of the pull failure", task.ID, task.Status.Err))
			case !strings.Contains(task.Status.Err, repo):
				return poll.Error(fmt.Errorf("task %s rejected with %q, expected it to name %s", task.ID, task.Status.Err, repo))
			}
			return poll.Success()
		}
		return poll.Continue("waiting for a task of service %s to be rejected", serviceID)
	}
}
