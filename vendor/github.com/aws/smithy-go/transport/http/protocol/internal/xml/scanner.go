package xml

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// scanner is a pull tokenizer over an in-memory XML document.
//
// It replaces encoding/xml.Decoder on the deserialization hot path, and is meant
// to accept and reject exactly what a strict Decoder does, and to produce the
// same token stream. FuzzScannerDifferential enforces that.
//
// Namespaces are not resolved: the deserializer only looks at local names. End
// tags are matched against the name as written, which is what Decoder does.
type scanner struct {
	p []byte
	i int

	// names of the open elements, as written
	open    [][]byte
	openBuf [16][]byte

	// set after a self-closing tag, its end element is yet to be returned
	pendingEnd bool
	err        error

	// the current token. text and local are only valid until the next call to
	// next. attrs is not reused.
	local []byte
	text  []byte
	attrs []scanAttr

	// holds character data that differs from the input
	buf []byte
}

type scanAttr struct {
	local string
	value string
}

type tokenKind uint8

const (
	tokStart tokenKind = iota + 1
	tokEnd
	tokText
	tokComment
	tokProcInst
	tokDirective
)

func (k tokenKind) String() string {
	switch k {
	case tokStart:
		return "xml.StartElement"
	case tokEnd:
		return "xml.EndElement"
	case tokText:
		return "xml.CharData"
	case tokComment:
		return "xml.Comment"
	case tokProcInst:
		return "xml.ProcInst"
	case tokDirective:
		return "xml.Directive"
	}
	return "unknown"
}

func (s *scanner) reset(p []byte) {
	s.p = p
	s.open = s.openBuf[:0]
}

// next returns the next token. Errors are sticky. At the end of a complete
// document it returns io.EOF.
func (s *scanner) next() (tokenKind, error) {
	if s.err != nil {
		return 0, s.err
	}
	k, err := s.scan()
	if err != nil {
		s.err = err
		return 0, err
	}
	return k, nil
}

func (s *scanner) syntaxError(msg string) error {
	return &xml.SyntaxError{
		Msg:  msg,
		Line: 1 + bytes.Count(s.p[:min(s.i, len(s.p))], []byte{'\n'}),
	}
}

func (s *scanner) unexpectedEOF() error {
	s.i = len(s.p)
	return s.syntaxError("unexpected EOF")
}

func (s *scanner) getc() (byte, error) {
	if s.i >= len(s.p) {
		return 0, s.unexpectedEOF()
	}
	c := s.p[s.i]
	s.i++
	return c, nil
}

func (s *scanner) space() {
	for s.i < len(s.p) {
		switch s.p[s.i] {
		case ' ', '\r', '\n', '\t':
			s.i++
		default:
			return
		}
	}
}

func (s *scanner) scan() (tokenKind, error) {
	if s.pendingEnd {
		s.pendingEnd = false
		s.local = localName(s.open[len(s.open)-1])
		s.open = s.open[:len(s.open)-1]
		return tokEnd, nil
	}

	if s.i >= len(s.p) {
		if len(s.open) > 0 {
			return 0, s.unexpectedEOF()
		}
		return 0, io.EOF
	}

	if s.p[s.i] != '<' {
		return tokText, s.scanText(-1, false)
	}
	s.i++

	c, err := s.getc()
	if err != nil {
		return 0, err
	}
	switch c {
	case '/':
		return tokEnd, s.scanEndElement()
	case '?':
		return tokProcInst, s.scanProcInst()
	case '!':
		return s.scanBang()
	}
	s.i--
	return tokStart, s.scanStartElement()
}

