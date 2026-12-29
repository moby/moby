package client

import (
	"math"
	"net/http"
	"testing"

	cerrdefs "github.com/containerd/errdefs"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
)

func TestContainerResizeError(t *testing.T) {
	client, err := New(WithMockClient(errorMock(http.StatusInternalServerError, "Server error")))
	assert.NilError(t, err)
	_, err = client.ContainerResize(t.Context(), "container_id", ContainerResizeOptions{})
	assert.Check(t, is.ErrorType(err, cerrdefs.IsInternal))

	_, err = client.ContainerResize(t.Context(), "", ContainerResizeOptions{})
	assert.Check(t, is.ErrorType(err, cerrdefs.IsInvalidArgument))
	assert.Check(t, is.ErrorContains(err, "value is empty"))

	_, err = client.ContainerResize(t.Context(), "    ", ContainerResizeOptions{})
	assert.Check(t, is.ErrorType(err, cerrdefs.IsInvalidArgument))
	assert.Check(t, is.ErrorContains(err, "value is empty"))
}

func TestExecResizeError(t *testing.T) {
	client, err := New(WithMockClient(errorMock(http.StatusInternalServerError, "Server error")))
	assert.NilError(t, err)
	_, err = client.ExecResize(t.Context(), "exec_id", ExecResizeOptions{})
	assert.Check(t, is.ErrorType(err, cerrdefs.IsInternal))
}

func largeResizeValues() (height, width uint, expectedHeight, expectedWidth string) {
	if math.MaxInt == math.MaxInt64 {
		return uint(math.MaxInt) + 1, uint(math.MaxInt) + 2, "9223372036854775808", "9223372036854775809"
	}
	return uint(math.MaxInt) + 1, uint(math.MaxInt) + 2, "2147483648", "2147483649"
}

func TestContainerResize(t *testing.T) {
	const expectedURL = "/containers/container_id/resize"
	largeHeight, largeWidth, expectedLargeHeight, expectedLargeWidth := largeResizeValues()

	tests := []struct {
		doc                           string
		opts                          ContainerResizeOptions
		expectedHeight, expectedWidth string
	}{
		{
			doc:            "zero width height", // valid, but not very useful
			opts:           ContainerResizeOptions{},
			expectedWidth:  "0",
			expectedHeight: "0",
		},
		{
			doc: "valid resize",
			opts: ContainerResizeOptions{
				Height: 500,
				Width:  600,
			},
			expectedHeight: "500",
			expectedWidth:  "600",
		},
		{
			doc: "larger than maxint",
			opts: ContainerResizeOptions{
				Height: largeHeight,
				Width:  largeWidth,
			},
			expectedHeight: expectedLargeHeight,
			expectedWidth:  expectedLargeWidth,
		},
	}
	for _, tc := range tests {
		t.Run(tc.doc, func(t *testing.T) {
			client, err := New(WithMockClient(resizeTransport(t, expectedURL, tc.expectedHeight, tc.expectedWidth)))
			assert.NilError(t, err)
			_, err = client.ContainerResize(t.Context(), "container_id", tc.opts)
			assert.NilError(t, err)
		})
	}
}

func TestExecResize(t *testing.T) {
	const expectedURL = "/exec/exec_id/resize"
	largeHeight, largeWidth, expectedLargeHeight, expectedLargeWidth := largeResizeValues()

	tests := []struct {
		doc                           string
		opts                          ExecResizeOptions
		expectedHeight, expectedWidth string
	}{
		{
			doc:            "zero width height", // valid, but not very useful
			opts:           ExecResizeOptions{},
			expectedWidth:  "0",
			expectedHeight: "0",
		},
		{
			doc: "valid resize",
			opts: ExecResizeOptions{
				Height: 500,
				Width:  600,
			},
			expectedHeight: "500",
			expectedWidth:  "600",
		},
		{
			doc: "larger than maxint",
			opts: ExecResizeOptions{
				Height: largeHeight,
				Width:  largeWidth,
			},
			expectedHeight: expectedLargeHeight,
			expectedWidth:  expectedLargeWidth,
		},
	}
	for _, tc := range tests {
		t.Run(tc.doc, func(t *testing.T) {
			client, err := New(WithMockClient(resizeTransport(t, expectedURL, tc.expectedHeight, tc.expectedWidth)))
			assert.NilError(t, err)
			_, err = client.ExecResize(t.Context(), "exec_id", tc.opts)
			assert.NilError(t, err)
		})
	}
}

func resizeTransport(t *testing.T, expectedURL, expectedHeight, expectedWidth string) func(req *http.Request) (*http.Response, error) {
	return func(req *http.Request) (*http.Response, error) {
		assert.Check(t, assertRequest(req, http.MethodPost, expectedURL))

		query := req.URL.Query()
		assert.Check(t, is.Equal(query.Get("h"), expectedHeight))
		assert.Check(t, is.Equal(query.Get("w"), expectedWidth))
		return mockResponse(http.StatusOK, nil, "")(req)
	}
}
