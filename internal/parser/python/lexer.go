package python

import (
	"strings"
	"unicode"

	"astview/internal/lexer"
)

type PyLexer struct {
	input     string
	pos       int
	line      int
	col       int
	lastToken lexer.Token
	indentStack []int
	tokens    []lexer.Token
	tokenPos  int
}

var pyKeywords = map[string]lexer.TokenType{
	"if":       lexer.TokenIf,
	"elif":     lexer.TokenElif,
	"else":     lexer.TokenElse,
	"for":      lexer.TokenFor,
	"while":    lexer.TokenWhile,
	"def":      lexer.TokenDef,
	"class":    lexer.TokenClass,
	"return":   lexer.TokenReturn,
	"yield":    lexer.TokenYield,
	"import":   lexer.TokenImport,
	"from":     lexer.TokenFrom,
	"as":       lexer.TokenAs,
	"True":     lexer.TokenTrue,
	"False":    lexer.TokenFalse,
	"None":     lexer.TokenNone,
	"and":      lexer.TokenAnd,
	"or":       lexer.TokenOr,
	"not":      lexer.TokenNot,
	"in":       lexer.TokenIn,
	"is":       lexer.TokenIs,
	"try":      lexer.TokenTry,
	"except":   lexer.TokenExcept,
	"finally":  lexer.TokenFinallyPy,
	"raise":    lexer.TokenRaise,
	"lambda":   lexer.TokenLambda,
	"pass":     lexer.TokenPass,
	"with":     lexer.TokenWith,
	"global":   lexer.TokenGlobal,
	"nonlocal": lexer.TokenNonlocal,
	"del":      lexer.TokenDel,
	"break":    lexer.TokenBreak,
	"continue": lexer.TokenContinue,
	"print":    lexer.TokenPrint,
	"async":    lexer.TokenAsync,
	"await":    lexer.TokenAwait,
}

func NewPyLexer(input string) *PyLexer {
	return &PyLexer{
		input:       input,
		pos:         0,
		line:        1,
		col:         1,
		indentStack: []int{0},
		tokens:      make([]lexer.Token, 0),
		tokenPos:    0,
	}
}

func (l *PyLexer) Tokenize() []lexer.Token {
	for l.pos < len(l.input) {
		tok := l.nextToken()
		l.tokens = append(l.tokens, tok)
		l.lastToken = tok
		if tok.Type == lexer.TokenEOF {
			break
		}
	}

	for len(l.indentStack) > 1 {
		l.indentStack = l.indentStack[:len(l.indentStack)-1]
		l.tokens = append(l.tokens, lexer.NewToken(lexer.TokenDedent, "", l.line, l.col))
	}

	l.tokens = append(l.tokens, lexer.NewToken(lexer.TokenEOF, "", l.line, l.col))
	return l.tokens
}

func (l *PyLexer) peekChar(offset int) byte {
	pos := l.pos + offset
	if pos >= len(l.input) {
		return 0
	}
	return l.input[pos]
}

func (l *PyLexer) readChar() byte {
	if l.pos >= len(l.input) {
		return 0
	}
	ch := l.input[l.pos]
	l.pos++
	l.col++
	if ch == '\n' {
		l.line++
		l.col = 1
	}
	return ch
}

func (l *PyLexer) skipWhitespace() {
	for l.pos < len(l.input) && (l.input[l.pos] == ' ' || l.input[l.pos] == '\t') {
		l.pos++
		l.col++
	}
}

func (l *PyLexer) atLineStart() bool {
	if l.pos == 0 {
		return true
	}
	i := l.pos - 1
	for i >= 0 && (l.input[i] == ' ' || l.input[i] == '\t') {
		i--
	}
	if i < 0 {
		return true
	}
	return l.input[i] == '\n'
}

func (l *PyLexer) readIndent() int {
	count := 0
	startCol := l.col
	for l.pos < len(l.input) && (l.input[l.pos] == ' ' || l.input[l.pos] == '\t') {
		if l.input[l.pos] == ' ' {
			count++
		} else {
			count += 4
		}
		l.pos++
		l.col++
	}
	_ = startCol
	return count
}

