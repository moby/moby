package xml

import (
	"encoding/base64"
	"fmt"
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/aws/smithy-go"
	"github.com/aws/smithy-go/document"
	"github.com/aws/smithy-go/internal/bignum"
	"github.com/aws/smithy-go/internal/serde"
	smithytime "github.com/aws/smithy-go/time"
	"github.com/aws/smithy-go/traits"
)

type ctxKind byte

const (
	ctxKindStruct ctxKind = iota
	ctxKindList
	ctxKindMap
	ctxKindUnion
)

type deserCtx struct {
	kind      ctxKind
	schema    *smithy.Schema
	flattened bool

	attrs     []scanAttr // of the start element, to read @xmlAttributes
	attrIndex int

	// for flattened list/map, ReadStructMember consumes the start element
	// when it discovers the member, subsequent calls to ReadMapKey or
	// ReadListItem will do that instead
	first bool

	// for map, ReadX after ReadMapKey will leave the stream at </value>
	// which the next call to ReadMapKey must consume
	inMapEntry bool
}

// ShapeDeserializer implements unmarshaling of XML into Smithy shapes.
//
// ShapeDeserializer consumes whole XML — the payload handed to
// NewShapeDeserializer must include the outermost tag that opens the shape
// being read. This is because the deserializer retains the outer
// StartElement so @xmlAttribute members can draw from its attributes.
//
// For example, an awsquery response body looks like this:
//
//	<[OperationName]Response>
//	    <[OperationName]Result>
//	        <Member1>...</Member1>
//	        <Member2>...</Member2>
//	        ...
//	        <MemberN>...</MemberN>
//	    </[OperationName]Result>
//	    <ResponseMetadata>
//	        ...
//	    </ResponseMetadata>
//	</[OperationName]Response>
//
// The deserializer must receive the Result element including its opening
// and closing tags — that is:
//
//	<[OperationName]Result>
//	    <Member1>...</Member1>
//	    ...
//	    <MemberN>...</MemberN>
//	</[OperationName]Result>
//
// The outer Response wrapper must not be included.
type ShapeDeserializer struct {
	sc    scanner
	stack serde.Stack[deserCtx]
	arena serde.StringArena

	// the last token was put back and is to be returned again
	peeked     bool
	peekedKind tokenKind

	// attributes of the most recent start element we saw in the token stream,
	// when we go into a struct context we grab them so we can read any
	// @xmlAttributes
	currAttrs []scanAttr
	hasStart  bool

	currAttr  string
	inAttr    bool
	chardataB []byte
}

var _ smithy.ShapeDeserializer = (*ShapeDeserializer)(nil)

// NewShapeDeserializer returns a new ShapeDeserializer.
//
// p must not change while the deserializer is in use. Values read from it are
// copies.
func NewShapeDeserializer(p []byte) *ShapeDeserializer {
	d := &ShapeDeserializer{stack: serde.NewStack[deserCtx]()}
	d.sc.reset(p)
	d.arena.Reset(len(p) / serde.ArenaPayloadFactor)
	return d
}

// NewShapeDeserializerAtElement scans payload for the first element named
// `name` and returns a ShapeDeserializer positioned to read that element as
// its opening tag. Used for protocols that have an arbitrary nesting of their
// modeled output shape in the wire response body.
//
// It forwards the underlying scanner's error, notably io.EOF, when the named
// element is not found.
func NewShapeDeserializerAtElement(payload []byte, name string) (*ShapeDeserializer, error) {
	d := NewShapeDeserializer(payload)
	for {
		kind, err := d.sc.next()
		if err != nil {
			return nil, err
		}

		if kind == tokStart && strings.EqualFold(string(d.sc.local), name) {
			d.currAttrs, d.hasStart = d.sc.attrs, true
			return d, nil
		}
	}
}

func xmlMemberName(schema *smithy.Schema) string {
	if t, ok := smithy.SchemaDirectTrait[*traits.XMLName](schema); ok {
		return t.Name
	}
	return schema.MemberName()
}

func findMember(schema *smithy.Schema, elemName []byte) *smithy.Schema {
	if schema == nil {
		return nil
	}

	ext := getExt(schema)
	if m, ok := ext.elems[string(elemName)]; ok {
		return m
	}
	return foldLookup(ext.members, serde.UnsafeString(elemName))
}

