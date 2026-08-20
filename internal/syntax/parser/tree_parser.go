package parser

import (
	"fmt"
	"gots/internal/source"
	"gots/internal/syntax/ast"
	"gots/internal/syntax/scanner"
	"gots/internal/syntax/token"
	"strings"
)

type SourceMode uint8

const (
	ModeJavaScript SourceMode = iota
	ModeTypeScript
	ModeTSX
)

type ParseOptions struct {
	Mode   SourceMode
	Module bool
}
type ParseDiagnostic struct {
	Code, Message string
	Span          source.Span
	Line, Column  int
}

type TreeParser struct {
	file          source.File
	scan          *scanner.Scanner
	current       token.Token
	options       ParseOptions
	lookahead     *token.Token
	diagnostics   []ParseDiagnostic
	loopDepth     int
	breakDepth    int
	functionDepth int
	labels        []string
}

func Parse(file source.File, options ParseOptions) (*ast.Program, []ParseDiagnostic) {
	p := &TreeParser{file: file, scan: scanner.New(file), options: options}
	p.next()
	program := p.parseProgram()
	return program, p.diagnostics
}
func (p *TreeParser) next() {
	if p.lookahead != nil {
		p.current = *p.lookahead
		p.lookahead = nil
		return
	}
	p.current = p.scan.Next()
}
func (p *TreeParser) peek() token.Token {
	if p.lookahead == nil {
		t := p.scan.Next()
		p.lookahead = &t
	}
	return *p.lookahead
}
func (p *TreeParser) span(start int) source.Span {
	return source.Span{Start: start, End: p.current.End}
}
func (p *TreeParser) diag(code, msg string) {
	p.diagnostics = append(p.diagnostics, ParseDiagnostic{Code: code, Message: msg, Span: source.Span{Start: p.current.Offset, End: p.current.End}, Line: p.current.Line, Column: p.current.Column})
	p.recover()
}
func (p *TreeParser) recover() {
	for p.current.Kind != token.EOF && p.current.Kind != token.Semicolon && p.current.Kind != token.RBrace {
		p.next()
	}
	p.accept(token.Semicolon)
}
func (p *TreeParser) accept(k token.Kind) bool {
	if p.current.Kind == k {
		p.next()
		return true
	}
	return false
}
func (p *TreeParser) expect(k token.Kind, msg string) bool {
	if p.accept(k) {
		return true
	}
	p.diag("GOTS2001", msg)
	return false
}
func (p *TreeParser) parseProgram() *ast.Program {
	body := []ast.Statement{}
	start := 0
	for p.current.Kind != token.EOF {
		before := p.current
		stmt := p.statement()
		if stmt != nil {
			body = append(body, stmt)
		} else if before.Offset == p.current.Offset && p.current.Kind != token.EOF {
			p.next()
		}
		p.accept(token.Semicolon)
	}
	return &ast.Program{Range: source.Span{Start: start, End: len(p.file.Text)}, Body: body, Module: p.options.Module}
}
func (p *TreeParser) statement() ast.Statement {
	if p.current.Kind == token.Identifier && p.peek().Kind == token.Colon {
		start, label := p.current.Offset, p.current.Text
		p.next()
		p.next()
		p.labels = append(p.labels, label)
		body := p.statement()
		p.labels = p.labels[:len(p.labels)-1]
		end := p.current.Offset
		if body != nil {
			end = body.Span().End
		}
		return &ast.LabeledStatement{Range: source.Span{Start: start, End: end}, Label: label, Body: body}
	}
	switch p.current.Kind {
	case token.Semicolon:
		start := p.current.Offset
		p.next()
		return &ast.EmptyStatement{Range: source.Span{Start: start, End: p.current.Offset}}
	case token.LBrace:
		return p.block()
	case token.Let, token.Const, token.Var:
		if p.current.Kind == token.Const && p.peek().Kind == token.Enum {
			p.next()
			return p.enumDeclaration(true)
		}
		return p.variable()
	case token.If:
		return p.ifStatement()
	case token.While:
		return p.whileStatement()
	case token.Do:
		return p.doWhileStatement()
	case token.For:
		return p.forStatement()
	case token.Switch:
		return p.switchStatement()
	case token.Try:
		return p.tryStatement()
	case token.Function:
		return p.functionDeclaration()
	case token.Async:
		if p.peek().Kind == token.Function {
			p.next()
			declaration := p.functionDeclaration()
			if fn, ok := declaration.(*ast.FunctionDeclaration); ok {
				fn.Async = true
			}
			return declaration
		}
		start := p.current.Offset
		expr := p.expression()
		if expr == nil {
			return nil
		}
		return &ast.ExpressionStatement{Range: source.Span{Start: start, End: expr.Span().End}, Expression: expr}
	case token.Class:
		return p.classDeclaration()
	case token.Import:
		return p.moduleDeclaration(false)
	case token.Export:
		return p.moduleDeclaration(true)
	case token.At:
		return p.decoratedStatement()
	case token.Return:
		if p.functionDepth == 0 {
			t := p.current
			p.diagnostics = append(p.diagnostics, ParseDiagnostic{Code: "GOTS2010", Message: "return is only valid inside a function", Span: source.Span{Start: t.Offset, End: t.End}, Line: t.Line, Column: t.Column})
		}
		return p.returnStatement()
	case token.Throw:
		return p.throwStatement()
	case token.Break:
		start := p.current.Offset
		end := p.current.End
		line, column := p.current.Line, p.current.Column
		p.next()
		label := ""
		if p.current.Kind == token.Identifier {
			label = p.current.Text
			p.next()
		}
		if label != "" && !p.hasLabel(label) {
			p.diagnostics = append(p.diagnostics, ParseDiagnostic{Code: "GOTS2030", Message: "unknown break label " + label, Span: source.Span{Start: start, End: p.current.Offset}, Line: line, Column: column})
		}
		if p.breakDepth == 0 {
			p.diagnostics = append(p.diagnostics, ParseDiagnostic{Code: "GOTS2011", Message: "break is only valid inside a loop", Span: source.Span{Start: start, End: end}, Line: line, Column: column})
		}
		return &ast.BreakStatement{Range: source.Span{Start: start, End: end}, Label: label}
	case token.Continue:
		start := p.current.Offset
		end := p.current.End
		line, column := p.current.Line, p.current.Column
		p.next()
		label := ""
		if p.current.Kind == token.Identifier {
			label = p.current.Text
			p.next()
		}
		if label != "" && !p.hasLabel(label) {
			p.diagnostics = append(p.diagnostics, ParseDiagnostic{Code: "GOTS2031", Message: "unknown continue label " + label, Span: source.Span{Start: start, End: p.current.Offset}, Line: line, Column: column})
		}
		if p.loopDepth == 0 {
			p.diagnostics = append(p.diagnostics, ParseDiagnostic{Code: "GOTS2012", Message: "continue is only valid inside a loop", Span: source.Span{Start: start, End: end}, Line: line, Column: column})
		}
		return &ast.ContinueStatement{Range: source.Span{Start: start, End: end}, Label: label}
	case token.Interface, token.Type, token.Enum, token.Namespace, token.Declare:
		if p.options.Mode == ModeJavaScript {
			p.diag("GOTS2002", "TypeScript declaration requires TypeScript source mode")
			return nil
		}
		start := p.current.Offset
		if p.current.Kind == token.Enum {
			return p.enumDeclaration(false)
		}
		if p.current.Kind == token.Namespace {
			return p.namespaceDeclaration()
		}
		p.next()
		name := ""
		if p.current.Kind == token.Identifier {
			name = p.current.Text
			p.next()
		}
		p.skipTypeDeclaration()
		return &ast.TypeDeclaration{Range: source.Span{Start: start, End: p.current.Offset}, Name: name}
	default:
		start := p.current.Offset
		expr := p.expression()
		if expr == nil {
			return nil
		}
		return &ast.ExpressionStatement{Range: source.Span{Start: start, End: expr.Span().End}, Expression: expr}
	}
}

