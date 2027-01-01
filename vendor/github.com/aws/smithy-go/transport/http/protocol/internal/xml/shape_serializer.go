package xml

import (
	"encoding/base64"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"sync"
	"time"

	"github.com/aws/smithy-go"
	"github.com/aws/smithy-go/document"
	"github.com/aws/smithy-go/encoding"
	"github.com/aws/smithy-go/internal/bignum"
	"github.com/aws/smithy-go/internal/serde"
	smithytime "github.com/aws/smithy-go/time"
	"github.com/aws/smithy-go/traits"
)

type serCtx struct {
	kind   ctxKind
	schema *smithy.Schema
	flat   bool

	wrapperName string // open/close ename for struct and NON-flat list/map
	itemName    string // per-item element name for list items and map _entries_
	inMapEntry  bool

	// @xmlAttribute members may be written in any order, so for structs we
	// keep the offset of the '>' of the start tag and insert them there
	attrAt int
}

// ShapeSerializer implements marshaling of Smithy shapes to XML.
type ShapeSerializer struct {
	// num holds number text while it is formatted
	num []byte

	w writer

	stack serde.Stack[serCtx]

	opts ShapeSerializerOptions

	// err is the first error hit while writing a value. It does not stop
	// further writes.
	err error
}

// ShapeSerializerOptions configures ShapeSerializer.
type ShapeSerializerOptions struct {
	RootNamespaceURI    string
	RootNamespacePrefix string
}

var _ smithy.ShapeSerializer = (*ShapeSerializer)(nil)

// maxCacheableBuf bounds what a pooled serializer retains. It matches the bound
// on pooled response buffers.
const maxCacheableBuf = 64 * 1024

var serPool = sync.Pool{
	New: func() any {
		return &ShapeSerializer{
			w:     writer{buf: make([]byte, 0, 1024)},
			stack: serde.NewStack[serCtx](),
		}
	},
}

// NewShapeSerializer creates a new ShapeSerializer.
func NewShapeSerializer(opts ...func(*ShapeSerializerOptions)) *ShapeSerializer {
	s := serPool.Get().(*ShapeSerializer)
	s.w.buf = s.w.buf[:0]
	s.stack.Reset()
	s.err = nil
	s.opts = ShapeSerializerOptions{}
	for _, fn := range opts {
		fn(&s.opts)
	}
	return s
}

// Close returns the serializer to the pool for reuse. The serializer must not be
// used afterwards. Slices returned by Bytes remain valid.
func (s *ShapeSerializer) Close() {
	if cap(s.w.buf) > maxCacheableBuf {
		return
	}
	s.stack.Reset()
	s.err = nil
	serPool.Put(s)
}

// Bytes returns a copy of the serialized XML bytes, safe to retain after Close.
func (s *ShapeSerializer) Bytes() []byte {
	return append([]byte(nil), s.w.buf...)
}

// WriteInt8 implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteInt8(schema *smithy.Schema, v int8) {
	s.writeInt(schema, int64(v))
}

// WriteInt16 implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteInt16(schema *smithy.Schema, v int16) {
	s.writeInt(schema, int64(v))
}

// WriteInt32 implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteInt32(schema *smithy.Schema, v int32) {
	s.writeInt(schema, int64(v))
}

// WriteInt64 implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteInt64(schema *smithy.Schema, v int64) {
	s.writeInt(schema, v)
}

func (s *ShapeSerializer) writeInt(schema *smithy.Schema, v int64) {
	s.writePlain(schema, func(b []byte) []byte { return strconv.AppendInt(b, v, 10) })
}

// writePlain writes a value whose text never needs escaping as element content,
// appending it straight to the output.
func (s *ShapeSerializer) writePlain(schema *smithy.Schema, appendValue func([]byte) []byte) {
	if isAttribute(schema) && s.bufferAttribute(schema, string(appendValue(nil))) {
		return
	}

	name := s.ctxEname(schema)
	s.w.writeStart(name, s.xmlns(schema))
	s.w.buf = appendValue(s.w.buf)
	s.w.writeEnd(name)
}

// WriteFloat32 implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteFloat32(schema *smithy.Schema, v float32) {
	s.writePlain(schema, func(b []byte) []byte { return appendFloat(b, float64(v), 32) })
}

// WriteFloat64 implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteFloat64(schema *smithy.Schema, v float64) {
	s.writePlain(schema, func(b []byte) []byte { return appendFloat(b, v, 64) })
}

// WriteBool implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteBool(schema *smithy.Schema, v bool) {
	s.writePlain(schema, func(b []byte) []byte { return strconv.AppendBool(b, v) })
}

