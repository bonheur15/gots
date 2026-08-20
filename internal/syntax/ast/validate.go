package ast

import (
	"fmt"
	"gots/internal/source"
)

// Validate checks structural invariants that every parser pass must preserve.
// It is deliberately independent of source text so it can run on fuzz output.
func Validate(program *Program, sourceLength int) []string {
	issues := []string{}
	if program == nil {
		return []string{"nil program"}
	}
	checkNode := func(n Node) {
		s := n.Span()
		if s.Start < 0 || s.End < s.Start || s.End > sourceLength {
			issues = append(issues, fmt.Sprintf("invalid span %d:%d", s.Start, s.End))
		}
	}
	checkNode(program)
	check := func(n Node) {
		s := n.Span()
		if s.Start < 0 || s.End < s.Start || s.End > sourceLength {
			issues = append(issues, fmt.Sprintf("invalid span %d:%d", s.Start, s.End))
		}
	}
	var statement func(Statement)
	var expression func(Expression)
	expression = func(e Expression) {
		if e == nil {
			return
		}
		check(e)
		switch n := e.(type) {
		case *UnaryExpression:
			expression(n.Argument)
		case *TypeAssertionExpression:
			expression(n.Expression)
		case *BinaryExpression:
			expression(n.Left)
			expression(n.Right)
		case *AssignmentExpression:
			expression(n.Target)
			expression(n.Value)
		case *CallExpression:
			expression(n.Callee)
			for _, a := range n.Arguments {
				expression(a)
			}
		case *MemberExpression:
			expression(n.Object)
			expression(n.Computed)
		case *ArrayExpression:
			for _, element := range n.Elements {
				expression(element)
			}
		case *ObjectExpression:
			for _, property := range n.Properties {
				expression(property.Value)
			}
		case *ConditionalExpression:
			expression(n.Test)
			expression(n.Consequent)
			expression(n.Alternate)
		case *UpdateExpression:
			expression(n.Argument)
		case *NewExpression:
			expression(n.Callee)
			for _, argument := range n.Arguments {
				expression(argument)
			}
		case *ArrowFunctionExpression:
			expression(n.Body)
		}
	}
	statement = func(s Statement) {
		if s == nil {
			return
		}
		check(s)
		switch n := s.(type) {
		case *Block:
			for _, x := range n.Body {
				statement(x)
			}
		case *VariableDeclaration:
			expression(n.Pattern)
			expression(n.Init)
		case *LabeledStatement:
			statement(n.Body)
		case *DecoratedStatement:
			for _, decorator := range n.Decorators {
				expression(decorator)
			}
			statement(n.Declaration)
		case *EnumDeclaration:
			for _, member := range n.Members {
				expression(member.Value)
			}
		case *NamespaceDeclaration:
			for _, child := range n.Body {
				statement(child)
			}
		case *ExpressionStatement:
			expression(n.Expression)
		case *IfStatement:
			expression(n.Test)
			statement(n.Consequent)
			statement(n.Alternate)
		case *WhileStatement:
			expression(n.Test)
			statement(n.Body)
		case *DoWhileStatement:
			statement(n.Body)
			expression(n.Test)
		case *ForStatement:
			statement(n.Init)
			expression(n.Test)
			expression(n.Update)
			statement(n.Body)
		case *ReturnStatement:
			expression(n.Argument)
		case *ThrowStatement:
			expression(n.Argument)
		case *SwitchStatement:
			expression(n.Discriminant)
			for _, c := range n.Cases {
				if c.Test != nil {
					expression(c.Test)
				}
				for _, x := range c.Consequent {
					statement(x)
				}
			}
		case *TryStatement:
			statement(n.Body)
			statement(n.Catch)
			statement(n.Finally)
		case *FunctionDeclaration:
			for _, parameter := range n.Parameters {
				checkNode(&parameterNode{parameter})
			}
			statement(n.Body)
		}
	}
	for _, s := range program.Body {
		statement(s)
	}
	return issues
}

// parameterNode adapts a parameter span to the Node contract for validation.
type parameterNode struct{ Parameter }

func (n *parameterNode) Span() source.Span { return n.Range }
