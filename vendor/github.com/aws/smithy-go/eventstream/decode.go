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
	"sync"
)

// DecoderOptions is the Decoder configuration options.
type DecoderOptions struct {
	Logger      logging.Logger
	LogMessages bool
}

// Decoder provides decoding of an Event Stream messages.
type Decoder struct {
	options DecoderOptions
}

// NewDecoder initializes and returns a Decoder for decoding event
// stream messages from the reader provided.
func NewDecoder(optFns ...func(*DecoderOptions)) *Decoder {
	options := DecoderOptions{}

	for _, fn := range optFns {
		fn(&options)
	}

	return &Decoder{
		options: options,
	}
}

// Decode attempts to decode a single message from the event stream reader.
// Will return the event stream message, or error if decodeMessage fails to read
// the message from the stream.
//
// payloadBuf is a byte slice that will be used in the returned Message.Payload. Callers
// must ensure that the Message.Payload from a previous decode has been consumed before passing in the same underlying
// payloadBuf byte slice.
func (d *Decoder) Decode(reader io.Reader, payloadBuf []byte) (m Message, err error) {
	if d.options.Logger != nil && d.options.LogMessages {
		debugMsgBuf := bytes.NewBuffer(nil)
		reader = io.TeeReader(reader, debugMsgBuf)
		defer func() {
			logMessageDecode(d.options.Logger, debugMsgBuf, m, err)
		}()
	}

	m, err = decodeMessage(reader, payloadBuf)

	return m, err
}

// Lengths up to these limits are read into memory sized from the prelude.
// Longer sections are read incrementally, so that a length that the stream does
// not back up cannot force a large allocation.
const (
	maxPresizedHeaders = 32 * 1024
	maxPresizedPayload = 1024 * 1024

	// maxPooledHeaders bounds what a pooled scratch buffer retains.
	maxPooledHeaders = 4 * 1024
)

// decodeScratch is the working memory for one decode. Buffers passed to an
// io.Reader escape to the heap, so they are pooled.
type decodeScratch struct {
	word    [4]byte
	headers []byte
}

var decodeScratchPool = sync.Pool{
	New: func() any { return new(decodeScratch) },
}

// readUint32 reads a big endian uint32, adding the bytes read to crc.
func (s *decodeScratch) readUint32(r io.Reader, crc *uint32) (uint32, error) {
	if _, err := io.ReadFull(r, s.word[:]); err != nil {
		return 0, err
	}
	*crc = crc32.Update(*crc, crc32IEEETable, s.word[:])
	return binary.BigEndian.Uint32(s.word[:]), nil
}

// decodeMessage attempts to decode a single message from the event stream reader.
// Will return the event stream message, or error if decodeMessage fails to read
// the message from the reader.
func decodeMessage(reader io.Reader, payloadBuf []byte) (m Message, err error) {
	scratch := decodeScratchPool.Get().(*decodeScratch)
	defer func() {
		if cap(scratch.headers) <= maxPooledHeaders {
			decodeScratchPool.Put(scratch)
		}
	}()

	var crc uint32
	prelude, err := decodePrelude(reader, scratch, &crc)
	if err != nil {
		return Message{}, err
	}

	if prelude.HeadersLen > 0 {
		m.Headers, err = readHeaders(reader, scratch, int(prelude.HeadersLen), &crc)
		if err != nil {
			return Message{}, err
		}
	}

	if payloadLen := prelude.PayloadLen(); payloadLen > 0 {
		m.Payload, err = readPayload(reader, payloadBuf, int(payloadLen), &crc)
		if err != nil {
			return Message{}, err
		}
	}

	expect := crc
	msgCRC, err := scratch.readUint32(reader, &crc)
	if err != nil {
		return Message{}, err
	}
	if msgCRC != expect {
		return Message{}, ChecksumError{}
	}

	return m, nil
}

// crcReader adds everything read through it to a CRC.
type crcReader struct {
	r   io.Reader
	crc *uint32
}

func (c crcReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	*c.crc = crc32.Update(*c.crc, crc32IEEETable, p[:n])
	return n, err
}