func (l *PyLexer) nextToken() lexer.Token {
	startLine := l.line
	startCol := l.col

	if l.pos >= len(l.input) {
		return lexer.NewToken(lexer.TokenEOF, "", l.line, l.col)
	}

	if l.atLineStart() {
		ch := l.peekChar(0)
		if ch == '\n' || ch == '#' {
			l.skipToEndOfLine()
			return l.nextToken()
		}

		indent := l.readIndent()
		if l.pos < len(l.input) && (l.input[l.pos] == '#' || l.input[l.pos] == '\n') {
			l.skipToEndOfLine()
			return l.nextToken()
		}

		prevIndent := l.indentStack[len(l.indentStack)-1]
		if indent > prevIndent {
			l.indentStack = append(l.indentStack, indent)
			return lexer.NewToken(lexer.TokenIndent, "", startLine, 1)
		} else if indent < prevIndent {
			for len(l.indentStack) > 1 && l.indentStack[len(l.indentStack)-1] > indent {
				l.indentStack = l.indentStack[:len(l.indentStack)-1]
				return lexer.NewToken(lexer.TokenDedent, "", startLine, 1)
			}
		}
	}

	ch := l.peekChar(0)

	if ch == '#' {
		return l.readComment()
	}

	if ch == '"' || ch == '\'' {
		return l.readString()
	}

	if unicode.IsDigit(rune(ch)) {
		return l.readNumber()
	}

	if unicode.IsLetter(rune(ch)) || ch == '_' {
		return l.readIdentifier()
	}

	if ch == '\n' {
		l.readChar()
		return lexer.NewToken(lexer.TokenNewline, "\\n", startLine, startCol)
	}

	if ch == ' ' || ch == '\t' {
		l.skipWhitespace()
		return l.nextToken()
	}

	switch ch {
	case '+':
		l.readChar()
		if l.peekChar(0) == '=' {
			l.readChar()
			return lexer.NewToken(lexer.TokenPlusAssign, "+=", startLine, startCol)
		}
		return lexer.NewToken(lexer.TokenPlus, "+", startLine, startCol)
	case '-':
		l.readChar()
		if l.peekChar(0) == '=' {
			l.readChar()
			return lexer.NewToken(lexer.TokenMinusAssign, "-=", startLine, startCol)
		}
		return lexer.NewToken(lexer.TokenMinus, "-", startLine, startCol)
	case '*':
		l.readChar()
		if l.peekChar(0) == '*' {
			l.readChar()
			if l.peekChar(0) == '=' {
				l.readChar()
				return lexer.NewToken(lexer.TokenStarAssign, "**=", startLine, startCol)
			}
			return lexer.NewToken(lexer.TokenPower, "**", startLine, startCol)
		}
		if l.peekChar(0) == '=' {
			l.readChar()
			return lexer.NewToken(lexer.TokenStarAssign, "*=", startLine, startCol)
		}
		return lexer.NewToken(lexer.TokenStar, "*", startLine, startCol)
	case '/':
		l.readChar()
		if l.peekChar(0) == '/' {
			l.readChar()
			if l.peekChar(0) == '=' {
				l.readChar()
				return lexer.NewToken(lexer.TokenSlashAssign, "//=", startLine, startCol)
			}
			return lexer.NewToken(lexer.TokenFloorDiv, "//", startLine, startCol)
		}
		if l.peekChar(0) == '=' {
			l.readChar()
			return lexer.NewToken(lexer.TokenSlashAssign, "/=", startLine, startCol)
		}
		return lexer.NewToken(lexer.TokenSlash, "/", startLine, startCol)
	case '%':
		l.readChar()
		if l.peekChar(0) == '=' {
			l.readChar()
			return lexer.NewToken(lexer.TokenPercentAssign, "%=", startLine, startCol)
		}
		return lexer.NewToken(lexer.TokenPercent, "%", startLine, startCol)
	case '=':
		l.readChar()
		if l.peekChar(0) == '=' {
			l.readChar()
			return lexer.NewToken(lexer.TokenEq, "==", startLine, startCol)
		}
		return lexer.NewToken(lexer.TokenAssign, "=", startLine, startCol)
	case '!':
		l.readChar()
		if l.peekChar(0) == '=' {
			l.readChar()
			return lexer.NewToken(lexer.TokenNotEq, "!=", startLine, startCol)
		}
		return lexer.NewToken(lexer.TokenError, "!", startLine, startCol)
	case '<':
		l.readChar()
		if l.peekChar(0) == '=' {
			l.readChar()
			return lexer.NewToken(lexer.TokenLte, "<=", startLine, startCol)
		}
		if l.peekChar(0) == '<' {
			l.readChar()
			return lexer.NewToken(lexer.TokenLShift, "<<", startLine, startCol)
		}
		return lexer.NewToken(lexer.TokenLt, "<", startLine, startCol)
	case '>':
		l.readChar()
		if l.peekChar(0) == '=' {
			l.readChar()
			return lexer.NewToken(lexer.TokenGte, ">=", startLine, startCol)
		}
		if l.peekChar(0) == '>' {
			l.readChar()
			return lexer.NewToken(lexer.TokenRShift, ">>", startLine, startCol)
		}
		return lexer.NewToken(lexer.TokenGt, ">", startLine, startCol)
	case '&':
		l.readChar()
		return lexer.NewToken(lexer.TokenBitAnd, "&", startLine, startCol)
	case '|':
		l.readChar()
		return lexer.NewToken(lexer.TokenBitOr, "|", startLine, startCol)
	case '^':
		l.readChar()
		return lexer.NewToken(lexer.TokenBitXor, "^", startLine, startCol)
	case '~':
		l.readChar()
		return lexer.NewToken(lexer.TokenBitNot, "~", startLine, startCol)
	case '(':
		l.readChar()
		return lexer.NewToken(lexer.TokenLParen, "(", startLine, startCol)
	case ')':
		l.readChar()
		return lexer.NewToken(lexer.TokenRParen, ")", startLine, startCol)
	case '[':
		l.readChar()
		return lexer.NewToken(lexer.TokenLBracket, "[", startLine, startCol)
	case ']':
		l.readChar()
		return lexer.NewToken(lexer.TokenRBracket, "]", startLine, startCol)
	case '{':
		l.readChar()
		return lexer.NewToken(lexer.TokenLBrace, "{", startLine, startCol)
	case '}':
		l.readChar()
		return lexer.NewToken(lexer.TokenRBrace, "}", startLine, startCol)
	case ',':
		l.readChar()
		return lexer.NewToken(lexer.TokenComma, ",", startLine, startCol)
	case '.':
		l.readChar()
		return lexer.NewToken(lexer.TokenDot, ".", startLine, startCol)
	case ':':
		l.readChar()
		return lexer.NewToken(lexer.TokenColon, ":", startLine, startCol)
	case ';':
		l.readChar()
		return lexer.NewToken(lexer.TokenSemicolon, ";", startLine, startCol)
	case '@':
		l.readChar()
		return lexer.NewToken(lexer.TokenAt, "@", startLine, startCol)
	case '\\':
		l.readChar()
		if l.peekChar(0) == '\n' {
			l.readChar()
			return l.nextToken()
		}
		return lexer.NewToken(lexer.TokenError, "\\", startLine, startCol)
	}

	l.readChar()
	return lexer.NewToken(lexer.TokenError, string(ch), startLine, startCol)
}

