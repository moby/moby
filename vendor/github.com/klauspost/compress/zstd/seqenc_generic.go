// Copyright 2026+ Klaus Post. All rights reserved.
// License information can be found in the LICENSE file.

//go:build (!amd64 && !arm64) || !gc || noasm

package zstd

const seqEncAsmEnabled = false

func encodeSeqsChunk(
	seqs []seq,
	seqIdx, stop int,
	buf []byte,
	w bitState,
	ofTT, mlTT, llTT []symbolTransform,
	ofTab, mlTab, llTab []uint16,
	ofState, mlState, llState uint16,
) (bitState, uint16, uint16, uint16) {
	return encodeSeqsGo(seqs, seqIdx, stop, buf, w, ofTT, mlTT, llTT, ofTab, mlTab, llTab, ofState, mlState, llState)
}
