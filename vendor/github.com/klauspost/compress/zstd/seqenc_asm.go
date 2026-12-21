// Copyright 2026+ Klaus Post. All rights reserved.
// License information can be found in the LICENSE file.

//go:build (amd64 || arm64) && !noasm && gc

package zstd

const seqEncAsmEnabled = true

type seqEncCtx struct {
	seqs    *seq
	count   int
	out     []byte
	outPos  int
	bitCont uint64
	nBits   uint64
	ofTT    *symbolTransform
	mlTT    *symbolTransform
	llTT    *symbolTransform
	ofTab   *uint16
	mlTab   *uint16
	llTab   *uint16
	ofState uint16
	mlState uint16
	llState uint16
}

// encodeSeqsChunk encodes seqs[stop+1 : seqIdx+1] in reverse order using assembly.
// Caller preconditions:
//   - !debugSequences
//   - 0 <= stop+1 <= seqIdx < len(seqs) (count = seqIdx - stop >= 1)
//   - 0 <= w.pos <= len(buf) and len(buf)-w.pos >= (seqIdx-stop)*seqMaxBytes+16
//   - w.nb <= 37 (at most 31 on entry in encodeBlock, at most 7 after each flush)
//   - len(ofTT), len(mlTT), len(llTT) >= 256
//   - non-empty ofTab, mlTab, llTab with valid state>>nb + deltaFindState indices
func encodeSeqsChunk(
	seqs []seq,
	seqIdx, stop int,
	buf []byte,
	w bitState,
	ofTT, mlTT, llTT []symbolTransform,
	ofTab, mlTab, llTab []uint16,
	ofState, mlState, llState uint16,
) (bitState, uint16, uint16, uint16) {
	ctx := seqEncCtx{
		seqs:    &seqs[seqIdx],
		count:   seqIdx - stop,
		out:     buf,
		outPos:  w.pos,
		bitCont: w.c,
		nBits:   uint64(w.nb),
		ofTT:    &ofTT[0],
		mlTT:    &mlTT[0],
		llTT:    &llTT[0],
		ofTab:   &ofTab[0],
		mlTab:   &mlTab[0],
		llTab:   &llTab[0],
		ofState: ofState,
		mlState: mlState,
		llState: llState,
	}
	encodeSeqsAsm(&ctx)
	w.pos = ctx.outPos
	w.c = ctx.bitCont
	w.nb = uint(ctx.nBits)
	return w, ctx.ofState, ctx.mlState, ctx.llState
}
