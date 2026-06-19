package lexer

type TokenType int

const (
	TokenEOF TokenType = iota
	TokenError

	TokenIdent
	TokenNumber
	TokenString
	TokenTemplateLiteral
	TokenMultiString
	TokenComment
	TokenDocstring

	TokenPlus
	TokenMinus
	TokenStar
	TokenSlash
	TokenPercent
	TokenPower
	TokenFloorDiv

	TokenAssign
	TokenPlusAssign
	TokenMinusAssign
	TokenStarAssign
	TokenSlashAssign
	TokenPercentAssign

	TokenEq
	TokenNotEq
	TokenLt
	TokenGt
	TokenLte
	TokenGte

	TokenAnd
	TokenOr
	TokenNot
	TokenIn
	TokenNotIn
	TokenIs
	TokenIsNot

	TokenBitAnd
	TokenBitOr
	TokenBitXor
	TokenBitNot
	TokenLShift
	TokenRShift

	TokenLParen
	TokenRParen
	TokenLBracket
	TokenRBracket
	TokenLBrace
	TokenRBrace

	TokenComma
	TokenDot
	TokenColon
	TokenSemicolon
	TokenArrow
	TokenBacktick
	TokenDollar
	TokenAt
	TokenSpread

	TokenIf
	TokenElse
	TokenElif
	TokenFor
	TokenWhile
	TokenDo
	TokenSwitch
	TokenCase
	TokenBreak
	TokenContinue
	TokenReturn
	TokenYield
	TokenAwait
	TokenAsync

	TokenDef
	TokenClass
	TokenFunction
	TokenConst
	TokenLet
	TokenVar
	TokenImport
	TokenFrom
	TokenExport
	TokenDefault
	TokenAs

	TokenTrue
	TokenFalse
	TokenNone
	TokenNull
	TokenUndefined
	TokenThis
	TokenSuper
	TokenNew

	TokenTry
	TokenCatch
	TokenFinally
	TokenThrow
	TokenExcept
	TokenRaise
	TokenFinallyPy

	TokenLambda
	TokenPass
	TokenWith
	TokenGlobal
	TokenNonlocal
	TokenDel
	TokenPrint

	TokenNewline
	TokenIndent
	TokenDedent
	TokenEOFMark
)

var tokenNames = map[TokenType]string{
	TokenEOF:           "EOF",
	TokenError:         "Error",
	TokenIdent:         "Identifier",
	TokenNumber:        "Number",
	TokenString:        "String",
	TokenTemplateLiteral: "TemplateLiteral",
	TokenMultiString:   "MultilineString",
	TokenComment:       "Comment",
	TokenDocstring:     "Docstring",
	TokenPlus:          "+",
	TokenMinus:         "-",
	TokenStar:          "*",
	TokenSlash:         "/",
	TokenPercent:       "%",
	TokenPower:         "**",
	TokenFloorDiv:      "//",
	TokenAssign:        "=",
	TokenPlusAssign:    "+=",
	TokenMinusAssign:   "-=",
	TokenStarAssign:    "*=",
	TokenSlashAssign:   "/=",
	TokenPercentAssign: "%=",
	TokenEq:            "==",
	TokenNotEq:         "!=",
	TokenLt:            "<",
	TokenGt:            ">",
	TokenLte:           "<=",
	TokenGte:           ">=",
	TokenAnd:           "and",
	TokenOr:            "or",
	TokenNot:           "not",
	TokenIn:            "in",
	TokenNotIn:         "not in",
	TokenIs:            "is",
	TokenIsNot:         "is not",
	TokenBitAnd:        "&",
	TokenBitOr:         "|",
	TokenBitXor:        "^",
	TokenBitNot:        "~",
	TokenLShift:        "<<",
	TokenRShift:        ">>",
	TokenLParen:        "(",
	TokenRParen:        ")",
	TokenLBracket:      "[",
	TokenRBracket:      "]",
	TokenLBrace:        "{",
	TokenRBrace:        "}",
	TokenComma:         ",",
	TokenDot:           ".",
	TokenColon:         ":",
	TokenSemicolon:     ";",
	TokenArrow:         "=>",
	TokenBacktick:      "`",
	TokenDollar:        "$",
	TokenAt:            "@",
	TokenSpread:        "...",
	TokenIf:            "if",
	TokenElse:          "else",
	TokenElif:          "elif",
	TokenFor:           "for",
	TokenWhile:         "while",
	TokenDo:            "do",
	TokenSwitch:        "switch",
	TokenCase:          "case",
	TokenBreak:         "break",
	TokenContinue:      "continue",
	TokenReturn:        "return",
	TokenYield:         "yield",
	TokenAwait:         "await",
	TokenAsync:         "async",
	TokenDef:           "def",
	TokenClass:         "class",
	TokenFunction:      "function",
	TokenConst:         "const",
	TokenLet:           "let",
	TokenVar:           "var",
	TokenImport:        "import",
	TokenFrom:          "from",
	TokenExport:        "export",
	TokenDefault:       "default",
	TokenAs:            "as",
	TokenTrue:          "true",
	TokenFalse:         "false",
	TokenNone:          "None",
	TokenNull:          "null",
	TokenUndefined:     "undefined",
	TokenThis:          "this",
	TokenSuper:         "super",
	TokenNew:           "new",
	TokenTry:           "try",
	TokenCatch:         "catch",
	TokenFinally:       "finally",
	TokenThrow:         "throw",
	TokenExcept:        "except",
	TokenRaise:         "raise",
	TokenFinallyPy:     "finally",
	TokenLambda:        "lambda",
	TokenPass:          "pass",
	TokenWith:          "with",
	TokenGlobal:        "global",
	TokenNonlocal:      "nonlocal",
	TokenDel:           "del",
	TokenPrint:         "print",
	TokenNewline:       "Newline",
	TokenIndent:        "Indent",
	TokenDedent:        "Dedent",
}

func (t TokenType) String() string {
	if name, ok := tokenNames[t]; ok {
		return name
	}
	return "Unknown"
}

type Token struct {
	Type    TokenType
	Literal string
	Line    int
	Column  int
}

func NewToken(typ TokenType, literal string, line, col int) Token {
	return Token{
		Type:    typ,
		Literal: literal,
		Line:    line,
		Column:  col,
	}
}
