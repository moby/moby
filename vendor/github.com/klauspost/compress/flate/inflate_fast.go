// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package flate

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/klauspost/compress/internal/le"
	"github.com/klauspost/compress/internal/regmask"
)

// peekBufio returns the buffered bytes of fr, performing at most one
// underlying Read (via Peek(1)) when empty. Never calls Peek(Size()),
// preserving non-blocking streaming semantics (#1169).
func peekBufio(fr *bufio.Reader) ([]byte, error) {
	if fr.Buffered() == 0 {
		if _, err := fr.Peek(1); err != nil && fr.Buffered() == 0 {
			return nil, err
		}
	}
	return fr.Peek(fr.Buffered())
}

func (f *decompressor) huffmanBlockDecoder() {
	switch f.r.(type) {
	case *bytes.Buffer, *bufio.Reader, *bytes.Reader, *strings.Reader:
		f.huffmanFast()
	default:
		f.huffmanGeneric()
	}
}

// commitInput advances or rewinds f.r so its stream position matches the exact
// pos bytes consumed from pbuf, and updates f.roffset accordingly.
func (f *decompressor) commitInput(pbuf []byte, pos int) {
	f.roffset += int64(pos)
	switch r := f.r.(type) {
	case *bytes.Buffer:
		if pos > 0 {
			r.Next(pos)
		}
	case *bufio.Reader:
		if pos > 0 {
			r.Discard(pos)
		}
	case io.Seeker:
		if rem := len(pbuf) - pos; rem > 0 {
			_, _ = r.Seek(int64(-rem), io.SeekCurrent)
		}
	}
}

type fastStatus uint8

const (
	fastMoreInput fastStatus = iota
	fastFlush
	fastEOB
	fastCorrupt
)

