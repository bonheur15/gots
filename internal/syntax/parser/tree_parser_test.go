package parser

import (
	"gots/internal/source"
	"gots/internal/syntax/ast"
	"testing"
)

func TestParseTreeAndTypeScriptAnnotation(t *testing.T) {
	program, diagnostics := Parse(source.New("x.ts", "let value: number = 1; if (value > 0) { value = value + 1; }"), ParseOptions{Mode: ModeTypeScript})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics=%v", diagnostics)
	}
	if len(program.Body) != 2 {
		t.Fatalf("body=%d", len(program.Body))
	}
	if issues := ast.Validate(program, len("let value: number = 1; if (value > 0) { value = value + 1; }")); len(issues) != 0 {
		t.Fatalf("invariants=%v", issues)
	}
	decl, ok := program.Body[0].(*ast.VariableDeclaration)
	if !ok || decl.Type != "number" {
		t.Fatalf("decl=%#v", program.Body[0])
	}
}

func TestParseRecoversAfterMalformedStatement(t *testing.T) {
	program, diagnostics := Parse(source.New("bad.js", "let = ; let good = 1;"), ParseOptions{Mode: ModeJavaScript})
	if len(diagnostics) == 0 {
		t.Fatal("expected diagnostic")
	}
	if len(program.Body) == 0 {
		t.Fatal("parser did not recover")
	}
}

func TestTSXSelfClosingElement(t *testing.T) {
	program, diagnostics := Parse(source.New("view.tsx", "const el = <div />;"), ParseOptions{Mode: ModeTSX})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics=%v", diagnostics)
	}
	decl := program.Body[0].(*ast.VariableDeclaration)
	if jsx, ok := decl.Init.(*ast.JSXElement); !ok || jsx.Tag != "div" || !jsx.SelfClosing {
		t.Fatalf("init=%#v", decl.Init)
	}
}

func TestFunctionDeclarationAndNestedReturn(t *testing.T) {
	src := "function add(a: number, b = 2) { return a + b; }"
	program, diagnostics := Parse(source.New("fn.ts", src), ParseOptions{Mode: ModeTypeScript})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics=%v", diagnostics)
	}
	fn, ok := program.Body[0].(*ast.FunctionDeclaration)
	if !ok || fn.Name != "add" || len(fn.Parameters) != 2 || fn.Body == nil {
		t.Fatalf("function=%#v", program.Body[0])
	}
	if fn.Parameters[0].Type != "number" {
		t.Fatalf("parameter=%#v", fn.Parameters[0])
	}
	if issues := ast.Validate(program, len(src)); len(issues) != 0 {
		t.Fatalf("invariants=%v", issues)
	}
}

func TestReturnOutsideFunctionIsEarlyError(t *testing.T) {
	_, diagnostics := Parse(source.New("return.js", "return 1;"), ParseOptions{})
	if len(diagnostics) != 1 || diagnostics[0].Code != "GOTS2010" {
		t.Fatalf("diagnostics=%v", diagnostics)
	}
}

func TestThrowStatementRequiresArgument(t *testing.T) {
	program, diagnostics := Parse(source.New("throw.js", "throw value;"), ParseOptions{})
	if len(diagnostics) != 0 || len(program.Body) != 1 {
		t.Fatalf("program=%#v diagnostics=%v", program, diagnostics)
	}
	if _, ok := program.Body[0].(*ast.ThrowStatement); !ok {
		t.Fatalf("statement=%T", program.Body[0])
	}
}

func TestControlFlowStatements(t *testing.T) {
	src := "for (let i = 0; i < 3; i = i + 1) { if (i == 2) break; } do { x = x - 1; } while (x > 0); switch (x) { case 1: throw x; default: x = 0; } try { x = 1; } catch (err) { x = err; } finally { x = 2; }"
	program, diagnostics := Parse(source.New("flow.js", src), ParseOptions{})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics=%v", diagnostics)
	}
	if len(program.Body) != 4 {
		t.Fatalf("body=%d", len(program.Body))
	}
	if issues := ast.Validate(program, len(src)); len(issues) != 0 {
		t.Fatalf("invariants=%v", issues)
	}
}