func (p *TreeParser) hasLabel(label string) bool {
	for i := len(p.labels) - 1; i >= 0; i-- {
		if p.labels[i] == label {
			return true
		}
	}
	return false
}
func (p *TreeParser) block() ast.Statement {
	start := p.current.Offset
	p.next()
	body := []ast.Statement{}
	for p.current.Kind != token.RBrace && p.current.Kind != token.EOF {
		if s := p.statement(); s != nil {
			body = append(body, s)
		}
		p.accept(token.Semicolon)
	}
	end := p.current.End
	p.expect(token.RBrace, "expected '}'")
	return &ast.Block{Range: source.Span{Start: start, End: end}, Body: body}
}
func (p *TreeParser) variable() ast.Statement {
	start := p.current.Offset
	k := ast.VarLet
	if p.current.Kind == token.Const {
		k = ast.VarConst
	}
	if p.current.Kind == token.Var {
		k = ast.VarVar
	}
	p.next()
	if p.current.Kind != token.Identifier && p.current.Kind != token.LBrace && p.current.Kind != token.LBracket {
		p.diag("GOTS2003", "expected variable name")
		return nil
	}
	if p.current.Kind == token.LBrace || p.current.Kind == token.LBracket {
		pattern := p.pattern()
		end := pattern.Span().End
		var init ast.Expression
		if p.accept(token.Equal) {
			init = p.expression()
			if init != nil {
				end = init.Span().End
			}
		}
		return &ast.VariableDeclaration{Range: source.Span{Start: start, End: end}, Kind: k, Pattern: pattern, Init: init}
	}
	name := p.current.Text
	end := p.current.End
	p.next()
	typ := ""
	if p.accept(token.Colon) {
		typ = p.parseTypeText()
		if typ == "" {
			p.diag("GOTS2004", "expected TypeScript type")
		}
	}
	var init ast.Expression
	if p.accept(token.Equal) {
		init = p.expression()
		if init != nil {
			end = init.Span().End
		}
	}
	if k == ast.VarConst && init == nil {
		p.diagnostics = append(p.diagnostics, ParseDiagnostic{Code: "GOTS2029", Message: "const declaration requires an initializer", Span: source.Span{Start: start, End: end}, Line: p.current.Line, Column: p.current.Column})
	}
	return &ast.VariableDeclaration{Range: source.Span{Start: start, End: end}, Kind: k, Name: name, Type: typ, Init: init}
}

func (p *TreeParser) pattern() ast.Expression {
	if p.current.Kind != token.LBrace && p.current.Kind != token.LBracket {
		return nil
	}
	return p.primary()
}

