// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package flate

import "github.com/klauspost/compress/internal/le"

// dictPad is the tail slack past limit so any single DEFLATE match (up to 258
// bytes) plus wild 8-byte copy overshoot fits linearly without wrap-around:
// wrPos <= limit-1, end <= limit+257, max store index <= end+6 <= limit+263 < limit+264.
// For winSize=32768, fullSize = 2*winSize = 65536 (exact 64 KiB size class) and
// limit = 65272.
const dictPad = 264

// shortDistStep[dist] is the smallest multiple of dist that is >= 8, used
// after priming 8 bytes to continue an overlapping short-distance copy with
// non-overlapping 8-byte loads and stores.
var shortDistStep = [8]int{0, 8, 8, 9, 8, 10, 12, 14}

// dictDecoder implements the LZ77 sliding dictionary as used in decompression.
// It maintains a linear non-wrapping buffer of length up to 2*winSize (64 KiB
// for DEFLATE):
//   - hist[0:winSize] holds the retained sliding history after a slide.
//   - hist[winSize:limit] accumulates new output before flushing.
//   - hist[limit:len(hist)] provides dictPad bytes of slack so any single
//     DEFLATE match (up to 258 bytes) and wild 8-byte stores complete linearly.
//
// For performance reasons, this implementation performs little to no sanity
// checks about the arguments. As such, the invariants documented for each
// method call must be respected.
type dictDecoder struct {
	hist    []byte // Sliding window buffer (nil until first use when deferred)
	winSize int    // Maximum match distance (32 KiB for DEFLATE)
	limit   int    // Flush threshold in linear mode = len(hist) - dictPad

	// Invariant:
	// - Linear mode (!wrapped): 0 <= rdPos <= wrPos <= len(hist).
	//   Recent history is hist[max(0, wrPos-winSize):wrPos].
	// - Wrapped mode (wrapped): len(hist) >= winSize and 0 <= rdPos <= wrPos <= winSize.
	//   Recent history is hist[wrPos:winSize] followed by hist[0:wrPos].
	wrPos   int   // Current output position in buffer
	rdPos   int   // Have emitted hist[:rdPos] already
	flushed int64 // Total bytes returned by readFlush since init
	wrapped bool  // True when stored blocks wrapped around hist[:winSize]
}

func (dd *dictDecoder) fullSize() int {
	return max(2*dd.winSize, dd.winSize+dictPad+1)
}

func (dd *dictDecoder) alloc(bufSize int) {
	if cap(dd.hist) < bufSize {
		dd.hist = make([]byte, bufSize)
	}
	dd.hist = dd.hist[:bufSize]
	dd.limit = bufSize - dictPad
}

// init initializes dictDecoder to have a sliding window dictionary of the given
// size. If a preset dict is provided, it will initialize the dictionary with
// the contents of dict.
func (dd *dictDecoder) init(size int, dict []byte) {
	*dd = dictDecoder{
		hist:    dd.hist,
		winSize: size,
	}

	full := dd.fullSize()
	// Start with a single-window buffer (32 KiB) when no preset dictionary
	// is supplied and no full buffer is already allocated, promoting to
	// fullSize (64 KiB) on the first slide. Reset reuses whatever capacity
	// is already allocated with zero allocations.
	bufSize := full
	if cap(dd.hist) < full && len(dict) == 0 && size > 2*dictPad {
		bufSize = size
	}
	dd.alloc(bufSize)

	if len(dict) > size {
		dict = dict[len(dict)-size:]
	}
	dd.wrPos = copy(dd.hist, dict)
	dd.rdPos = dd.wrPos
}

// initDeferred resets dictDecoder for a new stream without a preset dictionary,
// deferring buffer allocation until the first block if none is allocated yet.
// Existing capacity is reused with zero allocations.
func (dd *dictDecoder) initDeferred(size int) {
	hist := dd.hist
	*dd = dictDecoder{
		hist:    hist,
		winSize: size,
	}
	if cap(hist) > 0 {
		bufSize := dd.fullSize()
		if cap(hist) < bufSize {
			if size > 2*dictPad && cap(hist) >= size {
				bufSize = size
			} else {
				dd.hist = nil
				return
			}
		}
		dd.hist = hist[:bufSize]
		dd.limit = bufSize - dictPad
	}
}

