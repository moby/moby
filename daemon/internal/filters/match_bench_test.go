package filters

import (
	"strconv"
	"strings"
	"testing"
)

func BenchmarkMatcher(b *testing.B) {
	for _, n := range []int{32, 256} {
		args := NewArgs(
			Arg("name", "app-"),
			Arg("name", `^/k8s_`),
			Arg("name", "nope"),
		)
		sources := make([]string, n)
		for i := range sources {
			sources[i] = "/k8s_pause_" + strconv.Itoa(i) + "_" + strings.Repeat("a", 16)
		}

		b.Run("Match/"+strconv.Itoa(n), func(b *testing.B) {
			b.ReportAllocs()
			var matched int
			for b.Loop() {
				matched = 0
				for _, source := range sources {
					if args.Match("name", source) {
						matched++
					}
				}
			}
			if matched != n {
				b.Fatalf("matched %d, want %d", matched, n)
			}
		})

		b.Run("Matcher/"+strconv.Itoa(n), func(b *testing.B) {
			b.ReportAllocs()
			var matched int
			for b.Loop() {
				matched = 0
				match := args.Matcher("name")
				for _, source := range sources {
					if match(source) {
						matched++
					}
				}
			}
			if matched != n {
				b.Fatalf("matched %d, want %d", matched, n)
			}
		})
	}
}