// ReadStruct implements [smithy.ShapeDeserializer].
func (d *ShapeDeserializer) ReadStruct(s *smithy.Schema) error {
	if err := d.ensureStart(); err != nil {
		return err
	}

	d.stack.Push(deserCtx{kind: ctxKindStruct, schema: s, attrs: d.currAttrs})
	return nil
}

// ReadStructMember implements [smithy.ShapeDeserializer].
func (d *ShapeDeserializer) ReadStructMember() (*smithy.Schema, error) {
	ctx := d.stack.Top()
	if ctx == nil || ctx.kind != ctxKindStruct {
		return nil, fmt.Errorf("ReadStructMember called without ReadStruct")
	}

	if m := d.nextAttrMember(ctx); m != nil {
		return m, nil
	}

	for {
		ok, err := d.nextStart()
		if err != nil {
			return nil, err
		}
		if !ok {
			d.stack.Pop()
			return nil, nil
		}

		member := findMember(ctx.schema, d.sc.local)
		if member == nil {
			if err := d.skip(); err != nil {
				return nil, err
			}
			continue
		}

		if _, isAttr := smithy.SchemaTrait[*traits.XMLAttribute](member); isAttr {
			if err := d.skip(); err != nil {
				return nil, err
			}
			continue
		}

		return member, nil
	}
}

func (d *ShapeDeserializer) nextAttrMember(ctx *deserCtx) *smithy.Schema {
	for ctx.attrIndex < len(ctx.attrs) {
		a := ctx.attrs[ctx.attrIndex]
		ctx.attrIndex++

		member := findAttrMember(ctx.schema, a.local)
		if member == nil {
			continue
		}

		d.currAttr, d.inAttr = a.value, true
		return member
	}
	return nil
}

func findAttrMember(schema *smithy.Schema, elemName string) *smithy.Schema {
	if schema == nil {
		return nil
	}
	return foldLookup(getExt(schema).attrs, elemName)
}

// ReadList implements [smithy.ShapeDeserializer].
func (d *ShapeDeserializer) ReadList(s *smithy.Schema) error {
	_, flattened := smithy.SchemaTrait[*traits.XMLFlattened](s)
	d.stack.Push(deserCtx{
		kind:      ctxKindList,
		schema:    s,
		flattened: flattened,
		first:     flattened,
	})
	return nil
}

// ReadListItem implements [smithy.ShapeDeserializer].
func (d *ShapeDeserializer) ReadListItem(_ *smithy.Schema) (bool, error) {
	ctx := d.stack.Top()
	if ctx.flattened {
		return d.readFlatListItem()
	}
	return d.readWrappedListItem()
}

func (d *ShapeDeserializer) readWrappedListItem() (bool, error) {
	// the old version used WrapNodeDecoder on each item and didn't check its
	// name (or for xmlName) so we're ignoring it too
	ok, err := d.nextStart()
	if err != nil {
		return false, err
	}
	if !ok {
		d.stack.Pop()
		return false, nil
	}

	return true, nil
}

func (d *ShapeDeserializer) readFlatListItem() (bool, error) {
	ctx := d.stack.Top()
	if ctx.first {
		ctx.first = false
		return true, nil
	}

	expectName := xmlMemberName(ctx.schema)

	for {
		kind, err := d.token()
		if err != nil {
			return false, err
		}

		switch kind {
		case tokStart:
			if strings.EqualFold(string(d.sc.local), expectName) {
				return true, nil
			}

			d.unread(kind)
			d.stack.Pop()
			return false, nil
		case tokEnd:
			d.unread(kind)
			d.stack.Pop()
			return false, nil
		}
	}
}

// ReadMap implements [smithy.ShapeDeserializer].
func (d *ShapeDeserializer) ReadMap(s *smithy.Schema) error {
	_, flattened := smithy.SchemaTrait[*traits.XMLFlattened](s)
	d.stack.Push(deserCtx{
		kind:      ctxKindMap,
		schema:    s,
		flattened: flattened,
		first:     flattened,
	})
	return nil
}

// ReadMapKey implements [smithy.ShapeDeserializer].
func (d *ShapeDeserializer) ReadMapKey(ks *smithy.Schema) (string, bool, error) {
	ctx := d.stack.Top()
	if ctx.inMapEntry {
		ctx.inMapEntry = false
		if err := d.skip(); err != nil {
			return "", false, err
		}
	}

	vs := ctx.schema.MapValue()

	if ctx.flattened {
		return d.readFlatMapKey(ks, vs)
	}

	return d.readWrappedMapKey(ks, vs)
}

