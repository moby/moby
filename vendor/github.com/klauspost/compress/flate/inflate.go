// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package flate implements the DEFLATE compressed data format, described in
// RFC 1951.  The gzip and zlib packages implement access to DEFLATE-based file
// formats.
package flate

import (
	"bufio"
	"bytes"
	"compress/flate"
	"errors"
	"fmt"
	"io"
	"math/bits"
	"strings"
	"sync"

	"github.com/klauspost/compress/internal/regmask"
)

const (
	maxCodeLen     = 16 // max length of Huffman code
	maxCodeLenMask = 15 // mask for max length of Huffman code
	// The next three numbers come from the RFC section 3.2.7, with the
	// additional proviso in section 3.2.5 which implies that distance codes
	// 30 and 31 should never occur in compressed data.
	maxNumLit  = 286
	maxNumDist = 30
	numCodes   = 19 // number of codes in Huffman meta-code

	debugDecode = false
)

// RFC 1951 length base values for codes 257..285 (extra bits use lengthExtraBits).
var inflateLenBase = [32]uint16{
	3, 4, 5, 6, 7, 8, 9, 10,
	11, 13, 15, 17, 19, 23, 27, 31,
	35, 43, 51, 59, 67, 83, 99, 115,
	131, 163, 195, 227, 258,
}

// RFC 1951 distance base values and extra bits for codes 0..29.
var distBase = [32]uint16{
	1, 2, 3, 4, 5, 7, 9, 13,
	17, 25, 33, 49, 65, 97, 129, 193,
	257, 385, 513, 769, 1025, 1537, 2049, 3073,
	4097, 6145, 8193, 12289, 16385, 24577,
}

var distExtraBits = [32]uint8{
	0, 0, 0, 0, 1, 1, 2, 2,
	3, 3, 4, 4, 5, 5, 6, 6,
	7, 7, 8, 8, 9, 9, 10, 10,
	11, 11, 12, 12, 13, 13,
}

// Initialize the fixed Huffman tables once upon first use.
var fixedOnce sync.Once
var fixedLitTable litTable
var fixedDistTable distTable

// A CorruptInputError reports the presence of corrupt input at a given offset.
type CorruptInputError = flate.CorruptInputError

// An InternalError reports an error in the flate code itself.
type InternalError string

func (e InternalError) Error() string { return "flate: internal error: " + string(e) }

// A ReadError reports an error encountered while reading input.
//
// Deprecated: No longer returned.
type ReadError = flate.ReadError

// A WriteError reports an error encountered while writing output.
//
// Deprecated: No longer returned.
type WriteError = flate.WriteError

// Resetter resets a ReadCloser returned by NewReader or NewReaderDict to
// to switch to a new underlying Reader. This permits reusing a ReadCloser
// instead of allocating a new one.
type Resetter interface {
	// Reset discards any buffered data and resets the Resetter as if it was
	// newly initialized with the given reader.
	Reset(r io.Reader, dict []byte) error
}

// Packed flat 32-bit Huffman decoding table constants.
//
// LitLen table (10-bit root + canonical per-prefix flat subtables;
// max 1332 entries for 286 symbols, 1334 for 288 symbols):
//   - Literal:  bit 31 = 1 | (sym << 16) | codeLen
//   - Length:   bits 28..31 = 0 | (baseLen << 16) | ((codeLen+extra) << 8) | (extra << 4) | codeLen
//   - Subtable: bit 30 = 1 | (subOffset << 16) | subMask
//   - EOB:      bit 29 = 1 | codeLen
//   - Invalid:  bit 28 = 1 | codeLen (0 for missing/empty, actual len for reserved syms 286..287)
//
// Distance table (9-bit root + canonical per-prefix flat subtables;
// max 592 entries for 30 symbols, 594 for 32 symbols):
//   - Valid:    bits 30..31 = 0 | (baseDist << 15) | ((codeLen+extra) << 8) | (extra << 4) | codeLen
//   - Subtable: bit 30 = 1 | (subOffset << 15) | subMask
//   - Invalid:  bit 31 = 1 | codeLen (0 for missing/empty, actual len for reserved syms 30..31)
const (
	litRootBits  = 10
	litRootSize  = 1 << litRootBits
	litRootMask  = litRootSize - 1
	litTableSize = 1334

	distRootBits  = 9
	distRootSize  = 1 << distRootBits
	distRootMask  = distRootSize - 1
	distTableSize = 594

	litEntryLiteral     = 1 << 31
	litEntrySubtable    = 1 << 30
	litEntryEOB         = 1 << 29
	litEntryInvalid     = 1 << 28
	litEntryExceptional = litEntrySubtable | litEntryEOB | litEntryInvalid

	distEntrySubtable = 1 << 30
	distEntryInvalid  = 1 << 31
)

