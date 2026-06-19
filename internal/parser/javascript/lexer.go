package javascript

import (
	"unicode"

	"astview/internal/lexer"
)

type JSLexer struct {
	input string
	pos   int
	line  int
	col   int
}

var jsKeywords = map[string]lexer.TokenType{
	"if":        lexer.TokenIf,
	"else":      lexer.TokenElse,
	"for":       lexer.TokenFor,
	"while":     lexer.TokenWhile,
	"do":        lexer.TokenDo,
	"switch":    lexer.TokenSwitch,
	"case":      lexer.TokenCase,
	"break":     lexer.TokenBreak,
	"continue":  lexer.TokenContinue,
	"return":    lexer.TokenReturn,
	"yield":     lexer.TokenYield,
	"await":     lexer.TokenAwait,
	"async":     lexer.TokenAsync,
	"function":  lexer.TokenFunction,
	"const":     lexer.TokenConst,
	"let":       lexer.TokenLet,
	"var":       lexer.TokenVar,
	"import":    lexer.TokenImport,
	"from":      lexer.TokenFrom,
	"export":    lexer.TokenExport,
	"default":   lexer.TokenDefault,
	"as":        lexer.TokenAs,
	"true":      lexer.TokenTrue,
	"false":     lexer.TokenFalse,
	"null":      lexer.TokenNull,
	"undefined": lexer.TokenUndefined,
	"this":      lexer.TokenThis,
	"super":     lexer.TokenSuper,
	"new":       lexer.TokenNew,
	"try":       lexer.TokenTry,
	"catch":     lexer.TokenCatch,
	"finally":   lexer.TokenFinally,
	"throw":     lexer.TokenThrow,
	"class":     lexer.TokenClass,
	"delete":    lexer.TokenDel,
	"typeof":    lexer.TokenIdent,
	"instanceof": lexer.TokenIdent,
	"void":      lexer.TokenIdent,
	"in":        lexer.TokenIn,
	"of":        lexer.TokenIdent,
	"typeof":    lexer.TokenIdent,
	"void":      lexer.TokenIdent,
}

func NewJSLexer(input string) *JSLexer {
	return &JSLexer{
		input: input,
		pos:   0,
		line:  1,
		col:   1,
	}
}

func (l *JSLexer) Tokenize() []lexer.Token {
	tokens := make([]lexer.Token, 0)

	for l.pos < len(l.input) {
		tok := l.nextToken()
		tokens = append(tokens, tok)
		if tok.Type == lexer.TokenEOF {
			break
		}
	}

	return tokens
}

func (l *JSLexer) peekChar(offset int) byte {
	pos := l.pos + offset
	if pos >= len(l.input) {
		return 0
	}
	return l.input[pos]
}

func (l *JSLexer) readChar() byte {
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

func (l *JSLexer) skipWhitespace() {
	for l.pos < len(l.input) {
		ch := l.input[l.pos]
		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
			l.pos++
			l.col++
			if ch == '\n' {
				l.line++
				l.col = 1
			}
		} else {
			break
		}
	}
}

