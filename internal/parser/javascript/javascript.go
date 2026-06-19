package javascript

import (
	"astview/internal/ast"
)

func Parse(code string) (*ast.Node, error) {
	lexer := NewJSLexer(code)
	tokens := lexer.Tokenize()
	parser := NewJSParser(tokens)
	return parser.Parse()
}
