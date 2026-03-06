package lexer

// TokenType represents the type of a token
type TokenType string

// Token represents a single lexical token
type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Col     int
}

const (
	// Literals
	TOKEN_INT    TokenType = "INT"
	TOKEN_FLOAT  TokenType = "FLOAT"
	TOKEN_STRING TokenType = "STRING"

	// Identifiers
	TOKEN_IDENT TokenType = "IDENT"

	// Keywords
	TOKEN_LET      TokenType = "let"
	TOKEN_VAR      TokenType = "var"
	TOKEN_FUN      TokenType = "fun"
	TOKEN_RETURN   TokenType = "return"
	TOKEN_IF       TokenType = "if"
	TOKEN_ELIF     TokenType = "elif"
	TOKEN_ELSE     TokenType = "else"
	TOKEN_FOR      TokenType = "for"
	TOKEN_WHILE    TokenType = "while"
	TOKEN_IN       TokenType = "in"
	TOKEN_STRUCT   TokenType = "struct"
	TOKEN_GO       TokenType = "go"
	TOKEN_CHAN     TokenType = "chan"
	TOKEN_TRUE     TokenType = "true"
	TOKEN_FALSE    TokenType = "false"
	TOKEN_NULL     TokenType = "null"
	TOKEN_IMPORT   TokenType = "import"
	TOKEN_BREAK    TokenType = "break"
	TOKEN_CONTINUE TokenType = "continue"
	TOKEN_AND      TokenType = "and"
	TOKEN_OR       TokenType = "or"
	TOKEN_NOT      TokenType = "not"

	// Operators
	TOKEN_PLUS         TokenType = "+"
	TOKEN_MINUS        TokenType = "-"
	TOKEN_STAR         TokenType = "*"
	TOKEN_SLASH        TokenType = "/"
	TOKEN_PERCENT      TokenType = "%"
	TOKEN_EQ           TokenType = "=="
	TOKEN_NEQ          TokenType = "!="
	TOKEN_LT           TokenType = "<"
	TOKEN_GT           TokenType = ">"
	TOKEN_LTE          TokenType = "<="
	TOKEN_GTE          TokenType = ">="
	TOKEN_AND_OP       TokenType = "&&"
	TOKEN_OR_OP        TokenType = "||"
	TOKEN_BANG         TokenType = "!"
	TOKEN_ASSIGN       TokenType = "="
	TOKEN_PLUS_ASSIGN  TokenType = "+="
	TOKEN_MINUS_ASSIGN TokenType = "-="
	TOKEN_STAR_ASSIGN  TokenType = "*="
	TOKEN_SLASH_ASSIGN TokenType = "/="
	TOKEN_ARROW        TokenType = "->"
	TOKEN_LARROW       TokenType = "<-"
	TOKEN_DOT          TokenType = "."
	TOKEN_DOTDOT       TokenType = ".."

	// Delimiters
	TOKEN_LPAREN    TokenType = "("
	TOKEN_RPAREN    TokenType = ")"
	TOKEN_LBRACE    TokenType = "{"
	TOKEN_RBRACE    TokenType = "}"
	TOKEN_LBRACKET  TokenType = "["
	TOKEN_RBRACKET  TokenType = "]"
	TOKEN_COMMA     TokenType = ","
	TOKEN_COLON     TokenType = ":"
	TOKEN_SEMICOLON TokenType = ";"

	// Special
	TOKEN_NEWLINE TokenType = "NEWLINE"
	TOKEN_EOF     TokenType = "EOF"
	TOKEN_ILLEGAL TokenType = "ILLEGAL"
)

var keywords = map[string]TokenType{
	"let":      TOKEN_LET,
	"var":      TOKEN_VAR,
	"fun":      TOKEN_FUN,
	"return":   TOKEN_RETURN,
	"if":       TOKEN_IF,
	"elif":     TOKEN_ELIF,
	"else":     TOKEN_ELSE,
	"for":      TOKEN_FOR,
	"while":    TOKEN_WHILE,
	"in":       TOKEN_IN,
	"struct":   TOKEN_STRUCT,
	"go":       TOKEN_GO,
	"chan":      TOKEN_CHAN,
	"true":     TOKEN_TRUE,
	"false":    TOKEN_FALSE,
	"null":     TOKEN_NULL,
	"import":   TOKEN_IMPORT,
	"break":    TOKEN_BREAK,
	"continue": TOKEN_CONTINUE,
	"and":      TOKEN_AND,
	"or":       TOKEN_OR,
	"not":      TOKEN_NOT,
}

// LookupIdent returns the keyword token type if the identifier is a keyword,
// otherwise returns TOKEN_IDENT
func LookupIdent(ident string) TokenType {
	if tok, ok := keywords[ident]; ok {
		return tok
	}
	return TOKEN_IDENT
}

func (t Token) String() string {
	return string(t.Type) + "(" + t.Literal + ")"
}