// ensureStored ensures hist is allocated with at least winSize bytes for
// circular stored-block writes.
func (dd *dictDecoder) ensureStored() {
	if len(dd.hist) == 0 {
		bufSize := dd.winSize
		if dd.winSize <= 2*dictPad {
			bufSize = dd.fullSize()
		}
		dd.alloc(bufSize)
	}
}

// prepareHuffman ensures hist is allocated and linearized for Huffman decoding.
// On a fresh stream, small inputs start at winSize (32 KiB) while larger inputs
// allocate fullSize (64 KiB) directly to avoid a 32 KiB + 64 KiB double
// allocation.
func (dd *dictDecoder) prepareHuffman(large bool) {
	if len(dd.hist) == 0 {
		bufSize := dd.winSize
		if large || dd.winSize <= 2*dictPad {
			bufSize = dd.fullSize()
		}
		dd.alloc(bufSize)
		return
	}
	if dd.wrapped {
		dd.linearize()
	}
}

// linearize restores a wrapped circular stored-block window in hist[:winSize]
// into linear order in hist[:winSize] within a fullSize buffer while preserving
// any unflushed bytes in [rdPos, wrPos).
func (dd *dictDecoder) linearize() {
	unflushed := dd.wrPos - dd.rdPos
	full := dd.fullSize()
	if len(dd.hist) < full {
		buf := make([]byte, full)
		tail := copy(buf, dd.hist[dd.wrPos:dd.winSize])
		copy(buf[tail:], dd.hist[:dd.wrPos])
		dd.hist = buf
		dd.limit = full - dictPad
	} else if dd.wrPos > 0 && dd.wrPos < dd.winSize {
		// len(dd.hist) >= 2*winSize, so hist[winSize:winSize+wrPos] is scratch.
		copy(dd.hist[dd.winSize:dd.winSize+dd.wrPos], dd.hist[:dd.wrPos])
		tail := copy(dd.hist, dd.hist[dd.wrPos:dd.winSize])
		copy(dd.hist[tail:dd.winSize], dd.hist[dd.winSize:dd.winSize+dd.wrPos])
	}
	dd.wrPos = dd.winSize
	dd.rdPos = dd.winSize - unflushed
	dd.wrapped = false
}

// slide shifts the most recent winSize bytes of history down to hist[:winSize]
// once wrPos has reached or passed limit. Must only be called after readFlush
// has emitted all pending output (rdPos == wrPos), except when promoting a
// single-window buffer with wrPos <= winSize.
func (dd *dictDecoder) slide() {
	if dd.wrapped {
		dd.linearize()
		return
	}
	if dd.wrPos >= dd.limit {
		dd.doSlide()
	}
}

func (dd *dictDecoder) doSlide() {
	full := dd.fullSize()
	if len(dd.hist) < full {
		buf := make([]byte, full)
		copy(buf[:dd.wrPos], dd.hist[:dd.wrPos])
		dd.hist = buf
		dd.limit = full - dictPad
		return
	}
	copy(dd.hist[:dd.winSize], dd.hist[dd.wrPos-dd.winSize:dd.wrPos])
	dd.wrPos = dd.winSize
	dd.rdPos = dd.winSize
}

// histSize reports the total amount of historical data in the dictionary.
func (dd *dictDecoder) histSize() int {
	if dd.wrapped || dd.wrPos > dd.winSize {
		return dd.winSize
	}
	return dd.wrPos
}

// availRead reports the number of bytes that can be flushed by readFlush.
func (dd *dictDecoder) availRead() int {
	return dd.wrPos - dd.rdPos
}