func (s *scanner) scanStartElement() error {
	raw, err := s.nsname("expected element name after <")
	if err != nil {
		return err
	}

	s.local = localName(raw)
	s.attrs = nil
	for {
		s.space()
		c, err := s.getc()
		if err != nil {
			return err
		}
		if c == '/' {
			if c, err = s.getc(); err != nil {
				return err
			}
			if c != '>' {
				return s.syntaxError("expected /> in element")
			}
			s.pendingEnd = true
			break
		}
		if c == '>' {
			break
		}
		s.i--

		name, err := s.nsname("expected attribute name in element")
		if err != nil {
			return err
		}
		s.space()
		if c, err = s.getc(); err != nil {
			return err
		}
		if c != '=' {
			return s.syntaxError("attribute name without = in element")
		}
		s.space()
		if c, err = s.getc(); err != nil {
			return err
		}
		if c != '"' && c != '\'' {
			return s.syntaxError("unquoted or missing attribute value in element")
		}
		if err := s.scanText(int(c), false); err != nil {
			return err
		}
		s.attrs = append(s.attrs, scanAttr{local: string(localName(name)), value: string(s.text)})
	}

	s.open = append(s.open, raw)
	return nil
}

func (s *scanner) scanEndElement() error {
	raw, err := s.nsname("expected element name after </")
	if err != nil {
		return err
	}
	s.space()
	c, err := s.getc()
	if err != nil {
		return err
	}
	s.local = localName(raw)
	if c != '>' {
		return s.syntaxError("invalid characters between </" + string(s.local) + " and >")
	}

	if len(s.open) == 0 {
		return s.syntaxError("unexpected end element </" + string(s.local) + ">")
	}
	top := s.open[len(s.open)-1]
	if !bytes.Equal(top, raw) {
		return s.syntaxError("element <" + string(top) + "> closed by </" + string(raw) + ">")
	}
	s.open = s.open[:len(s.open)-1]
	return nil
}

// localName strips a namespace prefix the way Decoder does: a name is only split
// when both halves are non-empty.
func localName(raw []byte) []byte {
	i := bytes.IndexByte(raw, ':')
	if i <= 0 || i == len(raw)-1 {
		return raw
	}
	return raw[i+1:]
}

// nsname reads a name that may have one namespace prefix.
func (s *scanner) nsname(missing string) ([]byte, error) {
	name, err := s.name(missing)
	if err != nil {
		return nil, err
	}
	if i := bytes.IndexByte(name, ':'); i >= 0 && bytes.IndexByte(name[i+1:], ':') >= 0 {
		return nil, s.syntaxError(missing)
	}
	return name, nil
}

func (s *scanner) name(missing string) ([]byte, error) {
	start := s.i
	if start >= len(s.p) {
		return nil, s.unexpectedEOF()
	}

	i := start
	var high byte
	for i < len(s.p) {
		c := s.p[i]
		if c < utf8.RuneSelf && !isNameByte[c] {
			break
		}
		high |= c
		i++
	}
	if i == start {
		return nil, s.syntaxError(missing)
	}
	// a name is always followed by something
	if i >= len(s.p) {
		return nil, s.unexpectedEOF()
	}
	s.i = i

	name := s.p[start:i]
	if high < utf8.RuneSelf {
		if c := name[0]; c >= '0' && c <= '9' || c == '.' || c == '-' {
			return nil, s.syntaxError("invalid XML name: " + string(name))
		}
	} else if !validUnicodeName(name) {
		return nil, s.syntaxError("invalid XML name: " + string(name))
	}
	return name, nil
}

// validUnicodeName checks a name with non-ASCII characters against the
// character tables of encoding/xml, which it does not export. Such names are
// rare enough that asking a Decoder is preferable to copying the tables.
func validUnicodeName(name []byte) bool {
	_, err := xml.NewDecoder(strings.NewReader("<?" + string(name) + "?>")).RawToken()
	return err == nil
}

// textSpecial marks the bytes of character data that need a closer look.
var textSpecial = func() (t [256]bool) {
	for c := 0; c < 256; c++ {
		t[c] = c < 0x20 && c != '\t' && c != '\n' || c >= utf8.RuneSelf
	}
	for _, c := range []byte{'<', '&', ']', '"', '\''} {
		t[c] = true
	}
	return t
}()

var isNameByte = func() (t [256]bool) {
	for c := 0; c < 256; c++ {
		t[c] = 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z' || '0' <= c && c <= '9' ||
			c == '_' || c == ':' || c == '.' || c == '-'
	}
	return t
}()