type litTable struct {
	maxRead int
	table   [litTableSize]uint32
}

type distTable struct {
	maxRead int
	table   [distTableSize]uint32
}

// huffmanTables holds the dynamic Huffman decoding tables and code-length
// scratch buffer, allocated lazily on the first dynamic block so stored and
// fixed-Huffman streams avoid the 8 KiB allocation.
type huffmanTables struct {
	h1          litTable
	h2          distTable
	codeLengths [maxNumLit + maxNumDist]uint8
}

func makeLitEntry(sym, codeLen int) uint32 {
	if sym < 256 {
		return litEntryLiteral | uint32(sym)<<16 | uint32(codeLen)
	}
	if sym == 256 {
		return litEntryEOB | uint32(codeLen)
	}
	if sym < maxNumLit {
		idx := sym - 257
		base := uint32(inflateLenBase[idx])
		extra := uint32(lengthExtraBits[idx])
		return base<<16 | (uint32(codeLen)+extra)<<8 | extra<<4 | uint32(codeLen)
	}
	return litEntryInvalid | uint32(codeLen)
}

func makeDistEntry(sym, codeLen int) uint32 {
	if sym < maxNumDist {
		base := uint32(distBase[sym])
		extra := uint32(distExtraBits[sym])
		return base<<15 | (uint32(codeLen)+extra)<<8 | extra<<4 | uint32(codeLen)
	}
	return distEntryInvalid | uint32(codeLen)
}

// initFlatTable builds a packed flat canonical Huffman decoding table into tab.
// Returns (minCodeLen, true) on success, or (0, false) if lengths are
// oversubscribed or incomplete.
func initFlatTable(tab []uint32, lengths []uint8, rootBits int, isDist bool) (int, bool) {
	var count [maxCodeLen]int
	minLen, maxLen := maxCodeLen, 0
	for _, n := range lengths {
		if n == 0 {
			continue
		}
		ni := int(n)
		if ni < minLen {
			minLen = ni
		}
		if ni > maxLen {
			maxLen = ni
		}
		count[ni&maxCodeLenMask]++
	}

	rootSize := 1 << uint(rootBits)
	invalidEntry := uint32(litEntryInvalid)
	subFlag := uint32(litEntrySubtable)
	subShift := uint(16)
	if isDist {
		invalidEntry = distEntryInvalid
		subFlag = distEntrySubtable
		subShift = 15
	}

	if maxLen == 0 {
		for i := range rootSize {
			tab[i] = invalidEntry
		}
		return 0, true
	}

	code := 0
	for i := minLen; i <= maxLen; i++ {
		code = (code << 1) + count[i]
		if code > 1<<uint(i) {
			return 0, false
		}
	}
	if code != 1<<uint(maxLen) && !(code == 1 && maxLen == 1) {
		return 0, false
	}

	// Degenerate single-symbol tree (allowed by zlib).
	if code == 1 && maxLen == 1 {
		var sym int
		for i, n := range lengths {
			if n != 0 {
				sym = i
				break
			}
		}
		var entry uint32
		if isDist {
			entry = makeDistEntry(sym, 1)
		} else {
			entry = makeLitEntry(sym, 1)
		}
		for i := 0; i < rootSize; i += 2 {
			tab[i] = entry
			tab[i+1] = invalidEntry | 1
		}
		return minLen, true
	}

	// Sort symbols by code length.
	var offs [maxCodeLen]int
	total := 0
	for l := minLen; l <= maxLen; l++ {
		offs[l] = total
		total += count[l]
	}
	var sorted [maxNumLit + 2]uint16
	for sym, n := range lengths {
		if n != 0 {
			ni := int(n) & maxCodeLenMask
			sorted[offs[ni]] = uint16(sym)
			offs[ni]++
		}
	}

	// Populate root entries for codes of length <= rootBits using
	// progressive table doubling so each symbol performs one store.
	idx := 0
	c := 0
	rootMax := min(maxLen, rootBits)
	currSize := 1 << uint(minLen)
	for l := minLen; l <= rootMax; l++ {
		if l > minLen {
			copy(tab[currSize:currSize*2], tab[:currSize])
			currSize *= 2
		}
		cnt := count[l]
		if isDist {
			for range cnt {
				sym := int(sorted[idx])
				idx++
				rev := int(bits.Reverse16(uint16(c)) >> uint(16-l))
				tab[rev] = makeDistEntry(sym, l)
				c++
			}
		} else {
			for range cnt {
				sym := int(sorted[idx])
				idx++
				rev := int(bits.Reverse16(uint16(c)) >> uint(16-l))
				tab[rev] = makeLitEntry(sym, l)
				c++
			}
		}
		c <<= 1
	}
	for currSize < rootSize {
		copy(tab[currSize:currSize*2], tab[:currSize])
		currSize *= 2
	}

	if maxLen <= rootBits {
		return minLen, true
	}

	// Populate flat canonical subtables for codes of length > rootBits.
	l := rootBits + 1
	for count[l] == 0 {
		l++
		c <<= 1
	}
	rem := count[l]
	nextFree := rootSize

	for {
		prefix := c >> uint(l-rootBits)
		subBits := l - rootBits
		left := 1 << uint(subBits)
		avail := rem
		for {
			left -= avail
			if left <= 0 {
				break
			}
			subBits++
			left <<= 1
			avail = count[rootBits+subBits]
		}
		subSize := 1 << uint(subBits)
		subOff := nextFree
		nextFree += subSize

		revPrefix := int(bits.Reverse16(uint16(prefix)) >> uint(16-rootBits))
		tab[revPrefix] = subFlag | uint32(subOff)<<subShift | uint32(subSize-1)

		for {
			sym := int(sorted[idx])
			idx++
			subLen := l - rootBits
			var entry uint32
			if isDist {
				entry = makeDistEntry(sym, subLen)
			} else {
				entry = makeLitEntry(sym, subLen)
			}
			subCode := c & ((1 << uint(subLen)) - 1)
			revSub := int(bits.Reverse16(uint16(subCode)) >> uint(16-subLen))
			step := 1 << uint(subLen)
			for off := revSub; off < subSize; off += step {
				tab[subOff+off] = entry
			}
			c++
			rem--
			if rem == 0 {
				for {
					l++
					if l > maxLen {
						return minLen, true
					}
					c <<= 1
					if count[l] > 0 {
						rem = count[l]
						break
					}
				}
			}
			if (c >> uint(l-rootBits)) != prefix {
				break
			}
		}
	}
}

