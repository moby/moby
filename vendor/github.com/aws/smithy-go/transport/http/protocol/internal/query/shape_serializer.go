package query

import (
	"encoding/base64"
	"fmt"
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"sync"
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
	ctxKindList ctxKind = iota
	ctxKindMap
	ctxKindMapValue
	ctxKindStruct

	ctxKindNone ctxKind = 0xff
)

type serCtx struct {
	kind      ctxKind
	flattened bool
	prefix    string // popped back onto s.currPrefix as you pop out the stack

	listIndex  int
	listPrefix string

	mapIndex     int
	mapKeyName   string
	mapValueName string
	entryBase    int // where this map's entries begin in s.entries
}

// ShapeSerializer serializes Smithy shapes to the AWS query string format.
type ShapeSerializer struct {
	opts ShapeSerializerOptions

	values     []kv // in write order, sorted by Bytes
	stack      serde.Stack[serCtx]
	currPrefix string // runs as values are written e.g. for list

	// text backs the keys and numbers built while serializing, so that they do
	// not each take an allocation. Strings in values and entries alias it, so
	// it is only overwritten once those have been cleared.
	text    []byte
	scratch []byte

	// entries of the maps that are open, innermost last
	entries []mapEntry

	// err is the first error hit while writing a value. It does not stop
	// further writes.
	err error
}

// mapEntry records where the values of a map entry begin. An entry is written
// with its index in write order, and renumbered in key order on CloseMap.
type mapEntry struct {
	prefix     string
	key        string
	index      int
	start, end int // range of values
}

type kv struct {
	k, v string
}

// ShapeSerializerOptions configures a ShapeSerializer.
type ShapeSerializerOptions struct {
	// Adjusts serialization for the ec2Query protocol:
	//  - Member names resolve via @ec2QueryName, then @xmlName
	//    capitalized, then member name capitalized (instead of @xmlName
	//    or member name as-is).
	//  - All lists serialize as flat regardless of @xmlFlattened.
	//  - Empty lists are omitted (instead of emitting a "Key=" sentinel).
	EC2Mode bool
}

var _ smithy.ShapeSerializer = (*ShapeSerializer)(nil)

// NewShapeSerializer returns a new ShapeSerializer.
func NewShapeSerializer(action, version string, opts ...func(*ShapeSerializerOptions)) *ShapeSerializer {
	o := ShapeSerializerOptions{}
	for _, fn := range opts {
		fn(&o)
	}
	s := serPool.Get().(*ShapeSerializer)
	s.opts = o
	s.values = append(s.values, kv{"Action", action}, kv{"Version", version})
	return s
}

var serPool = sync.Pool{
	New: func() any {
		return &ShapeSerializer{
			values: make([]kv, 0, 16),
			stack:  serde.NewStack[serCtx](),
		}
	},
}

// limits on what a pooled serializer holds on to
const (
	maxPooledText   = 64 << 10
	maxPooledValues = 2048
)

// Close returns the serializer to a pool. It must not be used afterwards. The
// bytes returned by Bytes remain valid.
func (s *ShapeSerializer) Close() {
	if cap(s.text) > maxPooledText || cap(s.scratch) > maxPooledText ||
		cap(s.values) > maxPooledValues || cap(s.entries) > maxPooledValues {
		return
	}

	// drop references to the caller's strings
	clear(s.values[:cap(s.values)])
	clear(s.entries[:cap(s.entries)])
	s.values, s.entries = s.values[:0], s.entries[:0]
	s.text, s.scratch = s.text[:0], s.scratch[:0]
	s.stack.Reset()
	s.currPrefix, s.err = "", nil
	serPool.Put(s)
}