func (d *ShapeDeserializer) readWrappedMapKey(ks, vs *smithy.Schema) (string, bool, error) {
	for {
		a, err := d.nextStart()
		if err != nil {
			return "", false, err
		}
		if !a {
			d.stack.Pop()
			return "", false, nil
		}

		// unlike lists the old codegen actually DID check that the element was
		// named "entry", skipping if it wasn't
		if strings.EqualFold(string(d.sc.local), "entry") {
			return d.readEntry(ks, vs)
		}

		if err := d.skip(); err != nil {
			return "", false, err
		}
	}
}

func (d *ShapeDeserializer) readFlatMapKey(ks, vs *smithy.Schema) (string, bool, error) {
	ctx := d.stack.Top()
	if ctx.first {
		ctx.first = false
		return d.readEntry(ks, vs)
	}

	expectName := xmlMemberName(ctx.schema)
	for {
		kind, err := d.token()
		if err != nil {
			return "", false, err
		}

		switch kind {
		case tokStart:
			if strings.EqualFold(string(d.sc.local), expectName) {
				return d.readEntry(ks, vs)
			}

			d.unread(kind)
			d.stack.Pop()
			return "", false, nil
		case tokEnd:
			d.unread(kind)
			d.stack.Pop()
			return "", false, nil
		}
	}
}

func (d *ShapeDeserializer) readEntry(ks, vs *smithy.Schema) (string, bool, error) {
	ctx := d.stack.Top()

	kname := "key"
	if xn, ok := smithy.SchemaDirectTrait[*traits.XMLName](ks); ok {
		kname = xn.Name
	}

	vname := "value"
	if xn, ok := smithy.SchemaDirectTrait[*traits.XMLName](vs); ok {
		vname = xn.Name
	}

	var key string
	var haveKey bool
	// set when the value comes before the key: where to return to
	var value *position
	for {
		found, err := d.nextStart()
		if err != nil {
			return "", false, err
		}
		if !found {
			break
		}

		switch {
		case strings.EqualFold(string(d.sc.local), kname):
			key, err = d.chardata()
			if err != nil {
				return "", false, err
			}
			haveKey = true
			if value != nil {
				d.rewind(value)
				ctx.inMapEntry = true
				return key, true, nil
			}
		case value == nil && strings.EqualFold(string(d.sc.local), vname):
			if haveKey {
				ctx.inMapEntry = true
				return key, true, nil
			}
			value = d.mark()
			if err := d.skip(); err != nil {
				return "", false, err
			}
		default:
			if err := d.skip(); err != nil {
				return "", false, err
			}
		}
	}

	switch {
	case haveKey:
		return "", false, fmt.Errorf("map entry is missing its %q element", vname)
	case value != nil:
		return "", false, fmt.Errorf("map entry is missing its %q element", kname)
	default:
		return "", false, fmt.Errorf("map entry is missing its %q and %q elements", kname, vname)
	}
}

// position is a point in the document that can be returned to.
type position struct {
	sc    scanner
	attrs []scanAttr
}

// mark records the current position, which must not have a token put back.
func (d *ShapeDeserializer) mark() *position {
	p := &position{sc: d.sc, attrs: d.currAttrs}
	// reading on overwrites the stack of open elements
	p.sc.open = slices.Clone(d.sc.open)
	return p
}

func (d *ShapeDeserializer) rewind(p *position) {
	d.sc, d.currAttrs, d.hasStart = p.sc, p.attrs, true
}

// ReadNil implements [smithy.ShapeDeserializer].
func (d *ShapeDeserializer) ReadNil(_ *smithy.Schema) (bool, error) {
	return false, nil
}

// ReadBool implements [smithy.ShapeDeserializer].
func (d *ShapeDeserializer) ReadBool(_ *smithy.Schema, v *bool) error {
	text, err := d.scratchText()
	if err != nil {
		return err
	}

	b, err := strconv.ParseBool(text)
	if err != nil {
		return fmt.Errorf("parse bool %q: %w", text, err)
	}

	*v = b
	return nil
}