// copyMatchLong copies a match with dist (= dst - src) >= 8 until dst reaches
// end. Requires dst-src >= 8 and end+6 < len(hist).
func copyMatchLong(hist []byte, dst, src, end int) {
	if end-dst >= 32 {
		if dst-src >= end-dst {
			copy(hist[dst:end], hist[src:])
			return
		}
		copied := copy(hist[dst:end], hist[src:dst])
		for dst+copied < end {
			copied += copy(hist[dst+copied:end], hist[dst:dst+copied])
		}
		return
	}
	if dst-src >= 16 {
		for dst+16 <= end {
			a := le.Load64(hist, src)
			b := le.Load64(hist, src+8)
			le.Store64(hist, dst, a)
			le.Store64(hist, dst+8, b)
			src += 16
			dst += 16
		}
	}
	for dst < end {
		le.Store64(hist, dst, le.Load64(hist, src))
		src += 8
		dst += 8
	}
}

// copyMatchShort copies an overlapping match with 1 <= dist < 8 from src
// (= dst - dist) to dst for length bytes. Requires dst+max(length,8)+6 < len(hist).
func copyMatchShort(hist []byte, dst, src, dist, length int) {
	end := dst + length
	if dist == 1 {
		v := uint64(hist[src]) * 0x0101010101010101
		le.Store64(hist, dst, v)
		for d := dst + 8; d < end; d += 8 {
			le.Store64(hist, d, v)
		}
		return
	}
	// Prime 8 bytes of the repeating pattern so subsequent 8-byte loads are
	// non-overlapping at distance shortDistStep[dist] >= 8.
	_ = hist[dst+7]
	hist[dst] = hist[src]
	hist[dst+1] = hist[src+1]
	hist[dst+2] = hist[src+2]
	hist[dst+3] = hist[src+3]
	hist[dst+4] = hist[src+4]
	hist[dst+5] = hist[src+5]
	hist[dst+6] = hist[src+6]
	hist[dst+7] = hist[src+7]
	if length > 8 {
		d := dst + 8
		s := d - shortDistStep[dist&7]
		for d < end {
			le.Store64(hist, d, le.Load64(hist, s))
			s += 8
			d += 8
		}
	}
}

// copyMatch copies length bytes from dst-dist to dst using wild 8-byte stores.
// Requires length > 0, 0 < dist <= dst, and dst+max(length,8)+6 < len(hist).
func copyMatch(hist []byte, dst, dist, length int) {
	src := dst - dist
	if dist >= 8 {
		le.Store64(hist, dst, le.Load64(hist, src))
		if length > 8 {
			le.Store64(hist, dst+8, le.Load64(hist, src+8))
			if length > 16 {
				copyMatchLong(hist, dst+16, src+16, dst+length)
			}
		}
	} else {
		copyMatchShort(hist, dst, src, dist, length)
	}
}

// appendWindow appends the current sliding window (up to winSize most recent
// bytes, oldest first) to dst.
func (dd *dictDecoder) appendWindow(dst []byte) []byte {
	if dd.wrapped {
		dst = append(dst, dd.hist[dd.wrPos:dd.winSize]...)
		return append(dst, dd.hist[:dd.wrPos]...)
	}
	n := dd.histSize()
	if n == 0 {
		return dst
	}
	return append(dst, dd.hist[dd.wrPos-n:dd.wrPos]...)
}

// readFlush returns a slice of the historical buffer that is ready to be
// emitted to the user. The data returned by readFlush must be fully consumed
// before calling any other dictDecoder methods.
func (dd *dictDecoder) readFlush() []byte {
	toRead := dd.hist[dd.rdPos:dd.wrPos]
	dd.flushed += int64(len(toRead))
	dd.rdPos = dd.wrPos
	return toRead
}

// decoded reports the total number of bytes written into the dictionary since
// init (i.e. excluding any preset dict bytes).
func (dd *dictDecoder) decoded() int64 {
	return dd.flushed + int64(dd.wrPos-dd.rdPos)
}
