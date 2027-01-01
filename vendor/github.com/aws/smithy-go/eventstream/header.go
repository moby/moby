package eventstream

import (
	"encoding/binary"
	"fmt"
	"io"
)

// Headers are a collection of EventStream header values.
type Headers []Header

// Header is a single EventStream Key Value header pair.
type Header struct {
	Name  string
	Value Value
}

// Set associates the name with a value. If the header name already exists in
// the Headers the value will be replaced with the new one.
func (hs *Headers) Set(name string, value Value) {
	var i int
	for ; i < len(*hs); i++ {
		if (*hs)[i].Name == name {
			(*hs)[i].Value = value
			return
		}
	}

	*hs = append(*hs, Header{
		Name: name, Value: value,
	})
}

// Get returns the Value associated with the header. Nil is returned if the
// value does not exist.
func (hs Headers) Get(name string) Value {
	for i := range hs {
		if h := hs[i]; h.Name == name {
			return h.Value
		}
	}
	return nil
}

// Del deletes the value in the Headers if it exists.
func (hs *Headers) Del(name string) {
	for i := 0; i < len(*hs); i++ {
		if (*hs)[i].Name == name {
			copy((*hs)[i:], (*hs)[i+1:])
			(*hs) = (*hs)[:len(*hs)-1]
		}
	}
}

// Clone returns a deep copy of the headers
func (hs Headers) Clone() Headers {
	o := make(Headers, 0, len(hs))
	for _, h := range hs {
		o.Set(h.Name, h.Value)
	}
	return o
}

func decodeHeaders(r io.Reader) (Headers, error) {
	hs := Headers{}

	for {
		name, err := decodeHeaderName(r)
		if err != nil {
			if err == io.EOF {
				// EOF while getting header name means no more headers
				break
			}
			return nil, err
		}

		value, err := decodeHeaderValue(r)
		if err != nil {
			return nil, err
		}

		hs.Set(name, value)
	}

	return hs, nil
}

// parseHeaders decodes a whole header block. It reports false if the block is
// not well formed, leaving decodeHeaders to produce the result.
func parseHeaders(b []byte) (Headers, bool) {
	// enough for the headers of a typical event without growing
	hs := make(Headers, 0, 4)

	for len(b) > 0 {
		nameLen := int(b[0])
		if len(b) < 1+nameLen+1 {
			return nil, false
		}
		name := internHeaderName(b[1 : 1+nameLen])
		typ := valueType(b[1+nameLen])
		b = b[1+nameLen+1:]

		var size int
		switch typ {
		case trueValueType, falseValueType:
		case int8ValueType:
			size = 1
		case int16ValueType:
			size = 2
		case int32ValueType:
			size = 4
		case int64ValueType, timestampValueType:
			size = 8
		case uuidValueType:
			size = 16
		case bytesValueType, stringValueType:
			if len(b) < 2 {
				return nil, false
			}
			size = int(binary.BigEndian.Uint16(b))
			b = b[2:]
		default:
			return nil, false
		}
		if len(b) < size {
			return nil, false
		}
		data := b[:size]
		b = b[size:]

		var v Value
		switch typ {
		case trueValueType:
			v = BoolValue(true)
		case falseValueType:
			v = BoolValue(false)
		case int8ValueType:
			v = Int8Value(data[0])
		case int16ValueType:
			v = Int16Value(binary.BigEndian.Uint16(data))
		case int32ValueType:
			v = Int32Value(binary.BigEndian.Uint32(data))
		case int64ValueType:
			v = Int64Value(binary.BigEndian.Uint64(data))
		case timestampValueType:
			v = TimestampValue(timeFromEpochMilli(int64(binary.BigEndian.Uint64(data))))
		case uuidValueType:
			v = UUIDValue(data)
		case bytesValueType:
			v = BytesValue(append(make([]byte, 0, len(data)), data...))
		case stringValueType:
			v = internStringValue(data)
		}

		hs.Set(name, v)
	}

	return hs, true
}

// internHeaderName returns the header name, without allocating for the names
// that event stream messages commonly carry.
func internHeaderName(b []byte) string {
	switch string(b) {
	case EventTypeHeader:
		return EventTypeHeader
	case MessageTypeHeader:
		return MessageTypeHeader
	case ContentTypeHeader:
		return ContentTypeHeader
	case ExceptionTypeHeader:
		return ExceptionTypeHeader
	}
	return string(b)
}

// Values that most messages carry, converted to Value once.
var (
	eventMessageValue Value = StringValue(EventMessageType)
	jsonContentValue  Value = StringValue("application/json")
	cborContentValue  Value = StringValue("application/cbor")
	octetContentValue Value = StringValue("application/octet-stream")
)

func internStringValue(b []byte) Value {
	switch string(b) {
	case EventMessageType:
		return eventMessageValue
	case "application/json":
		return jsonContentValue
	case "application/cbor":
		return cborContentValue
	case "application/octet-stream":
		return octetContentValue
	}
	return StringValue(b)
}

func decodeHeaderName(r io.Reader) (string, error) {
	var n headerName

	var err error
	n.Len, err = decodeUint8(r)
	if err != nil {
		return "", err
	}

	name := n.Name[:n.Len]
	if _, err := io.ReadFull(r, name); err != nil {
		return "", err
	}

	return string(name), nil
}

func decodeHeaderValue(r io.Reader) (Value, error) {
	var raw rawValue

	typ, err := decodeUint8(r)
	if err != nil {
		return nil, err
	}
	raw.Type = valueType(typ)

	var v Value

	switch raw.Type {
	case trueValueType:
		v = BoolValue(true)
	case falseValueType:
		v = BoolValue(false)
	case int8ValueType:
		var tv Int8Value
		err = tv.decode(r)
		v = tv
	case int16ValueType:
		var tv Int16Value
		err = tv.decode(r)
		v = tv
	case int32ValueType:
		var tv Int32Value
		err = tv.decode(r)
		v = tv
	case int64ValueType:
		var tv Int64Value
		err = tv.decode(r)
		v = tv
	case bytesValueType:
		var tv BytesValue
		err = tv.decode(r)
		v = tv
	case stringValueType:
		var tv StringValue
		err = tv.decode(r)
		v = tv
	case timestampValueType:
		var tv TimestampValue
		err = tv.decode(r)
		v = tv
	case uuidValueType:
		var tv UUIDValue
		err = tv.decode(r)
		v = tv
	default:
		return nil, fmt.Errorf("unable to decode header of unknown value type %d", raw.Type)
	}

	// Error could be EOF, let caller deal with it
	return v, err
}

const maxHeaderNameLen = 255

type headerName struct {
	Len  uint8
	Name [maxHeaderNameLen]byte
}

func (v headerName) encode(w io.Writer) error {
	if err := binary.Write(w, binary.BigEndian, v.Len); err != nil {
		return err
	}

	_, err := w.Write(v.Name[:v.Len])
	return err
}