// init builds the packed flat litlen table from code lengths.
// Returns false if the code lengths are oversubscribed or incomplete.
func (h *litTable) init(lengths []uint8) bool {
	maxRead, ok := initFlatTable(h.table[:], lengths, litRootBits, false)
	h.maxRead = maxRead
	return ok
}

// init builds the packed flat distance table from code lengths.
// Returns false if the code lengths are oversubscribed or incomplete.
func (h *distTable) init(lengths []uint8) bool {
	maxRead, ok := initFlatTable(h.table[:], lengths, distRootBits, true)
	h.maxRead = maxRead
	return ok
}

// buildPrecodeTable builds a flat 7-bit precode lookup table (128 entries)
// from the 19 3-bit code lengths in codebits. Each entry packs (sym<<4 | len);
// 0 denotes an invalid code.
func buildPrecodeTable(tab *[128]uint16, codebits *[numCodes]uint8) (minLen int, ok bool) {
	var count [8]int
	minLen = 8
	maxLen := 0
	for _, n := range codebits {
		if n == 0 {
			continue
		}
		ni := int(n)
		if ni < minLen {
			minLen = ni
		}
		if ni > maxLen {
			maxLen = ni
		}
		count[ni&7]++
	}
	if maxLen == 0 {
		return 0, true
	}

	code := 0
	var nextCode [8]int
	for i := minLen; i <= maxLen; i++ {
		code <<= 1
		nextCode[i] = code
		code += count[i]
		if code > 1<<uint(i) {
			return 0, false
		}
	}
	if code != 1<<uint(maxLen) && !(code == 1 && maxLen == 1) {
		return 0, false
	}

	for sym, n := range codebits {
		if n == 0 {
			continue
		}
		ni := int(n)
		c := nextCode[ni]
		nextCode[ni]++
		entry := uint16(sym<<4 | ni)
		rev := int(bits.Reverse8(uint8(c)) >> uint(8-ni))
		step := 1 << uint(ni)
		for off := rev; off < 128; off += step {
			tab[off] = entry
		}
	}
	return minLen, true
}

// Reader is the actual read interface needed by NewReader.
// If the passed in io.Reader does not also have ReadByte,
// the NewReader will introduce its own buffering.
type Reader interface {
	io.Reader
	io.ByteReader
}

type step uint8

const (
	copyData step = iota + 1
	nextBlock
	huffmanFastStep
	huffmanGenericStep
)

// flushMode tells decompressor when to return data
type flushMode uint8

const (
	syncFlush    flushMode = iota // return data after sync flush block
	partialFlush                  // return data after each block
)