// scanText reads character data into s.text. quote is the closing quote of an
// attribute value, or -1.
func (s *scanner) scanText(quote int, cdata bool) error {
	p := s.p
	i := s.i
	start := i        // start of the input not yet copied to s.buf
	copied := false   // whether the result is in s.buf rather than the input
	validate := false // whether the result has bytes that need checking
	s.buf = s.buf[:0]

	end, next := 0, 0
scan:
	for {
		for i < len(p) && !textSpecial[p[i]] {
			i++
		}
		if i >= len(p) {
			if cdata {
				s.i = i
				return s.syntaxError("unexpected EOF in CDATA section")
			}
			if quote >= 0 {
				return s.unexpectedEOF()
			}
			end, next = i, i
			break
		}

		switch c := p[i]; {
		case c == '<' && !cdata:
			if quote >= 0 {
				s.i = i + 1
				return s.syntaxError("unescaped < inside quoted string")
			}
			end, next = i, i
			break scan

		case int(c) == quote:
			end, next = i, i+1
			break scan

		case c == ']' && quote < 0 && i+2 < len(p) && p[i+1] == ']' && p[i+2] == '>':
			if !cdata {
				s.i = i + 3
				return s.syntaxError("unescaped ]]> not in CDATA section")
			}
			end, next = i, i+3
			break scan

		case c == '&' && !cdata:
			s.buf = append(s.buf, p[start:i]...)
			s.i = i + 1
			r, err := s.entity()
			if err != nil {
				return err
			}
			s.buf = utf8.AppendRune(s.buf, r)
			validate = validate || r < 0x20 || r >= utf8.RuneSelf
			copied = true
			i = s.i
			start = i

		case c == '\r':
			// \r and \r\n both become \n
			s.buf = append(s.buf, p[start:i]...)
			s.buf = append(s.buf, '\n')
			copied = true
			i++
			if i < len(p) && p[i] == '\n' {
				i++
			}
			start = i

		default:
			validate = validate || c < 0x20 || c >= utf8.RuneSelf
			i++
		}
	}

	s.i = next
	if copied {
		s.buf = append(s.buf, p[start:end]...)
		s.text = s.buf
	} else {
		s.text = p[start:end]
	}

	if !validate {
		return nil
	}
	for b := s.text; len(b) > 0; {
		r, size := utf8.DecodeRune(b)
		if r == utf8.RuneError && size == 1 {
			return s.syntaxError("invalid UTF-8")
		}
		if !inCharacterRange(r) {
			return s.syntaxError(fmt.Sprintf("illegal character code %U", r))
		}
		b = b[size:]
	}
	return nil
}

// https://www.w3.org/TR/xml/#charsets
func inCharacterRange(r rune) bool {
	return r == 0x09 || r == 0x0A || r == 0x0D ||
		r >= 0x20 && r <= 0xD7FF ||
		r >= 0xE000 && r <= 0xFFFD ||
		r >= 0x10000 && r <= 0x10FFFF
}

// entity decodes the reference that follows a '&'. Only the five predefined
// entities and character references are recognized.
func (s *scanner) entity() (rune, error) {
	start := s.i
	c, err := s.getc()
	if err != nil {
		return 0, err
	}

	if c == '#' {
		if c, err = s.getc(); err != nil {
			return 0, err
		}
		base := 10
		if c == 'x' {
			base = 16
			if c, err = s.getc(); err != nil {
				return 0, err
			}
		}
		digits := s.i - 1
		for '0' <= c && c <= '9' || base == 16 && ('a' <= c && c <= 'f' || 'A' <= c && c <= 'F') {
			if c, err = s.getc(); err != nil {
				return 0, err
			}
		}
		if c == ';' {
			n, err := strconv.ParseUint(string(s.p[digits:s.i-1]), base, 64)
			if err == nil && n <= unicode.MaxRune {
				return rune(n), nil
			}
		}
		return 0, s.syntaxError("invalid character entity " + s.entityText(start))
	}

	for isNameByte[c] || c >= utf8.RuneSelf {
		if c, err = s.getc(); err != nil {
			return 0, err
		}
	}
	if c == ';' {
		switch string(s.p[start : s.i-1]) {
		case "lt":
			return '<', nil
		case "gt":
			return '>', nil
		case "amp":
			return '&', nil
		case "apos":
			return '\'', nil
		case "quot":
			return '"', nil
		}
	}
	return 0, s.syntaxError("invalid character entity " + s.entityText(start))
}