// Bytes returns the encoded query string as bytes.
func (s *ShapeSerializer) Bytes() []byte {
	// pairs are ordered by key, and values of the same key stay in write order
	slices.SortStableFunc(s.values, func(a, b kv) int {
		return strings.Compare(a.k, b.k)
	})

	var size int
	for _, p := range s.values {
		size += escapedLen(p.k) + escapedLen(p.v) + len("=&")
	}

	buf := make([]byte, 0, size)
	for i, p := range s.values {
		if i > 0 {
			buf = append(buf, '&')
		}
		buf = appendQueryEscape(buf, p.k)
		buf = append(buf, '=')
		buf = appendQueryEscape(buf, p.v)
	}
	return buf
}

// unreserved marks the bytes that a query string carries as they are.
var unreserved = func() (t [256]bool) {
	for _, c := range []byte("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_.~") {
		t[c] = true
	}
	return t
}()

func escapedLen(s string) int {
	n := len(s)
	for i := 0; i < len(s); i++ {
		if c := s[i]; c != ' ' && !unreserved[c] {
			n += 2
		}
	}
	return n
}

// appendQueryEscape appends s escaped as [net/url.QueryEscape] would.
func appendQueryEscape(dst []byte, s string) []byte {
	const hex = "0123456789ABCDEF"
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case unreserved[c]:
			dst = append(dst, c)
		case c == ' ':
			dst = append(dst, '+')
		default:
			dst = append(dst, '%', hex[c>>4], hex[c&0x0f])
		}
	}
	return dst
}

// built returns the text appended to s.text since it had the length start.
// Appending more never changes strings already returned.
func (s *ShapeSerializer) built(start int) string {
	return serde.UnsafeString(s.text[start:])
}

// room returns where the next piece of text, of at most n bytes, starts. A full
// buffer is replaced rather than grown: the strings already built keep the old
// one alive, so copying its contents would gain nothing.
func (s *ShapeSerializer) room(n int) int {
	if cap(s.text)-len(s.text) < n {
		s.text = make([]byte, 0, max(n, min(2*cap(s.text), maxPooledText), 512))
	}
	return len(s.text)
}

// writeScratch writes the value held in s.scratch.
func (s *ShapeSerializer) writeScratch(schema *smithy.Schema) {
	key := s.resolveKey(schema)
	start := s.room(len(s.scratch))
	s.text = append(s.text, s.scratch...)
	s.writeValue(key, s.built(start))
}

// join returns prefix.name
func (s *ShapeSerializer) join(prefix, name string) string {
	start := s.room(len(prefix) + 1 + len(name))
	s.text = append(append(append(s.text, prefix...), '.'), name...)
	return s.built(start)
}

// joinIndex returns prefix.index
func (s *ShapeSerializer) joinIndex(prefix string, index int) string {
	start := s.room(len(prefix) + len(".") + 20) // 20 digits fit any int64
	s.text = append(append(s.text, prefix...), '.')
	s.text = strconv.AppendInt(s.text, int64(index), 10)
	return s.built(start)
}

func (s *ShapeSerializer) top() ctxKind {
	t := s.stack.Top()
	if t == nil {
		return ctxKindNone
	}
	return t.kind
}

func (s *ShapeSerializer) memberName(schema *smithy.Schema) string {
	if schema.MemberName() == "" {
		return ""
	}

	if s.opts.EC2Mode {
		return ec2MemberName(schema)
	}
	if xn, ok := smithy.SchemaDirectTrait[*traits.XMLName](schema); ok {
		return xn.Name
	}
	return schema.MemberName()
}

func (s *ShapeSerializer) appendMemberPrefix(schema *smithy.Schema) {
	name := s.memberName(schema)
	if name == "" {
		return
	}
	if s.currPrefix != "" {
		s.currPrefix = s.join(s.currPrefix, name)
	} else {
		s.currPrefix = name
	}
}

// nexus point (alongside writeValue) through which basically every write flows
// to handle putting the appropriate prefix in place
func (s *ShapeSerializer) resolveKey(schema *smithy.Schema) string {
	switch s.top() {
	case ctxKindMapValue:
		valPrefix := s.consumeMapValue()
		return valPrefix
	case ctxKindList:
		ctx := s.stack.Top()
		ctx.listIndex++
		return s.joinIndex(s.currPrefix, ctx.listIndex)
	default:
		name := s.memberName(schema)
		if name == "" {
			return s.currPrefix
		}
		if s.currPrefix == "" {
			return name
		}
		return s.join(s.currPrefix, name)
	}
}