// Decompress state.
type decompressor struct {
	// Pointer-bearing fields first to minimize GC scan span.
	r      Reader
	br     *bufio.Reader // owned bufio.Reader reused across Reset
	inBuf  *[4096]byte   // reusable chunk buffer for bytes.Reader/strings.Reader
	dyn    *huffmanTables
	err    error
	toRead []byte
	hl     *litTable
	hd     *distTable
	cb     func(InflateCheckpoint)
	cp     *InflateCheckpoint // set by WithResumeFrom, cleared after applyCP
	cpBuf  []byte

	// Output history, buffer.
	dict dictDecoder

	// Scalar decompression and bit-buffer state.
	roffset   int64
	copyLen   int
	b         uint64 // input bit buffer (low nb bits valid)
	nb        uint
	uncOffset int64 // baseline uncompressed offset (from a resume checkpoint)

	// Small fields packed together (7 bytes total, 1 byte tail padding).
	buf       [4]byte
	step      step
	final     bool
	flushMode flushMode
}

func (f *decompressor) nextBlock() {
	for f.nb < 1+2 {
		if f.err = f.moreBits(); f.err != nil {
			return
		}
	}
	f.final = f.b&1 == 1
	f.b >>= 1
	typ := f.b & 3
	f.b >>= 2
	f.nb -= 1 + 2
	switch typ {
	case 0:
		f.dataBlock()
		if debugDecode {
			fmt.Println("stored block")
		}
	case 1:
		// compressed, fixed Huffman tables
		// Empty fixed blocks (7-bit EOB code 0x00, emitted by Close) need no
		// dictionary allocation or linearization.
		if f.nb < 7 {
			if f.err = f.moreBits(); f.err != nil {
				break
			}
		}
		if f.b&0x7F == 0 {
			f.b >>= 7
			f.nb -= 7
			f.finishBlock()
			break
		}
		f.prepareHuffman()
		f.hl = &fixedLitTable
		f.hd = &fixedDistTable
		f.huffmanBlockDecoder()
		if debugDecode {
			fmt.Println("predefinied huffman block")
		}
	case 2:
		// compressed, dynamic Huffman tables
		if f.err = f.readHuffman(); f.err != nil {
			break
		}
		if (f.dict.wrapped || len(f.dict.hist) == 0) && f.tryEmptyDynamic() {
			break
		}
		f.prepareHuffman()
		f.hl = &f.dyn.h1
		f.hd = &f.dyn.h2
		f.huffmanBlockDecoder()
		if debugDecode {
			fmt.Println("dynamic huffman block")
		}
	default:
		// 3 is reserved.
		if debugDecode {
			fmt.Println("reserved data block encountered")
		}
		f.err = CorruptInputError(f.roffset)
	}
}

// tryEmptyDynamic peeks the first symbol of a dynamic Huffman block when the
// dictionary is unallocated or wrapped. Empty (EOB-only) blocks finish without
// allocating or linearizing dict.hist.
func (f *decompressor) tryEmptyDynamic() bool {
	litTab := &f.dyn.h1.table
	need := uint(f.dyn.h1.maxRead)
	var entry uint32
	var totalCodeLen uint
	for {
		for f.nb < need {
			if err := f.moreBits(); err != nil {
				f.err = err
				return true
			}
		}
		entry = litTab[f.b&litRootMask]
		if entry&litEntrySubtable != 0 {
			sub := litTab[((entry>>16)&0xFFF)+(uint32(f.b>>litRootBits)&(entry&0xFF))]
			totalCodeLen = litRootBits + uint(sub&0xF)
			if totalCodeLen <= f.nb {
				entry = sub
				break
			}
			need = totalCodeLen
			continue
		}
		totalCodeLen = uint(entry & 0xF)
		if totalCodeLen <= f.nb {
			if totalCodeLen == 0 {
				f.err = CorruptInputError(f.roffset)
				return true
			}
			break
		}
		need = totalCodeLen
	}
	if entry&litEntryEOB != 0 {
		f.b >>= totalCodeLen & regmask.Shift64ByUint
		f.nb -= totalCodeLen
		f.finishBlock()
		return true
	}
	return false
}

// hintLarge reports whether the remaining compressed input is large enough
// that Huffman output is likely to exceed a single 32 KiB window.
// Above 8 KiB compressed (typically >32 KiB uncompressed) we allocate the full
// 64 KiB buffer directly to avoid a 32 KiB + 64 KiB double allocation; for
// bufio.Reader (4 KiB default buffer), a non-final block with >=3 KiB buffered
// signals a larger multi-block stream.
func (f *decompressor) hintLarge() bool {
	const largeCompressed = 8 << 10
	switch r := f.r.(type) {
	case *bytes.Buffer:
		return r.Len() > largeCompressed
	case *bytes.Reader:
		return r.Len() > largeCompressed
	case *strings.Reader:
		return r.Len() > largeCompressed
	case *bufio.Reader:
		return !f.final && r.Buffered() >= 3<<10
	default:
		return false
	}
}