func (l *PyLexer) skipToEndOfLine() {
	for l.pos < len(l.input) && l.input[l.pos] != '\n' {
		l.pos++
		l.col++
	}
}

func (l *PyLexer) readComment() lexer.Token {
	startLine := l.line
	startCol := l.col
	startPos := l.pos

	for l.pos < len(l.input) && l.input[l.pos] != '\n' {
		l.pos++
		l.col++
	}

	return lexer.NewToken(lexer.TokenComment, l.input[startPos:l.pos], startLine, startCol)
}

func (l *PyLexer) readString() lexer.Token {
	startLine := l.line
	startCol := l.col
	quote := l.input[l.pos]
	l.pos++
	l.col++

	if l.peekChar(0) == quote && l.peekChar(1) == quote {
		l.pos += 2
		l.col += 2
		return l.readTripleString(quote, startLine, startCol)
	}

	startPos := l.pos
	for l.pos < len(l.input) && l.input[l.pos] != quote {
		if l.input[l.pos] == '\\' {
			l.pos++
			l.col++
			if l.pos < len(l.input) {
				l.pos++
				l.col++
			}
		} else {
			l.pos++
			l.col++
		}
	}

	if l.pos < len(l.input) {
		l.pos++
		l.col++
	}

	value := l.input[startPos : l.pos-1]
	return lexer.NewToken(lexer.TokenString, value, startLine, startCol)
}

