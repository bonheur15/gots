package token

type Kind uint8

const (
	EOF Kind = iota
	Identifier
	Number
	String
	Plus
	Minus
	Star
	Slash
	Equal
	Semicolon
	LParen
	RParen
	LBrace
	RBrace
	Comma
	Dot
	Let
	Const
	Var
	True
	False
	Null
	If
	Else
	While
	EqualEqual
	NotEqual
	Less
	Greater
	LessEqual
	GreaterEqual
	Bang
	Colon
	Question
	Function
	Return
	Break
	Continue
	Interface
	Type
	As
	Satisfies
	Do
	For
	Switch
	Case
	Default
	Throw
	Try
	Catch
	Finally
	Class
	Extends
	New
	This
	Super
	Import
	Export
	From
	AsKeyword
	Async
	Await
	Yield
	Of
	In
	Instanceof
	Delete
	Typeof
	Void
	With
	Debugger
	Enum
	Namespace
	Declare
	Abstract
	Public
	Private
	Protected
	Readonly
	Implements
	AmpersandAmpersand
	PipePipe
	QuestionQuestion
	EqualEqualEqual
	NotEqualEqual
	PlusPlus
	MinusMinus
	Arrow
	Ellipsis
	Backtick
	LBracket
	RBracket
	At
	Regex
	Pipe
	Ampersand
)

type Token struct {
	Kind         Kind
	Text         string
	Offset, End  int
	Line, Column int
}