func (f *decompressor) prepareHuffman() {
	if len(f.dict.hist) == 0 {
		f.dict.prepareHuffman(f.hintLarge())
	} else if f.dict.wrapped {
		f.dict.linearize()
	}
}

func (f *decompressor) Read(b []byte) (int, error) {
	for {
		if len(f.toRead) > 0 {
			n := copy(b, f.toRead)
			f.toRead = f.toRead[n:]
			if len(f.toRead) == 0 {
				return n, f.err
			}
			return n, nil
		}
		if f.err != nil {
			return 0, f.err
		}

		f.doStep()

		if f.err != nil && len(f.toRead) == 0 {
			f.toRead = f.dict.readFlush() // Flush what's left in case of error
		}
	}
}

// WriteTo implements the io.WriteTo interface for io.Copy and friends.
func (f *decompressor) WriteTo(w io.Writer) (int64, error) {
	total := int64(0)
	flushed := false
	for {
		if len(f.toRead) > 0 {
			n, err := w.Write(f.toRead)
			total += int64(n)
			if err != nil {
				// f.err doubles as the end-of-stream marker and callers check
				// it with errors.Is, so a writer's io.EOF must not be kept as
				// is or wrapped with %w. It is not truncated input
				// (io.ErrUnexpectedEOF) either.
				f.err = err
				if errors.Is(err, io.EOF) {
					f.err = fmt.Errorf("flate: write: %v", err)
				}
				// A later Read must not replay bytes already handed to
				// the writer, even when the write also returned an error.
				f.toRead = f.toRead[:0]
				return total, err
			}
			if n != len(f.toRead) {
				f.err = io.ErrShortWrite
				f.toRead = f.toRead[:0]
				return total, f.err
			}
			f.toRead = f.toRead[:0]
		}
		if f.err != nil && flushed {
			if f.err == io.EOF {
				return total, nil
			}
			return total, f.err
		}
		if f.err == nil {
			f.doStep()
		}
		if len(f.toRead) == 0 && f.err != nil && !flushed {
			f.toRead = f.dict.readFlush() // Flush what's left in case of error
			flushed = true
		}
	}
}

func (f *decompressor) Close() error {
	if f.err == io.EOF {
		return nil
	}
	return f.err
}

// RFC 1951 section 3.2.7.
// Compression with dynamic Huffman codes.

var codeOrder = [...]int{16, 17, 18, 0, 8, 7, 9, 6, 10, 5, 11, 4, 12, 3, 13, 2, 14, 1, 15}

