package xml

import (
	"unicode/utf8"

	"github.com/aws/smithy-go/traits"
)

type writer struct {
	buf []byte
	// scratch holds the encoding of an attribute while it is moved into place
	scratch []byte
}

func (w *writer) writeChardata(s string) {
	w.buf = appendEscaped(w.buf, s)
}

func (w *writer) writeStart(name string, ns *traits.XMLNamespace) {
	w.buf = append(w.buf, '<')
	w.buf = appendEscaped(w.buf, name)
	if ns != nil {
		w.buf = append(w.buf, " xmlns"...)
		if ns.Prefix != "" {
			w.buf = append(w.buf, ':')
			w.buf = appendEscaped(w.buf, ns.Prefix)
		}
		w.buf = append(w.buf, `="`...)
		w.buf = appendEscaped(w.buf, ns.URI)
		w.buf = append(w.buf, '"')
	}
	w.buf = append(w.buf, '>')
}

// insertAttr adds an attribute to a start tag that has already been written,
// whose closing '>' is at offset at. It returns the new offset of the '>'.
func (w *writer) insertAttr(at int, name, value string) int {
	w.scratch = append(w.scratch[:0], ' ')
	w.scratch = appendEscaped(w.scratch, name)
	w.scratch = append(w.scratch, `="`...)
	w.scratch = appendEscaped(w.scratch, value)
	w.scratch = append(w.scratch, '"')

	n := len(w.scratch)
	w.buf = append(w.buf, w.scratch...)
	copy(w.buf[at+n:], w.buf[at:])
	copy(w.buf[at:], w.scratch)
	return at + n
}

func (w *writer) writeEnd(name string) {
	w.buf = append(w.buf, '<', '/')
	w.buf = appendEscaped(w.buf, name)
	w.buf = append(w.buf, '>')
}

// copied from smithy-go/encoding/xml/escape.go

var (
	escQuot     = []byte("&#34;")
	escApos     = []byte("&#39;")
	escAmp      = []byte("&amp;")
	escLT       = []byte("&lt;")
	escGT       = []byte("&gt;")
	escTab      = []byte("&#x9;")
	escNL       = []byte("&#xA;")
	escCR       = []byte("&#xD;")
	escFFFD     = []byte("\uFFFD")
	escNextLine = []byte("&#x85;")
	escLS       = []byte("&#x2028;")
)

func isInCharacterRange(r rune) bool {
	return r == 0x09 ||
		r == 0x0A ||
		r == 0x0D ||
		r >= 0x20 && r <= 0xD7FF ||
		r >= 0xE000 && r <= 0xFFFD ||
		r >= 0x10000 && r <= 0x10FFFF
}

// plainASCII marks the bytes that are written as they are.
var plainASCII = func() (t [256]bool) {
	for c := 0x20; c < utf8.RuneSelf; c++ {
		t[c] = true
	}
	for _, c := range []byte{'"', '\'', '&', '<', '>'} {
		t[c] = false
	}
	return t
}()

func appendEscaped(dst []byte, s string) []byte {
	// most names and values need no escaping at all
	i := 0
	for i < len(s) && plainASCII[s[i]] {
		i++
	}

	var esc []byte
	last := 0
	for i < len(s) {
		if plainASCII[s[i]] {
			i++
			continue
		}

		r, width := utf8.DecodeRuneInString(s[i:])
		i += width
		switch r {
		case '"':
			esc = escQuot
		case '\'':
			esc = escApos
		case '&':
			esc = escAmp
		case '<':
			esc = escLT
		case '>':
			esc = escGT
		case '\t':
			esc = escTab
		case '\n':
			esc = escNL
		case '\r':
			esc = escCR
		case '\u0085':
			esc = escNextLine
		case '\u2028':
			esc = escLS
		default:
			if !isInCharacterRange(r) || (r == 0xFFFD && width == 1) {
				esc = escFFFD
				break
			}
			continue
		}
		dst = append(dst, s[last:i-width]...)
		dst = append(dst, esc...)
		last = i
	}
	return append(dst, s[last:]...)
}