func (s *ShapeSerializer) writeValue(key, value string) {
	s.values = append(s.values, kv{k: key, v: value})
}

// WriteBool implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteBool(schema *smithy.Schema, v bool) {
	if v {
		s.writeValue(s.resolveKey(schema), "true")
	} else {
		s.writeValue(s.resolveKey(schema), "false")
	}
}

// WriteInt8 implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteInt8(schema *smithy.Schema, v int8) { writeInt(s, schema, v) }

// WriteInt16 implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteInt16(schema *smithy.Schema, v int16) { writeInt(s, schema, v) }

// WriteInt32 implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteInt32(schema *smithy.Schema, v int32) { writeInt(s, schema, v) }

// WriteInt64 implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteInt64(schema *smithy.Schema, v int64) { writeInt(s, schema, v) }

// WriteFloat32 implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteFloat32(schema *smithy.Schema, v float32) { writeFloat(s, schema, v) }

// WriteFloat64 implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteFloat64(schema *smithy.Schema, v float64) { writeFloat(s, schema, v) }

func writeInt[T int8 | int16 | int32 | int64](s *ShapeSerializer, schema *smithy.Schema, v T) {
	s.scratch = strconv.AppendInt(s.scratch[:0], int64(v), 10)
	s.writeScratch(schema)
}

func writeFloat[T float32 | float64](s *ShapeSerializer, schema *smithy.Schema, v T) {
	s.scratch = appendFloat(s.scratch[:0], float64(v))
	s.writeScratch(schema)
}

func appendFloat(dst []byte, v float64) []byte {
	switch {
	case math.IsInf(v, 1):
		return append(dst, "Infinity"...)
	case math.IsInf(v, -1):
		return append(dst, "-Infinity"...)
	case math.IsNaN(v):
		return append(dst, "NaN"...)
	default:
		return strconv.AppendFloat(dst, v, 'f', -1, 64)
	}
}

// WriteString implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteString(schema *smithy.Schema, v string) {
	s.writeValue(s.resolveKey(schema), v)
}

// WriteBlob implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteBlob(schema *smithy.Schema, v []byte) {
	if v == nil {
		s.WriteNil(schema)
		return
	}

	s.scratch = base64.StdEncoding.AppendEncode(s.scratch[:0], v)
	s.writeScratch(schema)
}

// WriteTime implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteTime(schema *smithy.Schema, v time.Time) {
	format := "date-time"
	if t, ok := smithy.SchemaTrait[*traits.TimestampFormat](schema); ok {
		format = t.Format
	}

	switch format {
	case "http-date":
		s.scratch = serde.AppendHTTPDate(s.scratch[:0], v)
	case "epoch-seconds":
		s.scratch = strconv.AppendFloat(s.scratch[:0], smithytime.FormatEpochSeconds(v), 'f', -1, 64)
	default:
		s.scratch = serde.AppendDateTime(s.scratch[:0], v)
	}

	s.writeScratch(schema)
}

// WriteStruct implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteStruct(schema *smithy.Schema) {
	saved := s.currPrefix
	switch s.top() {
	case ctxKindMapValue:
		valPrefix := s.consumeMapValue()
		s.currPrefix, saved = valPrefix, s.currPrefix
	case ctxKindList:
		ctx := s.stack.Top()
		ctx.listIndex++
		s.currPrefix = s.joinIndex(s.currPrefix, ctx.listIndex)
	default:
		s.appendMemberPrefix(schema)
	}

	s.stack.Push(serCtx{kind: ctxKindStruct, prefix: saved})
}

// CloseStruct implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) CloseStruct() {
	ctx := s.stack.Pop()
	s.currPrefix = ctx.prefix
}

