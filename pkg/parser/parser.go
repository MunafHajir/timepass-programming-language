package parser

import (
	"fmt"
	"strconv"

	"github.com/timepass-lang/timepass/pkg/lexer"
)

// Parser converts a token stream into an AST
type Parser struct {
	tokens  []lexer.Token
	pos     int
	errors  []string
}

// New creates a parser from a token slice
func New(tokens []lexer.Token) *Parser {
	return &Parser{tokens: tokens, pos: 0}
}

// Errors returns all parse errors accumulated
func (p *Parser) Errors() []string { return p.errors }

func (p *Parser) current() lexer.Token {
	if p.pos >= len(p.tokens) {
		return lexer.Token{Type: lexer.TOKEN_EOF}
	}
	return p.tokens[p.pos]
}

func (p *Parser) peek() lexer.Token {
	i := p.pos + 1
	for i < len(p.tokens) && p.tokens[i].Type == lexer.TOKEN_NEWLINE {
		i++
	}
	if i >= len(p.tokens) {
		return lexer.Token{Type: lexer.TOKEN_EOF}
	}
	return p.tokens[i]
}

func (p *Parser) advance() lexer.Token {
	tok := p.current()
	p.pos++
	return tok
}

func (p *Parser) skipNewlines() {
	for p.current().Type == lexer.TOKEN_NEWLINE {
		p.advance()
	}
}

func (p *Parser) expect(t lexer.TokenType) (lexer.Token, error) {
	if p.current().Type == t {
		return p.advance(), nil
	}
	tok := p.current()
	return tok, fmt.Errorf("line %d:%d: expected %q, got %q (%s)",
		tok.Line, tok.Col, t, tok.Literal, tok.Type)
}

func (p *Parser) expectNewlineOrEOF() {
	switch p.current().Type {
	case lexer.TOKEN_NEWLINE, lexer.TOKEN_EOF, lexer.TOKEN_SEMICOLON:
		p.advance()
	}
}

// Parse parses the full program
func (p *Parser) Parse() (*Program, error) {
	prog := &Program{}
	for {
		p.skipNewlines()
		if p.current().Type == lexer.TOKEN_EOF {
			break
		}
		stmt, err := p.parseStatement()
		if err != nil {
			p.errors = append(p.errors, err.Error())
			// skip to next newline to recover
			for p.current().Type != lexer.TOKEN_NEWLINE && p.current().Type != lexer.TOKEN_EOF {
				p.advance()
			}
			continue
		}
		if stmt != nil {
			prog.Statements = append(prog.Statements, stmt)
		}
	}
	if len(p.errors) > 0 {
		return prog, fmt.Errorf("%s", p.errors[0])
	}
	return prog, nil
}

func (p *Parser) parseStatement() (Statement, error) {
	switch p.current().Type {
	case lexer.TOKEN_LET:
		return p.parseLetStatement()
	case lexer.TOKEN_VAR:
		return p.parseVarStatement()
	case lexer.TOKEN_RETURN:
		return p.parseReturnStatement()
	case lexer.TOKEN_IF:
		return p.parseIfStatement()
	case lexer.TOKEN_FOR:
		return p.parseForStatement()
	case lexer.TOKEN_WHILE:
		return p.parseWhileStatement()
	case lexer.TOKEN_FUN:
		return p.parseFunctionStatement()
	case lexer.TOKEN_STRUCT:
		return p.parseStructStatement()
	case lexer.TOKEN_GO:
		return p.parseGoStatement()
	case lexer.TOKEN_BREAK:
		p.advance()
		p.expectNewlineOrEOF()
		return &BreakStatement{}, nil
	case lexer.TOKEN_CONTINUE:
		p.advance()
		p.expectNewlineOrEOF()
		return &ContinueStatement{}, nil
	case lexer.TOKEN_IMPORT:
		return p.parseImportStatement()
	default:
		return p.parseExpressionOrAssignStatement()
	}
}

