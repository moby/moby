package container

import (
	"context"
	"errors"
	"testing"
	"time"

	cerrdefs "github.com/containerd/errdefs"
	"github.com/distribution/reference"
	containertypes "github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/swarm"
	"github.com/moby/moby/v2/daemon"
	executorpkg "github.com/moby/moby/v2/daemon/cluster/executor"
	clustertypes "github.com/moby/moby/v2/daemon/cluster/provider"
	"github.com/moby/moby/v2/daemon/internal/image"
	"github.com/moby/moby/v2/daemon/server/backend"
	"github.com/moby/moby/v2/daemon/server/imagebackend"
	"github.com/moby/swarmkit/v2/agent/exec"
	"github.com/moby/swarmkit/v2/api"
	"gotest.tools/v3/assert"
)

type prepareBackend struct {
	*daemon.Daemon
}

func (*prepareBackend) CreateManagedContainer(context.Context, backend.ContainerCreateConfig) (containertypes.CreateResponse, error) {
	return containertypes.CreateResponse{ID: "container-id"}, nil
}

func (*prepareBackend) SetContainerDependencyStore(string, exec.DependencyGetter) error {
	return nil
}

func (*prepareBackend) SetContainerSecretReferences(string, []*swarm.SecretReference) error {
	return nil
}

func (*prepareBackend) SetContainerConfigReferences(string, []*swarm.ConfigReference) error {
	return nil
}

func (*prepareBackend) UpdateContainerServiceConfig(string, *clustertypes.ServiceConfig) error {
	return nil
}

type prepareDependencies struct {
	exec.DependencyGetter
}

func (prepareDependencies) Volumes() exec.VolumeGetter { return nil }

type prepareImageBackend struct {
	executorpkg.ImageBackend
	pulls     int
	pullErr   error
	lookupErr error
}

func (b *prepareImageBackend) PullImage(context.Context, reference.Named, imagebackend.PullOptions) error {
	b.pulls++
	return b.pullErr
}

func (b *prepareImageBackend) GetImage(context.Context, string, imagebackend.GetImageOpts) (*image.Image, error) {
	if b.lookupErr != nil {
		return nil, b.lookupErr
	}
	return &image.Image{}, nil
}

func newPrepareController(t *testing.T, images *prepareImageBackend) *controller {
	t.Helper()
	t.Setenv("DOCKER_SERVICE_PREFER_OFFLINE_IMAGE", "0")
	task := &api.Task{
		ID: "task-id",
		Spec: api.TaskSpec{
			Runtime: &api.TaskSpec_Container{
				Container: &api.ContainerSpec{Image: "busybox:latest"},
			},
		},
	}
	c, err := newController(&prepareBackend{Daemon: &daemon.Daemon{}}, images, nil, task, nil, prepareDependencies{})
	assert.NilError(t, err)
	t.Cleanup(func() {
		assert.NilError(t, c.Close())
	})
	return c
}

// TestPrepareImagePullRetry verifies that failed pulls are retried and
// successful pulls are reused by subsequent calls to Prepare.
func TestPrepareImagePullRetry(t *testing.T) {
	pullErr := exec.MakeTemporary(errors.New("pull timed out"))
	images := &prepareImageBackend{pullErr: pullErr, lookupErr: cerrdefs.ErrNotFound}
	c := newPrepareController(t, images)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	assert.ErrorIs(t, c.Prepare(ctx), pullErr)
	assert.NilError(t, c.pullErr)
	assert.Equal(t, images.pulls, 1)

	// A subsequent Prepare should retry the failed pull.
	images.pullErr = nil
	images.lookupErr = nil
	assert.NilError(t, c.Prepare(ctx))
	assert.Equal(t, images.pulls, 2)

	// A successful pull should be reused by subsequent calls to Prepare.
	assert.NilError(t, c.Prepare(ctx))
	assert.Equal(t, images.pulls, 2)
}

// TestPrepareImagePullWithLocalImage verifies that a failed pull does
// not prevent preparation if the image is available locally.
func TestPrepareImagePullWithLocalImage(t *testing.T) {
	images := &prepareImageBackend{pullErr: exec.MakeTemporary(errors.New("pull timed out"))}
	c := newPrepareController(t, images)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	assert.NilError(t, c.Prepare(ctx))
	assert.NilError(t, c.Prepare(ctx))
	assert.Equal(t, images.pulls, 1)
}

// TestPrepareImagePullLookupError verifies that unexpected image lookup
// errors are propagated and do not prevent subsequent pull attempts.
func TestPrepareImagePullLookupError(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
	}{
		{name: "unexpected error", err: errors.New("image lookup failed")},
		{name: "context canceled", err: context.Canceled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			images := &prepareImageBackend{
				pullErr:   exec.MakeTemporary(errors.New("pull timed out")),
				lookupErr: tc.err,
			}
			c := newPrepareController(t, images)
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()

			assert.ErrorIs(t, c.Prepare(ctx), tc.err)
			assert.NilError(t, c.pullErr)
			assert.Equal(t, images.pulls, 1)

			images.pullErr = nil
			images.lookupErr = nil
			assert.NilError(t, c.Prepare(ctx))
			assert.Equal(t, images.pulls, 2)
		})
	}
}