// WriteString implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteString(schema *smithy.Schema, v string) {
	s.writeScalar(schema, v)
}

// SerializationError returns the first error hit while writing a value, such
// as a number with too many digits. The value that failed is not written.
func (s *ShapeSerializer) SerializationError() error {
	return s.err
}

func (s *ShapeSerializer) setErr(err error) {
	if s.err == nil {
		s.err = err
	}
}

// WriteBigInt implements [smithy.ShapeSerializer].
//
// XML-based protocols carry a bigInteger as its decimal text representation
// inside the element, the same as integer and long.
func (s *ShapeSerializer) WriteBigInt(schema *smithy.Schema, v *big.Int) {
	if v == nil {
		return
	}
	text, err := bignum.AppendInteger(s.num[:0], v)
	if err != nil {
		s.setErr(fmt.Errorf("serialize bigInteger: %w", err))
		return
	}
	s.num = text
	// the text is copied into the document before num is used again
	s.writeScalar(schema, serde.UnsafeString(text))
}

// WriteBigDecimal implements [smithy.ShapeSerializer].
//
// XML-based protocols carry a bigDecimal as its decimal text representation
// inside the element, the same as float and double. The text keeps the scale of the value and uses
// exponent notation where plain notation could not.
func (s *ShapeSerializer) WriteBigDecimal(schema *smithy.Schema, v *smithy.BigDecimal) {
	if v == nil {
		return
	}
	text, err := bignum.FormatDecimal(*v)
	if err != nil {
		s.setErr(fmt.Errorf("serialize bigDecimal: %w", err))
		return
	}
	s.writeScalar(schema, string(text))
}

// WriteBlob implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteBlob(schema *smithy.Schema, v []byte) {
	if v == nil {
		return
	}
	s.writePlain(schema, func(b []byte) []byte { return base64.StdEncoding.AppendEncode(b, v) })
}

// WriteTime implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteTime(schema *smithy.Schema, v time.Time) {
	format := "date-time"
	if t, ok := smithy.SchemaTrait[*traits.TimestampFormat](schema); ok {
		format = t.Format
	}

	switch format {
	case "http-date":
		s.writePlain(schema, func(b []byte) []byte { return serde.AppendHTTPDate(b, v) })
	case "epoch-seconds":
		s.writePlain(schema, func(b []byte) []byte {
			return strconv.AppendFloat(b, smithytime.FormatEpochSeconds(v), 'f', -1, 64)
		})
	default:
		s.writePlain(schema, func(b []byte) []byte { return serde.AppendDateTime(b, v) })
	}
}

// WriteStruct implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteStruct(schema *smithy.Schema) {
	name := s.structEname(schema)

	// @xmlNamespace on a target structure does NOT propagate through member
	// references (the spec says nothing about inheritance, and the protocol
	// tests confirm: XmlNamespaceNested has @xmlNamespace but the <nested>
	// element does not get it). The exception is @httpPayload, where the
	// member and its target represent the same XML element.

	var ns *traits.XMLNamespace
	if isPayload(schema) {
		ns, _ = smithy.SchemaTrait[*traits.XMLNamespace](schema)
	} else {
		ns, _ = smithy.SchemaDirectTrait[*traits.XMLNamespace](schema)
	}

	// special case for the root struct where the service set a namespace
	if ns == nil && s.stack.Len() == 0 && s.opts.RootNamespaceURI != "" {
		ns = &traits.XMLNamespace{
			URI:    s.opts.RootNamespaceURI,
			Prefix: s.opts.RootNamespacePrefix,
		}
	}

	s.w.writeStart(name, ns)
	s.stack.Push(serCtx{
		kind:        ctxKindStruct,
		wrapperName: name,
		schema:      schema,
		attrAt:      len(s.w.buf) - 1,
	})
}

// CloseStruct implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) CloseStruct() {
	ctx := s.stack.Pop()
	s.w.writeEnd(ctx.wrapperName)
}

// WriteUnion implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteUnion(schema, variant *smithy.Schema) {
	name := s.structEname(schema)
	ns := s.xmlns(schema)
	if isPayload(schema) {
		ns, _ = smithy.SchemaTrait[*traits.XMLNamespace](schema)
		if ns == nil && s.stack.Len() == 0 && s.opts.RootNamespaceURI != "" {
			ns = &traits.XMLNamespace{
				URI:    s.opts.RootNamespaceURI,
				Prefix: s.opts.RootNamespacePrefix,
			}
		}
	}
	s.w.writeStart(name, ns)

	// the variant must not resolve its element name from an enclosing list or
	// map, which would name it as another item
	s.stack.Push(serCtx{
		kind:        ctxKindUnion,
		wrapperName: name,
		schema:      schema,
	})
}