// decodeFast runs the hot 64-bit register-buffered Huffman decode loop.
// Caller guarantees 0 <= fnb <= 7 with upper bits of fb zeroed,
// 0 <= wrPos < limit <= len(hist)-dictPad, and pos+8 <= len(pbuf).
// On return, whole unread bytes are rewound back into pos so 0 <= fnb <= 7
// and upper bits of fb are zeroed.
func decodeFast(
	pbuf []byte, pos int, fb uint64, fnb uint,
	hist []byte, wrPos, limit int,
	litTab *[litTableSize]uint32, distTab *[distTableSize]uint32,
) (int, uint64, uint, int, fastStatus) {
	// Prove table pointers non-nil and dictionary bounds before the hot loop.
	_ = litTab[0]
	_ = distTab[0]
	if limit < 0 || limit > len(hist)-dictPad || wrPos < 0 {
		panic("flate: invalid dictionary bounds")
	}
	safeEnd := len(pbuf) - 8
	status := fastMoreInput

	for pos <= safeEnd && wrPos < limit {
		// Branchless refill (Fabian Giesen Variant 4):
		// Invariant: bits [0..fnb-1] are valid unread bits; any non-zero bits
		// above fnb already equal the start of pbuf[pos:], so OR is idempotent.
		// After refill, 56 <= fnb <= 63 and pbuf[pos] aligns at bit fnb.
		fb |= le.Load64(pbuf, pos) << (fnb & regmask.Shift64ByUint)
		pos += int((63 - fnb) >> 3)
		fnb |= 56

		entry := litTab[fb&litRootMask]

		// Fast path: root-table literal (bit 31 set, codeLen <= 10).
		// Unroll up to 5 literals per refill (<= 50 of >= 56 bits).
		if int32(entry) < 0 {
			hist[wrPos] = byte(entry >> 16)
			n := uint(entry & 0xF)
			fb >>= n
			fnb -= n
			wrPos++

			entry = litTab[fb&litRootMask]
			if int32(entry) < 0 {
				hist[wrPos] = byte(entry >> 16)
				n = uint(entry & 0xF)
				fb >>= n
				fnb -= n
				wrPos++

				entry = litTab[fb&litRootMask]
				if int32(entry) < 0 {
					hist[wrPos] = byte(entry >> 16)
					n = uint(entry & 0xF)
					fb >>= n
					fnb -= n
					wrPos++

					entry = litTab[fb&litRootMask]
					if int32(entry) < 0 {
						hist[wrPos] = byte(entry >> 16)
						n = uint(entry & 0xF)
						fb >>= n
						fnb -= n
						wrPos++

						entry = litTab[fb&litRootMask]
						if int32(entry) < 0 {
							hist[wrPos] = byte(entry >> 16)
							n = uint(entry & 0xF)
							fb >>= n
							fnb -= n
							wrPos++
						}
					}
				}
			}
			continue
		}

		// Exceptional litlen entry: subtable, EOB, or invalid.
		if entry&litEntryExceptional != 0 {
			if entry&litEntrySubtable != 0 {
				fb >>= litRootBits
				fnb -= litRootBits
				entry = litTab[((entry>>16)&0xFFF)+(uint32(fb)&(entry&0xFF))]
				if int32(entry) < 0 {
					hist[wrPos] = byte(entry >> 16)
					wrPos++
					n := uint(entry & 0xF)
					fb >>= n
					fnb -= n
					continue
				}
			}
			if entry&litEntryEOB != 0 {
				n := uint(entry & 0xF)
				fb >>= n
				fnb -= n
				status = fastEOB
				break
			}
			if entry&litEntryInvalid != 0 {
				n := uint(entry & 0xF)
				fb >>= n
				fnb -= n
				status = fastCorrupt
				break
			}
		}

		// Match length (bits 28..31 == 0):
		// Guaranteed >= 56 bits (or >= 46 after 10-bit subtable shift);
		// worst-case full match uses 48 bits (or 38 after subtable shift).
		codeLen := uint(entry & 0xF)
		extra := uint((entry >> 4) & 0xF)
		length := int(entry>>16) + int((fb>>codeLen)&((uint64(1)<<extra)-1))
		total := uint((entry >> 8) & 0x1F)
		fb >>= total
		fnb -= total

		// Distance decode:
		dEntry := distTab[fb&distRootMask]
		if dEntry >= distEntrySubtable {
			if dEntry&distEntrySubtable != 0 {
				fb >>= distRootBits
				fnb -= distRootBits
				dEntry = distTab[((dEntry>>15)&0x7FFF)+(uint32(fb)&(dEntry&0xFF))]
			}
			if dEntry&distEntryInvalid != 0 {
				n := uint(dEntry & 0xF)
				fb >>= n
				fnb -= n
				status = fastCorrupt
				break
			}
		}
		dCodeLen := uint(dEntry & 0xF)
		dExtra := uint((dEntry >> 4) & 0xF)
		dist := int(dEntry>>15) + int((fb>>dCodeLen)&((uint64(1)<<dExtra)-1))
		dTotal := uint((dEntry >> 8) & 0x1F)
		fb >>= dTotal
		fnb -= dTotal

		if dist > wrPos {
			status = fastCorrupt
			break
		}

		src := wrPos - dist
		if dist >= 8 {
			le.Store64(hist, wrPos, le.Load64(hist, src))
			if length > 8 {
				le.Store64(hist, wrPos+8, le.Load64(hist, src+8))
				if length > 16 {
					copyMatchLong(hist, wrPos+16, src+16, wrPos+length)
				}
			}
		} else {
			copyMatchShort(hist, wrPos, src, dist, length)
		}
		wrPos += length
	}

	if status == fastMoreInput && wrPos >= limit {
		status = fastFlush
	}
	// Rewind whole unread bytes back to pos and mask fb to fnb in [0..7].
	pos -= int(fnb >> 3)
	fnb &= 7
	fb &= (uint64(1) << fnb) - 1
	return pos, fb, fnb, wrPos, status
}

