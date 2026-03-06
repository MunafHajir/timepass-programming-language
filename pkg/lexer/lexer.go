package lexer

import (
	"fmt"
	"strings"
)

// Lexer tokenizes timepass source code
type Lexer struct {
	source  []rune
	pos     int
	line    int
	col     int
	tokens  []Token
}

// New creates a new Lexer for the given source code
func New(source string) *Lexer {
	return &Lexer{
		source: []rune(source),
		pos:    0,
		line:   1,
		col:    1,
	}
}

// Tokenize converts the entire source into a slice of tokens
func (l *Lexer) Tokenize() ([]Token, error) {
	for {
		tok, err := l.nextToken()
		if err != nil {
			return nil, err
		}
		l.tokens = append(l.tokens, tok)
		if tok.Type == TOKEN_EOF {
			break
		}
	}
	return l.tokens, nil
}

func (l *Lexer) current() rune {
	if l.pos >= len(l.source) {
		return 0
	}
	return l.source[l.pos]
}

func (l *Lexer) peek() rune {
	if l.pos+1 >= len(l.source) {
		return 0
	}
	return l.source[l.pos+1]
}

func (l *Lexer) advance() rune {
	ch := l.current()
	l.pos++
	if ch == '\n' {
		l.line++
		l.col = 1
	} else {
		l.col++
	}
	return ch
}

func (l *Lexer) makeToken(t TokenType, lit string) Token {
	return Token{Type: t, Literal: lit, Line: l.line, Col: l.col}
}

func (l *Lexer) skipWhitespace() {
	for l.current() == ' ' || l.current() == '\t' || l.current() == '\r' {
		l.advance()
	}
}

func (l *Lexer) skipLineComment() {
	for l.current() != '\n' && l.current() != 0 {
		l.advance()
	}
}

func (l *Lexer) readString(quote rune) (Token, error) {
	line, col := l.line, l.col
	l.advance() // consume opening quote
	var sb strings.Builder
	for {
		ch := l.current()
		if ch == 0 {
			return Token{}, fmt.Errorf("line %d:%d: unterminated string literal", line, col)
		}
		if ch == '\n' {
			return Token{}, fmt.Errorf("line %d:%d: unterminated string literal", line, col)
		}
		if ch == quote {
			l.advance()
			break
		}
		if ch == '\\' {
			l.advance()
			switch l.current() {
			case 'n':
				sb.WriteRune('\n')
			case 't':
				sb.WriteRune('\t')
			case 'r':
				sb.WriteRune('\r')
			case '"':
				sb.WriteRune('"')
			case '\'':
				sb.WriteRune('\'')
			case '\\':
				sb.WriteRune('\\')
			default:
				sb.WriteRune('\\')
				sb.WriteRune(l.current())
			}
			l.advance()
			continue
		}
		sb.WriteRune(ch)
		l.advance()
	}
	return Token{Type: TOKEN_STRING, Literal: sb.String(), Line: line, Col: col}, nil
}

func (l *Lexer) readNumber() Token {
	line, col := l.line, l.col
	var sb strings.Builder
	isFloat := false
	for isDigit(l.current()) || (l.current() == '.' && isDigit(l.peek()) && !isFloat) {
		if l.current() == '.' {
			isFloat = true
		}
		sb.WriteRune(l.advance())
	}
	if isFloat {
		return Token{Type: TOKEN_FLOAT, Literal: sb.String(), Line: line, Col: col}
	}
	return Token{Type: TOKEN_INT, Literal: sb.String(), Line: line, Col: col}
}

func (l *Lexer) readIdent() Token {
	line, col := l.line, l.col
	var sb strings.Builder
	for isLetter(l.current()) || isDigit(l.current()) {
		sb.WriteRune(l.advance())
	}
	lit := sb.String()
	return Token{Type: LookupIdent(lit), Literal: lit, Line: line, Col: col}
}

