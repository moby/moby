// Copyright 2026+ Klaus Post. All rights reserved.
// License information can be found in the LICENSE file.

//go:build amd64 && !noasm && gc

package zstd

import "github.com/klauspost/compress/internal/cpuinfo"

//go:noescape
func encodeSeqs_amd64(ctx *seqEncCtx)

//go:noescape
func encodeSeqs_bmi2(ctx *seqEncCtx)

func encodeSeqsAsm(ctx *seqEncCtx) {
	if cpuinfo.HasBMI2() {
		encodeSeqs_bmi2(ctx)
		return
	}
	encodeSeqs_amd64(ctx)
}
