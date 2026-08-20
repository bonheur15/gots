package source

import "testing"

func TestPosition(t *testing.T) {
	f := New("x.ts", "a\nbb")
	line, col := f.Position(2)
	if line != 2 || col != 1 {
		t.Fatalf("got %d:%d", line, col)
	}
}

func TestLocateTracksUTF16(t *testing.T) {
	f := New("x.ts", "😀x")
	p := f.Locate(len("😀"))
	if p.Line != 1 || p.Column != 5 || p.UTF16Column != 3 {
		t.Fatalf("got %#v", p)
	}
}
