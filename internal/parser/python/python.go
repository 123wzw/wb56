package python

import (
	"astview/internal/ast"
)

func Parse(code string) (*ast.Node, error) {
	lexer := NewPyLexer(code)
	tokens := lexer.Tokenize()
	parser := NewPyParser(tokens)
	return parser.Parse()
}
