package requestcompression

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"sync"
)

// writers are pooled because each holds several hundred kilobytes of
// compression state.
var writers = sync.Pool{
	New: func() any { return gzip.NewWriter(io.Discard) },
}

func gzipCompress(input io.Reader) ([]byte, error) {
	var b bytes.Buffer
	w := writers.Get().(*gzip.Writer)
	w.Reset(&b)
	defer func() {
		// drop the reference to the output before pooling
		w.Reset(io.Discard)
		writers.Put(w)
	}()

	// an in-memory stream writes itself to w without being copied first
	if _, err := io.Copy(w, input); err != nil {
		return nil, fmt.Errorf("failed to compress payload, %v", err)
	}
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("failed to flush payload being compressed, %v", err)
	}

	return b.Bytes(), nil
}
