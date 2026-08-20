package conformance

import (
	"gots/internal/source"
	"gots/internal/syntax/ast"
	"gots/internal/syntax/parser"
	"testing"
)

type parseCase struct {
	name   string
	source string
	mode   parser.SourceMode
	module bool
	valid  bool
}

// These pinned, dependency-free smoke cases exercise the same parse/recovery
// categories used by the external Test262 and TypeScript corpus runners.
func TestPinnedParserCorpus(t *testing.T) {
	cases := []parseCase{
		{name: "script-control-flow", source: "let total = 0; for (let i = 0; i < 4; i++) total += i;", valid: false},
		{name: "module-import-export", source: "import { value } from 'pkg'; export { value };", mode: parser.ModeTypeScript, module: true, valid: true},
		{name: "typescript-class", source: "interface User { id: number } class Admin extends Base { value = 1; }", mode: parser.ModeTypeScript, valid: true},
		{name: "tsx-element", source: "const view = <Panel />;", mode: parser.ModeTSX, valid: true},
		{name: "malformed-recovery", source: "function broken( { let = ; }", valid: false},
		{name: "early-error-return", source: "return value;", valid: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			program, diagnostics := parser.Parse(source.New(tc.name, tc.source), parser.ParseOptions{Mode: tc.mode, Module: tc.module})
			if program == nil {
				t.Fatal("parser returned nil program")
			}
			if issues := ast.Validate(program, len(tc.source)); len(issues) != 0 {
				t.Fatalf("invariants=%v", issues)
			}
			if tc.valid && len(diagnostics) != 0 {
				t.Fatalf("unexpected diagnostics=%v", diagnostics)
			}
			if !tc.valid && len(diagnostics) == 0 {
				t.Fatal("expected diagnostics")
			}
		})
	}
}