func (p *Parser) parseLetStatement() (*LetStatement, error) {
	line := p.current().Line
	p.advance() // consume 'let'
	nameTok, err := p.expect(lexer.TOKEN_IDENT)
	if err != nil {
		return nil, err
	}
	typeAnnotation := ""
	if p.current().Type == lexer.TOKEN_COLON {
		p.advance()
		typeTok, e := p.expect(lexer.TOKEN_IDENT)
		if e != nil {
			return nil, e
		}
		typeAnnotation = typeTok.Literal
	}
	if _, err := p.expect(lexer.TOKEN_ASSIGN); err != nil {
		return nil, err
	}
	val, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	p.expectNewlineOrEOF()
	return &LetStatement{Line: line, Name: nameTok.Literal, TypeAnnotation: typeAnnotation, Value: val}, nil
}

func (p *Parser) parseVarStatement() (*VarStatement, error) {
	line := p.current().Line
	p.advance() // consume 'var'
	nameTok, err := p.expect(lexer.TOKEN_IDENT)
	if err != nil {
		return nil, err
	}
	typeAnnotation := ""
	if p.current().Type == lexer.TOKEN_COLON {
		p.advance()
		typeTok, e := p.expect(lexer.TOKEN_IDENT)
		if e != nil {
			return nil, e
		}
		typeAnnotation = typeTok.Literal
	}
	if _, err := p.expect(lexer.TOKEN_ASSIGN); err != nil {
		return nil, err
	}
	val, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	p.expectNewlineOrEOF()
	return &VarStatement{Line: line, Name: nameTok.Literal, TypeAnnotation: typeAnnotation, Value: val}, nil
}

func (p *Parser) parseReturnStatement() (*ReturnStatement, error) {
	line := p.current().Line
	p.advance() // consume 'return'
	if p.current().Type == lexer.TOKEN_NEWLINE || p.current().Type == lexer.TOKEN_EOF || p.current().Type == lexer.TOKEN_SEMICOLON {
		p.expectNewlineOrEOF()
		return &ReturnStatement{Line: line, Value: nil}, nil
	}
	val, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	p.expectNewlineOrEOF()
	return &ReturnStatement{Line: line, Value: val}, nil
}

func (p *Parser) parseIfStatement() (*IfStatement, error) {
	line := p.current().Line
	p.advance() // consume 'if'
	cond, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	stmt := &IfStatement{Line: line, Condition: cond, Then: body}

	for {
		p.skipNewlines()
		if p.current().Type != lexer.TOKEN_ELIF {
			break
		}
		p.advance() // consume 'elif'
		elifCond, e := p.parseExpression()
		if e != nil {
			return nil, e
		}
		elifBody, e := p.parseBlock()
		if e != nil {
			return nil, e
		}
		stmt.Elif = append(stmt.Elif, ElifClause{Condition: elifCond, Body: elifBody})
	}

	p.skipNewlines()
	if p.current().Type == lexer.TOKEN_ELSE {
		p.advance()
		elseBody, e := p.parseBlock()
		if e != nil {
			return nil, e
		}
		stmt.Else = elseBody
	}
	return stmt, nil
}

func (p *Parser) parseForStatement() (*ForStatement, error) {
	line := p.current().Line
	p.advance() // consume 'for'
	iterTok, err := p.expect(lexer.TOKEN_IDENT)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.TOKEN_IN); err != nil {
		return nil, err
	}
	iterable, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	return &ForStatement{Line: line, Iterator: iterTok.Literal, Iterable: iterable, Body: body}, nil
}

func (p *Parser) parseWhileStatement() (*WhileStatement, error) {
	line := p.current().Line
	p.advance() // consume 'while'
	cond, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	return &WhileStatement{Line: line, Condition: cond, Body: body}, nil
}

func (p *Parser) parseFunctionStatement() (*FunctionStatement, error) {
	line := p.current().Line
	p.advance() // consume 'fun'
	nameTok, err := p.expect(lexer.TOKEN_IDENT)
	if err != nil {
		return nil, err
	}
	params, err := p.parseParams()
	if err != nil {
		return nil, err
	}
	returnType := ""
	if p.current().Type == lexer.TOKEN_ARROW {
		p.advance()
		rtTok, e := p.expect(lexer.TOKEN_IDENT)
		if e != nil {
			return nil, e
		}
		returnType = rtTok.Literal
	}
	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	return &FunctionStatement{Line: line, Name: nameTok.Literal, Params: params, ReturnType: returnType, Body: body}, nil
}

