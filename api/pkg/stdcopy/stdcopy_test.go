package stdcopy_test

import (
	"bytes"
	"encoding/binary"
	"io"
	"math"
	"strings"
	"testing"

	"github.com/moby/moby/api/pkg/stdcopy"
)

// frameHeader returns an 8-byte frame header for the given stream and the
// given frame size, without the payload the size describes.
func frameHeader(streamType stdcopy.StdType, size uint32) []byte {
	hdr := make([]byte, 8)
	hdr[0] = byte(streamType)
	binary.BigEndian.PutUint32(hdr[4:], size)
	return hdr
}

// TestStdCopyRejectsOversizedFrame checks that a frame size StdCopy cannot
// handle is rejected instead of being used as a length. Sizes above
// [math.MaxInt32] do not fit in an int on 32-bit platforms, where they wrap
// to a negative frame size.
func TestStdCopyRejectsOversizedFrame(t *testing.T) {
	for _, size := range []uint32{64 * 1024 * 1024, math.MaxInt32 + 1, math.MaxUint32} {
		written, err := stdcopy.StdCopy(io.Discard, io.Discard, bytes.NewReader(frameHeader(stdcopy.Stdout, size)))
		if err == nil {
			t.Errorf("frame size %d: expected an error, got none", size)
		}
		if written != 0 {
			t.Errorf("frame size %d: expected 0 bytes written, got %d", size, written)
		}
	}
}

// TestStdCopyFrameLargerThanBuffer checks that a frame which does not fit in
// the starting buffer is still demultiplexed.
func TestStdCopyFrameLargerThanBuffer(t *testing.T) {
	const payloadLen = 64 * 1024
	payload := strings.Repeat("o", payloadLen)
	src := append(frameHeader(stdcopy.Stdout, payloadLen), payload...)

	var stdout, stderr bytes.Buffer
	written, err := stdcopy.StdCopy(&stdout, &stderr, bytes.NewReader(src))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if written != payloadLen {
		t.Errorf("expected %d bytes written, got %d", payloadLen, written)
	}
	if stdout.String() != payload {
		t.Error("stdout does not match the frame payload")
	}
	if stderr.Len() != 0 {
		t.Errorf("expected no bytes on stderr, got %d", stderr.Len())
	}
}
