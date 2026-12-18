package container

import (
	"context"
	"errors"
	"sync/atomic"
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
	pulls   atomic.Int32
	present atomic.Bool
	pull    func(context.Context, int32) error
}

func (b *prepareImageBackend) PullImage(ctx context.Context, _ reference.Named, _ imagebackend.PullOptions) error {
	err := b.pull(ctx, b.pulls.Add(1))
	if err == nil {
		b.present.Store(true)
	}
	return err
}

func (b *prepareImageBackend) GetImage(context.Context, string, imagebackend.GetImageOpts) (*image.Image, error) {
	if !b.present.Load() {
		return nil, cerrdefs.ErrNotFound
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
		if err := c.Close(); err != nil && !errors.Is(err, exec.ErrControllerClosed) {
			t.Error(err)
		}
	})
	return c
}

func TestPrepareImagePullRetry(t *testing.T) {
	pullErr := exec.MakeTemporary(errors.New("pull timed out"))
	images := &prepareImageBackend{
		pull: func(_ context.Context, n int32) error {
			if n <= 3 {
				return pullErr
			}
			return nil
		},
	}
	c := newPrepareController(t, images)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	for i := int32(1); i <= 3; i++ {
		assert.Equal(t, c.Prepare(ctx), pullErr)
		assert.Equal(t, images.pulls.Load(), i)
	}
	assert.NilError(t, c.Prepare(ctx))
	assert.Equal(t, images.pulls.Load(), int32(4))

	// A completed successful pull should still be reused.
	assert.NilError(t, c.Prepare(ctx))
	assert.Equal(t, images.pulls.Load(), int32(4))
}

func TestPrepareImagePullWithLocalImage(t *testing.T) {
	pullErr := exec.MakeTemporary(errors.New("pull timed out"))
	images := &prepareImageBackend{pull: func(context.Context, int32) error { return pullErr }}
	images.present.Store(true)
	c := newPrepareController(t, images)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	assert.NilError(t, c.Prepare(ctx))
	assert.NilError(t, c.Prepare(ctx))
	assert.Equal(t, images.pulls.Load(), int32(1))
}

func TestPrepareImagePullCanceled(t *testing.T) {
	for _, tc := range []struct {
		name string
		stop bool
	}{
		{name: "reuse in-flight pull"},
		{name: "close cancels retried pull", stop: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			prepareCtx, cancelPrepare := context.WithCancel(ctx)
			defer cancelPrepare()
			finish := make(chan struct{})
			pullErr := exec.MakeTemporary(errors.New("pull timed out"))
			var firstPullDone, retryPullDone <-chan struct{}
			images := &prepareImageBackend{pull: func(ctx context.Context, n int32) error {
				if n == 1 {
					firstPullDone = ctx.Done()
					return pullErr
				}
				if n == 2 {
					retryPullDone = ctx.Done()
				}
				cancelPrepare()
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-finish:
					return nil
				}
			}}
			c := newPrepareController(t, images)
			assert.Equal(t, c.Prepare(ctx), pullErr)
			select {
			case <-firstPullDone:
			default:
				t.Fatal("failed pull context was not canceled")
			}

			// Cancel Prepare once the retried download has started.
			assert.ErrorIs(t, c.Prepare(prepareCtx), context.Canceled)
			assert.Equal(t, images.pulls.Load(), int32(2))
			select {
			case <-retryPullDone:
				t.Fatal("canceling Prepare interrupted the pull")
			default:
			}

			if tc.stop {
				assert.NilError(t, c.Close())
				select {
				case <-c.pulled:
					assert.ErrorIs(t, c.pullErr, context.Canceled)
				case <-ctx.Done():
					t.Fatal("pull did not stop after Close")
				}
			} else {
				close(finish)
				assert.NilError(t, c.Prepare(ctx))
			}
			assert.Equal(t, images.pulls.Load(), int32(2))
		})
	}
}