// ReadInt8 implements [smithy.ShapeDeserializer].
func (d *ShapeDeserializer) ReadInt8(s *smithy.Schema, v *int8) error {
	n, err := d.readInt(8)
	if err != nil {
		return err
	}

	*v = int8(n)
	return nil
}

// ReadInt16 implements [smithy.ShapeDeserializer].
func (d *ShapeDeserializer) ReadInt16(s *smithy.Schema, v *int16) error {
	n, err := d.readInt(16)
	if err != nil {
		return err
	}

	*v = int16(n)
	return nil
}

// ReadInt32 implements [smithy.ShapeDeserializer].
func (d *ShapeDeserializer) ReadInt32(s *smithy.Schema, v *int32) error {
	n, err := d.readInt(32)
	if err != nil {
		return err
	}

	*v = int32(n)
	return nil
}

// ReadInt64 implements [smithy.ShapeDeserializer].
func (d *ShapeDeserializer) ReadInt64(s *smithy.Schema, v *int64) error {
	n, err := d.readInt(64)
	if err != nil {
		return err
	}

	*v = n
	return nil
}

// ReadFloat32 implements [smithy.ShapeDeserializer].
func (d *ShapeDeserializer) ReadFloat32(s *smithy.Schema, v *float32) error {
	n, err := d.readFloat()
	if err != nil {
		return err
	}

	*v = float32(n)
	return nil
}

// ReadFloat64 implements [smithy.ShapeDeserializer].
func (d *ShapeDeserializer) ReadFloat64(s *smithy.Schema, v *float64) error {
	n, err := d.readFloat()
	if err != nil {
		return err
	}

	*v = n
	return nil
}

// ReadString implements [smithy.ShapeDeserializer].
func (d *ShapeDeserializer) ReadString(_ *smithy.Schema, v *string) error {
	text, err := d.chardata()
	if err != nil {
		return err
	}

	*v = text
	return nil
}

// ReadTime implements [smithy.ShapeDeserializer].
func (d *ShapeDeserializer) ReadTime(schema *smithy.Schema, v *time.Time) error {
	format := "date-time"
	if t, ok := smithy.SchemaTrait[*traits.TimestampFormat](schema); ok {
		format = t.Format
	}

	text, err := d.chardata()
	if err != nil {
		return err
	}

	switch format {
	case "date-time":
		t, err := smithytime.ParseDateTime(text)
		if err != nil {
			return err
		}
		*v = t
	case "http-date":
		t, err := smithytime.ParseHTTPDate(text)
		if err != nil {
			return err
		}
		*v = t
	case "epoch-seconds":
		n, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return err
		}
		*v = smithytime.ParseEpochSeconds(n)
	default:
		return fmt.Errorf("unknown timestamp format: %s", format)
	}

	return nil
}

// ReadBlob implements [smithy.ShapeDeserializer].
func (d *ShapeDeserializer) ReadBlob(s *smithy.Schema, v *[]byte) error {
	text, err := d.scratchText()
	if err != nil {
		return err
	}

	if text == "" {
		return nil
	}

	b, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		return fmt.Errorf("decode base64 blob: %w", err)
	}
	*v = b
	return nil
}

// ReadUnion implements [smithy.ShapeDeserializer].
func (d *ShapeDeserializer) ReadUnion(s *smithy.Schema) (*smithy.Schema, error) {
	if err := d.ensureStart(); err != nil {
		return nil, err
	}

	for {
		ok, err := d.nextStart()
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, nil
		}

		member := findMember(s, d.sc.local)
		if member == nil {
			if err := d.skip(); err != nil {
				return nil, err
			}
			continue
		}

		return member, nil
	}
}

// ReadDocument is unimplemented for XML.
func (d *ShapeDeserializer) ReadDocument(_ *smithy.Schema, _ *document.Value) error {
	return fmt.Errorf("Document not supported")
}

func (d *ShapeDeserializer) token() (tokenKind, error) {
	if d.peeked {
		d.peeked = false
		return d.peekedKind, nil
	}

	kind, err := d.sc.next()
	if err != nil {
		return 0, err
	}

	if kind == tokStart {
		d.currAttrs, d.hasStart = d.sc.attrs, true
	}

	return kind, nil
}

// unread puts back the token just returned. Its name and attributes stay valid
// because nothing has been scanned since.
func (d *ShapeDeserializer) unread(kind tokenKind) {
	d.peeked, d.peekedKind = true, kind
}