// WriteUnion implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteUnion(schema, variant *smithy.Schema) {
	saved := s.currPrefix
	switch s.top() {
	case ctxKindMapValue:
		valPrefix := s.consumeMapValue()
		s.currPrefix, saved = valPrefix, s.currPrefix
	case ctxKindList:
		ctx := s.stack.Top()
		ctx.listIndex++
		s.currPrefix = s.joinIndex(s.currPrefix, ctx.listIndex)
	default:
		s.appendMemberPrefix(schema)
	}

	s.stack.Push(serCtx{kind: ctxKindNone, prefix: saved})
}

// CloseUnion implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) CloseUnion() {
	ctx := s.stack.Pop()
	s.currPrefix = ctx.prefix
}

// WriteNil implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteNil(_ *smithy.Schema) {
	if s.top() == ctxKindMapValue {
		s.consumeMapValue()
	}
}

// enterContainer handles the prefix setup common to WriteList and WriteMap.
// It returns the prefix to save for restoration on close.
func (s *ShapeSerializer) enterContainer(schema *smithy.Schema) string {
	saved := s.currPrefix
	switch s.top() {
	case ctxKindMapValue:
		// WriteKey set s.prefix to the value path and pushed ctxMapValue
		// with the map prefix. Pop ctxMapValue and use its saved prefix
		// as the restore point — s.prefix (the value path) is already
		// the correct working prefix.
		ctx := s.stack.Pop()
		saved = ctx.prefix
		return saved
	case ctxKindList:
		ctx := s.stack.Top()
		ctx.listIndex++
		s.currPrefix = s.joinIndex(s.currPrefix, ctx.listIndex)
		return saved
	}

	s.appendMemberPrefix(schema)
	return saved
}

// WriteList implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteList(schema *smithy.Schema) {
	saved := s.enterContainer(schema)

	_, flattened := smithy.SchemaTrait[*traits.XMLFlattened](schema)
	flattened = flattened || s.opts.EC2Mode

	listPrefix := s.currPrefix
	if !flattened {
		locName := "member"
		if schema != nil {
			if lm := schema.ListMember(); lm != nil {
				if xn, ok := smithy.SchemaDirectTrait[*traits.XMLName](lm); ok {
					locName = xn.Name
				}
			}
		}
		s.currPrefix = s.join(s.currPrefix, locName)
	}

	s.stack.Push(serCtx{
		kind:       ctxKindList,
		flattened:  flattened,
		prefix:     saved,
		listPrefix: listPrefix,
	})
}

// CloseList implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) CloseList() {
	if s.top() != ctxKindList {
		return
	}

	ctx := s.stack.Pop()
	if ctx.listIndex == 0 && !s.opts.EC2Mode {
		s.writeValue(ctx.listPrefix, "")
	}

	s.currPrefix = ctx.prefix
}

// WriteMap implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteMap(schema *smithy.Schema) {
	saved := s.enterContainer(schema)

	_, flattened := smithy.SchemaTrait[*traits.XMLFlattened](schema)
	if !flattened {
		s.currPrefix = s.join(s.currPrefix, "entry")
	}

	keyLoc, valLoc := "key", "value"
	if schema != nil {
		if mk := schema.MapKey(); mk != nil {
			if xn, ok := smithy.SchemaDirectTrait[*traits.XMLName](mk); ok {
				keyLoc = xn.Name
			}
		}
		if mv := schema.MapValue(); mv != nil {
			if xn, ok := smithy.SchemaDirectTrait[*traits.XMLName](mv); ok {
				valLoc = xn.Name
			}
		}
	}

	s.stack.Push(serCtx{
		kind:         ctxKindMap,
		flattened:    flattened,
		prefix:       saved,
		mapKeyName:   keyLoc,
		mapValueName: valLoc,
		entryBase:    len(s.entries),
	})
}

