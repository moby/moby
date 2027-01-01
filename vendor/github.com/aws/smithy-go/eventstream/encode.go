package eventstream

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/aws/smithy-go/logging"
	"hash/crc32"
	"io"
)

// EncoderOptions is the configuration options for Encoder.
type EncoderOptions struct {
	Logger      logging.Logger
	LogMessages bool
}

// Encoder provides EventStream message encoding.
type Encoder struct {
	options EncoderOptions

	headersBuf *bytes.Buffer
	messageBuf *bytes.Buffer
}

// NewEncoder initializes and returns an Encoder to encode Event Stream
// messages.
func NewEncoder(optFns ...func(*EncoderOptions)) *Encoder {
	o := EncoderOptions{}

	for _, fn := range optFns {
		fn(&o)
	}

	return &Encoder{
		options:    o,
		headersBuf: bytes.NewBuffer(nil),
		messageBuf: bytes.NewBuffer(nil),
	}
}

// Encode encodes a single EventStream message to the io.Writer the Encoder
// was created with. An error is returned if writing the message fails.
func (e *Encoder) Encode(w io.Writer, msg Message) (err error) {
	e.headersBuf.Reset()
	e.messageBuf.Reset()

	var encodeMsgBuf *bytes.Buffer
	if e.options.Logger != nil && e.options.LogMessages {
		encodeMsgBuf = bytes.NewBuffer(nil)
		defer func() {
			logMessageEncode(e.options.Logger, encodeMsgBuf, msg, err)
		}()
	}

	if err = EncodeHeaders(e.headersBuf, msg.Headers); err != nil {
		return err
	}

	if err = validateMessageLen(uint64(e.headersBuf.Len()), uint64(len(msg.Payload))); err != nil {
		return err
	}

	p := messagePrelude{
		Length:     minMsgLen + uint32(e.headersBuf.Len()) + uint32(len(msg.Payload)),
		HeadersLen: uint32(e.headersBuf.Len()),
	}
	if err = p.ValidateLens(); err != nil {
		return err
	}

	e.messageBuf.Grow(int(p.Length))
	b := e.messageBuf.AvailableBuffer()
	b = binary.BigEndian.AppendUint32(b, p.Length)
	b = binary.BigEndian.AppendUint32(b, p.HeadersLen)
	b = binary.BigEndian.AppendUint32(b, crc32.Checksum(b, crc32IEEETable))
	b = append(b, e.headersBuf.Bytes()...)
	b = append(b, msg.Payload...)
	b = binary.BigEndian.AppendUint32(b, crc32.Checksum(b, crc32IEEETable))
	e.messageBuf.Write(b)

	if encodeMsgBuf != nil {
		encodeMsgBuf.Write(b)
	}

	_, err = e.messageBuf.WriteTo(w)

	return err
}

func logMessageEncode(logger logging.Logger, msgBuf *bytes.Buffer, msg Message, encodeErr error) {
	w := bytes.NewBuffer(nil)
	defer func() { logger.Logf(logging.Debug, w.String()) }()

	fmt.Fprintf(w, "Message to encode:\n")
	encoder := json.NewEncoder(w)
	if err := encoder.Encode(msg); err != nil {
		fmt.Fprintf(w, "Failed to get encoded message, %v\n", err)
	}

	if encodeErr != nil {
		fmt.Fprintf(w, "Encode error: %v\n", encodeErr)
		return
	}

	fmt.Fprintf(w, "Raw message:\n%s\n", hex.Dump(msgBuf.Bytes()))
}

// validateMessageLen returns an error if a message with the given headers and
// payload lengths would be longer than maxMsgLen. The sum is computed in 64
// bits so it cannot wrap the way the prelude's 32-bit length field would.
func validateMessageLen(headersLen, payloadLen uint64) error {
	if total := minMsgLen + headersLen + payloadLen; total > maxMsgLen {
		// Convert through a variable: int(maxMsgLen) would fail to compile on
		// 32-bit systems, where the constant overflows int.
		maxLen := uint64(maxMsgLen)
		return LengthError{
			Part: "message",
			Want: int(maxLen),
			Have: int(total),
		}
	}
	return nil
}

// EncodeHeaders writes the header values to the writer encoded in the event
// stream format. Returns an error if a header fails to encode.
func EncodeHeaders(w io.Writer, headers Headers) error {
	buf, _ := w.(*bytes.Buffer)
	for _, h := range headers {
		if len(h.Name) > maxHeaderNameLen {
			return LengthError{
				Part: "header name",
				Want: maxHeaderNameLen, Have: len(h.Name),
				Value: h.Name,
			}
		}
		if buf != nil {
			// append straight into the buffer, avoiding an allocation for each
			// field written through binary.Write
			b, ok, err := appendHeader(buf.AvailableBuffer(), h)
			if err != nil {
				return err
			}
			if ok {
				buf.Write(b)
				continue
			}
		}

		hn := headerName{
			Len: uint8(len(h.Name)),
		}
		copy(hn.Name[:hn.Len], h.Name)
		if err := hn.encode(w); err != nil {
			return err
		}

		if err := h.Value.encode(w); err != nil {
			return err
		}
	}

	return nil
}

// appendHeader appends the encoding of a header whose name length has already
// been checked. It reports false for a value type that it does not know.
func appendHeader(dst []byte, h Header) ([]byte, bool, error) {
	dst = append(dst, uint8(len(h.Name)))
	dst = append(dst, h.Name...)

	switch v := h.Value.(type) {
	case BoolValue:
		dst = append(dst, byte(v.valueType()))
	case Int8Value:
		dst = append(dst, byte(int8ValueType), byte(v))
	case Int16Value:
		dst = binary.BigEndian.AppendUint16(append(dst, byte(int16ValueType)), uint16(v))
	case Int32Value:
		dst = binary.BigEndian.AppendUint32(append(dst, byte(int32ValueType)), uint32(v))
	case Int64Value:
		dst = binary.BigEndian.AppendUint64(append(dst, byte(int64ValueType)), uint64(v))
	case TimestampValue:
		dst = binary.BigEndian.AppendUint64(append(dst, byte(timestampValueType)), uint64(v.epochMilli()))
	case UUIDValue:
		dst = append(append(dst, byte(uuidValueType)), v[:]...)
	case StringValue:
		if len(v) > maxHeaderValueLen {
			return nil, false, LengthError{
				Part: "header value",
				Want: maxHeaderValueLen, Have: len(v),
				Value: string(v),
			}
		}
		dst = binary.BigEndian.AppendUint16(append(dst, byte(stringValueType)), uint16(len(v)))
		dst = append(dst, v...)
	case BytesValue:
		if len(v) > maxHeaderValueLen {
			return nil, false, LengthError{
				Part: "header value",
				Want: maxHeaderValueLen, Have: len(v),
				Value: []byte(v),
			}
		}
		dst = binary.BigEndian.AppendUint16(append(dst, byte(bytesValueType)), uint16(len(v)))
		dst = append(dst, v...)
	default:
		return nil, false, nil
	}

	return dst, true, nil
}

func binaryWriteFields(w io.Writer, order binary.ByteOrder, vs ...any) error {
	for _, v := range vs {
		if err := binary.Write(w, order, v); err != nil {
			return err
		}
	}
	return nil
}