func TestTryRequiresHandler(t *testing.T) {
	_, diagnostics := Parse(source.New("try.js", "try {}"), ParseOptions{})
	found := false
	for _, d := range diagnostics {
		if d.Code == "GOTS2023" {
			found = true
		}
	}
	if !found {
		t.Fatalf("diagnostics=%v", diagnostics)
	}
}

func TestClassAndTypeDeclarations(t *testing.T) {
	src := "interface User { id: number } type ID = number; class Admin extends Base { value = 1; }"
	program, diagnostics := Parse(source.New("decl.ts", src), ParseOptions{Mode: ModeTypeScript})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics=%v", diagnostics)
	}
	if len(program.Body) != 3 {
		t.Fatalf("body=%d", len(program.Body))
	}
	if _, ok := program.Body[2].(*ast.ClassDeclaration); !ok {
		t.Fatalf("class=%T", program.Body[2])
	}
}

func TestModuleDeclarations(t *testing.T) {
	src := "import { value } from 'lib'; export { value };"
	program, diagnostics := Parse(source.New("module.ts", src), ParseOptions{Mode: ModeTypeScript, Module: true})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics=%v", diagnostics)
	}
	if len(program.Body) != 2 {
		t.Fatalf("body=%d", len(program.Body))
	}
	imp, ok := program.Body[0].(*ast.ModuleDeclaration)
	if !ok || imp.From != "lib" {
		t.Fatalf("import=%#v", program.Body[0])
	}
}

func TestModernExpressionForms(t *testing.T) {
	src := "const value = condition ? new Box({name, items: [1,,2]}) : source[index]++;"
	program, diagnostics := Parse(source.New("expressions.js", src), ParseOptions{})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics=%v", diagnostics)
	}
	if issues := ast.Validate(program, len(src)); len(issues) != 0 {
		t.Fatalf("invariants=%v", issues)
	}
	decl := program.Body[0].(*ast.VariableDeclaration)
	if _, ok := decl.Init.(*ast.ConditionalExpression); !ok {
		t.Fatalf("init=%T", decl.Init)
	}
}

func TestKeywordUnaryExpressions(t *testing.T) {
	src := "let result = typeof value || delete object[key] || void 0;"
	program, diagnostics := Parse(source.New("unary.js", src), ParseOptions{})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics=%v", diagnostics)
	}
	if issues := ast.Validate(program, len(src)); len(issues) != 0 {
		t.Fatalf("invariants=%v", issues)
	}
}

func TestSingleParameterArrowFunctions(t *testing.T) {
	src := "const map = value => value + outer; const load = async path => path;"
	program, diagnostics := Parse(source.New("arrows.js", src), ParseOptions{})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics=%v", diagnostics)
	}
	first := program.Body[0].(*ast.VariableDeclaration).Init
	if arrow, ok := first.(*ast.ArrowFunctionExpression); !ok || arrow.Async {
		t.Fatalf("arrow=%#v", first)
	}
	second := program.Body[1].(*ast.VariableDeclaration).Init
	if arrow, ok := second.(*ast.ArrowFunctionExpression); !ok || !arrow.Async {
		t.Fatalf("async arrow=%#v", second)
	}
}

func TestLabelsDestructuringAndDecorators(t *testing.T) {
	src := "@sealed class Model { value = 1; } outer: for (const {id, name} of records) { if (id) break outer; }"
	program, diagnostics := Parse(source.New("advanced.ts", src), ParseOptions{Mode: ModeTypeScript})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics=%v", diagnostics)
	}
	if len(program.Body) != 2 {
		t.Fatalf("body=%d", len(program.Body))
	}
	if _, ok := program.Body[0].(*ast.DecoratedStatement); !ok {
		t.Fatalf("decorated=%T", program.Body[0])
	}
	if _, ok := program.Body[1].(*ast.LabeledStatement); !ok {
		t.Fatalf("label=%T", program.Body[1])
	}
	if issues := ast.Validate(program, len(src)); len(issues) != 0 {
		t.Fatalf("invariants=%v", issues)
	}
}

