package parser

import (
	"gots/internal/source"
	"testing"
)

func FuzzParseNeverPanics(f *testing.F) {
	f.Add("let x: number = 1; if (x) { x = x + 1; }")
	f.Add("function bad( {")
	f.Fuzz(func(t *testing.T, input string) {
		program, _ := Parse(source.New("fuzz.ts", input), ParseOptions{Mode: ModeTypeScript})
		if program == nil || program.Range.Start < 0 || program.Range.End > len(input) {
			t.Fatalf("invalid program span: %#v", program)
		}
	})
}
