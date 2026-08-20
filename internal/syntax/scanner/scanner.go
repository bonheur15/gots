package scanner

import (
	"gots/internal/source"
	"gots/internal/syntax/token"
	"strconv"
	"unicode"
	"unicode/utf8"
)

type Scanner struct {
	file   source.File
	offset int
	last   token.Kind
}

func New(file source.File) *Scanner               { return &Scanner{file: file} }
func (s *Scanner) emit(t token.Token) token.Token { s.last = t.Kind; return t }
func (s *Scanner) canStartRegex() bool {
	switch s.last {
	case token.EOF, token.Equal, token.LParen, token.LBrace, token.LBracket, token.Comma, token.Colon, token.Semicolon, token.Return, token.Throw, token.Case, token.Question, token.Arrow:
		return true
	default:
		return s.last == 0
	}
}
func (s *Scanner) Next() token.Token {
	for s.offset < len(s.file.Text) {
		if s.offset == 0 && len(s.file.Text) >= 2 && s.file.Text[0:2] == "#!" {
			for s.offset < len(s.file.Text) && s.file.Text[s.offset] != '\n' {
				s.offset++
			}
			continue
		}
		if s.file.Text[s.offset] == '/' && s.offset+1 < len(s.file.Text) && s.file.Text[s.offset+1] == '/' {
			s.offset += 2
			for s.offset < len(s.file.Text) && s.file.Text[s.offset] != '\n' {
				s.offset++
			}
			continue
		}
		if s.file.Text[s.offset] == '/' && s.offset+1 < len(s.file.Text) && s.file.Text[s.offset+1] == '*' {
			s.offset += 2
			for s.offset+1 < len(s.file.Text) && !(s.file.Text[s.offset] == '*' && s.file.Text[s.offset+1] == '/') {
				s.offset++
			}
			if s.offset+1 < len(s.file.Text) {
				s.offset += 2
			}
			continue
		}
		r, size := utf8.DecodeRuneInString(s.file.Text[s.offset:])
		if unicode.IsSpace(r) {
			s.offset += size
			continue
		}
		break
	}
	start := s.offset
	line, col := s.file.Position(start)
	if start >= len(s.file.Text) {
		return s.emit(token.Token{Kind: token.EOF, Offset: start, End: start, Line: line, Column: col})
	}
	c := s.file.Text[s.offset]
	if c == '/' && s.canStartRegex() {
		s.offset++
		inClass, escaped := false, false
		for s.offset < len(s.file.Text) {
			ch := s.file.Text[s.offset]
			s.offset++
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == '[' {
				inClass = true
				continue
			}
			if ch == ']' {
				inClass = false
				continue
			}
			if ch == '/' && !inClass {
				for s.offset < len(s.file.Text) {
					r := s.file.Text[s.offset]
					if !(unicode.IsLetter(rune(r)) || unicode.IsDigit(rune(r))) {
						break
					}
					s.offset++
				}
				return s.emit(token.Token{Kind: token.Regex, Text: s.file.Text[start:s.offset], Offset: start, End: s.offset, Line: line, Column: col})
			}
		}
		return s.emit(token.Token{Kind: token.Regex, Text: s.file.Text[start:s.offset], Offset: start, End: s.offset, Line: line, Column: col})
	}
	if c >= '0' && c <= '9' {
		if c == '0' && s.offset+1 < len(s.file.Text) {
			switch s.file.Text[s.offset+1] {
			case 'x', 'X', 'b', 'B', 'o', 'O':
				s.offset += 2
				for s.offset < len(s.file.Text) && (s.file.Text[s.offset] == '_' || unicode.IsDigit(rune(s.file.Text[s.offset])) || (s.file.Text[s.offset] >= 'a' && s.file.Text[s.offset] <= 'f') || (s.file.Text[s.offset] >= 'A' && s.file.Text[s.offset] <= 'F')) {
					s.offset++
				}
				if s.offset < len(s.file.Text) && s.file.Text[s.offset] == 'n' {
					s.offset++
				}
				return s.emit(token.Token{Kind: token.Number, Text: s.file.Text[start:s.offset], Offset: start, End: s.offset, Line: line, Column: col})
			}
		}
		for s.offset < len(s.file.Text) && ((s.file.Text[s.offset] >= '0' && s.file.Text[s.offset] <= '9') || s.file.Text[s.offset] == '_' || s.file.Text[s.offset] == '.') {
			s.offset++
		}
		if s.offset < len(s.file.Text) && (s.file.Text[s.offset] == 'e' || s.file.Text[s.offset] == 'E') {
			s.offset++
			if s.offset < len(s.file.Text) && (s.file.Text[s.offset] == '+' || s.file.Text[s.offset] == '-') {
				s.offset++
			}
			for s.offset < len(s.file.Text) && (s.file.Text[s.offset] == '_' || (s.file.Text[s.offset] >= '0' && s.file.Text[s.offset] <= '9')) {
				s.offset++
			}
		}
		if s.offset < len(s.file.Text) && s.file.Text[s.offset] == 'n' {
			s.offset++
		}
		return s.emit(token.Token{Kind: token.Number, Text: s.file.Text[start:s.offset], Offset: start, End: s.offset, Line: line, Column: col})
	}
	if c == '\'' || c == '"' || c == '`' {
		quote := c
		s.offset++
		for s.offset < len(s.file.Text) && s.file.Text[s.offset] != quote {
			if s.file.Text[s.offset] == '\\' && s.offset+1 < len(s.file.Text) {
				s.offset += 2
			} else {
				_, n := utf8.DecodeRuneInString(s.file.Text[s.offset:])
				if n == 0 {
					n = 1
				}
				s.offset += n
			}
		}
		if s.offset < len(s.file.Text) {
			s.offset++
		}
		end := s.offset
		if end > start+1 && s.file.Text[end-1] == quote {
			end--
		}
		raw := s.file.Text[start+1 : end]
		if quote != '`' {
			if v, err := strconv.Unquote(string(quote) + raw + string(quote)); err == nil {
				raw = v
			}
		}
		return s.emit(token.Token{Kind: token.String, Text: raw, Offset: start, End: s.offset, Line: line, Column: col})
	}
	r, _ := utf8.DecodeRuneInString(s.file.Text[start:])
	if unicode.IsLetter(r) || unicode.Is(unicode.Mn, r) || c == '_' || c == '$' {
		for s.offset < len(s.file.Text) {
			r, n := utf8.DecodeRuneInString(s.file.Text[s.offset:])
			if !(unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) || r == '_' || r == '$') {
				break
			}
			s.offset += n
		}
		text := s.file.Text[start:s.offset]
		k := token.Identifier
		switch text {
		case "let":
			k = token.Let
		case "const":
			k = token.Const
		case "var":
			k = token.Var
		case "true":
			k = token.True
		case "false":
			k = token.False
		case "null":
			k = token.Null
		case "if":
			k = token.If
		case "else":
			k = token.Else
		case "while":
			k = token.While
		case "function":
			k = token.Function
		case "return":
			k = token.Return
		case "break":
			k = token.Break
		case "continue":
			k = token.Continue
		case "interface":
			k = token.Interface
		case "type":
			k = token.Type
		case "as":
			k = token.As
		case "satisfies":
			k = token.Satisfies
		case "do":
			k = token.Do
		case "for":
			k = token.For
		case "switch":
			k = token.Switch
		case "case":
			k = token.Case
		case "default":
			k = token.Default
		case "throw":
			k = token.Throw
		case "try":
			k = token.Try
		case "catch":
			k = token.Catch
		case "finally":
			k = token.Finally
		case "class":
			k = token.Class
		case "extends":
			k = token.Extends
		case "new":
			k = token.New
		case "this":
			k = token.This
		case "super":
			k = token.Super
		case "import":
			k = token.Import
		case "export":
			k = token.Export
		case "from":
			k = token.From
		case "async":
			k = token.Async
		case "await":
			k = token.Await
		case "yield":
			k = token.Yield
		case "of":
			k = token.Of
		case "in":
			k = token.In
		case "instanceof":
			k = token.Instanceof
		case "delete":
			k = token.Delete
		case "typeof":
			k = token.Typeof
		case "void":
			k = token.Void
		case "with":
			k = token.With
		case "debugger":
			k = token.Debugger
		case "enum":
			k = token.Enum
		case "namespace":
			k = token.Namespace
		case "declare":
			k = token.Declare
		case "abstract":
			k = token.Abstract
		case "public":
			k = token.Public
		case "private":
			k = token.Private
		case "protected":
			k = token.Protected
		case "readonly":
			k = token.Readonly
		case "implements":
			k = token.Implements
		}
		return s.emit(token.Token{Kind: k, Text: text, Offset: start, End: s.offset, Line: line, Column: col})
	}
	s.offset++
	kind := token.EOF
	switch c {
	case '*':
		kind = token.Star
	case '/':
		kind = token.Slash
	case '=':
		kind = token.Equal
		if s.offset < len(s.file.Text) && s.file.Text[s.offset] == '=' {
			s.offset++
			kind = token.EqualEqual
			if s.offset < len(s.file.Text) && s.file.Text[s.offset] == '=' {
				s.offset++
				kind = token.EqualEqualEqual
			}
		} else if s.offset < len(s.file.Text) && s.file.Text[s.offset] == '>' {
			s.offset++
			kind = token.Arrow
		}
	case '!':
		kind = token.Bang
		if s.offset < len(s.file.Text) && s.file.Text[s.offset] == '=' {
			s.offset++
			kind = token.NotEqual
			if s.offset < len(s.file.Text) && s.file.Text[s.offset] == '=' {
				s.offset++
				kind = token.NotEqualEqual
			}
		}
	case '<':
		kind = token.Less
		if s.offset < len(s.file.Text) && s.file.Text[s.offset] == '=' {
			s.offset++
			kind = token.LessEqual
		}
	case '>':
		kind = token.Greater
		if s.offset < len(s.file.Text) && s.file.Text[s.offset] == '=' {
			s.offset++
			kind = token.GreaterEqual
		}
	case ':':
		kind = token.Colon
	case '?':
		kind = token.Question
		if s.offset < len(s.file.Text) && s.file.Text[s.offset] == '?' {
			s.offset++
			kind = token.QuestionQuestion
		}
	case '|':
		if s.offset < len(s.file.Text) && s.file.Text[s.offset] == '|' {
			s.offset++
			kind = token.PipePipe
		} else {
			kind = token.Pipe
		}
	case '+':
		kind = token.Plus
		if s.offset < len(s.file.Text) && s.file.Text[s.offset] == '+' {
			s.offset++
			kind = token.PlusPlus
		}
	case '-':
		kind = token.Minus
		if s.offset < len(s.file.Text) && s.file.Text[s.offset] == '-' {
			s.offset++
			kind = token.MinusMinus
		}
	case '.':
		kind = token.Dot
		if s.offset+1 < len(s.file.Text) && s.file.Text[s.offset] == '.' && s.file.Text[s.offset+1] == '.' {
			s.offset += 2
			kind = token.Ellipsis
		}
	case '&':
		if s.offset < len(s.file.Text) && s.file.Text[s.offset] == '&' {
			s.offset++
			kind = token.AmpersandAmpersand
		} else {
			kind = token.Ampersand
		}
	case ';':
		kind = token.Semicolon
	case '(':
		kind = token.LParen
	case ')':
		kind = token.RParen
	case '{':
		kind = token.LBrace
	case '}':
		kind = token.RBrace
	case '[':
		kind = token.LBracket
	case ']':
		kind = token.RBracket
	case '@':
		kind = token.At
	case ',':
		kind = token.Comma
	}
	return s.emit(token.Token{Kind: kind, Text: s.file.Text[start:s.offset], Offset: start, End: s.offset, Line: line, Column: col})
}