func readHeaders(r io.Reader, scratch *decodeScratch, n int, crc *uint32) (Headers, error) {
	if n > maxPresizedHeaders {
		// copy the CRC so that only this uncommon path moves it to the heap
		sum := *crc
		hs, err := decodeHeaders(io.LimitReader(crcReader{r, &sum}, int64(n)))
		*crc = sum
		return hs, err
	}

	if cap(scratch.headers) < n {
		scratch.headers = make([]byte, n)
	}
	block := scratch.headers[:n]

	read, err := io.ReadFull(r, block)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return nil, err
	}
	block = block[:read]
	*crc = crc32.Update(*crc, crc32IEEETable, block)

	if hs, ok := parseHeaders(block); ok {
		return hs, nil
	}
	// the block is truncated or malformed, let the stream decoder say how
	return decodeHeaders(bytes.NewReader(block))
}

func readPayload(r io.Reader, buf []byte, n int, crc *uint32) ([]byte, error) {
	if n > cap(buf) {
		if n > maxPresizedPayload {
			sum := *crc
			p, err := decodePayload(buf, io.LimitReader(crcReader{r, &sum}, int64(n)))
			*crc = sum
			return p, err
		}
		buf = make([]byte, n)
	}
	buf = buf[:n]

	read := 0
	for read < n {
		k, err := r.Read(buf[read:])
		read += k
		if err == io.EOF {
			// a short payload is reported when the message CRC is read
			break
		}
		if err != nil {
			return nil, err
		}
	}

	*crc = crc32.Update(*crc, crc32IEEETable, buf[:read])
	return buf[:read], nil
}

func logMessageDecode(logger logging.Logger, msgBuf *bytes.Buffer, msg Message, decodeErr error) {
	w := bytes.NewBuffer(nil)
	defer func() { logger.Logf(logging.Debug, w.String()) }()

	fmt.Fprintf(w, "Raw message:\n%s\n",
		hex.Dump(msgBuf.Bytes()))

	if decodeErr != nil {
		fmt.Fprintf(w, "decodeMessage error: %v\n", decodeErr)
		return
	}

	rawMsg, err := msg.rawMessage()
	if err != nil {
		fmt.Fprintf(w, "failed to create raw message, %v\n", err)
		return
	}

	decodedMsg := decodedMessage{
		rawMessage: rawMsg,
		Headers:    decodedHeaders(msg.Headers),
	}

	fmt.Fprintf(w, "Decoded message:\n")
	encoder := json.NewEncoder(w)
	if err := encoder.Encode(decodedMsg); err != nil {
		fmt.Fprintf(w, "failed to generate decoded message, %v\n", err)
	}
}

func decodePrelude(r io.Reader, scratch *decodeScratch, crc *uint32) (messagePrelude, error) {
	var p messagePrelude

	var err error
	p.Length, err = scratch.readUint32(r, crc)
	if err != nil {
		return messagePrelude{}, err
	}

	p.HeadersLen, err = scratch.readUint32(r, crc)
	if err != nil {
		return messagePrelude{}, err
	}

	if err := p.ValidateLens(); err != nil {
		return messagePrelude{}, err
	}

	preludeCRC := *crc
	got, err := scratch.readUint32(r, crc)
	if err != nil {
		return messagePrelude{}, err
	}
	if got != preludeCRC {
		return messagePrelude{}, ChecksumError{}
	}

	p.PreludeCRC = preludeCRC

	return p, nil
}

func decodePayload(buf []byte, r io.Reader) ([]byte, error) {
	w := bytes.NewBuffer(buf[0:0])

	_, err := io.Copy(w, r)
	return w.Bytes(), err
}

func decodeUint8(r io.Reader) (uint8, error) {
	type byteReader interface {
		ReadByte() (byte, error)
	}

	if br, ok := r.(byteReader); ok {
		v, err := br.ReadByte()
		return v, err
	}

	var b [1]byte
	_, err := io.ReadFull(r, b[:])
	return b[0], err
}

func decodeUint16(r io.Reader) (uint16, error) {
	var b [2]byte
	bs := b[:]
	_, err := io.ReadFull(r, bs)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint16(bs), nil
}

func decodeUint32(r io.Reader) (uint32, error) {
	var b [4]byte
	bs := b[:]
	_, err := io.ReadFull(r, bs)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint32(bs), nil
}

func decodeUint64(r io.Reader) (uint64, error) {
	var b [8]byte
	bs := b[:]
	_, err := io.ReadFull(r, bs)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint64(bs), nil
}