func (p *Parser) parseParams() ([]Param, error) {
	if _, err := p.expect(lexer.TOKEN_LPAREN); err != nil {
		return nil, err
	}
	p.skipNewlines()
	var params []Param
	for p.current().Type != lexer.TOKEN_RPAREN && p.current().Type != lexer.TOKEN_EOF {
		nameTok, err := p.expect(lexer.TOKEN_IDENT)
		if err != nil {
			return nil, err
		}
		paramType := ""
		if p.current().Type == lexer.TOKEN_COLON {
			p.advance()
			typeTok, e := p.expect(lexer.TOKEN_IDENT)
			if e != nil {
				return nil, e
			}
			paramType = typeTok.Literal
		}
		params = append(params, Param{Name: nameTok.Literal, Type: paramType})
		p.skipNewlines()
		if p.current().Type == lexer.TOKEN_COMMA {
			p.advance()
			p.skipNewlines()
		}
	}
	if _, err := p.expect(lexer.TOKEN_RPAREN); err != nil {
		return nil, err
	}
	return params, nil
}

func (p *Parser) parseStructStatement() (*StructStatement, error) {
	line := p.current().Line
	p.advance() // consume 'struct'
	nameTok, err := p.expect(lexer.TOKEN_IDENT)
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(lexer.TOKEN_LBRACE); err != nil {
		return nil, err
	}
	p.skipNewlines()
	var fields []StructField
	for p.current().Type != lexer.TOKEN_RBRACE && p.current().Type != lexer.TOKEN_EOF {
		fieldName, e := p.expect(lexer.TOKEN_IDENT)
		if e != nil {
			return nil, e
		}
		if _, e := p.expect(lexer.TOKEN_COLON); e != nil {
			return nil, e
		}
		fieldType, e := p.expect(lexer.TOKEN_IDENT)
		if e != nil {
			return nil, e
		}
		fields = append(fields, StructField{Name: fieldName.Literal, Type: fieldType.Literal})
		p.skipNewlines()
		if p.current().Type == lexer.TOKEN_COMMA {
			p.advance()
			p.skipNewlines()
		}
	}
	if _, err := p.expect(lexer.TOKEN_RBRACE); err != nil {
		return nil, err
	}
	return &StructStatement{Line: line, Name: nameTok.Literal, Fields: fields}, nil
}

func (p *Parser) parseGoStatement() (*GoStatement, error) {
	line := p.current().Line
	p.advance() // consume 'go'
	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	return &GoStatement{Line: line, Body: body}, nil
}

func (p *Parser) parseImportStatement() (*ImportStatement, error) {
	line := p.current().Line
	p.advance() // consume 'import'
	pathTok, err := p.expect(lexer.TOKEN_STRING)
	if err != nil {
		return nil, err
	}
	p.expectNewlineOrEOF()
	return &ImportStatement{Line: line, Path: pathTok.Literal}, nil
}

func (p *Parser) parseBlock() (*BlockStatement, error) {
	p.skipNewlines()
	line := p.current().Line
	if _, err := p.expect(lexer.TOKEN_LBRACE); err != nil {
		return nil, err
	}
	p.skipNewlines()
	block := &BlockStatement{Line: line}
	for p.current().Type != lexer.TOKEN_RBRACE && p.current().Type != lexer.TOKEN_EOF {
		stmt, err := p.parseStatement()
		if err != nil {
			return nil, err
		}
		if stmt != nil {
			block.Statements = append(block.Statements, stmt)
		}
		p.skipNewlines()
	}
	if _, err := p.expect(lexer.TOKEN_RBRACE); err != nil {
		return nil, err
	}
	return block, nil
}