func (p *TreeParser) decoratedStatement() ast.Statement {
	start := p.current.Offset
	decorators := []ast.Expression{}
	for p.accept(token.At) {
		decorator := p.expression()
		if decorator != nil {
			decorators = append(decorators, decorator)
		}
	}
	declaration := p.statement()
	end := p.current.Offset
	if declaration != nil {
		end = declaration.Span().End
	}
	return &ast.DecoratedStatement{Range: source.Span{Start: start, End: end}, Decorators: decorators, Declaration: declaration}
}
func (p *TreeParser) ifStatement() ast.Statement {
	start := p.current.Offset
	p.next()
	p.expect(token.LParen, "expected '('")
	test := p.expression()
	p.expect(token.RParen, "expected ')' ")
	cons := p.statement()
	var alt ast.Statement
	if p.accept(token.Else) {
		alt = p.statement()
	}
	end := p.current.Offset
	if alt != nil {
		end = alt.Span().End
	} else if cons != nil {
		end = cons.Span().End
	}
	return &ast.IfStatement{Range: source.Span{Start: start, End: end}, Test: test, Consequent: cons, Alternate: alt}
}
func (p *TreeParser) whileStatement() ast.Statement {
	start := p.current.Offset
	p.next()
	p.expect(token.LParen, "expected '('")
	test := p.expression()
	p.expect(token.RParen, "expected ')' ")
	p.loopDepth++
	p.breakDepth++
	body := p.statement()
	p.loopDepth--
	p.breakDepth--
	end := p.current.Offset
	if body != nil {
		end = body.Span().End
	}
	return &ast.WhileStatement{Range: source.Span{Start: start, End: end}, Test: test, Body: body}
}

func (p *TreeParser) doWhileStatement() ast.Statement {
	start := p.current.Offset
	p.next()
	p.loopDepth++
	p.breakDepth++
	body := p.statement()
	p.loopDepth--
	p.breakDepth--
	if p.current.Kind != token.While {
		p.diag("GOTS2018", "expected while after do body")
		return &ast.DoWhileStatement{Range: source.Span{Start: start, End: p.current.Offset}, Body: body}
	}
	p.next()
	p.expect(token.LParen, "expected '(' after while")
	test := p.expression()
	p.expect(token.RParen, "expected ')' after do-while test")
	end := p.current.Offset
	if test != nil {
		end = test.Span().End
	}
	return &ast.DoWhileStatement{Range: source.Span{Start: start, End: end}, Body: body, Test: test}
}

func (p *TreeParser) forStatement() ast.Statement {
	start := p.current.Offset
	p.next()
	p.expect(token.LParen, "expected '(' after for")
	var init ast.Statement
	if p.current.Kind != token.Semicolon {
		if p.current.Kind == token.Let || p.current.Kind == token.Const || p.current.Kind == token.Var {
			init = p.variable()
		} else if e := p.expression(); e != nil {
			init = &ast.ExpressionStatement{Range: e.Span(), Expression: e}
		}
	}
	inLoop, ofLoop := false, false
	if p.current.Kind == token.In {
		inLoop = true
		p.next()
	}
	if p.current.Kind == token.Of {
		ofLoop = true
		p.next()
	}
	if inLoop || ofLoop {
		right := p.expression()
		p.expect(token.RParen, "expected ')' after for-in/of")
		p.loopDepth++
		p.breakDepth++
		body := p.statement()
		p.loopDepth--
		p.breakDepth--
		end := p.current.Offset
		if body != nil {
			end = body.Span().End
		}
		return &ast.ForStatement{Range: source.Span{Start: start, End: end}, Init: init, Test: right, Body: body, In: inLoop, Of: ofLoop}
	}
	p.expect(token.Semicolon, "expected ';' in for statement")
	var test ast.Expression
	if p.current.Kind != token.Semicolon {
		test = p.expression()
	}
	p.expect(token.Semicolon, "expected second ';' in for statement")
	var update ast.Expression
	if p.current.Kind != token.RParen {
		update = p.expression()
	}
	p.expect(token.RParen, "expected ')' after for clauses")
	p.loopDepth++
	p.breakDepth++
	body := p.statement()
	p.loopDepth--
	p.breakDepth--
	end := p.current.Offset
	if body != nil {
		end = body.Span().End
	}
	return &ast.ForStatement{Range: source.Span{Start: start, End: end}, Init: init, Test: test, Update: update, Body: body}
}

func (p *TreeParser) switchStatement() ast.Statement {
	start := p.current.Offset
	p.next()
	p.expect(token.LParen, "expected '(' after switch")
	discriminant := p.expression()
	p.expect(token.RParen, "expected ')' after switch expression")
	p.expect(token.LBrace, "expected '{' after switch")
	p.breakDepth++
	cases := []ast.SwitchCase{}
	for p.current.Kind != token.RBrace && p.current.Kind != token.EOF {
		caseStart := p.current.Offset
		var test ast.Expression
		if p.accept(token.Case) {
			test = p.expression()
		} else if p.accept(token.Default) {
		} else {
			p.diag("GOTS2019", "expected case or default")
			continue
		}
		p.expect(token.Colon, "expected ':' after switch label")
		consequent := []ast.Statement{}
		for p.current.Kind != token.Case && p.current.Kind != token.Default && p.current.Kind != token.RBrace && p.current.Kind != token.EOF {
			if s := p.statement(); s != nil {
				consequent = append(consequent, s)
			}
			p.accept(token.Semicolon)
		}
		end := p.current.Offset
		if len(consequent) > 0 {
			end = consequent[len(consequent)-1].Span().End
		}
		cases = append(cases, ast.SwitchCase{Range: source.Span{Start: caseStart, End: end}, Test: test, Consequent: consequent})
	}
	end := p.current.End
	p.expect(token.RBrace, "expected '}' after switch")
	p.breakDepth--
	return &ast.SwitchStatement{Range: source.Span{Start: start, End: end}, Discriminant: discriminant, Cases: cases}
}

