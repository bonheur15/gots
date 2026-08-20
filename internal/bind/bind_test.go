package bind

import (
	"gots/internal/source"
	"gots/internal/syntax/parser"
	"testing"
)

func TestDuplicateAndConstAssignment(t *testing.T) {
	p, parseDiagnostics := parser.Parse(source.New("x.js", "let x = 1; let x = 2; const y = 1; y = 2;"), parser.ParseOptions{})
	if len(parseDiagnostics) != 0 {
		t.Fatalf("parse diagnostics=%v", parseDiagnostics)
	}
	r := Analyze(p)
	if len(r.Diagnostics) != 2 {
		t.Fatalf("diagnostics=%v", r.Diagnostics)
	}
}

func TestFunctionParametersAndCapturedBindings(t *testing.T) {
	p, parseDiagnostics := parser.Parse(source.New("capture.js", "let outer = 1; function add(value) { return outer + value; }"), parser.ParseOptions{})
	if len(parseDiagnostics) != 0 {
		t.Fatalf("parse diagnostics=%v", parseDiagnostics)
	}
	r := Analyze(p)
	if len(r.Diagnostics) != 0 {
		t.Fatalf("bind diagnostics=%v", r.Diagnostics)
	}
	outer := r.Global.Symbols["outer"]
	if outer == nil || !outer.Captured || outer.References != 1 {
		t.Fatalf("outer=%#v", outer)
	}
	if r.Global.Symbols["add"] == nil {
		t.Fatal("function declaration was not bound")
	}
	if len(r.Global.Children) != 1 || len(r.Global.Children[0].Symbols) < 2 {
		t.Fatalf("function scope=%#v", r.Global.Children)
	}
}

func TestDestructuringBindings(t *testing.T) {
	p, diagnostics := parser.Parse(source.New("pattern.ts", "const {id, name} = user; let [first, second] = values;"), parser.ParseOptions{Mode: parser.ModeTypeScript})
	if len(diagnostics) != 0 {
		t.Fatalf("parse diagnostics=%v", diagnostics)
	}
	r := Analyze(p)
	for _, name := range []string{"id", "name", "first", "second"} {
		if r.Global.Symbols[name] == nil {
			t.Fatalf("missing binding %s", name)
		}
	}
}