func (f *decompressor) readHuffman() error {
	b, nb := f.b, f.nb

	// HLIT[5], HDIST[5], HCLEN[4].
	for nb < 5+5+4 {
		c, err := f.r.ReadByte()
		if err != nil {
			f.b, f.nb = b, nb
			return noEOF(err)
		}
		f.roffset++
		b |= uint64(c) << (nb & regmask.Shift64ByUint)
		nb += 8
	}
	nlit := int(b&0x1F) + 257
	if nlit > maxNumLit {
		f.b, f.nb = b, nb
		if debugDecode {
			fmt.Println("nlit > maxNumLit", nlit)
		}
		return CorruptInputError(f.roffset)
	}
	b >>= 5
	ndist := int(b&0x1F) + 1
	if ndist > maxNumDist {
		f.b, f.nb = b, nb
		if debugDecode {
			fmt.Println("ndist > maxNumDist", ndist)
		}
		return CorruptInputError(f.roffset)
	}
	b >>= 5
	nclen := int(b&0xF) + 4
	// numCodes is 19, so nclen is always valid.
	b >>= 4
	nb -= 5 + 5 + 4

	// (HCLEN+4)*3 bits: code lengths in the magic codeOrder order.
	var codebits [numCodes]uint8
	for i := range nclen {
		for nb < 3 {
			c, err := f.r.ReadByte()
			if err != nil {
				f.b, f.nb = b, nb
				return noEOF(err)
			}
			f.roffset++
			b |= uint64(c) << (nb & regmask.Shift64ByUint)
			nb += 8
		}
		codebits[codeOrder[i]] = uint8(b & 0x7)
		b >>= 3
		nb -= 3
	}

	var preTab [128]uint16
	preMin, ok := buildPrecodeTable(&preTab, &codebits)
	if !ok {
		f.b, f.nb = b, nb
		if debugDecode {
			fmt.Println("init codebits failed")
		}
		return CorruptInputError(f.roffset)
	}

	if f.dyn == nil {
		f.dyn = new(huffmanTables)
	}

	// HLIT + 257 code lengths, HDIST + 1 code lengths,
	// using the 7-bit precode table.
	lens := f.dyn.codeLengths[:]
	n := nlit + ndist
	for i := 0; i < n; {
		need := uint(preMin)
		var entry uint16
		var clen uint
		for {
			for nb < need {
				c, err := f.r.ReadByte()
				if err != nil {
					f.b, f.nb = b, nb
					return noEOF(err)
				}
				f.roffset++
				b |= uint64(c) << (nb & regmask.Shift64ByUint)
				nb += 8
			}
			entry = preTab[b&0x7F]
			clen = uint(entry & 0xF)
			if clen <= nb {
				if clen == 0 {
					f.b, f.nb = b, nb
					return CorruptInputError(f.roffset)
				}
				break
			}
			need = clen
		}
		b >>= clen
		nb -= clen
		x := uint8(entry >> 4)
		if x < 16 {
			lens[i] = x
			i++
			continue
		}
		var rep int
		var eb uint
		var val uint8
		switch x {
		default:
			f.b, f.nb = b, nb
			return InternalError("unexpected length code")
		case 16:
			if i == 0 {
				f.b, f.nb = b, nb
				return CorruptInputError(f.roffset)
			}
			rep = 3
			eb = 2
			val = lens[i-1]
		case 17:
			rep = 3
			eb = 3
			val = 0
		case 18:
			rep = 11
			eb = 7
			val = 0
		}
		for nb < eb {
			c, err := f.r.ReadByte()
			if err != nil {
				f.b, f.nb = b, nb
				return noEOF(err)
			}
			f.roffset++
			b |= uint64(c) << (nb & regmask.Shift64ByUint)
			nb += 8
		}
		rep += int(b & ((uint64(1) << (eb & 7)) - 1))
		b >>= eb & 7
		nb -= eb
		if i+rep > n {
			f.b, f.nb = b, nb
			return CorruptInputError(f.roffset)
		}
		if val == 0 {
			clear(lens[i : i+rep])
		} else {
			for j := range rep {
				lens[i+j] = val
			}
		}
		i += rep
	}
	f.b, f.nb = b, nb

	if !f.dyn.h1.init(lens[0:nlit]) || !f.dyn.h2.init(lens[nlit:n]) {
		if debugDecode {
			fmt.Println("init2 failed")
		}
		return CorruptInputError(f.roffset)
	}
	return nil
}

// Copy a single uncompressed data block from input to output.
func (f *decompressor) dataBlock() {
	// Uncompressed.
	// Discard current half-byte.
	left := f.nb & 7
	f.nb -= left
	f.b >>= left

	offBytes := f.nb >> 3
	// Unfilled values will be overwritten.
	f.buf[0] = uint8(f.b)
	f.buf[1] = uint8(f.b >> 8)
	f.buf[2] = uint8(f.b >> 16)
	f.buf[3] = uint8(f.b >> 24)

	f.nb, f.b = 0, 0

	// Length then ones-complement of length.
	nr, err := io.ReadFull(f.r, f.buf[offBytes:4])
	f.roffset += int64(nr)
	if err != nil {
		f.err = noEOF(err)
		return
	}
	n := uint16(f.buf[0]) | uint16(f.buf[1])<<8
	nn := uint16(f.buf[2]) | uint16(f.buf[3])<<8
	if nn != ^n {
		if debugDecode {
			ncomp := ^n
			fmt.Println("uint16(nn) != uint16(^n)", nn, ncomp)
		}
		f.err = CorruptInputError(f.roffset)
		return
	}

	if n == 0 {
		if f.flushMode == syncFlush {
			f.toRead = f.dict.readFlush()
		}

		f.finishBlock()
		return
	}

	f.copyLen = int(n)
	f.copyData()
}