func TestParenthesizedArrowAndJSXChildren(t *testing.T) {
	src := "const add = (a: number, b) => a + b; const view = <Panel><Child />text</Panel>; const fragment = <>hello<Child /></>;"
	program, diagnostics := Parse(source.New("tsx.tsx", src), ParseOptions{Mode: ModeTSX})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics=%v", diagnostics)
	}
	if _, ok := program.Body[0].(*ast.VariableDeclaration).Init.(*ast.ArrowFunctionExpression); !ok {
		t.Fatalf("arrow=%T", program.Body[0].(*ast.VariableDeclaration).Init)
	}
	jsx := program.Body[1].(*ast.VariableDeclaration).Init.(*ast.JSXElement)
	if jsx.SelfClosing || len(jsx.Children) != 2 {
		t.Fatalf("jsx=%#v", jsx)
	}
	fragment := program.Body[2].(*ast.VariableDeclaration).Init.(*ast.JSXElement)
	if fragment.Tag != "" || len(fragment.Children) != 2 {
		t.Fatalf("fragment=%#v", fragment)
	}
}

func TestTypeAssertionsAndCompositeTypes(t *testing.T) {
	src := "let value: string | number[] = input as string satisfies string; let sure = value!;"
	program, diagnostics := Parse(source.New("types.ts", src), ParseOptions{Mode: ModeTypeScript})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics=%v", diagnostics)
	}
	if program.Body[0].(*ast.VariableDeclaration).Type != "string|number[]" {
		t.Fatalf("type=%q", program.Body[0].(*ast.VariableDeclaration).Type)
	}
	if _, ok := program.Body[0].(*ast.VariableDeclaration).Init.(*ast.TypeAssertionExpression); !ok {
		t.Fatalf("assertion=%T", program.Body[0].(*ast.VariableDeclaration).Init)
	}
}

func TestAsyncGeneratorAndReturnTypes(t *testing.T) {
	src := "async function load(path: string): Promise<string> { return path; } function* values(): Iterable<number> { yield* source; }"
	program, diagnostics := Parse(source.New("async.ts", src), ParseOptions{Mode: ModeTypeScript})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics=%v", diagnostics)
	}
	load := program.Body[0].(*ast.FunctionDeclaration)
	if !load.Async || load.Generator {
		t.Fatalf("load=%#v", load)
	}
	values := program.Body[1].(*ast.FunctionDeclaration)
	if values.Async || !values.Generator {
		t.Fatalf("values=%#v", values)
	}
}

func TestEnumsAndNamespaces(t *testing.T) {
	src := "enum Color { Red, Green = 2 } const enum Flags { Read = 1, Write = 2 } namespace Model { let id: number = 1; }"
	program, diagnostics := Parse(source.New("enum.ts", src), ParseOptions{Mode: ModeTypeScript})
	if len(diagnostics) != 0 {
		t.Fatalf("diagnostics=%v", diagnostics)
	}
	if _, ok := program.Body[0].(*ast.EnumDeclaration); !ok {
		t.Fatalf("enum=%T", program.Body[0])
	}
	if e, ok := program.Body[1].(*ast.EnumDeclaration); !ok || !e.Const {
		t.Fatalf("const enum=%#v", program.Body[1])
	}
	if n, ok := program.Body[2].(*ast.NamespaceDeclaration); !ok || len(n.Body) != 1 {
		t.Fatalf("namespace=%#v", program.Body[2])
	}
}

func TestUnknownLabelIsEarlyError(t *testing.T) {
	_, diagnostics := Parse(source.New("label.js", "while (ok) { break missing; }"), ParseOptions{})
	found := false
	for _, diagnostic := range diagnostics {
		if diagnostic.Code == "GOTS2030" {
			found = true
		}
	}
	if !found {
		t.Fatalf("diagnostics=%v", diagnostics)
	}
}
