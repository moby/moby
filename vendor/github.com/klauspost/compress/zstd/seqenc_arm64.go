// Copyright 2026+ Klaus Post. All rights reserved.
// License information can be found in the LICENSE file.

//go:build arm64 && !noasm && gc

package zstd

//go:noescape
func encodeSeqs_arm64(ctx *seqEncCtx)

func encodeSeqsAsm(ctx *seqEncCtx) {
	encodeSeqs_arm64(ctx)
}