func (l *JSLexer) nextToken() lexer.Token {
	l.skipWhitespace()

	startLine := l.line
	startCol := l.col

	if l.pos >= len(l.input) {
		return lexer.NewToken(lexer.TokenEOF, "", l.line, l.col)
	}

	ch := l.peekChar(0)

	if ch == '/' {
		if l.peekChar(1) == '/' {
			return l.readLineComment()
		}
		if l.peekChar(1) == '*' {
			return l.readBlockComment()
		}
	}

	if ch == '"' || ch == '\'' {
		return l.readString()
	}

	if ch == '`' {
		return l.readTemplateLiteral()
	}

	if unicode.IsDigit(rune(ch)) || (ch == '.' && unicode.IsDigit(rune(l.peekChar(1)))) {
		return l.readNumber()
	}

	if unicode.IsLetter(rune(ch)) || ch == '_' || ch == '$' {
		return l.readIdentifier()
	}

	switch ch {
	case '+':
		l.readChar()
		if l.peekChar(0) == '+' {
			l.readChar()
			return lexer.NewToken(lexer.TokenError, "++", startLine, startCol)
		}
		if l.peekChar(0) == '=' {
			l.readChar()
			return lexer.NewToken(lexer.TokenPlusAssign, "+=", startLine, startCol)
		}
		return lexer.NewToken(lexer.TokenPlus, "+", startLine, startCol)
	case '-':
		l.readChar()
		if l.peekChar(0) == '-' {
			l.readChar()
			return lexer.NewToken(lexer.TokenError, "--", startLine, startCol)
		}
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
			if l.peekChar(0) == '=' {
				l.readChar()
				return lexer.NewToken(lexer.TokenEq, "===", startLine, startCol)
			}
			return lexer.NewToken(lexer.TokenEq, "==", startLine, startCol)
		}
		if l.peekChar(0) == '>' {
			l.readChar()
			return lexer.NewToken(lexer.TokenArrow, "=>", startLine, startCol)
		}
		return lexer.NewToken(lexer.TokenAssign, "=", startLine, startCol)
	case '!':
		l.readChar()
		if l.peekChar(0) == '=' {
			l.readChar()
			if l.peekChar(0) == '=' {
				l.readChar()
				return lexer.NewToken(lexer.TokenNotEq, "!==", startLine, startCol)
			}
			return lexer.NewToken(lexer.TokenNotEq, "!=", startLine, startCol)
		}
		return lexer.NewToken(lexer.TokenNot, "!", startLine, startCol)
	case '<':
		l.readChar()
		if l.peekChar(0) == '=' {
			l.readChar()
			return lexer.NewToken(lexer.TokenLte, "<=", startLine, startCol)
		}
		if l.peekChar(0) == '<' {
			l.readChar()
			if l.peekChar(0) == '=' {
				l.readChar()
				return lexer.NewToken(lexer.TokenError, "<<=", startLine, startCol)
			}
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
			if l.peekChar(0) == '>' {
				l.readChar()
				if l.peekChar(0) == '=' {
					l.readChar()
					return lexer.NewToken(lexer.TokenError, ">>>=", startLine, startCol)
				}
				return lexer.NewToken(lexer.TokenRShift, ">>>", startLine, startCol)
			}
			if l.peekChar(0) == '=' {
				l.readChar()
				return lexer.NewToken(lexer.TokenError, ">>=", startLine, startCol)
			}
			return lexer.NewToken(lexer.TokenRShift, ">>", startLine, startCol)
		}
		return lexer.NewToken(lexer.TokenGt, ">", startLine, startCol)
	case '&':
		l.readChar()
		if l.peekChar(0) == '&' {
			l.readChar()
			if l.peekChar(0) == '=' {
				l.readChar()
				return lexer.NewToken(lexer.TokenError, "&&=", startLine, startCol)
			}
			return lexer.NewToken(lexer.TokenAnd, "&&", startLine, startCol)
		}
		if l.peekChar(0) == '=' {
			l.readChar()
			return lexer.NewToken(lexer.TokenError, "&=", startLine, startCol)
		}
		return lexer.NewToken(lexer.TokenBitAnd, "&", startLine, startCol)
	case '|':
		l.readChar()
		if l.peekChar(0) == '|' {
			l.readChar()
			if l.peekChar(0) == '=' {
				l.readChar()
				return lexer.NewToken(lexer.TokenError, "||=", startLine, startCol)
			}
			return lexer.NewToken(lexer.TokenOr, "||", startLine, startCol)
		}
		if l.peekChar(0) == '=' {
			l.readChar()
			return lexer.NewToken(lexer.TokenError, "|=", startLine, startCol)
		}
		return lexer.NewToken(lexer.TokenBitOr, "|", startLine, startCol)
	case '^':
		l.readChar()
		if l.peekChar(0) == '=' {
			l.readChar()
			return lexer.NewToken(lexer.TokenError, "^=", startLine, startCol)
		}
		return lexer.NewToken(lexer.TokenBitXor, "^", startLine, startCol)
	case '~':
		l.readChar()
		return lexer.NewToken(lexer.TokenBitNot, "~", startLine, startCol)
	case '?':
		l.readChar()
		if l.peekChar(0) == '?' {
			l.readChar()
			if l.peekChar(0) == '=' {
				l.readChar()
				return lexer.NewToken(lexer.TokenError, "??=", startLine, startCol)
			}
			return lexer.NewToken(lexer.TokenError, "??", startLine, startCol)
		}
		if l.peekChar(0) == '.' {
			l.readChar()
			return lexer.NewToken(lexer.TokenError, "?.", startLine, startCol)
		}
		return lexer.NewToken(lexer.TokenError, "?", startLine, startCol)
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
		if l.peekChar(0) == '.' && l.peekChar(1) == '.' {
			l.readChar()
			l.readChar()
			return lexer.NewToken(lexer.TokenSpread, "...", startLine, startCol)
		}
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
	case '$':
		l.readChar()
		return lexer.NewToken(lexer.TokenDollar, "$", startLine, startCol)
	}

	l.readChar()
	return lexer.NewToken(lexer.TokenError, string(ch), startLine, startCol)
}

func (l *JSLexer) readLineComment() lexer.Token {
	startLine := l.line
	startCol := l.col
	startPos := l.pos

	for l.pos < len(l.input) && l.input[l.pos] != '\n' {
		l.pos++
		l.col++
	}

	return lexer.NewToken(lexer.TokenComment, l.input[startPos:l.pos], startLine, startCol)
}

func (l *JSLexer) readBlockComment() lexer.Token {
	startLine := l.line
	startCol := l.col
	startPos := l.pos

	l.pos += 2
	l.col += 2

	for l.pos+1 < len(l.input) {
		if l.input[l.pos] == '*' && l.input[l.pos+1] == '/' {
			l.pos += 2
			l.col += 2
			return lexer.NewToken(lexer.TokenComment, l.input[startPos:l.pos], startLine, startCol)
		}
		if l.input[l.pos] == '\n' {
			l.line++
			l.col = 1
		} else {
			l.col++
		}
		l.pos++
	}

	l.pos = len(l.input)
	return lexer.NewToken(lexer.TokenComment, l.input[startPos:l.pos], startLine, startCol)
}

