package bind

import (
	"gots/internal/source"
	"gots/internal/syntax/ast"
)

type SymbolKind uint8

const (
	VariableSymbol SymbolKind = iota
	ParameterSymbol
	FunctionSymbol
	TypeSymbol
)

type Symbol struct {
	Name       string
	Kind       SymbolKind
	Const      bool
	Declared   source.Span
	References int
	Captured   bool
}
type Scope struct {
	Parent   *Scope
	Node     ast.Node
	Symbols  map[string]*Symbol
	Children []*Scope
}
type Diagnostic struct {
	Code, Message string
	Span          source.Span
}
type Result struct {
	Global      *Scope
	Diagnostics []Diagnostic
}

func Analyze(program *ast.Program) Result {
	r := Result{Global: &Scope{Node: program, Symbols: map[string]*Symbol{}}}
	for _, s := range program.Body {
		r.statement(r.Global, s)
	}
	return r
}
func (r *Result) error(code, msg string, span source.Span) {
	r.Diagnostics = append(r.Diagnostics, Diagnostic{code, msg, span})
}
func (r *Result) declare(scope *Scope, name string, kind SymbolKind, constant bool, span source.Span) {
	if _, exists := scope.Symbols[name]; exists {
		r.error("GOTS2101", "duplicate declaration of "+name, span)
		return
	}
	scope.Symbols[name] = &Symbol{Name: name, Kind: kind, Const: constant, Declared: span}
}
func (r *Result) statement(scope *Scope, s ast.Statement) {
	switch n := s.(type) {
	case *ast.Block:
		child := &Scope{Parent: scope, Node: n, Symbols: map[string]*Symbol{}}
		scope.Children = append(scope.Children, child)
		for _, x := range n.Body {
			r.statement(child, x)
		}
	case *ast.VariableDeclaration:
		if n.Pattern != nil {
			r.pattern(scope, n.Pattern, n.Kind == ast.VarConst, n.Range)
		} else {
			r.declare(scope, n.Name, VariableSymbol, n.Kind == ast.VarConst, n.Range)
		}
		if n.Init != nil {
			r.expression(scope, n.Init)
		}
	case *ast.LabeledStatement:
		if n.Body != nil {
			r.statement(scope, n.Body)
		}
	case *ast.DecoratedStatement:
		for _, decorator := range n.Decorators {
			r.expression(scope, decorator)
		}
		if n.Declaration != nil {
			r.statement(scope, n.Declaration)
		}
	case *ast.ExpressionStatement:
		r.expression(scope, n.Expression)
	case *ast.IfStatement:
		r.expression(scope, n.Test)
		if n.Consequent != nil {
			r.statement(scope, n.Consequent)
		}
		if n.Alternate != nil {
			r.statement(scope, n.Alternate)
		}
	case *ast.WhileStatement:
		r.expression(scope, n.Test)
		if n.Body != nil {
			r.statement(scope, n.Body)
		}
	case *ast.DoWhileStatement:
		if n.Body != nil {
			r.statement(scope, n.Body)
		}
		r.expression(scope, n.Test)
	case *ast.ForStatement:
		if n.Init != nil {
			r.statement(scope, n.Init)
		}
		if n.Test != nil {
			r.expression(scope, n.Test)
		}
		if n.Update != nil {
			r.expression(scope, n.Update)
		}
		if n.Body != nil {
			r.statement(scope, n.Body)
		}
	case *ast.ReturnStatement:
		if n.Argument != nil {
			r.expression(scope, n.Argument)
		}
	case *ast.ThrowStatement:
		if n.Argument != nil {
			r.expression(scope, n.Argument)
		}
	case *ast.SwitchStatement:
		r.expression(scope, n.Discriminant)
		for _, c := range n.Cases {
			if c.Test != nil {
				r.expression(scope, c.Test)
			}
			for _, x := range c.Consequent {
				r.statement(scope, x)
			}
		}
	case *ast.TryStatement:
		if n.Body != nil {
			r.statement(scope, n.Body)
		}
		if n.Catch != nil {
			r.statement(scope, n.Catch)
		}
		if n.Finally != nil {
			r.statement(scope, n.Finally)
		}
	case *ast.FunctionDeclaration:
		r.declare(scope, n.Name, FunctionSymbol, false, n.Range)
		functionScope := &Scope{Parent: scope, Node: n, Symbols: map[string]*Symbol{}}
		scope.Children = append(scope.Children, functionScope)
		// Named function declarations are recursively visible in their body.
		r.declare(functionScope, n.Name, FunctionSymbol, false, n.Range)
		for _, parameter := range n.Parameters {
			r.declare(functionScope, parameter.Name, ParameterSymbol, false, parameter.Range)
		}
		if n.Body != nil {
			r.statement(functionScope, n.Body)
		}
	case *ast.ClassDeclaration:
		r.declare(scope, n.Name, VariableSymbol, false, n.Range)
	case *ast.TypeDeclaration:
		r.declare(scope, n.Name, TypeSymbol, false, n.Range)
	case *ast.EnumDeclaration:
		r.declare(scope, n.Name, VariableSymbol, false, n.Range)
		for _, member := range n.Members {
			if member.Value != nil {
				r.expression(scope, member.Value)
			}
		}
	case *ast.NamespaceDeclaration:
		r.declare(scope, n.Name, VariableSymbol, false, n.Range)
		child := &Scope{Parent: scope, Node: n, Symbols: map[string]*Symbol{}}
		scope.Children = append(scope.Children, child)
		for _, childStatement := range n.Body {
			r.statement(child, childStatement)
		}
	}
}