// refillBuf fetches the next input slice for safeTail when pos >= len(pbuf).
// A non-nil err indicates EOF/error and terminates decoding (input is already committed).
func (f *decompressor) refillBuf(pbuf []byte, pos int, readErr error) ([]byte, int, error, error) {
	switch r := f.r.(type) {
	case *bufio.Reader:
		if pos > 0 {
			r.Discard(pos)
			f.roffset += int64(pos)
		}
		var err error
		pbuf, err = peekBufio(r)
		if len(pbuf) == 0 {
			return nil, 0, err, noEOF(err)
		}
		return pbuf, 0, err, nil
	case *bytes.Reader, *strings.Reader:
		if readErr == nil {
			f.roffset += int64(pos)
			if f.inBuf == nil {
				f.inBuf = new([4096]byte)
			}
			var n int
			n, readErr = r.Read(f.inBuf[:])
			if n == 0 {
				return nil, 0, readErr, noEOF(readErr)
			}
			return f.inBuf[:n], 0, readErr, nil
		}
	}
	f.commitInput(pbuf, pos)
	if readErr != nil {
		return nil, 0, readErr, noEOF(readErr)
	}
	return nil, 0, nil, io.ErrUnexpectedEOF
}

// huffmanFast decodes a Huffman block for *bytes.Buffer, *bufio.Reader,
// *bytes.Reader, and *strings.Reader using decodeFast for the bulk of the
// stream and a byte-at-a-time tail for short buffers and boundaries.
func (f *decompressor) huffmanFast() {
	dict := &f.dict
	dict.slide()
	hist, wrPos, limit := dict.hist, dict.wrPos, dict.limit
	litTab := &f.hl.table
	distTab := &f.hd.table

	var smallBuf [256]byte
	var pbuf []byte
	var readErr error
	var seekable bool
	pos := 0

	switch r := f.r.(type) {
	case *bytes.Buffer:
		pbuf = r.Bytes()
	case *bufio.Reader:
		pbuf, _ = r.Peek(r.Buffered())
	case *bytes.Reader:
		seekable = true
		remLen := r.Len()
		var dst []byte
		if remLen <= len(smallBuf) {
			dst = smallBuf[:remLen]
		} else if f.step == huffmanFastStep && f.inBuf != nil {
			dst = f.inBuf[:]
		} else {
			dst = smallBuf[:64]
		}
		var n int
		n, readErr = r.Read(dst)
		pbuf = dst[:n]
		if readErr == nil && n == remLen {
			readErr = io.EOF
		}
	case *strings.Reader:
		seekable = true
		remLen := r.Len()
		var dst []byte
		if remLen <= len(smallBuf) {
			dst = smallBuf[:remLen]
		} else if f.step == huffmanFastStep && f.inBuf != nil {
			dst = f.inBuf[:]
		} else {
			dst = smallBuf[:64]
		}
		var n int
		n, readErr = r.Read(dst)
		pbuf = dst[:n]
		if readErr == nil && n == remLen {
			readErr = io.EOF
		}
	}

	fb, fnb := f.b, f.nb
	canFast := true

	for wrPos < limit {
		// Upgrade to decodeFast once fnb <= 7 (upper bits of fb zeroed) and
		// >= 8 bytes remain in pbuf[pos:] so decodeFast's 64-bit loads stay
		// in bounds. If decodeFast returns fastMoreInput without refilling
		// pbuf, clear canFast until refillBuf supplies a fresh slice.
		if canFast && fnb <= 7 && pos+8 <= len(pbuf) {
			for {
				var status fastStatus
				pos, fb, fnb, wrPos, status = decodeFast(pbuf, pos, fb, fnb, hist, wrPos, limit, litTab, distTab)
				switch status {
				case fastFlush:
					f.commitInput(pbuf, pos)
					f.b, f.nb = fb, fnb
					dict.wrPos = wrPos
					f.toRead = dict.readFlush()
					f.step = huffmanFastStep
					return
				case fastEOB:
					f.commitInput(pbuf, pos)
					f.b, f.nb = fb, fnb
					dict.wrPos = wrPos
					f.finishBlock()
					return
				case fastCorrupt:
					f.commitInput(pbuf, pos)
					f.b, f.nb = fb, fnb
					dict.wrPos = wrPos
					if debugDecode {
						fmt.Println("corrupt input at", f.roffset)
					}
					f.err = CorruptInputError(f.roffset)
					return
				}

				// fastMoreInput: approaching end of pbuf (< 8 bytes left).
				// For bytes.Reader / strings.Reader, refill inBuf directly to stay in decodeFast.
				if seekable && readErr == nil && pos > 0 {
					if f.inBuf == nil {
						f.inBuf = new([4096]byte)
					}
					f.roffset += int64(pos)
					rem := copy(f.inBuf[:], pbuf[pos:])
					var n int
					n, readErr = f.r.Read(f.inBuf[rem:])
					pbuf = f.inBuf[:rem+n]
					pos = 0
					if len(pbuf) >= 8 {
						continue
					}
				}
				canFast = false
				break
			}
		}

		// Decode litlen symbol safely with exact bit-availability checks.
		need := uint(f.hl.maxRead)
		var entry uint32
		var totalCodeLen uint
		for {
			for fnb < need {
				if pos >= len(pbuf) {
					var err error
					if pbuf, pos, readErr, err = f.refillBuf(pbuf, pos, readErr); err != nil {
						f.b, f.nb = fb, fnb
						dict.wrPos = wrPos
						f.err = err
						return
					}
					canFast = true
				}
				fb |= uint64(pbuf[pos]) << (fnb & regmask.Shift64ByUint)
				pos++
				fnb += 8
			}
			entry = litTab[fb&litRootMask]
			if entry&litEntrySubtable != 0 {
				sub := litTab[((entry>>16)&0xFFF)+(uint32(fb>>litRootBits)&(entry&0xFF))]
				totalCodeLen = litRootBits + uint(sub&0xF)
				if totalCodeLen <= fnb {
					entry = sub
					break
				}
				need = totalCodeLen
				continue
			}
			totalCodeLen = uint(entry & 0xF)
			if totalCodeLen <= fnb {
				if totalCodeLen == 0 {
					f.commitInput(pbuf, pos)
					f.b, f.nb = fb, fnb
					dict.wrPos = wrPos
					f.err = CorruptInputError(f.roffset)
					return
				}
				break
			}
			need = totalCodeLen
		}
		fb >>= totalCodeLen & regmask.Shift64ByUint
		fnb -= totalCodeLen

		if int32(entry) < 0 {
			hist[wrPos] = byte(entry >> 16)
			wrPos++
			continue
		}
		if entry&litEntryEOB != 0 {
			f.commitInput(pbuf, pos)
			f.b, f.nb = fb, fnb
			dict.wrPos = wrPos
			f.finishBlock()
			return
		}
		if entry&litEntryInvalid != 0 {
			f.commitInput(pbuf, pos)
			f.b, f.nb = fb, fnb
			dict.wrPos = wrPos
			f.err = CorruptInputError(f.roffset)
			return
		}

		// Match length extra bits:
		extra := uint((entry >> 4) & 0xF)
		for fnb < extra {
			if pos >= len(pbuf) {
				var err error
				if pbuf, pos, readErr, err = f.refillBuf(pbuf, pos, readErr); err != nil {
					f.b, f.nb = fb, fnb
					dict.wrPos = wrPos
					f.err = err
					return
				}
				canFast = true
			}
			fb |= uint64(pbuf[pos]) << (fnb & regmask.Shift64ByUint)
			pos++
			fnb += 8
		}
		length := int(entry>>16) + int(fb&((uint64(1)<<extra)-1))
		fb >>= extra
		fnb -= extra

		// Distance decode:
		need = uint(f.hd.maxRead)
		var dEntry uint32
		var dTotalCodeLen uint
		for {
			for fnb < need {
				if pos >= len(pbuf) {
					var err error
					if pbuf, pos, readErr, err = f.refillBuf(pbuf, pos, readErr); err != nil {
						f.b, f.nb = fb, fnb
						dict.wrPos = wrPos
						f.err = err
						return
					}
					canFast = true
				}
				fb |= uint64(pbuf[pos]) << (fnb & regmask.Shift64ByUint)
				pos++
				fnb += 8
			}
			dEntry = distTab[fb&distRootMask]
			if dEntry&distEntrySubtable != 0 {
				sub := distTab[((dEntry>>15)&0x7FFF)+(uint32(fb>>distRootBits)&(dEntry&0xFF))]
				dTotalCodeLen = distRootBits + uint(sub&0xF)
				if dTotalCodeLen <= fnb {
					dEntry = sub
					break
				}
				need = dTotalCodeLen
				continue
			}
			dTotalCodeLen = uint(dEntry & 0xF)
			if dTotalCodeLen <= fnb {
				if dTotalCodeLen == 0 {
					f.commitInput(pbuf, pos)
					f.b, f.nb = fb, fnb
					dict.wrPos = wrPos
					f.err = CorruptInputError(f.roffset)
					return
				}
				break
			}
			need = dTotalCodeLen
		}
		fb >>= dTotalCodeLen & regmask.Shift64ByUint
		fnb -= dTotalCodeLen

		if dEntry&distEntryInvalid != 0 {
			f.commitInput(pbuf, pos)
			f.b, f.nb = fb, fnb
			dict.wrPos = wrPos
			f.err = CorruptInputError(f.roffset)
			return
		}

		dExtra := uint((dEntry >> 4) & 0xF)
		for fnb < dExtra {
			if pos >= len(pbuf) {
				var err error
				if pbuf, pos, readErr, err = f.refillBuf(pbuf, pos, readErr); err != nil {
					f.b, f.nb = fb, fnb
					dict.wrPos = wrPos
					f.err = err
					return
				}
				canFast = true
			}
			fb |= uint64(pbuf[pos]) << (fnb & regmask.Shift64ByUint)
			pos++
			fnb += 8
		}
		dist := int(dEntry>>15) + int(fb&((uint64(1)<<dExtra)-1))
		fb >>= dExtra
		fnb -= dExtra

		if dist > wrPos {
			f.commitInput(pbuf, pos)
			f.b, f.nb = fb, fnb
			dict.wrPos = wrPos
			f.err = CorruptInputError(f.roffset)
			return
		}

		copyMatch(hist, wrPos, dist, length)
		wrPos += length
	}

	// safeTail exited because wrPos >= limit -> flush and return.
	f.commitInput(pbuf, pos)
	f.b, f.nb = fb, fnb
	dict.wrPos = wrPos
	f.toRead = dict.readFlush()
	f.step = huffmanFastStep
}

