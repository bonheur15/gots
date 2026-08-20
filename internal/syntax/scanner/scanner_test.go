package scanner

import (
	"gots/internal/source"
	"gots/internal/syntax/token"
	"testing"
)

func TestScannerTokens(t *testing.T) {
	s := New(source.New("x.ts", "let x = 12 + 'ok';"))
	want := []token.Kind{token.Let, token.Identifier, token.Equal, token.Number, token.Plus, token.String, token.Semicolon, token.EOF}
	for i, k := range want {
		if got := s.Next().Kind; got != k {
			t.Fatalf("token %d: got %v want %v", i, got, k)
		}
	}
}

func TestScannerSkipsCommentsAndCompares(t *testing.T) {
	s := New(source.New("x.ts", "/* a */ true != false"))
	if got := s.Next().Kind; got != token.True {
		t.Fatalf("got %v", got)
	}
	if got := s.Next().Kind; got != token.NotEqual {
		t.Fatalf("got %v", got)
	}
	if got := s.Next().Kind; got != token.False {
		t.Fatalf("got %v", got)
	}
}

func TestScannerUnicodeIdentifiersAndModernOperators(t *testing.T) {
	s := New(source.New("x.js", "let café = 1_000; café += 2; x === y && a ?? b => c"))
	want := []token.Kind{token.Let, token.Identifier, token.Equal, token.Number, token.Semicolon, token.Identifier, token.Plus, token.Equal, token.Number, token.Semicolon, token.Identifier, token.EqualEqualEqual, token.Identifier, token.AmpersandAmpersand, token.Identifier, token.QuestionQuestion, token.Identifier, token.Arrow, token.Identifier, token.EOF}
	for i, expected := range want {
		if got := s.Next().Kind; got != expected {
			t.Fatalf("token %d: got %v want %v", i, got, expected)
		}
	}
}

func TestScannerHashbangAndTemplate(t *testing.T) {
	s := New(source.New("x.js", "#!/usr/bin/env gots\n`hello ${name}`"))
	got := s.Next()
	if got.Kind != token.String || got.Text != "hello ${name}" {
		t.Fatalf("template=%#v", got)
	}
}

func TestScannerDistinguishesRegexFromDivision(t *testing.T) {
	s := New(source.New("regex.js", "const pattern = /a+/u; const quotient = value / 2;"))
	seenRegex, seenDivision := false, false
	for {
		t := s.Next()
		if t.Kind == token.Regex {
			seenRegex = true
		}
		if t.Kind == token.Slash {
			seenDivision = true
		}
		if t.Kind == token.EOF {
			break
		}
	}
	if !seenRegex || !seenDivision {
		t.Fatalf("regex=%v division=%v", seenRegex, seenDivision)
	}
}
