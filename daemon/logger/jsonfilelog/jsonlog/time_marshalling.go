package jsonlog

import (
	"bytes"
	"errors"
	"time"
)

const jsonFormat = `"` + time.RFC3339Nano + `"`

// appendTimeField appends the JSON "time" field to buf, avoiding
// the intermediate allocation made by [time.Time.MarshalJSON].
// If the year is outside the supported range, buf is left unchanged.
func appendTimeField(buf *bytes.Buffer, t time.Time) error {
	if y := t.Year(); y < 0 || y >= 10000 {
		// RFC 3339 is clear that years are 4 digits exactly.
		// See golang.org/issue/4556#c15 for more discussion.
		return errors.New("time.MarshalJSON: year outside of range [0,9999]")
	}
	buf.WriteString(`"time":`)
	buf.Write(t.AppendFormat(buf.AvailableBuffer(), jsonFormat))
	return nil
}