func (l *PyLexer) readTripleString(quote byte, startLine, startCol int) lexer.Token {
	startPos := l.pos
	quoteStr := strings.Repeat(string(quote), 3)

	for l.pos+2 < len(l.input) {
		if l.input[l.pos] == quote && l.input[l.pos+1] == quote && l.input[l.pos+2] == quote {
			value := l.input[startPos:l.pos]
			l.pos += 3
			l.col += 3
			tokType := lexer.TokenMultiString
			if strings.Contains(value, "\n") {
				tokType = lexer.TokenMultiString
			}
			return lexer.NewToken(tokType, value, startLine, startCol)
		}
		if l.input[l.pos] == '\n' {
			l.line++
			l.col = 1
		} else {
			l.col++
		}
		l.pos++
	}

	value := l.input[startPos:l.pos]
	return lexer.NewToken(lexer.TokenMultiString, value, startLine, startCol)
}

func (l *PyLexer) readNumber() lexer.Token {
	startLine := l.line
	startCol := l.col
	startPos := l.pos

	for l.pos < len(l.input) && (unicode.IsDigit(rune(l.input[l.pos])) || l.input[l.pos] == '.') {
		if l.input[l.pos] == '.' && l.pos+1 < len(l.input) && l.input[l.pos+1] == '.' {
			break
		}
		l.pos++
		l.col++
	}

	if l.pos < len(l.input) && (l.input[l.pos] == 'e' || l.input[l.pos] == 'E') {
		l.pos++
		l.col++
		if l.pos < len(l.input) && (l.input[l.pos] == '+' || l.input[l.pos] == '-') {
			l.pos++
			l.col++
		}
		for l.pos < len(l.input) && unicode.IsDigit(rune(l.input[l.pos])) {
			l.pos++
			l.col++
		}
	}

	if l.pos < len(l.input) && (l.input[l.pos] == 'j' || l.input[l.pos] == 'J') {
		l.pos++
		l.col++
	}

	return lexer.NewToken(lexer.TokenNumber, l.input[startPos:l.pos], startLine, startCol)
}

func (l *PyLexer) readIdentifier() lexer.Token {
	startLine := l.line
	startCol := l.col
	startPos := l.pos

	for l.pos < len(l.input) && (unicode.IsLetter(rune(l.input[l.pos])) || unicode.IsDigit(rune(l.input[l.pos])) || l.input[l.pos] == '_') {
		l.pos++
		l.col++
	}

	ident := l.input[startPos:l.pos]

	if keyword, ok := pyKeywords[ident]; ok {
		if keyword == lexer.TokenNot && l.peekChar(0) == ' ' && l.peekChar(1) == 'i' && l.peekChar(2) == 'n' {
			rest := l.input[l.pos:]
			if strings.HasPrefix(rest, "not in") {
				l.pos += 6
				l.col += 6
				return lexer.NewToken(lexer.TokenNotIn, "not in", startLine, startCol)
			}
		}
		if keyword == lexer.TokenIs && l.peekChar(0) == ' ' && l.peekChar(1) == 'n' && l.peekChar(2) == 'o' && l.peekChar(3) == 't' {
			rest := l.input[l.pos:]
			if strings.HasPrefix(rest, "not") && (l.pos+3 >= len(l.input) || !unicode.IsLetter(rune(l.input[l.pos+3])) && l.input[l.pos+3] != '_') {
				l.pos += 4
				l.col += 4
				return lexer.NewToken(lexer.TokenIsNot, "is not", startLine, startCol)
			}
		}
		return lexer.NewToken(keyword, ident, startLine, startCol)
	}

	return lexer.NewToken(lexer.TokenIdent, ident, startLine, startCol)
}
