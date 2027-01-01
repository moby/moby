package json

import (
	"bytes"
)

// Encoder is JSON encoder that supports construction of JSON values
// using methods.
type Encoder struct {
	w *bytes.Buffer
	Value
}

// NewEncoder returns a new JSON encoder
func NewEncoder() *Encoder {
	// the encoder and everything it starts out with, in one allocation
	a := &struct {
		Encoder
		buf     bytes.Buffer
		scratch []byte
		arr     [64]byte
	}{}
	a.scratch = a.arr[:]
	a.w = &a.buf
	a.Value = newValue(&a.buf, &a.scratch)
	return &a.Encoder
}

// String returns the String output of the JSON encoder
func (e Encoder) String() string {
	return e.w.String()
}

// Bytes returns the []byte slice of the JSON encoder
func (e Encoder) Bytes() []byte {
	return e.w.Bytes()
}
