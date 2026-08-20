package gots

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestRunArithmeticAndConsole(t *testing.T) {
	var out bytes.Buffer
	e, err := New(Options{Stdout: &out, Limits: Limits{MaxSteps: 100}})
	if err != nil {
		t.Fatal(err)
	}
	v, ex, err := e.RunSource(context.Background(), Source{Name: "test.ts", Text: "let x = 2 + 3 * 4; console.log(x);"})
	if err != nil || ex != nil {
		t.Fatalf("run failed: err=%v exception=%v", err, ex)
	}
	if !v.IsUndefined() || out.String() != "14\n" {
		t.Fatalf("got value=%q output=%q", v.String(), out.String())
	}
}

func TestCompileDiagnostics(t *testing.T) {
	e, _ := New(Options{})
	_, ds := e.Compile(context.Background(), Source{Name: "bad.ts", Text: "let = 1;"}, CompileOptions{})
	if len(ds) == 0 || !strings.HasPrefix(ds[0].Code, "GOTS") {
		t.Fatalf("expected diagnostic, got %#v", ds)
	}
}

func TestStepLimit(t *testing.T) {
	e, _ := New(Options{Limits: Limits{MaxSteps: 1}})
	_, ex, err := e.RunSource(context.Background(), Source{Name: "limited.ts", Text: "1 + 2;"})
	if err != nil || ex == nil {
		t.Fatalf("expected execution exception, err=%v ex=%v", err, ex)
	}
}

func TestControlFlowAndComments(t *testing.T) {
	var out bytes.Buffer
	e, _ := New(Options{Stdout: &out, Limits: Limits{MaxSteps: 200}})
	source := "// counter\nlet x = 0; while (x < 3) { console.log(x); x = x + 1; } if (x == 3) { console.log(true); }"
	_, ex, err := e.RunSource(context.Background(), Source{Name: "control.ts", Text: source})
	if err != nil || ex != nil {
		t.Fatalf("run failed: err=%v ex=%v", err, ex)
	}
	if got, want := out.String(), "0\n1\n2\ntrue\n"; got != want {
		t.Fatalf("output=%q want=%q", got, want)
	}
}

func TestDiagnosticRenderers(t *testing.T) {
	d := Diagnostic{Code: "GOTS0001", Message: "bad input", File: "x.ts", Line: 2, Column: 4, Notes: []string{"check the expression"}}
	if got := d.FormatText(); !strings.Contains(got, "x.ts:2:4: error: GOTS0001: bad input") {
		t.Fatalf("text=%q", got)
	}
	b, err := d.JSON()
	if err != nil || !strings.Contains(string(b), "GOTS0001") {
		t.Fatalf("json=%s err=%v", b, err)
	}
}