// huffmanGeneric decodes a Huffman block byte-by-byte for custom flate.Reader
// implementations that are not *bytes.Buffer, *bufio.Reader, *bytes.Reader,
// or *strings.Reader.
func (f *decompressor) huffmanGeneric() {
	fr := f.r
	dict := &f.dict
	dict.slide()
	hist, wrPos, limit := dict.hist, dict.wrPos, dict.limit
	litTab := &f.hl.table
	distTab := &f.hd.table
	fb, fnb := f.b, f.nb

	for wrPos < limit {
		need := uint(f.hl.maxRead)
		var entry uint32
		var totalCodeLen uint
		for {
			for fnb < need {
				c, err := fr.ReadByte()
				if err != nil {
					f.b, f.nb = fb, fnb
					dict.wrPos = wrPos
					f.err = noEOF(err)
					return
				}
				f.roffset++
				fb |= uint64(c) << (fnb & regmask.Shift64ByUint)
				fnb += 8
			}
			entry = litTab[fb&litRootMask]
			if entry&litEntrySubtable != 0 {
				sub := litTab[((entry>>16)&0xFFF)+(uint32(fb>>litRootBits)&(entry&0xFF))]
				totalCodeLen = litRootBits + uint(sub&0xF)
				if totalCodeLen <= fnb {
					entry = sub
					break
				}
				need = totalCodeLen
				continue
			}
			totalCodeLen = uint(entry & 0xF)
			if totalCodeLen <= fnb {
				if totalCodeLen == 0 {
					f.b, f.nb = fb, fnb
					dict.wrPos = wrPos
					f.err = CorruptInputError(f.roffset)
					return
				}
				break
			}
			need = totalCodeLen
		}
		fb >>= totalCodeLen & regmask.Shift64ByUint
		fnb -= totalCodeLen

		if int32(entry) < 0 {
			hist[wrPos] = byte(entry >> 16)
			wrPos++
			continue
		}
		if entry&litEntryEOB != 0 {
			f.b, f.nb = fb, fnb
			dict.wrPos = wrPos
			f.finishBlock()
			return
		}
		if entry&litEntryInvalid != 0 {
			f.b, f.nb = fb, fnb
			dict.wrPos = wrPos
			f.err = CorruptInputError(f.roffset)
			return
		}

		extra := uint((entry >> 4) & 0xF)
		for fnb < extra {
			c, err := fr.ReadByte()
			if err != nil {
				f.b, f.nb = fb, fnb
				dict.wrPos = wrPos
				f.err = noEOF(err)
				return
			}
			f.roffset++
			fb |= uint64(c) << (fnb & regmask.Shift64ByUint)
			fnb += 8
		}
		length := int(entry>>16) + int(fb&((uint64(1)<<extra)-1))
		fb >>= extra
		fnb -= extra

		need = uint(f.hd.maxRead)
		var dEntry uint32
		var dTotalCodeLen uint
		for {
			for fnb < need {
				c, err := fr.ReadByte()
				if err != nil {
					f.b, f.nb = fb, fnb
					dict.wrPos = wrPos
					f.err = noEOF(err)
					return
				}
				f.roffset++
				fb |= uint64(c) << (fnb & regmask.Shift64ByUint)
				fnb += 8
			}
			dEntry = distTab[fb&distRootMask]
			if dEntry&distEntrySubtable != 0 {
				sub := distTab[((dEntry>>15)&0x7FFF)+(uint32(fb>>distRootBits)&(dEntry&0xFF))]
				dTotalCodeLen = distRootBits + uint(sub&0xF)
				if dTotalCodeLen <= fnb {
					dEntry = sub
					break
				}
				need = dTotalCodeLen
				continue
			}
			dTotalCodeLen = uint(dEntry & 0xF)
			if dTotalCodeLen <= fnb {
				if dTotalCodeLen == 0 {
					f.b, f.nb = fb, fnb
					dict.wrPos = wrPos
					f.err = CorruptInputError(f.roffset)
					return
				}
				break
			}
			need = dTotalCodeLen
		}
		fb >>= dTotalCodeLen & regmask.Shift64ByUint
		fnb -= dTotalCodeLen

		if dEntry&distEntryInvalid != 0 {
			f.b, f.nb = fb, fnb
			dict.wrPos = wrPos
			f.err = CorruptInputError(f.roffset)
			return
		}

		dExtra := uint((dEntry >> 4) & 0xF)
		for fnb < dExtra {
			c, err := fr.ReadByte()
			if err != nil {
				f.b, f.nb = fb, fnb
				dict.wrPos = wrPos
				f.err = noEOF(err)
				return
			}
			f.roffset++
			fb |= uint64(c) << (fnb & regmask.Shift64ByUint)
			fnb += 8
		}
		dist := int(dEntry>>15) + int(fb&((uint64(1)<<dExtra)-1))
		fb >>= dExtra
		fnb -= dExtra

		if dist > wrPos {
			f.b, f.nb = fb, fnb
			dict.wrPos = wrPos
			f.err = CorruptInputError(f.roffset)
			return
		}

		copyMatch(hist, wrPos, dist, length)
		wrPos += length
	}

	f.b, f.nb = fb, fnb
	dict.wrPos = wrPos
	f.toRead = dict.readFlush()
	f.step = huffmanGenericStep
}