func (p *Parser) parseExpressionOrAssignStatement() (Statement, error) {
	line := p.current().Line
	expr, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	// Check for assignment operators
	switch p.current().Type {
	case lexer.TOKEN_ASSIGN, lexer.TOKEN_PLUS_ASSIGN, lexer.TOKEN_MINUS_ASSIGN,
		lexer.TOKEN_STAR_ASSIGN, lexer.TOKEN_SLASH_ASSIGN:
		op := p.advance().Literal
		val, e := p.parseExpression()
		if e != nil {
			return nil, e
		}
		p.expectNewlineOrEOF()
		return &AssignStatement{Line: line, Target: expr, Op: op, Value: val}, nil
	case lexer.TOKEN_LARROW:
		// ch <- val (send) — treat as expression statement
	}
	p.expectNewlineOrEOF()
	return &ExpressionStatement{Line: line, Expression: expr}, nil
}

// ── Expression Parsing (Pratt-style) ─────────────────────────────────────────

func (p *Parser) parseExpression() (Expression, error) {
	return p.parseOr()
}

func (p *Parser) parseOr() (Expression, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for p.current().Type == lexer.TOKEN_OR_OP || p.current().Type == lexer.TOKEN_OR {
		op := p.advance().Literal
		right, e := p.parseAnd()
		if e != nil {
			return nil, e
		}
		left = &InfixExpression{Left: left, Op: op, Right: right}
	}
	return left, nil
}

func (p *Parser) parseAnd() (Expression, error) {
	left, err := p.parseEquality()
	if err != nil {
		return nil, err
	}
	for p.current().Type == lexer.TOKEN_AND_OP || p.current().Type == lexer.TOKEN_AND {
		op := p.advance().Literal
		right, e := p.parseEquality()
		if e != nil {
			return nil, e
		}
		left = &InfixExpression{Left: left, Op: op, Right: right}
	}
	return left, nil
}

func (p *Parser) parseEquality() (Expression, error) {
	left, err := p.parseComparison()
	if err != nil {
		return nil, err
	}
	for p.current().Type == lexer.TOKEN_EQ || p.current().Type == lexer.TOKEN_NEQ {
		op := p.advance().Literal
		right, e := p.parseComparison()
		if e != nil {
			return nil, e
		}
		left = &InfixExpression{Left: left, Op: op, Right: right}
	}
	return left, nil
}

func (p *Parser) parseComparison() (Expression, error) {
	left, err := p.parseAddSub()
	if err != nil {
		return nil, err
	}
	for p.current().Type == lexer.TOKEN_LT || p.current().Type == lexer.TOKEN_GT ||
		p.current().Type == lexer.TOKEN_LTE || p.current().Type == lexer.TOKEN_GTE {
		op := p.advance().Literal
		right, e := p.parseAddSub()
		if e != nil {
			return nil, e
		}
		left = &InfixExpression{Left: left, Op: op, Right: right}
	}
	return left, nil
}

func (p *Parser) parseAddSub() (Expression, error) {
	left, err := p.parseMulDiv()
	if err != nil {
		return nil, err
	}
	for p.current().Type == lexer.TOKEN_PLUS || p.current().Type == lexer.TOKEN_MINUS {
		op := p.advance().Literal
		right, e := p.parseMulDiv()
		if e != nil {
			return nil, e
		}
		left = &InfixExpression{Left: left, Op: op, Right: right}
	}
	return left, nil
}

func (p *Parser) parseMulDiv() (Expression, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	for p.current().Type == lexer.TOKEN_STAR || p.current().Type == lexer.TOKEN_SLASH ||
		p.current().Type == lexer.TOKEN_PERCENT {
		op := p.advance().Literal
		right, e := p.parseUnary()
		if e != nil {
			return nil, e
		}
		left = &InfixExpression{Left: left, Op: op, Right: right}
	}
	return left, nil
}

func (p *Parser) parseUnary() (Expression, error) {
	if p.current().Type == lexer.TOKEN_MINUS || p.current().Type == lexer.TOKEN_BANG ||
		p.current().Type == lexer.TOKEN_NOT {
		op := p.advance().Literal
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &PrefixExpression{Op: op, Right: right}, nil
	}
	if p.current().Type == lexer.TOKEN_LARROW {
		line := p.current().Line
		p.advance()
		chanExpr, err := p.parsePostfix()
		if err != nil {
			return nil, err
		}
		return &ReceiveExpression{Line: line, Chan: chanExpr}, nil
	}
	return p.parsePostfix()
}