func (l *Lexer) nextToken() (Token, error) {
	l.skipWhitespace()

	line, col := l.line, l.col
	ch := l.current()

	switch {
	case ch == 0:
		return l.makeToken(TOKEN_EOF, ""), nil

	case ch == '\n':
		l.advance()
		return Token{Type: TOKEN_NEWLINE, Literal: "\\n", Line: line, Col: col}, nil

	case ch == '/' && l.peek() == '/':
		l.skipLineComment()
		return l.nextToken()

	case ch == '"' || ch == '\'':
		return l.readString(ch)

	case isDigit(ch):
		return l.readNumber(), nil

	case isLetter(ch):
		return l.readIdent(), nil

	case ch == '+':
		l.advance()
		if l.current() == '=' {
			l.advance()
			return Token{Type: TOKEN_PLUS_ASSIGN, Literal: "+=", Line: line, Col: col}, nil
		}
		return Token{Type: TOKEN_PLUS, Literal: "+", Line: line, Col: col}, nil

	case ch == '-':
		l.advance()
		if l.current() == '>' {
			l.advance()
			return Token{Type: TOKEN_ARROW, Literal: "->", Line: line, Col: col}, nil
		}
		if l.current() == '=' {
			l.advance()
			return Token{Type: TOKEN_MINUS_ASSIGN, Literal: "-=", Line: line, Col: col}, nil
		}
		return Token{Type: TOKEN_MINUS, Literal: "-", Line: line, Col: col}, nil

	case ch == '*':
		l.advance()
		if l.current() == '=' {
			l.advance()
			return Token{Type: TOKEN_STAR_ASSIGN, Literal: "*=", Line: line, Col: col}, nil
		}
		return Token{Type: TOKEN_STAR, Literal: "*", Line: line, Col: col}, nil

	case ch == '/':
		l.advance()
		if l.current() == '=' {
			l.advance()
			return Token{Type: TOKEN_SLASH_ASSIGN, Literal: "/=", Line: line, Col: col}, nil
		}
		return Token{Type: TOKEN_SLASH, Literal: "/", Line: line, Col: col}, nil

	case ch == '%':
		l.advance()
		return Token{Type: TOKEN_PERCENT, Literal: "%", Line: line, Col: col}, nil

	case ch == '=':
		l.advance()
		if l.current() == '=' {
			l.advance()
			return Token{Type: TOKEN_EQ, Literal: "==", Line: line, Col: col}, nil
		}
		return Token{Type: TOKEN_ASSIGN, Literal: "=", Line: line, Col: col}, nil

	case ch == '!':
		l.advance()
		if l.current() == '=' {
			l.advance()
			return Token{Type: TOKEN_NEQ, Literal: "!=", Line: line, Col: col}, nil
		}
		return Token{Type: TOKEN_BANG, Literal: "!", Line: line, Col: col}, nil

	case ch == '<':
		l.advance()
		if l.current() == '=' {
			l.advance()
			return Token{Type: TOKEN_LTE, Literal: "<=", Line: line, Col: col}, nil
		}
		if l.current() == '-' {
			l.advance()
			return Token{Type: TOKEN_LARROW, Literal: "<-", Line: line, Col: col}, nil
		}
		return Token{Type: TOKEN_LT, Literal: "<", Line: line, Col: col}, nil

	case ch == '>':
		l.advance()
		if l.current() == '=' {
			l.advance()
			return Token{Type: TOKEN_GTE, Literal: ">=", Line: line, Col: col}, nil
		}
		return Token{Type: TOKEN_GT, Literal: ">", Line: line, Col: col}, nil

	case ch == '&':
		l.advance()
		if l.current() == '&' {
			l.advance()
			return Token{Type: TOKEN_AND_OP, Literal: "&&", Line: line, Col: col}, nil
		}
		return Token{Type: TOKEN_ILLEGAL, Literal: "&", Line: line, Col: col}, nil

	case ch == '|':
		l.advance()
		if l.current() == '|' {
			l.advance()
			return Token{Type: TOKEN_OR_OP, Literal: "||", Line: line, Col: col}, nil
		}
		return Token{Type: TOKEN_ILLEGAL, Literal: "|", Line: line, Col: col}, nil

	case ch == '.':
		l.advance()
		if l.current() == '.' {
			l.advance()
			return Token{Type: TOKEN_DOTDOT, Literal: "..", Line: line, Col: col}, nil
		}
		return Token{Type: TOKEN_DOT, Literal: ".", Line: line, Col: col}, nil

	case ch == '(':
		l.advance()
		return Token{Type: TOKEN_LPAREN, Literal: "(", Line: line, Col: col}, nil

	case ch == ')':
		l.advance()
		return Token{Type: TOKEN_RPAREN, Literal: ")", Line: line, Col: col}, nil

	case ch == '{':
		l.advance()
		return Token{Type: TOKEN_LBRACE, Literal: "{", Line: line, Col: col}, nil

	case ch == '}':
		l.advance()
		return Token{Type: TOKEN_RBRACE, Literal: "}", Line: line, Col: col}, nil

	case ch == '[':
		l.advance()
		return Token{Type: TOKEN_LBRACKET, Literal: "[", Line: line, Col: col}, nil

	case ch == ']':
		l.advance()
		return Token{Type: TOKEN_RBRACKET, Literal: "]", Line: line, Col: col}, nil

	case ch == ',':
		l.advance()
		return Token{Type: TOKEN_COMMA, Literal: ",", Line: line, Col: col}, nil

	case ch == ':':
		l.advance()
		return Token{Type: TOKEN_COLON, Literal: ":", Line: line, Col: col}, nil

	case ch == ';':
		l.advance()
		return Token{Type: TOKEN_SEMICOLON, Literal: ";", Line: line, Col: col}, nil

	default:
		l.advance()
		return Token{Type: TOKEN_ILLEGAL, Literal: string(ch), Line: line, Col: col}, nil
	}
}

func isDigit(ch rune) bool {
	return ch >= '0' && ch <= '9'
}

func isLetter(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_'
}