func (p *TreeParser) tryStatement() ast.Statement {
	start := p.current.Offset
	p.next()
	body, _ := p.block().(*ast.Block)
	catchParam := ""
	var catchBody, finallyBody *ast.Block
	if p.accept(token.Catch) {
		if p.accept(token.LParen) {
			if p.current.Kind == token.Identifier {
				catchParam = p.current.Text
				p.next()
			} else {
				p.diag("GOTS2020", "expected catch binding")
			}
			p.expect(token.RParen, "expected ')' after catch binding")
		}
		if p.current.Kind == token.LBrace {
			catchBody, _ = p.block().(*ast.Block)
		} else {
			p.diag("GOTS2021", "expected catch body")
		}
	}
	if p.accept(token.Finally) {
		if p.current.Kind == token.LBrace {
			finallyBody, _ = p.block().(*ast.Block)
		} else {
			p.diag("GOTS2022", "expected finally body")
		}
	}
	if catchBody == nil && finallyBody == nil {
		p.diagnostics = append(p.diagnostics, ParseDiagnostic{Code: "GOTS2023", Message: "try must have catch or finally", Span: source.Span{Start: start, End: p.current.Offset}, Line: p.current.Line, Column: p.current.Column})
	}
	end := p.current.Offset
	if finallyBody != nil {
		end = finallyBody.Span().End
	} else if catchBody != nil {
		end = catchBody.Span().End
	} else if body != nil {
		end = body.Span().End
	}
	return &ast.TryStatement{Range: source.Span{Start: start, End: end}, Body: body, CatchParam: catchParam, Catch: catchBody, Finally: finallyBody}
}

func (p *TreeParser) functionDeclaration() ast.Statement {
	start := p.current.Offset
	p.next() // function
	generator := p.accept(token.Star)
	if p.current.Kind != token.Identifier {
		p.diag("GOTS2013", "expected function name")
		return nil
	}
	name := p.current.Text
	p.next()
	// TypeScript generic parameters are erased at runtime. Consume a balanced
	// parameter list without allowing it to become a relational expression.
	if p.options.Mode != ModeJavaScript && p.current.Kind == token.Less {
		p.skipTypeParameters()
	}
	if !p.expect(token.LParen, "expected '(' after function name") {
		return nil
	}
	params := []ast.Parameter{}
	for p.current.Kind != token.RParen && p.current.Kind != token.EOF {
		paramStart := p.current.Offset
		if p.current.Kind != token.Identifier {
			p.diag("GOTS2014", "expected parameter name")
			break
		}
		paramName := p.current.Text
		paramEnd := p.current.End
		p.next()
		p.accept(token.Question)
		paramType := ""
		if p.accept(token.Colon) {
			paramType = p.parseTypeText()
			if paramType == "" {
				p.diag("GOTS2015", "expected parameter type")
			} else {
				paramEnd = p.current.Offset
			}
		}
		// Default values are runtime expressions; parse them so spans and
		// diagnostics remain accurate even though the current execution spine
		// does not yet lower function declarations.
		if p.accept(token.Equal) {
			if value := p.expression(); value != nil {
				paramEnd = value.Span().End
			}
		}
		params = append(params, ast.Parameter{Range: source.Span{Start: paramStart, End: paramEnd}, Name: paramName, Type: paramType})
		if !p.accept(token.Comma) {
			break
		}
	}
	p.expect(token.RParen, "expected ')' after parameters")
	if p.accept(token.Colon) {
		if p.parseTypeText() == "" {
			p.diag("GOTS2034", "expected function return type")
		}
	}
	if p.current.Kind != token.LBrace {
		p.diag("GOTS2016", "expected function body")
		return nil
	}
	oldLoopDepth := p.loopDepth
	oldBreakDepth := p.breakDepth
	oldLabels := p.labels
	p.loopDepth = 0
	p.breakDepth = 0
	p.labels = nil
	p.functionDepth++
	body, _ := p.block().(*ast.Block)
	p.functionDepth--
	p.loopDepth = oldLoopDepth
	p.breakDepth = oldBreakDepth
	p.labels = oldLabels
	end := p.current.Offset
	if body != nil {
		end = body.Span().End
	}
	return &ast.FunctionDeclaration{Range: source.Span{Start: start, End: end}, Name: name, Parameters: params, Body: body, Generator: generator}
}

func (p *TreeParser) parseTypeText() string {
	var b strings.Builder
	for p.current.Kind != token.EOF {
		switch p.current.Kind {
		case token.Equal, token.Comma, token.RParen, token.Semicolon, token.LBrace, token.RBrace, token.Arrow:
			return b.String()
		}
		b.WriteString(p.current.Text)
		p.next()
	}
	return b.String()
}

