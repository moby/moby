package filters

import (
	"fmt"
	"testing"
)

func BenchmarkArgsMatch(b *testing.B) {
	args := NewArgs()
	for i := range 32 {
		args.Add("name", fmt.Sprintf("^container-%03d$", i))
	}
	b.ResetTimer()
	for b.Loop() {
		if args.Match("name", "unmatched-container") {
			b.Fatal("unexpected match")
		}
	}
}
