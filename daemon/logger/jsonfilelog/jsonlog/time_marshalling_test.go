package jsonlog

import (
	"bytes"
	"strconv"
	"testing"
	"time"

	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
)

func TestAppendTimeFieldWithInvalidYear(t *testing.T) {
	for _, year := range []int{-1, 10000} {
		t.Run(strconv.Itoa(year), func(t *testing.T) {
			const prefix = `{"stream":"stdout",`
			buf := bytes.NewBufferString(prefix)

			ts := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
			err := appendTimeField(buf, ts)

			assert.Check(t, is.ErrorContains(err, "year outside of range"))
			assert.Check(t, is.Equal(buf.String(), prefix))
		})
	}
}

func TestAppendTimeField(t *testing.T) {
	location, err := time.LoadLocation("Europe/Paris")
	assert.NilError(t, err)

	tests := []struct {
		name     string
		location *time.Location
		expected string
	}{
		{
			name:     "UTC",
			location: time.UTC,
			expected: `"time":"2015-05-29T11:01:02.000000003Z"`,
		},
		{
			name:     "Europe/Paris",
			location: location,
			expected: `"time":"2015-05-29T11:01:02.000000003+02:00"`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			const prefix = `{"stream":"stdout",`
			buf := bytes.NewBufferString(prefix)

			ts := time.Date(2015, 5, 29, 11, 1, 2, 3, tc.location)
			assert.NilError(t, appendTimeField(buf, ts))
			assert.Check(t, is.Equal(buf.String(), prefix+tc.expected))
		})
	}
}
