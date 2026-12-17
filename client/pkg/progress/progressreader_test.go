package progress_test

import (
	"bytes"
	"io"
	"testing"

	"github.com/moby/moby/client/pkg/progress"
	"gotest.tools/v3/assert"
)

type progressOutput []progress.Progress

func (out *progressOutput) WriteProgress(p progress.Progress) error {
	*out = append(*out, p)
	return nil
}

// TestOutputOnPrematureClose verifies that closing a partially consumed
// progress reader reports completion.
func TestOutputOnPrematureClose(t *testing.T) {
	content := []byte("TESTING")
	reader := io.NopCloser(bytes.NewReader(content))

	var out progressOutput
	pr := progress.NewProgressReader(reader, &out, int64(len(content)), "Test", "Read")
	t.Cleanup(func() { _ = pr.Close() })

	part := make([]byte, 4)
	_, err := io.ReadFull(pr, part)
	assert.NilError(t, err)

	// Discard progress updates produced while reading.
	out = nil

	assert.NilError(t, pr.Close())
	assert.DeepEqual(t, out, progressOutput{
		{
			ID:      "Test",
			Action:  "Read",
			Current: int64(len(content)),
			Total:   int64(len(content)),
		},
	})
}

// TestCompleteSilently verifies that closing a fully consumed progress
// reader does not produce an additional progress update.
func TestCompleteSilently(t *testing.T) {
	content := []byte("TESTING")
	reader := io.NopCloser(bytes.NewReader(content))

	var out progressOutput
	pr := progress.NewProgressReader(reader, &out, int64(len(content)), "Test", "Read")
	t.Cleanup(func() { _ = pr.Close() })

	data, err := io.ReadAll(pr)
	assert.NilError(t, err)
	assert.DeepEqual(t, data, content)

	// Discard progress updates produced while reading.
	out = nil

	assert.NilError(t, pr.Close())
	assert.Equal(t, len(out), 0)
}