func (p *Parser) parsePostfix() (Expression, error) {
	expr, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	for {
		switch p.current().Type {
		case lexer.TOKEN_LBRACKET:
			p.advance()
			idx, e := p.parseExpression()
			if e != nil {
				return nil, e
			}
			if _, e := p.expect(lexer.TOKEN_RBRACKET); e != nil {
				return nil, e
			}
			expr = &IndexExpression{Left: expr, Index: idx}
		case lexer.TOKEN_DOT:
			p.advance()
			field, e := p.expect(lexer.TOKEN_IDENT)
			if e != nil {
				return nil, e
			}
			expr = &DotExpression{Left: expr, Right: field.Literal}
		case lexer.TOKEN_LPAREN:
			args, e := p.parseArgs()
			if e != nil {
				return nil, e
			}
			expr = &CallExpression{Function: expr, Args: args}
		case lexer.TOKEN_LARROW:
			// send: ch <- val — handled as statement/expression
			p.advance()
			val, e := p.parseExpression()
			if e != nil {
				return nil, e
			}
			return &SendExpression{Chan: expr, Value: val}, nil
		case lexer.TOKEN_DOTDOT:
			p.advance()
			end, e := p.parseExpression()
			if e != nil {
				return nil, e
			}
			return &RangeExpression{Start: expr, End: end}, nil
		default:
			return expr, nil
		}
	}
}

func (p *Parser) parseArgs() ([]Expression, error) {
	if _, err := p.expect(lexer.TOKEN_LPAREN); err != nil {
		return nil, err
	}
	p.skipNewlines()
	var args []Expression
	for p.current().Type != lexer.TOKEN_RPAREN && p.current().Type != lexer.TOKEN_EOF {
		arg, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		args = append(args, arg)
		p.skipNewlines()
		if p.current().Type == lexer.TOKEN_COMMA {
			p.advance()
			p.skipNewlines()
		}
	}
	if _, err := p.expect(lexer.TOKEN_RPAREN); err != nil {
		return nil, err
	}
	return args, nil
}

func (p *Parser) parsePrimary() (Expression, error) {
	tok := p.current()
	switch tok.Type {
	case lexer.TOKEN_INT:
		p.advance()
		val, _ := strconv.ParseInt(tok.Literal, 10, 64)
		return &IntLiteral{Line: tok.Line, Value: val}, nil

	case lexer.TOKEN_FLOAT:
		p.advance()
		val, _ := strconv.ParseFloat(tok.Literal, 64)
		return &FloatLiteral{Line: tok.Line, Value: val}, nil

	case lexer.TOKEN_STRING:
		p.advance()
		return &StringLiteral{Line: tok.Line, Value: tok.Literal}, nil

	case lexer.TOKEN_TRUE:
		p.advance()
		return &BoolLiteral{Line: tok.Line, Value: true}, nil

	case lexer.TOKEN_FALSE:
		p.advance()
		return &BoolLiteral{Line: tok.Line, Value: false}, nil

	case lexer.TOKEN_NULL:
		p.advance()
		return &NullLiteral{Line: tok.Line}, nil

	case lexer.TOKEN_IDENT:
		p.advance()
		// Check for struct literal: Ident { field: val, ... }
		// Use lookahead to distinguish from block: require { IDENT : pattern
		if p.current().Type == lexer.TOKEN_LBRACE && p.looksLikeStructLiteral() {
			return p.parseStructLiteral(tok.Literal, tok.Line)
		}
		return &Identifier{Line: tok.Line, Value: tok.Literal}, nil

	case lexer.TOKEN_LPAREN:
		p.advance()
		p.skipNewlines()
		expr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		p.skipNewlines()
		if _, err := p.expect(lexer.TOKEN_RPAREN); err != nil {
			return nil, err
		}
		return expr, nil

	case lexer.TOKEN_LBRACKET:
		return p.parseListLiteral()

	case lexer.TOKEN_LBRACE:
		return p.parseMapLiteral()

	case lexer.TOKEN_FUN:
		return p.parseFunctionLiteral()

	case lexer.TOKEN_CHAN:
		p.advance()
		if p.current().Type == lexer.TOKEN_LPAREN {
			p.advance()
			if _, err := p.expect(lexer.TOKEN_RPAREN); err != nil {
				return nil, err
			}
		}
		return &ChanExpression{Line: tok.Line}, nil

	default:
		return nil, fmt.Errorf("line %d:%d: unexpected token %q (%s)",
			tok.Line, tok.Col, tok.Literal, tok.Type)
	}
}

