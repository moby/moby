package httputils

import (
	"testing"

	"gotest.tools/v3/assert"
)

type closeStreamsRecorder struct {
	name  string
	calls *[]string
}

func (s *closeStreamsRecorder) CloseWrite() error {
	*s.calls = append(*s.calls, s.name+".CloseWrite")
	return nil
}

func (s *closeStreamsRecorder) Close() error {
	*s.calls = append(*s.calls, s.name+".Close")
	return nil
}

func TestCloseStreamsHalfClosesBeforeClosing(t *testing.T) {
	var calls []string
	inStream := &closeStreamsRecorder{name: "in", calls: &calls}
	outStream := &closeStreamsRecorder{name: "out", calls: &calls}

	CloseStreams(inStream, outStream)

	assert.DeepEqual(t, calls, []string{
		"in.CloseWrite",
		"out.CloseWrite",
		"in.Close",
		"out.Close",
	})
}

type closeOnlyRecorder struct {
	closed bool
}

func (s *closeOnlyRecorder) Close() error {
	s.closed = true
	return nil
}

func TestCloseStreamsClosesPlainClosers(t *testing.T) {
	stream := &closeOnlyRecorder{}

	CloseStreams(stream)

	assert.Assert(t, stream.closed, "CloseStreams did not close a stream that only implements io.Closer")
}