func (p *TreeParser) classDeclaration() ast.Statement {
	start := p.current.Offset
	p.next()
	if p.options.Mode == ModeTypeScript || p.options.Mode == ModeTSX {
		for p.current.Kind == token.Abstract {
			p.next()
		}
	}
	if p.current.Kind != token.Identifier {
		p.diag("GOTS2024", "expected class name")
		return nil
	}
	name := p.current.Text
	p.next()
	extends := ""
	if p.accept(token.Extends) {
		if p.current.Kind == token.Identifier {
			extends = p.current.Text
			p.next()
		} else {
			p.diag("GOTS2025", "expected superclass name")
		}
	}
	if p.current.Kind == token.Implements {
		p.next()
		for p.current.Kind == token.Identifier || p.current.Kind == token.Comma {
			p.next()
		}
	}
	if !p.expect(token.LBrace, "expected '{' in class body") {
		return nil
	}
	depth := 1
	for p.current.Kind != token.EOF && depth > 0 {
		if p.current.Kind == token.LBrace {
			depth++
		}
		if p.current.Kind == token.RBrace {
			depth--
		}
		p.next()
	}
	end := p.current.Offset
	if depth != 0 {
		p.diagnostics = append(p.diagnostics, ParseDiagnostic{Code: "GOTS2026", Message: "unterminated class body", Span: source.Span{Start: start, End: end}, Line: p.current.Line, Column: p.current.Column})
	}
	return &ast.ClassDeclaration{Range: source.Span{Start: start, End: end}, Name: name, Extends: extends}
}

func (p *TreeParser) moduleDeclaration(exported bool) ast.Statement {
	start := p.current.Offset
	p.next()
	decl := &ast.ModuleDeclaration{Export: exported}
	if exported && p.accept(token.Default) {
		decl.Default = true
	}
	depth := 0
	for p.current.Kind != token.EOF {
		if p.current.Kind == token.LBrace || p.current.Kind == token.LParen || p.current.Kind == token.Less {
			depth++
		}
		if p.current.Kind == token.RBrace || p.current.Kind == token.RParen || p.current.Kind == token.Greater {
			if depth > 0 {
				depth--
			} else {
				break
			}
		}
		if p.current.Kind == token.String {
			decl.From = p.current.Text
		}
		if depth == 0 && p.current.Kind == token.Semicolon {
			p.next()
			break
		}
		p.next()
	}
	return &ast.ModuleDeclaration{Range: source.Span{Start: start, End: p.current.Offset}, Export: decl.Export, Default: decl.Default, From: decl.From}
}

func (p *TreeParser) skipTypeParameters() {
	depth := 0
	for p.current.Kind != token.EOF {
		switch p.current.Kind {
		case token.Less:
			depth++
		case token.Greater:
			depth--
		}
		p.next()
		if depth == 0 {
			return
		}
	}
}
func (p *TreeParser) returnStatement() ast.Statement {
	start := p.current.Offset
	p.next()
	if p.current.Kind == token.Semicolon || p.current.Kind == token.RBrace || p.current.Kind == token.EOF {
		return &ast.ReturnStatement{Range: source.Span{Start: start, End: p.current.Offset}}
	}
	arg := p.expression()
	end := p.current.Offset
	if arg != nil {
		end = arg.Span().End
	}
	return &ast.ReturnStatement{Range: source.Span{Start: start, End: end}, Argument: arg}
}

func (p *TreeParser) throwStatement() ast.Statement {
	start := p.current.Offset
	p.next()
	if p.current.Kind == token.Semicolon || p.current.Kind == token.RBrace || p.current.Kind == token.EOF {
		p.diagnostics = append(p.diagnostics, ParseDiagnostic{Code: "GOTS2017", Message: "throw requires an expression", Span: source.Span{Start: start, End: p.current.Offset}, Line: p.current.Line, Column: p.current.Column})
		return &ast.ThrowStatement{Range: source.Span{Start: start, End: p.current.Offset}}
	}
	argument := p.expression()
	end := p.current.Offset
	if argument != nil {
		end = argument.Span().End
	}
	return &ast.ThrowStatement{Range: source.Span{Start: start, End: end}, Argument: argument}
}

func (p *TreeParser) enumDeclaration(constant bool) ast.Statement {
	start := p.current.Offset
	if p.current.Kind == token.Enum {
		p.next()
	}
	if p.current.Kind != token.Identifier {
		p.diag("GOTS2035", "expected enum name")
		return nil
	}
	name := p.current.Text
	p.next()
	p.expect(token.LBrace, "expected '{' in enum declaration")
	members := []ast.EnumMember{}
	for p.current.Kind != token.RBrace && p.current.Kind != token.EOF {
		if p.current.Kind != token.Identifier && p.current.Kind != token.String {
			p.diag("GOTS2036", "expected enum member name")
			break
		}
		member := ast.EnumMember{Range: source.Span{Start: p.current.Offset, End: p.current.End}, Name: p.current.Text}
		p.next()
		if p.accept(token.Equal) {
			member.Value = p.assignment()
			if member.Value != nil {
				member.Range.End = member.Value.Span().End
			}
		}
		members = append(members, member)
		if !p.accept(token.Comma) {
			break
		}
	}
	end := p.current.End
	p.expect(token.RBrace, "expected '}' after enum declaration")
	return &ast.EnumDeclaration{Range: source.Span{Start: start, End: end}, Name: name, Const: constant, Members: members}
}