// copyData copies f.copyLen bytes from the underlying reader into f.dict.
// It pauses for reads when f.dict needs to flush.
func (f *decompressor) copyData() {
	dd := &f.dict
	dd.ensureStored()

	// If linear history extends past winSize (after a Huffman block in a
	// 64 KiB buffer), small stored blocks that fit before limit stay linear
	// without copying or wrapping. Once a stored block would reach limit,
	// flush pending output and transition to circular stored mode in hist[:winSize].
	if !dd.wrapped && dd.wrPos > dd.winSize {
		if dd.wrPos+f.copyLen < dd.limit {
			cnt, err := io.ReadFull(f.r, dd.hist[dd.wrPos:dd.wrPos+f.copyLen])
			f.roffset += int64(cnt)
			f.copyLen -= cnt
			dd.wrPos += cnt
			if err != nil {
				f.err = noEOF(err)
				return
			}
			f.finishBlock()
			return
		}
		if dd.availRead() > 0 {
			f.toRead = dd.readFlush()
			f.step = copyData
			return
		}
		if f.copyLen < dd.winSize && (!f.final || f.cb != nil) {
			copy(dd.hist[:dd.winSize], dd.hist[dd.wrPos-dd.winSize:dd.wrPos])
			dd.wrapped = true
		}
		dd.wrPos = 0
		dd.rdPos = 0
	}

	// Circular stored mode in hist[:winSize]: zero memmoves across stored
	// blocks of any size (including 16 KiB stdlib blocks). When wrPos reaches
	// winSize, flush and wrap to 0; linearize() restores linear order only if
	// a Huffman block follows.
	if dd.wrPos == dd.winSize {
		if dd.availRead() > 0 {
			f.toRead = dd.readFlush()
			f.step = copyData
			return
		}
		dd.wrPos = 0
		dd.rdPos = 0
		dd.wrapped = true
	}

	n := min(f.copyLen, dd.winSize-dd.wrPos)
	cnt, err := io.ReadFull(f.r, dd.hist[dd.wrPos:dd.wrPos+n])
	f.roffset += int64(cnt)
	f.copyLen -= cnt
	dd.wrPos += cnt
	if err != nil {
		f.err = noEOF(err)
		return
	}

	if dd.wrPos == dd.winSize {
		f.toRead = dd.readFlush()
		if f.copyLen > 0 {
			f.step = copyData
			return
		}
		f.finishBlock()
		return
	}
	f.finishBlock()
}

func (f *decompressor) finishBlock() {
	if f.final {
		if f.dict.availRead() > 0 {
			f.toRead = f.dict.readFlush()
		}

		f.err = io.EOF
	} else if f.flushMode == partialFlush && f.dict.availRead() > 0 {
		f.toRead = f.dict.readFlush()
	}

	if f.cb != nil {
		bitPos := f.roffset*8 - int64(f.nb)
		f.cpBuf = f.dict.appendWindow(f.cpBuf[:0])
		f.cb(InflateCheckpoint{
			UncompressedOffset: f.uncOffset + f.dict.decoded(),
			CompressedOffset:   bitPos / 8,
			Final:              f.final,
			BitOffset:          uint8(bitPos & 7),
			Window:             f.cpBuf,
		})
	}

	f.step = nextBlock
}

func (f *decompressor) doStep() {
	switch f.step {
	case copyData:
		f.copyData()
	case nextBlock:
		f.nextBlock()
	case huffmanFastStep:
		f.huffmanFast()
	case huffmanGenericStep:
		f.huffmanGeneric()
	default:
		panic("BUG: unexpected step state")
	}
}

// noEOF returns err, unless err == io.EOF, in which case it returns io.ErrUnexpectedEOF.
func noEOF(e error) error {
	if e == io.EOF {
		return io.ErrUnexpectedEOF
	}
	return e
}

func (f *decompressor) moreBits() error {
	c, err := f.r.ReadByte()
	if err != nil {
		return noEOF(err)
	}
	f.roffset++
	f.b |= uint64(c) << (f.nb & regmask.Shift64ByUint)
	f.nb += 8
	return nil
}

func (f *decompressor) makeReader(r io.Reader) Reader {
	if rr, ok := r.(Reader); ok {
		if f.br != nil {
			f.br.Reset(nil)
		}
		return rr
	}
	if f.br == nil {
		f.br = bufio.NewReader(r)
	} else {
		f.br.Reset(r)
	}
	return f.br
}

func fixedHuffmanDecoderInit() {
	fixedOnce.Do(func() {
		// These come from RFC 1951 section 3.2.6.
		var litLens [288]uint8
		for i := range 144 {
			litLens[i] = 8
		}
		for i := 144; i < 256; i++ {
			litLens[i] = 9
		}
		for i := 256; i < 280; i++ {
			litLens[i] = 7
		}
		for i := 280; i < 288; i++ {
			litLens[i] = 8
		}
		fixedLitTable.init(litLens[:])

		var distLens [32]uint8
		for i := range distLens {
			distLens[i] = 5
		}
		fixedDistTable.init(distLens[:])
	})
}

func (f *decompressor) resetState(r io.Reader) {
	f.r = f.makeReader(r)
	f.roffset = 0
	f.step = nextBlock
	f.err = nil
	f.toRead = nil
	f.hl = nil
	f.hd = nil
	f.copyLen = 0
	f.b = 0
	f.nb = 0
	f.final = false
	f.flushMode = syncFlush
	f.cb = nil
	f.cp = nil
	f.uncOffset = 0
	f.cpBuf = nil
}

func (f *decompressor) Reset(r io.Reader, dict []byte) error {
	f.resetState(r)
	if len(dict) > 0 {
		f.dict.init(maxMatchOffset, dict)
	} else {
		f.dict.initDeferred(maxMatchOffset)
	}
	return nil
}

