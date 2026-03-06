package parser

import "fmt"

// Node is the base interface for all AST nodes
type Node interface {
	nodeType() string
	String() string
}

// Statement nodes
type Statement interface {
	Node
	statementNode()
}

// Expression nodes
type Expression interface {
	Node
	expressionNode()
}

// ── Program ──────────────────────────────────────────────────────────────────

type Program struct {
	Statements []Statement
}

func (p *Program) nodeType() string { return "Program" }
func (p *Program) String() string {
	s := ""
	for _, stmt := range p.Statements {
		s += stmt.String() + "\n"
	}
	return s
}

// ── Statements ───────────────────────────────────────────────────────────────

type LetStatement struct {
	Line           int
	Name           string
	TypeAnnotation string // optional
	Value          Expression
}

func (s *LetStatement) statementNode()  {}
func (s *LetStatement) nodeType() string { return "LetStatement" }
func (s *LetStatement) String() string {
	return fmt.Sprintf("let %s = %s", s.Name, s.Value)
}

type VarStatement struct {
	Line           int
	Name           string
	TypeAnnotation string
	Value          Expression
}

func (s *VarStatement) statementNode()  {}
func (s *VarStatement) nodeType() string { return "VarStatement" }
func (s *VarStatement) String() string {
	return fmt.Sprintf("var %s = %s", s.Name, s.Value)
}

type AssignStatement struct {
	Line   int
	Target Expression // Identifier, IndexExpr, or DotExpr
	Op     string     // "=", "+=", "-=", "*=", "/="
	Value  Expression
}

func (s *AssignStatement) statementNode()  {}
func (s *AssignStatement) nodeType() string { return "AssignStatement" }
func (s *AssignStatement) String() string {
	return fmt.Sprintf("%s %s %s", s.Target, s.Op, s.Value)
}

type ReturnStatement struct {
	Line  int
	Value Expression // nil = bare return
}

func (s *ReturnStatement) statementNode()  {}
func (s *ReturnStatement) nodeType() string { return "ReturnStatement" }
func (s *ReturnStatement) String() string {
	if s.Value == nil {
		return "return"
	}
	return "return " + s.Value.String()
}

type ExpressionStatement struct {
	Line       int
	Expression Expression
}

func (s *ExpressionStatement) statementNode()  {}
func (s *ExpressionStatement) nodeType() string { return "ExpressionStatement" }
func (s *ExpressionStatement) String() string   { return s.Expression.String() }

type BlockStatement struct {
	Line       int
	Statements []Statement
}

func (s *BlockStatement) statementNode()  {}
func (s *BlockStatement) nodeType() string { return "BlockStatement" }
func (s *BlockStatement) String() string   { return "{ ... }" }

type ElifClause struct {
	Condition Expression
	Body      *BlockStatement
}

type IfStatement struct {
	Line      int
	Condition Expression
	Then      *BlockStatement
	Elif      []ElifClause
	Else      *BlockStatement
}

func (s *IfStatement) statementNode()  {}
func (s *IfStatement) nodeType() string { return "IfStatement" }
func (s *IfStatement) String() string   { return "if ..." }

type ForStatement struct {
	Line     int
	Iterator string
	Iterable Expression
	Body     *BlockStatement
}

func (s *ForStatement) statementNode()  {}
func (s *ForStatement) nodeType() string { return "ForStatement" }
func (s *ForStatement) String() string {
	return fmt.Sprintf("for %s in %s { ... }", s.Iterator, s.Iterable)
}

type WhileStatement struct {
	Line      int
	Condition Expression
	Body      *BlockStatement
}

func (s *WhileStatement) statementNode()  {}
func (s *WhileStatement) nodeType() string { return "WhileStatement" }
func (s *WhileStatement) String() string   { return "while ..." }

type Param struct {
	Name string
	Type string
}

type FunctionStatement struct {
	Line       int
	Name       string
	Params     []Param
	ReturnType string
	Body       *BlockStatement
}

func (s *FunctionStatement) statementNode()  {}
func (s *FunctionStatement) nodeType() string { return "FunctionStatement" }
func (s *FunctionStatement) String() string {
	return fmt.Sprintf("fun %s(...) { ... }", s.Name)
}

type StructField struct {
	Name string
	Type string
}

type StructStatement struct {
	Line   int
	Name   string
	Fields []StructField
}

func (s *StructStatement) statementNode()  {}
func (s *StructStatement) nodeType() string { return "StructStatement" }
func (s *StructStatement) String() string {
	return fmt.Sprintf("struct %s { ... }", s.Name)
}

type GoStatement struct {
	Line int
	Body *BlockStatement
}

func (s *GoStatement) statementNode()  {}
func (s *GoStatement) nodeType() string { return "GoStatement" }
func (s *GoStatement) String() string   { return "go { ... }" }

type BreakStatement struct{ Line int }

func (s *BreakStatement) statementNode()  {}
func (s *BreakStatement) nodeType() string { return "BreakStatement" }
func (s *BreakStatement) String() string   { return "break" }

type ContinueStatement struct{ Line int }

func (s *ContinueStatement) statementNode()  {}
func (s *ContinueStatement) nodeType() string { return "ContinueStatement" }
func (s *ContinueStatement) String() string   { return "continue" }

type ImportStatement struct {
	Line int
	Path string
}

func (s *ImportStatement) statementNode()  {}
func (s *ImportStatement) nodeType() string { return "ImportStatement" }
func (s *ImportStatement) String() string   { return fmt.Sprintf("import %q", s.Path) }

// ── Expressions ──────────────────────────────────────────────────────────────

type IntLiteral struct {
	Line  int
	Value int64
}

