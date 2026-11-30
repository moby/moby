package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"testing/iotest"

	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
)

func TestValueOrZero(t *testing.T) {
	type value struct{ Name string }
	type options struct{ Value *value }

	t.Run("nil", func(t *testing.T) {
		opts := options{}

		got := valueOrZero(opts.Value)
		assert.Equal(t, value{}, got)
	})

	t.Run("non-nil", func(t *testing.T) {
		want := value{Name: "foo"}
		opts := options{Value: &want}

		got := valueOrZero(opts.Value)
		assert.Equal(t, want, got)
	})
}

func TestEncodePlatforms(t *testing.T) {
	tests := []struct {
		doc       string
		platforms []ocispec.Platform
		expected  []string
	}{
		{
			doc: "single platform",
			platforms: []ocispec.Platform{
				{Architecture: "arm64", OS: "windows", Variant: "v8", OSVersion: "99.99.99"},
			},
			expected: []string{
				`{"architecture":"arm64","os":"windows","os.version":"99.99.99","variant":"v8"}`,
			},
		},
		{
			doc: "multiple platforms",
			platforms: []ocispec.Platform{
				{Architecture: "arm64", OS: "linux", Variant: "v8"},
				{Architecture: "arm64", OS: "windows", Variant: "v8", OSVersion: "99.99.99"},
			},
			expected: []string{
				`{"architecture":"arm64","os":"linux","variant":"v8"}`,
				`{"architecture":"arm64","os":"windows","os.version":"99.99.99","variant":"v8"}`,
			},
		},
		{
			doc: "multiple platforms with duplicates",
			platforms: []ocispec.Platform{
				{Architecture: "arm64", OS: "linux", Variant: "v8"},
				{Architecture: "arm64", OS: "windows", Variant: "v8", OSVersion: "99.99.99"},
				{Architecture: "arm64", OS: "linux", Variant: "v8"},
			},
			expected: []string{
				`{"architecture":"arm64","os":"linux","variant":"v8"}`,
				`{"architecture":"arm64","os":"windows","os.version":"99.99.99","variant":"v8"}`,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.doc, func(t *testing.T) {
			out, err := encodePlatforms(tc.platforms...)
			assert.NilError(t, err)
			assert.Check(t, is.DeepEqual(out, tc.expected))
		})
	}
}

func TestNewCancelReadCloserRace(t *testing.T) {
	for range 1000 {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		_ = newCancelReadCloser(ctx, io.NopCloser(strings.NewReader("")))
	}
}

// TestCancelReadCloserRead verifies that read errors are replaced with the
// context error on cancellation, while io.EOF is preserved.
//
// relates to https://github.com/docker/cli/issues/7552#issuecomment-7278179550
func TestCancelReadCloserRead(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		cancel bool
		want   error
	}{
		{
			name: "read error",
			err:  net.ErrClosed,
			want: net.ErrClosed,
		},
		{
			name:   "read error after cancellation",
			err:    net.ErrClosed,
			cancel: true,
			want:   context.Canceled,
		},
		{
			name:   "closed response body after cancellation",
			err:    errors.New("http: read on closed response body"),
			cancel: true,
			want:   context.Canceled,
		},
		{
			name: "EOF",
			err:  io.EOF,
			want: io.EOF,
		},
		{
			name:   "EOF after cancellation",
			err:    io.EOF,
			cancel: true,
			want:   io.EOF,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, data := range []string{"", "hello"} {
				t.Run(fmt.Sprintf("bytes=%d", len(data)), func(t *testing.T) {
					ctx, cancel := context.WithCancel(t.Context())
					defer cancel()

					r := iotest.DataErrReader(io.MultiReader(
						strings.NewReader(data),
						iotest.ErrReader(tc.err),
					))
					rc := newCancelReadCloser(ctx, io.NopCloser(r))
					defer func() { _ = rc.Close() }()

					if tc.cancel {
						cancel()
					}

					buf := make([]byte, 32)
					n, err := rc.Read(buf)
					assert.Equal(t, n, len(data))
					assert.Equal(t, string(buf[:n]), data)
					assert.ErrorIs(t, err, tc.want)
				})
			}
		})
	}
}