// WriteKey implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) WriteKey(_ *smithy.Schema, key string) {
	ctx := s.stack.Top()
	ctx.mapIndex++

	prefix := s.joinIndex(s.currPrefix, ctx.mapIndex)
	s.entries = append(s.entries, mapEntry{
		prefix: prefix,
		key:    key,
		index:  ctx.mapIndex,
		start:  len(s.values),
	})

	s.writeValue(s.join(prefix, ctx.mapKeyName), key)

	// Push ctxMapValue with the current prefix so the next value write can
	// restore it. Set s.prefix to the value path.
	s.stack.Push(serCtx{kind: ctxKindMapValue, prefix: s.currPrefix})
	s.currPrefix = s.join(prefix, ctx.mapValueName)
}

// CloseMap implements [smithy.ShapeSerializer].
func (s *ShapeSerializer) CloseMap() {
	if s.top() != ctxKindMap {
		return
	}

	ctx := s.stack.Pop()

	entries := s.entries[ctx.entryBase:]
	for i := range entries {
		if i+1 < len(entries) {
			entries[i].end = entries[i+1].start
		} else {
			entries[i].end = len(s.values)
		}
	}

	// Sort entries by map key for deterministic output.
	slices.SortFunc(entries, func(a, b mapEntry) int {
		return strings.Compare(a.key, b.key)
	})

	// Renumber the entries whose position changed.
	for i, entry := range entries {
		if entry.index == i+1 {
			continue
		}
		newPrefix := s.joinIndex(s.currPrefix, i+1)
		for j := entry.start; j < entry.end; j++ {
			suffix := strings.TrimPrefix(s.values[j].k, entry.prefix)
			start := s.room(len(newPrefix) + len(suffix))
			s.text = append(append(s.text, newPrefix...), suffix...)
			s.values[j].k = s.built(start)
		}
	}

	s.entries = s.entries[:ctx.entryBase]
	s.currPrefix = ctx.prefix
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
// Query protocols carry a bigInteger as its decimal text representation, the
// same as integer and long.
func (s *ShapeSerializer) WriteBigInt(schema *smithy.Schema, v *big.Int) {
	if v == nil {
		s.WriteNil(schema)
		return
	}
	text, err := bignum.AppendInteger(s.scratch[:0], v)
	if err != nil {
		s.setErr(fmt.Errorf("serialize bigInteger: %w", err))
		return
	}
	s.scratch = text
	s.writeScratch(schema)
}

// WriteBigDecimal implements [smithy.ShapeSerializer].
//
// Query protocols carry a bigDecimal as its decimal text representation, the
// same as float and double. The text keeps the scale of the value and uses
// exponent notation where plain notation could not.
func (s *ShapeSerializer) WriteBigDecimal(schema *smithy.Schema, v *smithy.BigDecimal) {
	if v == nil {
		s.WriteNil(schema)
		return
	}
	text, err := bignum.FormatDecimal(*v)
	if err != nil {
		s.setErr(fmt.Errorf("serialize bigDecimal: %w", err))
		return
	}
	s.writeValue(s.resolveKey(schema), string(text))
}

// WriteDocument is unimplemented.
func (s *ShapeSerializer) WriteDocument(_ *smithy.Schema, _ document.Value) {
	panic("query: Document not supported")
}

func (s *ShapeSerializer) consumeMapValue() string {
	ctx := s.stack.Pop()
	valPrefix := s.currPrefix
	s.currPrefix = ctx.prefix
	return valPrefix
}

func ec2MemberName(schema *smithy.Schema) string {
	if t, ok := smithy.SchemaTrait[*traits.EC2QueryName](schema); ok {
		return t.Name
	}
	if xn, ok := smithy.SchemaDirectTrait[*traits.XMLName](schema); ok {
		return capitalize(xn.Name)
	}
	return capitalize(schema.MemberName())
}

func capitalize(s string) string {
	if s == "" || s[0] >= 'A' && s[0] <= 'Z' {
		return s
	}

	return string(s[0]-'a'+'A') + s[1:]
}