// entityText renders a bad reference for an error message.
func (s *scanner) entityText(start int) string {
	if s.p[s.i-1] == ';' {
		return "&" + string(s.p[start:s.i])
	}
	return "&" + string(s.p[start:s.i-1]) + " (no semicolon)"
}

func (s *scanner) scanProcInst() error {
	target, err := s.name("expected target name after <?")
	if err != nil {
		return err
	}
	s.space()

	n := bytes.Index(s.p[s.i:], []byte("?>"))
	if n < 0 {
		return s.unexpectedEOF()
	}
	content := s.p[s.i : s.i+n]
	s.i += n + 2

	if string(target) != "xml" {
		return nil
	}
	decl := string(content)
	if ver := procInstParam("version", decl); ver != "" && ver != "1.0" {
		return fmt.Errorf("xml: unsupported version %q; only version 1.0 is supported", ver)
	}
	if enc := procInstParam("encoding", decl); enc != "" && !strings.EqualFold(enc, "utf-8") {
		return fmt.Errorf("xml: encoding %q declared but Decoder.CharsetReader is nil", enc)
	}
	return nil
}

// procInstParam mirrors procInst in encoding/xml.
func procInstParam(param, s string) string {
	param += "="
	i := 0
	var sep byte
	for i < len(s) {
		sub := s[i:]
		k := strings.Index(sub, param)
		if k < 0 || len(param)+k >= len(sub) {
			return ""
		}
		i += len(param) + k + 1
		if c := sub[len(param)+k]; c == '\'' || c == '"' {
			sep = c
			break
		}
	}
	if sep == 0 {
		return ""
	}
	j := strings.IndexByte(s[i:], sep)
	if j < 0 {
		return ""
	}
	return s[i : i+j]
}

// scanBang reads what follows "<!": a comment, CDATA section or directive.
func (s *scanner) scanBang() (tokenKind, error) {
	c, err := s.getc()
	if err != nil {
		return 0, err
	}

	switch c {
	case '-':
		if c, err = s.getc(); err != nil {
			return 0, err
		}
		if c != '-' {
			return 0, s.syntaxError("invalid sequence <!- not part of <!--")
		}
		n := bytes.Index(s.p[s.i:], []byte("--"))
		if n < 0 {
			return 0, s.unexpectedEOF()
		}
		s.i += n + 2
		if c, err = s.getc(); err != nil {
			return 0, err
		}
		if c != '>' {
			return 0, s.syntaxError(`invalid sequence "--" not allowed in comments`)
		}
		return tokComment, nil

	case '[':
		for i := 0; i < len("CDATA["); i++ {
			if c, err = s.getc(); err != nil {
				return 0, err
			}
			if c != "CDATA["[i] {
				return 0, s.syntaxError("invalid <![ sequence")
			}
		}
		return tokText, s.scanText(-1, true)
	}

	return tokDirective, s.scanDirective()
}

// scanDirective skips a directive such as <!DOCTYPE ...>. Quoted angle brackets
// and those in nested comments do not count for nesting. The first byte after
// "<!" has already been consumed, and is not interpreted.
func (s *scanner) scanDirective() error {
	var quote byte
	depth := 0
	for {
		c, err := s.getc()
		if err != nil {
			return err
		}
		if quote == 0 && c == '>' && depth == 0 {
			return nil
		}

	handle:
		switch {
		case c == quote:
			quote = 0
		case quote != 0:
		case c == '\'' || c == '"':
			quote = c
		case c == '>':
			depth--
		case c == '<':
			const open = "!--"
			for i := 0; i < len(open); i++ {
				if c, err = s.getc(); err != nil {
					return err
				}
				if c != open[i] {
					depth++
					goto handle
				}
			}
			n := bytes.Index(s.p[s.i:], []byte("-->"))
			if n < 0 {
				return s.unexpectedEOF()
			}
			s.i += n + 3
		}
	}
}
