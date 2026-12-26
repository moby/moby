package containerd

import (
	"encoding/json"
	"runtime"
	"testing"

	"github.com/containerd/containerd/v2/pkg/namespaces"
	"github.com/containerd/containerd/v2/plugins/content/local"
	"github.com/moby/moby/v2/daemon/internal/image"
	"github.com/moby/moby/v2/internal/testutil/labelstore"
	"gotest.tools/v3/assert"
)

func TestCreateImageWithoutLayer(t *testing.T) {
	ctx := namespaces.WithNamespace(t.Context(), "testing")
	store, err := local.NewLabeledStore(t.TempDir(), &labelstore.InMemory{})
	assert.NilError(t, err)
	service := fakeImageService(t, ctx, store)

	config, err := json.Marshal(image.Image{
		V1Image: image.V1Image{OS: runtime.GOOS, Architecture: runtime.GOARCH},
		RootFS:  image.NewRootFS(),
		History: []image.History{{CreatedBy: "ARG FOO=bar", EmptyLayer: true}},
	})
	assert.NilError(t, err)

	// Restoring a metadata-only cache entry provides no diff archive.
	first, err := service.CreateImage(ctx, config, "", "")
	assert.NilError(t, err)

	// A second build can restore the same intermediate image again.
	second, err := service.CreateImage(ctx, config, "", "")
	assert.NilError(t, err)
	assert.Equal(t, second.ImageID(), first.ImageID())
}