func (p *TreeParser) namespaceDeclaration() ast.Statement {
	start := p.current.Offset
	p.next()
	if p.current.Kind != token.Identifier {
		p.diag("GOTS2037", "expected namespace name")
		return nil
	}
	name := p.current.Text
	p.next()
	if p.current.Kind != token.LBrace {
		p.diag("GOTS2038", "expected namespace body")
		return nil
	}
	body, _ := p.block().(*ast.Block)
	end := p.current.Offset
	if body != nil {
		end = body.Span().End
	}
	var statements []ast.Statement
	if body != nil {
		statements = body.Body
	}
	return &ast.NamespaceDeclaration{Range: source.Span{Start: start, End: end}, Name: name, Body: statements}
}

func (p *TreeParser) skipTypeDeclaration() {
	depth := 0
	brace := false
	for p.current.Kind != token.EOF {
		if p.current.Kind == token.LBrace {
			depth++
			brace = true
		}
		if p.current.Kind == token.RBrace {
			if depth == 0 {
				break
			}
			depth--
		}
		if brace && depth == 0 {
			p.next()
			return
		}
		if depth == 0 && p.current.Kind == token.Semicolon {
			p.next()
			break
		}
		p.next()
	}
}

func (p *TreeParser) expression() ast.Expression { return p.assignment() }
func (p *TreeParser) assignment() ast.Expression {
	left := p.conditional()
	if p.accept(token.Equal) {
		name := ""
		switch target := left.(type) {
		case *ast.Identifier:
			name = target.Name
		case *ast.MemberExpression:
		default:
			p.diag("GOTS2005", "invalid assignment target")
			return left
		}
		right := p.assignment()
		end := left.Span().End
		if right != nil {
			end = right.Span().End
		}
		return &ast.AssignmentExpression{Range: source.Span{Start: left.Span().Start, End: end}, Name: name, Target: left, Value: right}
	}
	return left
}

func (p *TreeParser) conditional() ast.Expression {
	test := p.logical()
	if test == nil || !p.accept(token.Question) {
		return test
	}
	consequent := p.assignment()
	p.expect(token.Colon, "expected ':' in conditional expression")
	alternate := p.assignment()
	end := test.Span().End
	if alternate != nil {
		end = alternate.Span().End
	} else if consequent != nil {
		end = consequent.Span().End
	}
	return &ast.ConditionalExpression{Range: source.Span{Start: test.Span().Start, End: end}, Test: test, Consequent: consequent, Alternate: alternate}
}
func (p *TreeParser) equality() ast.Expression {
	left := p.relational()
	if left == nil {
		return nil
	}
	for p.current.Kind == token.EqualEqual || p.current.Kind == token.NotEqual || p.current.Kind == token.EqualEqualEqual || p.current.Kind == token.NotEqualEqual {
		k := p.current
		p.next()
		right := p.relational()
		if right == nil {
			return left
		}
		left = &ast.BinaryExpression{Range: source.Span{Start: left.Span().Start, End: right.Span().End}, Operator: k.Text, Left: left, Right: right}
	}
	return left
}

