package httpbinding

import (
	"bytes"
	"fmt"
	"unsafe"
)

const (
	uriTokenStart = '{'
	uriTokenStop  = '}'
	uriTokenSkip  = '+'
)

func bufCap(b []byte, n int) []byte {
	if cap(b) < n {
		// room to spare, so the buffer serves the next element too
		return make([]byte, 0, max(n, 64))
	}

	return b[0:0]
}

// replacePathElement replaces a single element in the path []byte.
// Escape is used to control whether the value will be escaped using Amazon path escape style.
func replacePathElement(path, fieldBuf []byte, key, val string, escape bool) ([]byte, []byte, error) {
	// search for "{<key>}". If not found, search for the greedy version "{<key>+}". If none are found, return error
	fieldBuf = bufCap(fieldBuf, len(key)+2) // { <key> }
	fieldBuf = append(fieldBuf, uriTokenStart)
	fieldBuf = append(fieldBuf, key...)
	fieldBuf = append(fieldBuf, uriTokenStop)

	start := bytes.Index(path, fieldBuf)
	encodeSep := true
	if start < 0 {
		fieldBuf = bufCap(fieldBuf, len(key)+3) // { <key> [+] }
		fieldBuf = append(fieldBuf, uriTokenStart)
		fieldBuf = append(fieldBuf, key...)
		fieldBuf = append(fieldBuf, uriTokenSkip)
		fieldBuf = append(fieldBuf, uriTokenStop)

		start = bytes.Index(path, fieldBuf)
		if start < 0 {
			return path, fieldBuf, fmt.Errorf("invalid path index, start=%d. %s", start, path)
		}
		encodeSep = false
	}
	end := start + len(fieldBuf)

	if escape {
		// escape straight into the scratch buffer, no intermediate string
		if n := escapedPathLen(val, encodeSep); n != len(val) {
			fieldBuf = appendEscapedPath(bufCap(fieldBuf, n), val, encodeSep)
		} else {
			fieldBuf = append(bufCap(fieldBuf, n), val...)
		}
	} else {
		fieldBuf = append(bufCap(fieldBuf, len(val)), val...)
	}

	keyLen := end - start
	valLen := len(fieldBuf)

	if keyLen == valLen {
		copy(path[start:], fieldBuf)
		return path, fieldBuf, nil
	}

	newLen := len(path) + (valLen - keyLen)
	if len(path) < newLen {
		path = path[:cap(path)]
	}
	if cap(path) < newLen {
		newURI := make([]byte, newLen)
		copy(newURI, path)
		path = newURI
	}

	// shift
	copy(path[start+valLen:], path[end:])
	path = path[:newLen]
	copy(path[start:], fieldBuf)

	return path, fieldBuf, nil
}

// EscapePath escapes part of a URL path in Amazon style.
func EscapePath(path string, encodeSep bool) string {
	n := escapedPathLen(path, encodeSep)
	if n == len(path) {
		return path
	}
	var buf [128]byte
	if n <= len(buf) {
		return string(appendEscapedPath(buf[:0], path, encodeSep))
	}
	long := appendEscapedPath(make([]byte, 0, n), path, encodeSep)
	return unsafe.String(&long[0], len(long)) // long is not used again
}

// escapedPathLen returns the length of path once escaped.
func escapedPathLen(path string, encodeSep bool) int {
	keep := keptBytes(encodeSep)
	n := len(path)
	for i := 0; i < len(path); i++ {
		if !keep[path[i]] {
			n += 2
		}
	}
	return n
}

func appendEscapedPath(dst []byte, path string, encodeSep bool) []byte {
	const hex = "0123456789ABCDEF"
	keep := keptBytes(encodeSep)
	for i := 0; i < len(path); i++ {
		if c := path[i]; keep[c] {
			dst = append(dst, c)
		} else {
			dst = append(dst, '%', hex[c>>4], hex[c&0x0f])
		}
	}
	return dst
}

// keptBytes returns the bytes that are not escaped.
func keptBytes(encodeSep bool) *[256]bool {
	if encodeSep {
		return &noEscape
	}
	return &noEscapeButSep
}

var noEscape, noEscapeButSep [256]bool

func init() {
	for i := 0; i < len(noEscape); i++ {
		// AWS expects every character except these to be escaped
		noEscape[i] = (i >= 'A' && i <= 'Z') ||
			(i >= 'a' && i <= 'z') ||
			(i >= '0' && i <= '9') ||
			i == '-' ||
			i == '.' ||
			i == '_' ||
			i == '~'
	}
	noEscapeButSep = noEscape
	noEscapeButSep['/'] = true
}