// chardata returns the text of the current element or attribute as a string that
// may be retained.
func (d *ShapeDeserializer) chardata() (string, error) {
	if d.inAttr {
		d.inAttr = false
		return d.currAttr, nil
	}

	b, err := d.textBytes()
	if err != nil {
		return "", err
	}
	return d.arena.String(b), nil
}

// scratchText is chardata for callers that parse the text right away. The result
// is overwritten by the next read and must not be retained.
func (d *ShapeDeserializer) scratchText() (string, error) {
	if d.inAttr {
		d.inAttr = false
		return d.currAttr, nil
	}

	b, err := d.textBytes()
	if err != nil {
		return "", err
	}
	return serde.UnsafeString(b), nil
}

func (d *ShapeDeserializer) textBytes() ([]byte, error) {
	// a single "inner XML" node can be multiple text tokens so we need to
	// accumulate them
	d.chardataB = d.chardataB[:0]

	for {
		kind, err := d.token()
		if err != nil {
			return nil, err
		}

		switch kind {
		case tokText:
			d.chardataB = append(d.chardataB, d.sc.text...)

		// IMPORTANT: also consumes the closing tag AFTER the chardata, so
		// future ReadWhatevers don't have to think about that
		case tokEnd:
			return d.chardataB, nil

		case tokComment, tokProcInst, tokDirective:
			continue

		default:
			return nil, fmt.Errorf("unexpected token %v", kind)
		}
	}
}

// assumes we already consumed the start element, and handles any peeked tokens
func (d *ShapeDeserializer) skip() error {
	depth := 1
	for depth > 0 {
		kind, err := d.token()
		if err != nil {
			return err
		}

		switch kind {
		case tokStart:
			depth++
		case tokEnd:
			depth--
		}
	}

	return nil
}

// nextStart advances to the next start element, returning false if the current
// element ends first.
func (d *ShapeDeserializer) nextStart() (bool, error) {
	for {
		kind, err := d.token()
		if err != nil {
			return false, err
		}

		switch kind {
		case tokStart:
			return true, nil
		case tokEnd: // ie. the end of the struct/list/map
			return false, nil
		}
	}
}

// make sure we have the start element when we go into a struct/union context
func (d *ShapeDeserializer) ensureStart() error {
	if !d.hasStart {
		if ok, err := d.nextStart(); err != nil {
			return err
		} else if !ok {
			return fmt.Errorf("expected start element")
		}
	}
	return nil
}

func (d *ShapeDeserializer) readInt(bits int) (int64, error) {
	text, err := d.scratchText()
	if err != nil {
		return 0, err
	}

	return strconv.ParseInt(text, 10, bits)
}

func (d *ShapeDeserializer) readFloat() (float64, error) {
	text, err := d.scratchText()
	if err != nil {
		return 0, err
	}

	switch {
	case strings.EqualFold(text, "NaN"):
		return math.NaN(), nil
	case strings.EqualFold(text, "Infinity"):
		return math.Inf(1), nil
	case strings.EqualFold(text, "-Infinity"):
		return math.Inf(-1), nil
	default:
		return strconv.ParseFloat(text, 64)
	}
}

func stripPrefix(name string) string {
	if _, after, ok := strings.Cut(name, ":"); ok {
		return after
	}
	return name
}

// ReadBigInt implements [smithy.ShapeDeserializer].
func (d *ShapeDeserializer) ReadBigInt(_ *smithy.Schema, v **big.Int) error {
	text, err := d.chardata()
	if err != nil {
		return err
	}
	n, err := bignum.ParseInteger([]byte(strings.TrimSpace(text)))
	if err != nil {
		return fmt.Errorf("deserialize bigInteger: %w", err)
	}
	*v = n
	return nil
}

// ReadBigDecimal implements [smithy.ShapeDeserializer].
func (d *ShapeDeserializer) ReadBigDecimal(_ *smithy.Schema, v **smithy.BigDecimal) error {
	text, err := d.chardata()
	if err != nil {
		return err
	}
	dec, err := bignum.ParseDecimal([]byte(strings.TrimSpace(text)))
	if err != nil {
		return fmt.Errorf("deserialize bigDecimal: %w", err)
	}
	*v = &dec
	return nil
}