// ResetCP will adjust the input to the provided checkpoint.
// It is assumed the input stream is forwarded to cp.CompressedOffset.
func (f *decompressor) ResetCP(r io.Reader, cp InflateCheckpoint) error {
	f.resetState(r)
	return f.applyCP(cp)
}

// applyCP seeds the decompressor state from a resume checkpoint:
// loads the sliding window, sets the absolute compressed/uncompressed
// offsets, and skips cp.BitOffset bits into the first input byte so
// the next decode aligns with the start of a deflate block.
func (f *decompressor) applyCP(cp InflateCheckpoint) error {
	if cp.BitOffset > 7 {
		f.err = CorruptInputError(cp.CompressedOffset)
		return f.err
	}
	if len(cp.Window) > 0 {
		f.dict.init(maxMatchOffset, cp.Window)
	} else {
		f.dict.initDeferred(maxMatchOffset)
	}
	f.roffset = cp.CompressedOffset
	f.uncOffset = cp.UncompressedOffset
	f.final = cp.Final
	f.b = 0
	f.nb = 0
	if cp.BitOffset > 0 {
		c, err := f.r.ReadByte()
		if err != nil {
			return noEOF(err)
		}
		f.roffset++
		f.b = uint64(c) >> cp.BitOffset
		f.nb = 8 - uint(cp.BitOffset)
	}
	if cp.Final {
		f.err = io.EOF
	}
	return nil
}

type ReaderOpt func(*decompressor)

// WithPartialBlock tells decompressor to return after each block,
// so it can read data written with partial flush
func WithPartialBlock() ReaderOpt {
	return func(f *decompressor) {
		f.flushMode = partialFlush
	}
}

// WithDict initializes the reader with a preset dictionary
func WithDict(dict []byte) ReaderOpt {
	return func(f *decompressor) {
		if len(dict) > 0 {
			f.dict.init(maxMatchOffset, dict)
		} else {
			f.dict.initDeferred(maxMatchOffset)
		}
	}
}

// InflateCheckpoint provides a resumable checkpoint for inflate.
type InflateCheckpoint struct {
	UncompressedOffset int64  // Byte offset in the decompressed stream
	CompressedOffset   int64  // Byte offset in the compressed stream
	Final              bool   // True if this is the final block
	BitOffset          uint8  // 0-7 bits
	Window             []byte // 32KB sliding window dictionary
}

// WithEobCallback will call the provided function after each block
// with the current gzip checkpoint.
// After returning the provided window can no longer be referenced.
// The checkpoint after the final block has Final set and is the last one.
// Resuming from it returns io.EOF without reading another block.
// The callback is not retained after Reset.
func WithEobCallback(cb func(InflateCheckpoint)) ReaderOpt {
	return func(f *decompressor) {
		f.cb = cb
	}
}

// WithResumeFrom will adjust the input to the provided checkpoint.
// It is assumed the input stream is forwarded to the provided offset.
// The checkpoint is removed when Reset is called.
func WithResumeFrom(cp InflateCheckpoint) ReaderOpt {
	return func(f *decompressor) {
		f.cp = &cp
	}
}

// NewReaderOpts returns new reader with provided options
func NewReaderOpts(r io.Reader, opts ...ReaderOpt) io.ReadCloser {
	fixedHuffmanDecoderInit()

	f := new(decompressor)
	f.r = f.makeReader(r)
	f.step = nextBlock

	for _, opt := range opts {
		opt(f)
	}

	if f.cp != nil {
		if err := f.applyCP(*f.cp); err != nil {
			f.err = err
		}
		f.cp = nil
	} else if f.dict.winSize == 0 {
		f.dict.initDeferred(maxMatchOffset)
	}

	return f
}

// NewReader returns a new ReadCloser that can be used
// to read the uncompressed version of r.
// If r does not also implement io.ByteReader,
// the decompressor may read more data than necessary from r.
// It is the caller's responsibility to call Close on the ReadCloser
// when finished reading.
//
// The ReadCloser returned by NewReader also implements Resetter.
func NewReader(r io.Reader) io.ReadCloser {
	return NewReaderOpts(r)
}

// NewReaderDict is like NewReader but initializes the reader
// with a preset dictionary. The returned Reader behaves as if
// the uncompressed data stream started with the given dictionary,
// which has already been read. NewReaderDict is typically used
// to read data compressed by NewWriterDict.
//
// The ReadCloser returned by NewReader also implements Resetter.
func NewReaderDict(r io.Reader, dict []byte) io.ReadCloser {
	return NewReaderOpts(r, WithDict(dict))
}
