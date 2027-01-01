package eventstream

import (
	"bytes"
	"fmt"
	"io"
	"sync"

	"github.com/aws/smithy-go"
	"github.com/aws/smithy-go/eventstream"
	"github.com/aws/smithy-go/internal/serde"
	"github.com/aws/smithy-go/traits"
)

// Codec orchestrates event stream message serde for protocols that use the
// standard event stream binary framing.
// Framing encoders and decoding buffers are local to each call because a codec
// is shared by concurrent event streams on the same client.
type Codec struct {
	Serializer   func() smithy.ShapeSerializer
	Deserializer func([]byte) smithy.ShapeDeserializer
	ContentType  string

	// Protocol-specific hook to retrieve error information from some payload.
	ErrorInfo func(payload []byte) (code, message string, err error)
}

// Encoders are pooled for their framing buffers, which are otherwise as large as
// the message and allocated for every one.
var encoders = sync.Pool{
	New: func() any { return eventstream.NewEncoder() },
}

// decoder is shared by all streams: a Decoder holds only its options, which
// Decode does not change.
var decoder = eventstream.NewDecoder()

// maxPooledMessage bounds the buffers that a pooled encoder retains. The
// encoder keeps both the encoded headers and the whole message, so the bound
// applies to headers and payload together.
const maxPooledMessage = 64 * 1024

func encodeMessage(w io.Writer, msg eventstream.Message) error {
	enc := encoders.Get().(*eventstream.Encoder)
	if poolable(msg) {
		defer encoders.Put(enc)
	}
	return enc.Encode(w, msg)
}

// poolable reports whether an encoder that encoded msg may be returned to the
// pool. It bounds the encoded size of the headers and payload from above.
func poolable(msg eventstream.Message) bool {
	n := len(msg.Payload)
	for _, h := range msg.Headers {
		// name length, name and value type
		n += 2 + len(h.Name)
		switch v := h.Value.(type) {
		case eventstream.StringValue:
			n += 2 + len(v)
		case eventstream.BytesValue:
			n += 2 + len(v)
		default:
			// fixed-size values are at most 16 bytes (UUID)
			n += 16
		}
		if n > maxPooledMessage {
			return false
		}
	}
	return n <= maxPooledMessage
}

// SerializeEventMessage serializes an event to the input stream.
func (c *Codec) SerializeEventMessage(schema, variant *smithy.Schema, v smithy.Serializable, w io.Writer) error {
	// room for the three protocol headers and those bound to members
	headers := 3
	for _, m := range variant.Members() {
		if _, ok := smithy.SchemaTrait[*traits.EventHeader](m); ok {
			headers++
		}
	}
	msg := eventstream.Message{Headers: make(eventstream.Headers, 0, headers)}

	inner := c.Serializer()
	defer serde.Close(inner)
	ss := eventstream.NewShapeSerializer(&msg, inner)

	v.Serialize(ss)
	if err := serde.SerializationError(inner); err != nil {
		return &smithy.SerializationError{Err: err}
	}

	// header order matches the legacy per-operation serializers: the event type
	// is written before the message type
	msg.Headers.Set(eventstream.EventTypeHeader, eventstream.StringValue(variant.MemberName()))
	msg.Headers.Set(eventstream.MessageTypeHeader, eventstream.StringValue(eventstream.EventMessageType))

	if ct := ss.ContentType(); ct != "" {
		msg.Headers.Set(eventstream.ContentTypeHeader, eventstream.StringValue(ct))
	} else if payload := inner.Bytes(); len(payload) > 0 {
		msg.Payload = payload
		msg.Headers.Set(eventstream.ContentTypeHeader, eventstream.StringValue(c.ContentType))
	}

	return encodeMessage(w, msg)
}

// DeserializeEventMessage reads an event from the output stream.
func (c *Codec) DeserializeEventMessage(schema *smithy.Schema, types *smithy.TypeRegistry, r io.Reader) (smithy.Deserializable, error) {
	for {
		msg, err := decoder.Decode(r, nil)
		if err != nil {
			if isEOF(err) {
				return nil, io.EOF
			}
			return nil, fmt.Errorf("decode event: %w", err)
		}

		msgType := msg.Headers.Get(eventstream.MessageTypeHeader)
		if msgType == nil {
			return nil, fmt.Errorf("missing %s header", eventstream.MessageTypeHeader)
		}

		switch msgType.String() {
		case eventstream.EventMessageType:
			event, err := c.deserializeEvent(schema, types, &msg)
			if err != nil {
				return nil, err
			}
			return event, nil
		case eventstream.ExceptionMessageType:
			return nil, c.deserializeException(schema, types, &msg)
		case eventstream.ErrorMessageType:
			return nil, deserializeError(&msg)
		default:
			mc := msg.Clone()
			return nil, &eventstream.UnknownMessageError{
				Type:    msgType.String(),
				Message: &mc,
			}
		}
	}
}