func (e *IntLiteral) expressionNode()  {}
func (e *IntLiteral) nodeType() string { return "IntLiteral" }
func (e *IntLiteral) String() string   { return fmt.Sprintf("%d", e.Value) }

type FloatLiteral struct {
	Line  int
	Value float64
}

func (e *FloatLiteral) expressionNode()  {}
func (e *FloatLiteral) nodeType() string { return "FloatLiteral" }
func (e *FloatLiteral) String() string   { return fmt.Sprintf("%g", e.Value) }

type StringLiteral struct {
	Line  int
	Value string
}

func (e *StringLiteral) expressionNode()  {}
func (e *StringLiteral) nodeType() string { return "StringLiteral" }
func (e *StringLiteral) String() string   { return fmt.Sprintf("%q", e.Value) }

type BoolLiteral struct {
	Line  int
	Value bool
}

func (e *BoolLiteral) expressionNode()  {}
func (e *BoolLiteral) nodeType() string { return "BoolLiteral" }
func (e *BoolLiteral) String() string {
	if e.Value {
		return "true"
	}
	return "false"
}

type NullLiteral struct{ Line int }

func (e *NullLiteral) expressionNode()  {}
func (e *NullLiteral) nodeType() string { return "NullLiteral" }
func (e *NullLiteral) String() string   { return "null" }

type Identifier struct {
	Line  int
	Value string
}

func (e *Identifier) expressionNode()  {}
func (e *Identifier) nodeType() string { return "Identifier" }
func (e *Identifier) String() string   { return e.Value }

type ListLiteral struct {
	Line     int
	Elements []Expression
}

func (e *ListLiteral) expressionNode()  {}
func (e *ListLiteral) nodeType() string { return "ListLiteral" }
func (e *ListLiteral) String() string   { return "[...]" }

type MapLiteral struct {
	Line  int
	Keys  []Expression
	Pairs map[Expression]Expression
}

func (e *MapLiteral) expressionNode()  {}
func (e *MapLiteral) nodeType() string { return "MapLiteral" }
func (e *MapLiteral) String() string   { return "{...}" }

type FunctionLiteral struct {
	Line       int
	Params     []Param
	ReturnType string
	Body       *BlockStatement
}

func (e *FunctionLiteral) expressionNode()  {}
func (e *FunctionLiteral) nodeType() string { return "FunctionLiteral" }
func (e *FunctionLiteral) String() string   { return "fun(...) { ... }" }

type CallExpression struct {
	Line     int
	Function Expression
	Args     []Expression
}

func (e *CallExpression) expressionNode()  {}
func (e *CallExpression) nodeType() string { return "CallExpression" }
func (e *CallExpression) String() string {
	return fmt.Sprintf("%s(...)", e.Function)
}

type IndexExpression struct {
	Line  int
	Left  Expression
	Index Expression
}

func (e *IndexExpression) expressionNode()  {}
func (e *IndexExpression) nodeType() string { return "IndexExpression" }
func (e *IndexExpression) String() string {
	return fmt.Sprintf("%s[%s]", e.Left, e.Index)
}

type DotExpression struct {
	Line  int
	Left  Expression
	Right string
}

func (e *DotExpression) expressionNode()  {}
func (e *DotExpression) nodeType() string { return "DotExpression" }
func (e *DotExpression) String() string {
	return fmt.Sprintf("%s.%s", e.Left, e.Right)
}

type StructLiteral struct {
	Line   int
	Name   string
	Keys   []string
	Fields map[string]Expression
}

func (e *StructLiteral) expressionNode()  {}
func (e *StructLiteral) nodeType() string { return "StructLiteral" }
func (e *StructLiteral) String() string {
	return fmt.Sprintf("%s{...}", e.Name)
}

type InfixExpression struct {
	Line  int
	Left  Expression
	Op    string
	Right Expression
}

func (e *InfixExpression) expressionNode()  {}
func (e *InfixExpression) nodeType() string { return "InfixExpression" }
func (e *InfixExpression) String() string {
	return fmt.Sprintf("(%s %s %s)", e.Left, e.Op, e.Right)
}

type PrefixExpression struct {
	Line  int
	Op    string
	Right Expression
}

func (e *PrefixExpression) expressionNode()  {}
func (e *PrefixExpression) nodeType() string { return "PrefixExpression" }
func (e *PrefixExpression) String() string {
	return fmt.Sprintf("(%s%s)", e.Op, e.Right)
}

type RangeExpression struct {
	Line  int
	Start Expression
	End   Expression
}

func (e *RangeExpression) expressionNode()  {}
func (e *RangeExpression) nodeType() string { return "RangeExpression" }
func (e *RangeExpression) String() string {
	return fmt.Sprintf("%s..%s", e.Start, e.End)
}

type ChanExpression struct{ Line int }

func (e *ChanExpression) expressionNode()  {}
func (e *ChanExpression) nodeType() string { return "ChanExpression" }
func (e *ChanExpression) String() string   { return "chan()" }

type SendExpression struct {
	Line  int
	Chan  Expression
	Value Expression
}

func (e *SendExpression) expressionNode()  {}
func (e *SendExpression) nodeType() string { return "SendExpression" }
func (e *SendExpression) String() string {
	return fmt.Sprintf("%s <- %s", e.Chan, e.Value)
}

type ReceiveExpression struct {
	Line int
	Chan Expression
}

func (e *ReceiveExpression) expressionNode()  {}
func (e *ReceiveExpression) nodeType() string { return "ReceiveExpression" }
func (e *ReceiveExpression) String() string {
	return fmt.Sprintf("<-%s", e.Chan)
}
