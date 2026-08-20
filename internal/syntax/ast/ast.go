package ast

import "gots/internal/source"

type Node interface{ Span() source.Span }
type Statement interface {
	Node
	statementNode()
}
type Expression interface {
	Node
	expressionNode()
}
type Program struct {
	Range  source.Span
	Body   []Statement
	Module bool
}

func (n *Program) Span() source.Span { return n.Range }

type Block struct {
	Range source.Span
	Body  []Statement
}

func (*Block) statementNode()      {}
func (n *Block) Span() source.Span { return n.Range }

type VariableKind uint8

const (
	VarLet VariableKind = iota
	VarConst
	VarVar
)

type VariableDeclaration struct {
	Range      source.Span
	Kind       VariableKind
	Name, Type string
	Pattern    Expression
	Init       Expression
}

func (*VariableDeclaration) statementNode()      {}
func (n *VariableDeclaration) Span() source.Span { return n.Range }

type ExpressionStatement struct {
	Range      source.Span
	Expression Expression
}

func (*ExpressionStatement) statementNode()      {}
func (n *ExpressionStatement) Span() source.Span { return n.Range }

type IfStatement struct {
	Range                 source.Span
	Test                  Expression
	Consequent, Alternate Statement
}

func (*IfStatement) statementNode()      {}
func (n *IfStatement) Span() source.Span { return n.Range }

type WhileStatement struct {
	Range source.Span
	Test  Expression
	Body  Statement
}

func (*WhileStatement) statementNode()      {}
func (n *WhileStatement) Span() source.Span { return n.Range }

type DoWhileStatement struct {
	Range source.Span
	Body  Statement
	Test  Expression
}

func (*DoWhileStatement) statementNode()      {}
func (n *DoWhileStatement) Span() source.Span { return n.Range }

type ForStatement struct {
	Range  source.Span
	Init   Statement
	Test   Expression
	Update Expression
	Body   Statement
	In     bool
	Of     bool
}

func (*ForStatement) statementNode()      {}
func (n *ForStatement) Span() source.Span { return n.Range }

type ReturnStatement struct {
	Range    source.Span
	Argument Expression
}

func (*ReturnStatement) statementNode()      {}
func (n *ReturnStatement) Span() source.Span { return n.Range }

type ThrowStatement struct {
	Range    source.Span
	Argument Expression
}

func (*ThrowStatement) statementNode()      {}
func (n *ThrowStatement) Span() source.Span { return n.Range }

type SwitchCase struct {
	Range      source.Span
	Test       Expression
	Consequent []Statement
}

type SwitchStatement struct {
	Range        source.Span
	Discriminant Expression
	Cases        []SwitchCase
}

func (*SwitchStatement) statementNode()      {}
func (n *SwitchStatement) Span() source.Span { return n.Range }

type TryStatement struct {
	Range      source.Span
	Body       *Block
	CatchParam string
	Catch      *Block
	Finally    *Block
}

func (*TryStatement) statementNode()      {}
func (n *TryStatement) Span() source.Span { return n.Range }

type BreakStatement struct {
	Range source.Span
	Label string
}

func (*BreakStatement) statementNode()      {}
func (n *BreakStatement) Span() source.Span { return n.Range }

type ContinueStatement struct {
	Range source.Span
	Label string
}

func (*ContinueStatement) statementNode()      {}
func (n *ContinueStatement) Span() source.Span { return n.Range }

type EmptyStatement struct{ Range source.Span }

func (*EmptyStatement) statementNode()      {}
func (n *EmptyStatement) Span() source.Span { return n.Range }

type LabeledStatement struct {
	Range source.Span
	Label string
	Body  Statement
}

func (*LabeledStatement) statementNode()      {}
func (n *LabeledStatement) Span() source.Span { return n.Range }

type DecoratedStatement struct {
	Range       source.Span
	Decorators  []Expression
	Declaration Statement
}

func (*DecoratedStatement) statementNode()      {}
func (n *DecoratedStatement) Span() source.Span { return n.Range }

type Parameter struct {
	Range source.Span
	Name  string
	Type  string
}

type FunctionDeclaration struct {
	Range      source.Span
	Name       string
	Parameters []Parameter
	Body       *Block
	Async      bool
	Generator  bool
}

func (*FunctionDeclaration) statementNode()      {}
func (n *FunctionDeclaration) Span() source.Span { return n.Range }

type ClassDeclaration struct {
	Range   source.Span
	Name    string
	Extends string
}

func (*ClassDeclaration) statementNode()      {}
func (n *ClassDeclaration) Span() source.Span { return n.Range }

type TypeDeclaration struct {
	Range source.Span
	Name  string
}

