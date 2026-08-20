package scanner

import (
	"gots/internal/source"
	"testing"
)

func FuzzScannerNeverPanics(f *testing.F) {
	f.Add("let x = 1 + 2;")
	f.Add("/* comment */ `template` // line")
	f.Fuzz(func(t *testing.T, input string) {
		s := New(source.New("fuzz.ts", input))
		for i := 0; i < len(input)+2; i++ {
			if s.Next().Kind == 0 {
				break
			}
		}
	})
}