func (p *TreeParser) logical() ast.Expression {
	left := p.equality()
	if left == nil {
		return nil
	}
	for p.current.Kind == token.AmpersandAmpersand || p.current.Kind == token.PipePipe || p.current.Kind == token.QuestionQuestion {
		k := p.current
		p.next()
		right := p.equality()
		if right == nil {
			return left
		}
		left = &ast.BinaryExpression{Range: source.Span{Start: left.Span().Start, End: right.Span().End}, Operator: k.Text, Left: left, Right: right}
	}
	return left
}
func (p *TreeParser) relational() ast.Expression {
	left := p.additive()
	if left == nil {
		return nil
	}
	for {
		switch p.current.Kind {
		case token.Less, token.Greater, token.LessEqual, token.GreaterEqual:
			k := p.current
			p.next()
			right := p.additive()
			if right == nil {
				return left
			}
			left = &ast.BinaryExpression{Range: source.Span{Start: left.Span().Start, End: right.Span().End}, Operator: k.Text, Left: left, Right: right}
		default:
			return left
		}
	}
}
func (p *TreeParser) additive() ast.Expression {
	left := p.term()
	if left == nil {
		return nil
	}
	for p.current.Kind == token.Plus || p.current.Kind == token.Minus {
		k := p.current
		p.next()
		right := p.term()
		if right == nil {
			return left
		}
		left = &ast.BinaryExpression{Range: source.Span{Start: left.Span().Start, End: right.Span().End}, Operator: k.Text, Left: left, Right: right}
	}
	return left
}
func (p *TreeParser) term() ast.Expression {
	left := p.unary()
	if left == nil {
		return nil
	}
	for p.current.Kind == token.Star || p.current.Kind == token.Slash {
		k := p.current
		p.next()
		right := p.unary()
		if right == nil {
			return left
		}
		left = &ast.BinaryExpression{Range: source.Span{Start: left.Span().Start, End: right.Span().End}, Operator: k.Text, Left: left, Right: right}
	}
	return left
}
func (p *TreeParser) unary() ast.Expression {
	if p.current.Kind == token.Minus || p.current.Kind == token.Bang || p.current.Kind == token.Typeof || p.current.Kind == token.Void || p.current.Kind == token.Delete || p.current.Kind == token.Await || p.current.Kind == token.Yield {
		k := p.current
		p.next()
		if k.Kind == token.Yield && p.accept(token.Star) {
			k.Text = "yield*"
		}
		arg := p.unary()
		if arg == nil {
			return nil
		}
		return &ast.UnaryExpression{Range: source.Span{Start: k.Offset, End: arg.Span().End}, Operator: k.Text, Argument: arg}
	}
	if p.current.Kind == token.PlusPlus || p.current.Kind == token.MinusMinus {
		k := p.current
		p.next()
		argument := p.unary()
		if argument == nil {
			return nil
		}
		return &ast.UpdateExpression{Range: source.Span{Start: k.Offset, End: argument.Span().End}, Operator: k.Text, Argument: argument, Prefix: true}
	}
	return p.primary()
}
func (p *TreeParser) primary() ast.Expression {
	t := p.current
	var out ast.Expression
	switch t.Kind {
	case token.LBracket:
		start := t.Offset
		p.next()
		elements := []ast.Expression{}
		for p.current.Kind != token.RBracket && p.current.Kind != token.EOF {
			if p.accept(token.Comma) {
				elements = append(elements, nil)
				continue
			}
			element := p.assignment()
			if element != nil {
				elements = append(elements, element)
			}
			if !p.accept(token.Comma) {
				break
			}
		}
		end := p.current.End
		p.expect(token.RBracket, "expected ']' after array literal")
		out = &ast.ArrayExpression{Range: source.Span{Start: start, End: end}, Elements: elements}
	case token.LBrace:
		start := t.Offset
		p.next()
		properties := []ast.ObjectProperty{}
		for p.current.Kind != token.RBrace && p.current.Kind != token.EOF {
			keyToken := p.current
			if keyToken.Kind != token.Identifier && keyToken.Kind != token.String && keyToken.Kind != token.Number {
				p.diag("GOTS2027", "expected object property name")
				break
			}
			p.next()
			var value ast.Expression
			shorthand := false
			if p.accept(token.Colon) {
				value = p.assignment()
			} else {
				shorthand = true
				value = &ast.Identifier{Range: source.Span{Start: keyToken.Offset, End: keyToken.End}, Name: keyToken.Text}
			}
			end := keyToken.End
			if value != nil {
				end = value.Span().End
			}
			properties = append(properties, ast.ObjectProperty{Range: source.Span{Start: keyToken.Offset, End: end}, Key: keyToken.Text, Value: value, Shorthand: shorthand})
			if !p.accept(token.Comma) {
				break
			}
		}
		end := p.current.End
		p.expect(token.RBrace, "expected '}' after object literal")
		out = &ast.ObjectExpression{Range: source.Span{Start: start, End: end}, Properties: properties}
	case token.This, token.Super:
		out = &ast.ThisExpression{Range: source.Span{Start: t.Offset, End: t.End}, Super: t.Kind == token.Super}
		p.next()
	case token.New:
		start := t.Offset
		p.next()
		callee := p.primary()
		if callee == nil {
			return nil
		}
		end := callee.Span().End
		args := []ast.Expression{}
		if call, ok := callee.(*ast.CallExpression); ok {
			args = call.Arguments
			callee = call.Callee
		}
		out = &ast.NewExpression{Range: source.Span{Start: start, End: end}, Callee: callee, Arguments: args}
	case token.Less:
		if p.options.Mode != ModeTSX {
			p.diag("GOTS2008", "JSX syntax requires TSX source mode")
			return nil
		}
		start := t.Offset
		p.next()
		tag := ""
		if p.current.Kind == token.Identifier {
			tag = p.current.Text
			p.next()
		} else if p.current.Kind != token.Greater {
			p.diag("GOTS2009", "expected JSX tag name")
			return nil
		}
		selfClosing := p.accept(token.Slash)
		end := p.current.End
		p.expect(token.Greater, "expected '>'")
		children := []ast.Expression{}
		if !selfClosing {
			for p.current.Kind != token.EOF {
				if p.current.Kind == token.Less && p.peek().Kind == token.Slash {
					p.next()
					p.next()
					if tag != "" && p.current.Kind == token.Identifier {
						p.next()
					}
					end = p.current.End
					p.expect(token.Greater, "expected '>' after JSX closing tag")
					break
				}
				if p.current.Kind == token.Less {
					if child := p.primary(); child != nil {
						children = append(children, child)
					}
					continue
				}
				if p.current.Kind == token.String {
					children = append(children, &ast.Literal{Range: source.Span{Start: p.current.Offset, End: p.current.End}, Kind: ast.StringLiteral, Raw: p.current.Text})
					p.next()
					continue
				}
				if p.current.Kind == token.Identifier {
					children = append(children, &ast.Identifier{Range: source.Span{Start: p.current.Offset, End: p.current.End}, Name: p.current.Text})
					p.next()
					continue
				}
				p.diag("GOTS2033", "unexpected token in JSX children")
			}
		}
		out = &ast.JSXElement{Range: source.Span{Start: start, End: end}, Tag: tag, SelfClosing: selfClosing, Children: children}
	case token.Number:
		out = &ast.Literal{Range: source.Span{Start: t.Offset, End: t.End}, Kind: ast.NumberLiteral, Raw: t.Text}
		p.next()
	case token.String:
		out = &ast.Literal{Range: source.Span{Start: t.Offset, End: t.End}, Kind: ast.StringLiteral, Raw: t.Text}
		p.next()
	case token.Regex:
		out = &ast.Literal{Range: source.Span{Start: t.Offset, End: t.End}, Kind: ast.RegexLiteral, Raw: t.Text}
		p.next()
	case token.True, token.False:
		out = &ast.Literal{Range: source.Span{Start: t.Offset, End: t.End}, Kind: ast.BooleanLiteral, Raw: t.Text}
		p.next()
	case token.Null:
		out = &ast.Literal{Range: source.Span{Start: t.Offset, End: t.End}, Kind: ast.NullLiteral, Raw: t.Text}
		p.next()
	case token.Identifier:
		out = &ast.Identifier{Range: source.Span{Start: t.Offset, End: t.End}, Name: t.Text}
		p.next()
		if p.accept(token.Arrow) {
			body := p.assignment()
			end := t.End
			if body != nil {
				end = body.Span().End
			}
			out = &ast.ArrowFunctionExpression{Range: source.Span{Start: t.Offset, End: end}, Parameters: []ast.Parameter{{Range: source.Span{Start: t.Offset, End: t.End}, Name: t.Text}}, Body: body}
		}
	case token.Async:
		start := t.Offset
		p.next()
		if p.current.Kind != token.Identifier {
			p.diag("GOTS2028", "expected async arrow parameter")
			return nil
		}
		parameter := p.current
		p.next()
		if !p.expect(token.Arrow, "expected '=>' after async parameter") {
			return nil
		}
		body := p.assignment()
		end := parameter.End
		if body != nil {
			end = body.Span().End
		}
		out = &ast.ArrowFunctionExpression{Range: source.Span{Start: start, End: end}, Parameters: []ast.Parameter{{Range: source.Span{Start: parameter.Offset, End: parameter.End}, Name: parameter.Text}}, Body: body, Async: true}
	case token.LParen:
		parenStart := t.Offset
		p.next()
		if p.current.Kind == token.Identifier && (p.peek().Kind == token.Comma || p.peek().Kind == token.RParen || p.peek().Kind == token.Colon || p.peek().Kind == token.Question) {
			params := []ast.Parameter{}
			for {
				if p.current.Kind != token.Identifier {
					break
				}
				param := ast.Parameter{Range: source.Span{Start: p.current.Offset, End: p.current.End}, Name: p.current.Text}
				p.next()
				p.accept(token.Question)
				if p.accept(token.Colon) && p.current.Kind == token.Identifier {
					param.Type = p.current.Text
					param.Range.End = p.current.End
					p.next()
				}
				params = append(params, param)
				if !p.accept(token.Comma) {
					break
				}
			}
			p.expect(token.RParen, "expected ')' after arrow parameters")
			if p.accept(token.Arrow) {
				body := p.assignment()
				end := p.current.Offset
				if body != nil {
					end = body.Span().End
				}
				out = &ast.ArrowFunctionExpression{Range: source.Span{Start: parenStart, End: end}, Parameters: params, Body: body}
			} else if len(params) == 1 {
				out = &ast.Identifier{Range: params[0].Range, Name: params[0].Name}
			} else {
				p.diagnostics = append(p.diagnostics, ParseDiagnostic{Code: "GOTS2032", Message: "parenthesized comma expression requires an arrow", Span: source.Span{Start: parenStart, End: p.current.Offset}, Line: p.current.Line, Column: p.current.Column})
				return nil
			}
		} else {
			out = p.expression()
			p.expect(token.RParen, "expected ')' ")
		}
	default:
		p.diag("GOTS2006", fmt.Sprintf("unexpected token %q", t.Text))
		return nil
	}
	if out == nil {
		return nil
	}
	for p.current.Kind == token.LParen || p.current.Kind == token.Dot || p.current.Kind == token.LBracket {
		if p.accept(token.Dot) {
			if p.current.Kind != token.Identifier {
				p.diag("GOTS2007", "expected property name")
				return out
			}
			property := p.current.Text
			end := p.current.End
			p.next()
			out = &ast.MemberExpression{Range: source.Span{Start: out.Span().Start, End: end}, Object: out, Property: property}
			continue
		}
		if p.accept(token.LBracket) {
			computed := p.expression()
			end := p.current.End
			p.expect(token.RBracket, "expected ']' after computed property")
			out = &ast.MemberExpression{Range: source.Span{Start: out.Span().Start, End: end}, Object: out, Computed: computed}
			continue
		}
		start := out.Span().Start
		p.next()
		args := []ast.Expression{}
		if p.current.Kind != token.RParen {
			for {
				if arg := p.expression(); arg != nil {
					args = append(args, arg)
				}
				if !p.accept(token.Comma) {
					break
				}
			}
		}
		end := p.current.End
		p.expect(token.RParen, "expected ')' ")
		out = &ast.CallExpression{Range: source.Span{Start: start, End: end}, Callee: out, Arguments: args}
	}
	for p.options.Mode != ModeJavaScript && (p.current.Kind == token.As || p.current.Kind == token.Satisfies) {
		start := out.Span().Start
		p.next()
		typ := p.parseTypeText()
		out = &ast.TypeAssertionExpression{Range: source.Span{Start: start, End: p.current.Offset}, Expression: out, Type: typ}
	}
	if p.options.Mode != ModeJavaScript && p.current.Kind == token.Bang {
		end := p.current.End
		p.next()
		out = &ast.TypeAssertionExpression{Range: source.Span{Start: out.Span().Start, End: end}, Expression: out, NonNull: true}
	}
	if p.current.Kind == token.PlusPlus || p.current.Kind == token.MinusMinus {
		operator := p.current
		p.next()
		out = &ast.UpdateExpression{Range: source.Span{Start: out.Span().Start, End: operator.End}, Operator: operator.Text, Argument: out}
	}
	return out
}