func (c *Codec) deserializeEvent(schema *smithy.Schema, types *smithy.TypeRegistry, msg *eventstream.Message) (smithy.Deserializable, error) {
	eventType := msg.Headers.Get(eventstream.EventTypeHeader)
	if eventType == nil {
		return nil, fmt.Errorf("missing %s header", eventstream.EventTypeHeader)
	}

	member := schema.Member(eventType.String())
	if member == nil {
		return c.unknownEvent(eventType.String(), msg)
	}

	entry, ok := types.LookupEntry(member.TargetID().String())
	if !ok {
		return c.unknownEvent(eventType.String(), msg)
	}

	instance, ok := entry.New().(smithy.Deserializable)
	if !ok {
		return nil, fmt.Errorf("event type %s is not deserializable", eventType.String())
	}

	inner := c.Deserializer(msg.Payload)
	defer serde.Close(inner)
	ed := eventstream.NewShapeDeserializer(msg, inner)
	if err := instance.Deserialize(ed); err != nil {
		return nil, fmt.Errorf("deserialize event %s: %w", eventType.String(), err)
	}

	return instance, nil
}

func (c *Codec) unknownEvent(tag string, msg *eventstream.Message) (*eventstream.UnknownUnionMember, error) {
	var buf bytes.Buffer
	eventstream.NewEncoder().Encode(&buf, *msg)
	return &eventstream.UnknownUnionMember{Tag: tag, Value: buf.Bytes()}, nil
}

func (c *Codec) deserializeException(schema *smithy.Schema, types *smithy.TypeRegistry, msg *eventstream.Message) error {
	exType := msg.Headers.Get(eventstream.ExceptionTypeHeader)
	if exType == nil {
		return fmt.Errorf("missing %s header", eventstream.ExceptionTypeHeader)
	}

	var id string
	if member := schema.Member(exType.String()); member != nil {
		id = member.TargetID().String()
	} else {
		id = exType.String()
	}

	perr, ok := types.DeserializableError(id)
	if !ok {
		code := exType.String()
		message := "UnknownError"
		if c.ErrorInfo != nil {
			bodyCode, bodyMessage, err := c.ErrorInfo(msg.Payload)
			if err != nil {
				return &smithy.DeserializationError{
					Err:      fmt.Errorf("get error info: %w", err),
					Snapshot: msg.Payload,
				}
			}
			if len(code) == 0 && len(bodyCode) != 0 {
				code = bodyCode
			}
			if len(bodyMessage) != 0 {
				message = bodyMessage
			}
		}
		return &smithy.GenericAPIError{
			Code:    code,
			Message: message,
		}
	}

	inner := c.Deserializer(msg.Payload)
	defer serde.Close(inner)
	ed := eventstream.NewShapeDeserializer(msg, inner)
	if err := perr.Deserialize(ed); err != nil {
		return fmt.Errorf("deserialize exception %s: %w", exType.String(), err)
	}

	return perr
}

// SerializeInitialRequest serializes the operation input as the first event
// stream message with :event-type "initial-request".
func (c *Codec) SerializeInitialRequest(schema *smithy.Schema, v smithy.Serializable, w io.Writer) error {
	ss := c.Serializer()
	defer serde.Close(ss)
	v.Serialize(ss)
	if err := serde.SerializationError(ss); err != nil {
		return &smithy.SerializationError{Err: err}
	}

	msg := eventstream.Message{Headers: make(eventstream.Headers, 0, 3)}
	msg.Headers.Set(eventstream.MessageTypeHeader, eventstream.StringValue(eventstream.EventMessageType))
	msg.Headers.Set(eventstream.EventTypeHeader, eventstream.StringValue("initial-request"))
	if payload := ss.Bytes(); len(payload) > 0 {
		msg.Payload = payload
		msg.Headers.Set(eventstream.ContentTypeHeader, eventstream.StringValue(c.ContentType))
	}

	return encodeMessage(w, msg)
}

// DeserializeInitialResponse reads the first event stream message and
// deserializes it as the operation output.
func (c *Codec) DeserializeInitialResponse(schema *smithy.Schema, r io.Reader, out smithy.Deserializable) error {
	msg, err := decoder.Decode(r, nil)
	if err != nil {
		return fmt.Errorf("decode initial response: %w", err)
	}

	eventType := msg.Headers.Get(eventstream.EventTypeHeader)
	if eventType == nil || eventType.String() != "initial-response" {
		return fmt.Errorf("expected initial-response, got %v", eventType)
	}

	if len(msg.Payload) > 0 {
		sd := c.Deserializer(msg.Payload)
		defer serde.Close(sd)
		if err := out.Deserialize(sd); err != nil {
			return fmt.Errorf("deserialize initial response: %w", err)
		}
	}

	return nil
}

func deserializeError(msg *eventstream.Message) error {
	code := "UnknownError"
	message := code
	if v := msg.Headers.Get(eventstream.ErrorCodeHeader); v != nil {
		code = v.String()
	}
	if v := msg.Headers.Get(eventstream.ErrorMessageHeader); v != nil {
		message = v.String()
	}
	return &smithy.GenericAPIError{
		Code:    code,
		Message: message,
	}
}

func isEOF(err error) bool {
	return err == io.EOF || err == io.ErrUnexpectedEOF
}