func (p *Parser) parseListLiteral() (*ListLiteral, error) {
	line := p.current().Line
	p.advance() // consume '['
	p.skipNewlines()
	var elems []Expression
	for p.current().Type != lexer.TOKEN_RBRACKET && p.current().Type != lexer.TOKEN_EOF {
		elem, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		elems = append(elems, elem)
		p.skipNewlines()
		if p.current().Type == lexer.TOKEN_COMMA {
			p.advance()
			p.skipNewlines()
		}
	}
	if _, err := p.expect(lexer.TOKEN_RBRACKET); err != nil {
		return nil, err
	}
	return &ListLiteral{Line: line, Elements: elems}, nil
}

func (p *Parser) parseMapLiteral() (*MapLiteral, error) {
	line := p.current().Line
	p.advance() // consume '{'
	p.skipNewlines()
	m := &MapLiteral{Line: line, Pairs: make(map[Expression]Expression)}
	for p.current().Type != lexer.TOKEN_RBRACE && p.current().Type != lexer.TOKEN_EOF {
		key, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(lexer.TOKEN_COLON); err != nil {
			return nil, err
		}
		val, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		m.Keys = append(m.Keys, key)
		m.Pairs[key] = val
		p.skipNewlines()
		if p.current().Type == lexer.TOKEN_COMMA {
			p.advance()
			p.skipNewlines()
		}
	}
	if _, err := p.expect(lexer.TOKEN_RBRACE); err != nil {
		return nil, err
	}
	return m, nil
}

func (p *Parser) parseStructLiteral(name string, line int) (*StructLiteral, error) {
	p.advance() // consume '{'
	p.skipNewlines()
	sl := &StructLiteral{Line: line, Name: name, Fields: make(map[string]Expression)}
	for p.current().Type != lexer.TOKEN_RBRACE && p.current().Type != lexer.TOKEN_EOF {
		fieldTok, err := p.expect(lexer.TOKEN_IDENT)
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(lexer.TOKEN_COLON); err != nil {
			return nil, err
		}
		val, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		sl.Keys = append(sl.Keys, fieldTok.Literal)
		sl.Fields[fieldTok.Literal] = val
		p.skipNewlines()
		if p.current().Type == lexer.TOKEN_COMMA {
			p.advance()
			p.skipNewlines()
		}
	}
	if _, err := p.expect(lexer.TOKEN_RBRACE); err != nil {
		return nil, err
	}
	return sl, nil
}

// looksLikeStructLiteral peeks past the current '{' to see if we have { IDENT : ...
// which is the signature of a struct literal vs a plain block.
func (p *Parser) looksLikeStructLiteral() bool {
	i := p.pos + 1 // skip '{'
	for i < len(p.tokens) && p.tokens[i].Type == lexer.TOKEN_NEWLINE {
		i++
	}
	if i+1 >= len(p.tokens) {
		return false
	}
	return p.tokens[i].Type == lexer.TOKEN_IDENT && p.tokens[i+1].Type == lexer.TOKEN_COLON
}

func (p *Parser) parseFunctionLiteral() (*FunctionLiteral, error) {
	line := p.current().Line
	p.advance() // consume 'fun'
	params, err := p.parseParams()
	if err != nil {
		return nil, err
	}
	returnType := ""
	if p.current().Type == lexer.TOKEN_ARROW {
		p.advance()
		rtTok, e := p.expect(lexer.TOKEN_IDENT)
		if e != nil {
			return nil, e
		}
		returnType = rtTok.Literal
	}
	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	return &FunctionLiteral{Line: line, Params: params, ReturnType: returnType, Body: body}, nil
}