func (l *JSLexer) readString() lexer.Token {
	startLine := l.line
	startCol := l.col
	quote := l.input[l.pos]
	l.pos++
	l.col++

	startPos := l.pos
	for l.pos < len(l.input) && l.input[l.pos] != quote {
		if l.input[l.pos] == '\\' {
			l.pos++
			l.col++
			if l.pos < len(l.input) {
				if l.input[l.pos] == '\n' {
					l.line++
					l.col = 1
				} else {
					l.col++
				}
				l.pos++
			}
		} else if l.input[l.pos] == '\n' {
			l.line++
			l.col = 1
			l.pos++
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
	if len(value) > 0 && value[0] == '\n' || len(value) > 20 {
		return lexer.NewToken(lexer.TokenMultiString, value, startLine, startCol)
	}
	return lexer.NewToken(lexer.TokenString, value, startLine, startCol)
}

func (l *JSLexer) readTemplateLiteral() lexer.Token {
	startLine := l.line
	startCol := l.col
	l.pos++
	l.col++

	startPos := l.pos
	depth := 1

	for l.pos < len(l.input) && depth > 0 {
		ch := l.input[l.pos]

		if ch == '`' {
			l.pos++
			l.col++
			depth--
			continue
		}

		if ch == '$' && l.peekChar(1) == '{' {
			l.pos += 2
			l.col += 2
			depth++
			continue
		}

		if ch == '}' && depth > 1 {
			l.pos++
			l.col++
			depth--
			continue
		}

		if ch == '\\' {
			l.pos++
			l.col++
			if l.pos < len(l.input) {
				l.pos++
				l.col++
			}
			continue
		}

		if ch == '\n' {
			l.line++
			l.col = 1
		} else {
			l.col++
		}
		l.pos++
	}

	value := l.input[startPos : l.pos-1]
	return lexer.NewToken(lexer.TokenTemplateLiteral, value, startLine, startCol)
}

func (l *JSLexer) readNumber() lexer.Token {
	startLine := l.line
	startCol := l.col
	startPos := l.pos

	if l.peekChar(0) == '0' && (l.peekChar(1) == 'x' || l.peekChar(1) == 'X') {
		l.pos += 2
		l.col += 2
		for l.pos < len(l.input) && (unicode.IsDigit(rune(l.input[l.pos])) ||
			(l.input[l.pos] >= 'a' && l.input[l.pos] <= 'f') ||
			(l.input[l.pos] >= 'A' && l.input[l.pos] <= 'F')) {
			l.pos++
			l.col++
		}
		return lexer.NewToken(lexer.TokenNumber, l.input[startPos:l.pos], startLine, startCol)
	}

	if l.peekChar(0) == '0' && (l.peekChar(1) == 'b' || l.peekChar(1) == 'B') {
		l.pos += 2
		l.col += 2
		for l.pos < len(l.input) && (l.input[l.pos] == '0' || l.input[l.pos] == '1') {
			l.pos++
			l.col++
		}
		return lexer.NewToken(lexer.TokenNumber, l.input[startPos:l.pos], startLine, startCol)
	}

	if l.peekChar(0) == '0' && (l.peekChar(1) == 'o' || l.peekChar(1) == 'O') {
		l.pos += 2
		l.col += 2
		for l.pos < len(l.input) && l.input[l.pos] >= '0' && l.input[l.pos] <= '7' {
			l.pos++
			l.col++
		}
		return lexer.NewToken(lexer.TokenNumber, l.input[startPos:l.pos], startLine, startCol)
	}

	hasDot := false
	for l.pos < len(l.input) && (unicode.IsDigit(rune(l.input[l.pos])) || l.input[l.pos] == '.') {
		if l.input[l.pos] == '.' {
			if hasDot {
				break
			}
			hasDot = true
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

	if l.pos < len(l.input) && (l.input[l.pos] == 'n' || l.input[l.pos] == 'N') {
		l.pos++
		l.col++
	}

	return lexer.NewToken(lexer.TokenNumber, l.input[startPos:l.pos], startLine, startCol)
}

func (l *JSLexer) readIdentifier() lexer.Token {
	startLine := l.line
	startCol := l.col
	startPos := l.pos

	for l.pos < len(l.input) && (unicode.IsLetter(rune(l.input[l.pos])) ||
		unicode.IsDigit(rune(l.input[l.pos])) ||
		l.input[l.pos] == '_' || l.input[l.pos] == '$') {
		l.pos++
		l.col++
	}

	ident := l.input[startPos:l.pos]

	if keyword, ok := jsKeywords[ident]; ok {
		return lexer.NewToken(keyword, ident, startLine, startCol)
	}

	return lexer.NewToken(lexer.TokenIdent, ident, startLine, startCol)
}