func (*TypeDeclaration) statementNode()      {}
func (n *TypeDeclaration) Span() source.Span { return n.Range }

type EnumMember struct {
	Range source.Span
	Name  string
	Value Expression
}
type EnumDeclaration struct {
	Range   source.Span
	Name    string
	Const   bool
	Members []EnumMember
}

func (*EnumDeclaration) statementNode()      {}
func (n *EnumDeclaration) Span() source.Span { return n.Range }

type NamespaceDeclaration struct {
	Range source.Span
	Name  string
	Body  []Statement
}

func (*NamespaceDeclaration) statementNode()      {}
func (n *NamespaceDeclaration) Span() source.Span { return n.Range }

type ModuleDeclaration struct {
	Range   source.Span
	Export  bool
	Default bool
	From    string
}

func (*ModuleDeclaration) statementNode()      {}
func (n *ModuleDeclaration) Span() source.Span { return n.Range }

type Identifier struct {
	Range source.Span
	Name  string
}

func (*Identifier) expressionNode()     {}
func (n *Identifier) Span() source.Span { return n.Range }

type LiteralKind uint8

const (
	NumberLiteral LiteralKind = iota
	StringLiteral
	BooleanLiteral
	NullLiteral
	RegexLiteral
)

type Literal struct {
	Range source.Span
	Kind  LiteralKind
	Raw   string
}

func (*Literal) expressionNode()     {}
func (n *Literal) Span() source.Span { return n.Range }

type UnaryExpression struct {
	Range    source.Span
	Operator string
	Argument Expression
}

func (*UnaryExpression) expressionNode()     {}
func (n *UnaryExpression) Span() source.Span { return n.Range }

type TypeAssertionExpression struct {
	Range      source.Span
	Expression Expression
	Type       string
	NonNull    bool
}

func (*TypeAssertionExpression) expressionNode()     {}
func (n *TypeAssertionExpression) Span() source.Span { return n.Range }

type BinaryExpression struct {
	Range       source.Span
	Operator    string
	Left, Right Expression
}

func (*BinaryExpression) expressionNode()     {}
func (n *BinaryExpression) Span() source.Span { return n.Range }

type AssignmentExpression struct {
	Range  source.Span
	Name   string
	Target Expression
	Value  Expression
}

func (*AssignmentExpression) expressionNode()     {}
func (n *AssignmentExpression) Span() source.Span { return n.Range }

type CallExpression struct {
	Range     source.Span
	Callee    Expression
	Arguments []Expression
}

func (*CallExpression) expressionNode()     {}
func (n *CallExpression) Span() source.Span { return n.Range }

type MemberExpression struct {
	Range    source.Span
	Object   Expression
	Property string
	Computed Expression
}

func (*MemberExpression) expressionNode()     {}
func (n *MemberExpression) Span() source.Span { return n.Range }

type ArrayExpression struct {
	Range    source.Span
	Elements []Expression
}

func (*ArrayExpression) expressionNode()     {}
func (n *ArrayExpression) Span() source.Span { return n.Range }

type ObjectProperty struct {
	Range     source.Span
	Key       string
	Value     Expression
	Shorthand bool
}

type ObjectExpression struct {
	Range      source.Span
	Properties []ObjectProperty
}

func (*ObjectExpression) expressionNode()     {}
func (n *ObjectExpression) Span() source.Span { return n.Range }

type ConditionalExpression struct {
	Range                       source.Span
	Test, Consequent, Alternate Expression
}

func (*ConditionalExpression) expressionNode()     {}
func (n *ConditionalExpression) Span() source.Span { return n.Range }

type UpdateExpression struct {
	Range    source.Span
	Operator string
	Argument Expression
	Prefix   bool
}

func (*UpdateExpression) expressionNode()     {}
func (n *UpdateExpression) Span() source.Span { return n.Range }

type NewExpression struct {
	Range     source.Span
	Callee    Expression
	Arguments []Expression
}

func (*NewExpression) expressionNode()     {}
func (n *NewExpression) Span() source.Span { return n.Range }

type ThisExpression struct {
	Range source.Span
	Super bool
}

func (*ThisExpression) expressionNode()     {}
func (n *ThisExpression) Span() source.Span { return n.Range }

type ArrowFunctionExpression struct {
	Range      source.Span
	Parameters []Parameter
	Body       Expression
	Async      bool
}

func (*ArrowFunctionExpression) expressionNode()     {}
func (n *ArrowFunctionExpression) Span() source.Span { return n.Range }

type JSXElement struct {
	Range       source.Span
	Tag         string
	SelfClosing bool
	Children    []Expression
}

func (*JSXElement) expressionNode()     {}
func (n *JSXElement) Span() source.Span { return n.Range }