// CloseUnion implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) CloseUnion() {
	ctx := s.stack.Pop()
	s.w.writeEnd(ctx.wrapperName)
}

// WriteNil implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteNil(schema *smithy.Schema) {
}

// WriteList implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteList(schema *smithy.Schema) {
	_, flat := smithy.SchemaTrait[*traits.XMLFlattened](schema)

	ename := s.ctxEname(schema)
	iname := ename
	if !flat {
		ns, _ := smithy.SchemaDirectTrait[*traits.XMLNamespace](schema)
		s.w.writeStart(ename, ns)
		iname = s.ename(schema.ListMember())
	} else {
		ename = ""
	}

	s.stack.Push(serCtx{
		kind:        ctxKindList,
		wrapperName: ename,
		itemName:    iname,
		schema:      schema,
		flat:        flat,
	})
}

// CloseList implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) CloseList() {
	ctx := s.stack.Pop()
	if !ctx.flat {
		s.w.writeEnd(ctx.wrapperName)
	}
}

// WriteMap implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteMap(schema *smithy.Schema) {
	_, flattened := smithy.SchemaTrait[*traits.XMLFlattened](schema)

	wrapperName := s.ctxEname(schema)
	itemName := "entry"
	if flattened {
		itemName = wrapperName
		wrapperName = ""
	} else {
		ns, _ := smithy.SchemaDirectTrait[*traits.XMLNamespace](schema)
		s.w.writeStart(wrapperName, ns)
	}

	s.stack.Push(serCtx{
		kind:        ctxKindMap,
		wrapperName: wrapperName,
		itemName:    itemName,
		schema:      schema,
		flat:        flattened,
	})
}

// WriteKey implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteKey(schema *smithy.Schema, k string) {
	top := s.stack.Top()
	if top == nil || top.kind != ctxKindMap {
		return
	}

	if top.inMapEntry {
		s.w.writeEnd(top.itemName)
		top.inMapEntry = false
	}

	// a flattened map has no wrapper, so each entry carries the namespace of
	// the member holding the map
	var entryNS *traits.XMLNamespace
	if top.flat {
		entryNS, _ = smithy.SchemaDirectTrait[*traits.XMLNamespace](top.schema)
	}
	s.w.writeStart(top.itemName, entryNS)

	keyName := s.ename(schema)
	ns, _ := smithy.SchemaDirectTrait[*traits.XMLNamespace](top.schema.MapKey())
	s.w.writeStart(keyName, ns)
	s.w.writeChardata(k)
	s.w.writeEnd(keyName)

	top.inMapEntry = true
}

// CloseMap implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) CloseMap() {
	ctx := s.stack.Pop()

	if ctx.inMapEntry {
		s.w.writeEnd(ctx.itemName)
	}

	if ctx.wrapperName != "" {
		s.w.writeEnd(ctx.wrapperName)
	}
}

// WriteDocument is unimplemented for XML.
func (s *ShapeSerializer) WriteDocument(schema *smithy.Schema, v document.Value) {
	panic("WriteDocument not supported for XML")
}

func (s *ShapeSerializer) writeScalar(schema *smithy.Schema, v string) {
	if s.bufferAttribute(schema, v) {
		return
	}

	name := s.ctxEname(schema)
	s.w.writeStart(name, s.xmlns(schema))
	s.w.writeChardata(v)
	s.w.writeEnd(name)
}

func (s *ShapeSerializer) bufferAttribute(schema *smithy.Schema, v string) bool {
	if !isAttribute(schema) {
		return false
	}

	top := s.stack.Top()
	if top == nil || top.kind != ctxKindStruct {
		return false
	}

	top.attrAt = s.w.insertAttr(top.attrAt, s.ename(schema), v)
	return true
}

func isAttribute(schema *smithy.Schema) bool {
	_, ok := smithy.SchemaTrait[*traits.XMLAttribute](schema)
	return ok
}

func appendFloat(dst []byte, v float64, bits int) []byte {
	switch {
	case math.IsNaN(v):
		return append(dst, "NaN"...)
	case math.IsInf(v, 1):
		return append(dst, "Infinity"...)
	case math.IsInf(v, -1):
		return append(dst, "-Infinity"...)
	}
	return encoding.EncodeFloat(dst, v, bits)
}

func isPayload(schema *smithy.Schema) bool {
	_, ok := smithy.SchemaTrait[*traits.HTTPPayload](schema)
	return ok
}
