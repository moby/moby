package remote

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	containerd "github.com/containerd/containerd/v2/client"
	"github.com/containerd/containerd/v2/core/content"
	c8dimages "github.com/containerd/containerd/v2/core/images"
	"github.com/containerd/containerd/v2/core/metadata"
	"github.com/containerd/containerd/v2/pkg/namespaces"
	"github.com/containerd/containerd/v2/plugins/content/local"
	cerrdefs "github.com/containerd/errdefs"
	"github.com/opencontainers/go-digest"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	bolt "go.etcd.io/bbolt"
	"gotest.tools/v3/assert"
)

func TestCheckpointContentLeases(t *testing.T) {
	ctx := namespaces.WithNamespace(t.Context(), "moby")
	dir := t.TempDir()
	store, err := local.NewStore(filepath.Join(dir, "content"))
	assert.NilError(t, err)
	db, err := bolt.Open(filepath.Join(dir, "metadata.db"), 0o600, nil)
	assert.NilError(t, err)
	mdb := metadata.NewDB(db, store, nil)
	t.Cleanup(func() { assert.Check(t, mdb.Close()) })
	assert.NilError(t, mdb.Init(ctx))
	cs := mdb.ContentStore()
	cli, err := containerd.New("", containerd.WithServices(
		containerd.WithContentStore(cs),
		containerd.WithLeasesService(metadata.NewLeaseManager(mdb)),
	))
	assert.NilError(t, err)
	t.Cleanup(func() { assert.Check(t, cli.Close()) })
	c := &client{client: cli}

	data := []byte("shared checkpoint")
	dgst := digest.FromBytes(data)
	upload := func() func(context.Context) error {
		t.Helper()
		leasedCtx, release, err := cli.WithLease(ctx)
		assert.NilError(t, err)
		desc, err := c.writeContent(leasedCtx, c8dimages.MediaTypeContainerd1Checkpoint, bytes.NewReader(data))
		assert.NilError(t, err)
		assert.Equal(t, desc.Digest, dgst.String())
		assert.Equal(t, desc.Size, int64(len(data)))
		return release
	}

	// Finish the original upload while the second restore still needs the blob.
	first := upload()
	second := upload()
	assert.NilError(t, first(ctx))
	_, err = mdb.GarbageCollect(ctx)
	assert.NilError(t, err)
	got, err := content.ReadBlob(ctx, cs, ocispec.Descriptor{Digest: dgst})
	assert.NilError(t, err)
	assert.Equal(t, string(got), string(data))

	assert.NilError(t, second(ctx))
	_, err = mdb.GarbageCollect(ctx)
	assert.NilError(t, err)
	_, err = cs.Info(ctx, dgst)
	assert.Assert(t, cerrdefs.IsNotFound(err), err)
}
