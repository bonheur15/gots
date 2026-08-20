package parser

import (
	"fmt"
	"gots/internal/bytecode"
	"gots/internal/source"
	"gots/internal/syntax/scanner"
	"gots/internal/syntax/token"
)

type Parser struct {
	scan    *scanner.Scanner
	current token.Token
	code    []bytecode.Instruction
	consts  []string
	diags   []Diagnostic
}
type Diagnostic struct {
	Code, Message string
	Line, Column  int
}

func Compile(file source.File) ([]bytecode.Instruction, []string, []Diagnostic) {
	p := &Parser{scan: scanner.New(file)}
	p.next()
	p.program()
	return p.code, p.consts, p.diags
}
func (p *Parser) next() { p.current = p.scan.Next() }
func (p *Parser) error(msg string) {
	p.diags = append(p.diags, Diagnostic{"GOTS1001", msg, p.current.Line, p.current.Column})
	if p.current.Kind != token.EOF {
		p.next()
	}
}
func (p *Parser) accept(k token.Kind) bool {
	if p.current.Kind == k {
		p.next()
		return true
	}
	return false
}
func (p *Parser) expect(k token.Kind, msg string) bool {
	if p.accept(k) {
		return true
	}
	p.error(msg)
	return false
}
func (p *Parser) program() {
	for p.current.Kind != token.EOF {
		p.statement()
		p.accept(token.Semicolon)
	}
	p.code = append(p.code, bytecode.Instruction{Op: bytecode.OpReturn})
}
func (p *Parser) statement() {
	switch p.current.Kind {
	case token.LBrace:
		p.next()
		for p.current.Kind != token.RBrace && p.current.Kind != token.EOF {
			p.statement()
			p.accept(token.Semicolon)
		}
		p.expect(token.RBrace, "expected '}'")
	case token.Let, token.Const, token.Var:
		p.next()
		if p.current.Kind != token.Identifier {
			p.error("expected identifier")
			return
		}
		name := p.current.Text
		p.next()
		if p.accept(token.Colon) && p.current.Kind == token.Identifier {
			p.next()
		}
		if p.accept(token.Equal) {
			p.expression()
		} else {
			p.addConst("undefined")
		}
		p.emit(bytecode.Instruction{Op: bytecode.OpStore, Name: name})
	case token.If:
		p.next()
		p.expect(token.LParen, "expected '('")
		p.expression()
		p.expect(token.RParen, "expected ')'")
		jf := p.emit(bytecode.Instruction{Op: bytecode.OpJumpIfFalse, Arg: -1})
		p.statement()
		p.accept(token.Semicolon)
		if p.accept(token.Else) {
			je := p.emit(bytecode.Instruction{Op: bytecode.OpJump, Arg: -1})
			p.patch(jf, len(p.code))
			p.statement()
			p.patch(je, len(p.code))
		} else {
			p.patch(jf, len(p.code))
		}
	case token.While:
		p.next()
		start := len(p.code)
		p.expect(token.LParen, "expected '('")
		p.expression()
		p.expect(token.RParen, "expected ')'")
		jf := p.emit(bytecode.Instruction{Op: bytecode.OpJumpIfFalse, Arg: -1})
		p.statement()
		p.accept(token.Semicolon)
		p.emit(bytecode.Instruction{Op: bytecode.OpJump, Arg: start})
		p.patch(jf, len(p.code))
	default:
		p.expression()
		p.emit(bytecode.Instruction{Op: bytecode.OpPop})
	}
}
func (p *Parser) expression() { p.equality() }
func (p *Parser) equality() {
	p.relational()
	for p.current.Kind == token.EqualEqual || p.current.Kind == token.NotEqual {
		k := p.current.Kind
		p.next()
		p.relational()
		if k == token.EqualEqual {
			p.emit(bytecode.Instruction{Op: bytecode.OpEq})
		} else {
			p.emit(bytecode.Instruction{Op: bytecode.OpNe})
		}
	}
}
func (p *Parser) relational() {
	p.additive()
	for {
		k := p.current.Kind
		var op bytecode.Op
		switch k {
		case token.Less:
			op = bytecode.OpLt
		case token.Greater:
			op = bytecode.OpGt
		case token.LessEqual:
			op = bytecode.OpLe
		case token.GreaterEqual:
			op = bytecode.OpGe
		default:
			return
		}
		p.next()
		p.additive()
		p.emit(bytecode.Instruction{Op: op})
	}
}
func (p *Parser) additive() {
	p.term()
	for p.current.Kind == token.Plus || p.current.Kind == token.Minus {
		k := p.current.Kind
		p.next()
		p.term()
		if k == token.Plus {
			p.emit(bytecode.Instruction{Op: bytecode.OpAdd})
		} else {
			p.emit(bytecode.Instruction{Op: bytecode.OpSub})
		}
	}
}
func (p *Parser) term() {
	p.unary()
	for p.current.Kind == token.Star || p.current.Kind == token.Slash {
		k := p.current.Kind
		p.next()
		p.unary()
		if k == token.Star {
			p.emit(bytecode.Instruction{Op: bytecode.OpMul})
		} else {
			p.emit(bytecode.Instruction{Op: bytecode.OpDiv})
		}
	}
}
func (p *Parser) unary() {
	if p.accept(token.Minus) {
		p.unary()
		p.emit(bytecode.Instruction{Op: bytecode.OpNeg})
		return
	}
	if p.accept(token.Bang) {
		p.unary()
		p.emit(bytecode.Instruction{Op: bytecode.OpNot})
		return
	}
	p.factor()
}
func (p *Parser) factor() {
	switch p.current.Kind {
	case token.Number, token.String:
		p.addConst(p.current.Text)
		p.next()
	case token.True:
		p.addConst("true")
		p.next()
	case token.False:
		p.addConst("false")
		p.next()
	case token.Null:
		p.addConst("null")
		p.next()
	case token.Identifier:
		name := p.current.Text
		p.next()
		if p.accept(token.Equal) {
			p.expression()
			p.emit(bytecode.Instruction{Op: bytecode.OpStore, Name: name})
			p.emit(bytecode.Instruction{Op: bytecode.OpLoad, Name: name})
			return
		}
		if name == "console" && p.accept(token.Dot) && p.current.Text == "log" {
			p.next()
			p.expect(token.LParen, "expected '('")
			p.expression()
			p.expect(token.RParen, "expected ')' ")
			p.emit(bytecode.Instruction{Op: bytecode.OpPrint})
			return
		}
		p.emit(bytecode.Instruction{Op: bytecode.OpLoad, Name: name})
	case token.LParen:
		p.next()
		p.expression()
		p.expect(token.RParen, "expected ')' ")
	default:
		p.error(fmt.Sprintf("unexpected token %q", p.current.Text))
	}
}
func (p *Parser) addConst(v string) {
	p.emit(bytecode.Instruction{Op: bytecode.OpConst, Arg: len(p.consts)})
	p.consts = append(p.consts, v)
}
func (p *Parser) emit(i bytecode.Instruction) int { p.code = append(p.code, i); return len(p.code) - 1 }
func (p *Parser) patch(at, target int) {
	if at >= 0 && at < len(p.code) {
		p.code[at].Arg = target
	}
}