func (r *Result) pattern(scope *Scope, pattern ast.Expression, constant bool, span source.Span) {
	switch n := pattern.(type) {
	case *ast.Identifier:
		r.declare(scope, n.Name, VariableSymbol, constant, span)
	case *ast.ArrayExpression:
		for _, element := range n.Elements {
			if element != nil {
				r.pattern(scope, element, constant, span)
			}
		}
	case *ast.ObjectExpression:
		for _, property := range n.Properties {
			if property.Value != nil {
				r.pattern(scope, property.Value, constant, span)
			}
		}
	}
}
func (r *Result) resolve(scope *Scope, name string) *Symbol {
	for s := scope; s != nil; s = s.Parent {
		if sym := s.Symbols[name]; sym != nil {
			return sym
		}
	}
	return nil
}
func (r *Result) expression(scope *Scope, e ast.Expression) {
	switch n := e.(type) {
	case *ast.Identifier:
		if sym := r.resolve(scope, n.Name); sym != nil {
			sym.References++
			if symScope := owner(scope, sym); symScope != scope {
				sym.Captured = true
			}
		}
	case *ast.AssignmentExpression:
		if n.Name != "" {
			if sym := r.resolve(scope, n.Name); sym != nil {
				if sym.Const {
					r.error("GOTS2102", "cannot assign to const "+n.Name, n.Range)
				}
				sym.References++
			}
		} else if n.Target != nil {
			r.expression(scope, n.Target)
		}
		r.expression(scope, n.Value)
	case *ast.BinaryExpression:
		r.expression(scope, n.Left)
		r.expression(scope, n.Right)
	case *ast.UnaryExpression:
		r.expression(scope, n.Argument)
	case *ast.TypeAssertionExpression:
		r.expression(scope, n.Expression)
	case *ast.CallExpression:
		r.expression(scope, n.Callee)
		for _, a := range n.Arguments {
			r.expression(scope, a)
		}
	case *ast.MemberExpression:
		r.expression(scope, n.Object)
		if n.Computed != nil {
			r.expression(scope, n.Computed)
		}
	case *ast.ArrayExpression:
		for _, element := range n.Elements {
			r.expression(scope, element)
		}
	case *ast.ObjectExpression:
		for _, property := range n.Properties {
			r.expression(scope, property.Value)
		}
	case *ast.ConditionalExpression:
		r.expression(scope, n.Test)
		r.expression(scope, n.Consequent)
		r.expression(scope, n.Alternate)
	case *ast.UpdateExpression:
		r.expression(scope, n.Argument)
	case *ast.NewExpression:
		r.expression(scope, n.Callee)
		for _, argument := range n.Arguments {
			r.expression(scope, argument)
		}
	case *ast.ArrowFunctionExpression:
		functionScope := &Scope{Parent: scope, Node: n, Symbols: map[string]*Symbol{}}
		scope.Children = append(scope.Children, functionScope)
		for _, parameter := range n.Parameters {
			r.declare(functionScope, parameter.Name, ParameterSymbol, false, parameter.Range)
		}
		r.expression(functionScope, n.Body)
	}
}
func owner(scope *Scope, sym *Symbol) *Scope {
	for s := scope; s != nil; s = s.Parent {
		if s.Symbols[sym.Name] == sym {
			return s
		}
	}
	return nil
}
