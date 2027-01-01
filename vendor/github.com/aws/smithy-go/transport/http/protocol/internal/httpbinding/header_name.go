package httpbinding

import (
	"net/http"
	"strings"
)

// isHeaderToken reports whether every byte of s may appear in a header name.
func isHeaderToken(s string) bool {
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9':
		case strings.IndexByte("!#$%&'*+-.^_`|~", c) >= 0:
		default:
			return false
		}
	}
	return true
}

// canonicalHeaderName returns http.CanonicalHeaderKey(prefix + key), allocating
// once rather than once to join and again to change case.
func canonicalHeaderName(prefix, key string) string {
	if !isHeaderToken(prefix) || !isHeaderToken(key) {
		return http.CanonicalHeaderKey(prefix + key)
	}

	var b strings.Builder
	b.Grow(len(prefix) + len(key))
	upper := true
	for _, s := range [2]string{prefix, key} {
		for i := 0; i < len(s); i++ {
			c := s[i]
			if upper && 'a' <= c && c <= 'z' {
				c -= 'a' - 'A'
			} else if !upper && 'A' <= c && c <= 'Z' {
				c += 'a' - 'A'
			}
			b.WriteByte(c)
			upper = c == '-'
		}
	}
	return b.String()
}

// isCanonicalHeaderName reports whether name is a valid header name that
// http.CanonicalHeaderKey leaves as it is.
func isCanonicalHeaderName(name string) bool {
	upper := true
	for i := 0; i < len(name); i++ {
		c := name[i]
		if upper && 'a' <= c && c <= 'z' || !upper && 'A' <= c && c <= 'Z' {
			return false
		}
		upper = c == '-'
	}
	return isHeaderToken(name)
}
