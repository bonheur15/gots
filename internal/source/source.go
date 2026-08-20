package source

type File struct {
	Name, Text string
	Lines      []int
}

type Span struct{ Start, End int }
type Position struct{ Offset, Line, Column, UTF16Column int }

func New(name, text string) File {
	f := File{Name: name, Text: text, Lines: []int{0}}
	for i, r := range text {
		if r == '\n' {
			f.Lines = append(f.Lines, i+1)
		}
	}
	return f
}

func (f File) Position(offset int) (line, column int) {
	if offset < 0 {
		offset = 0
	}
	if offset > len(f.Text) {
		offset = len(f.Text)
	}
	line = 1
	for i, start := range f.Lines {
		if start > offset {
			break
		}
		line = i + 1
	}
	start := f.Lines[line-1]
	return line, offset - start + 1
}

func (f File) Locate(offset int) Position {
	line, column := f.Position(offset)
	start := f.Lines[line-1]
	utf16 := 0
	for _, r := range f.Text[start:offset] {
		if r > 0xffff {
			utf16 += 2
		} else {
			utf16++
		}
	}
	return Position{Offset: offset, Line: line, Column: column, UTF16Column: utf16 + 1}
}

func (f File) TextSpan(span Span) string {
	start, end := span.Start, span.End
	if start < 0 {
		start = 0
	}
	if end < start {
		end = start
	}
	if start > len(f.Text) {
		start = len(f.Text)
	}
	if end > len(f.Text) {
		end = len(f.Text)
	}
	return f.Text[start:end]
}
