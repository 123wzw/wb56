package javascript

import (
	"fmt"
	"strings"

	"astview/internal/ast"
	"astview/internal/lexer"
)

type JSParser struct {
	tokens []lexer.Token
	pos    int
}

func NewJSParser(tokens []lexer.Token) *JSParser {
	return &JSParser{
		tokens: tokens,
		pos:    0,
	}
}

func (p *JSParser) current() lexer.Token {
	if p.pos >= len(p.tokens) {
		return lexer.NewToken(lexer.TokenEOF, "", 0, 0)
	}
	return p.tokens[p.pos]
}

func (p *JSParser) peek(offset int) lexer.Token {
	pos := p.pos + offset
	if pos >= len(p.tokens) {
		return lexer.NewToken(lexer.TokenEOF, "", 0, 0)
	}
	return p.tokens[pos]
}

func (p *JSParser) advance() lexer.Token {
	tok := p.current()
	p.pos++
	return tok
}

func (p *JSParser) expect(typ lexer.TokenType) (lexer.Token, error) {
	tok := p.current()
	if tok.Type != typ {
		return tok, fmt.Errorf("expected %s, got %s at line %d", typ, tok.Type, tok.Line)
	}
	p.advance()
	return tok, nil
}

func (p *JSParser) check(typ lexer.TokenType) bool {
	return p.current().Type == typ
}

func (p *JSParser) checkTypes(types ...lexer.TokenType) bool {
	for _, t := range types {
		if p.current().Type == t {
			return true
		}
	}
	return false
}

func (p *JSParser) skipSemicolons() {
	for p.check(lexer.TokenSemicolon) {
		p.advance()
	}
}

func (p *JSParser) Parse() (*ast.Node, error) {
	program := ast.NewNode(ast.NodeProgram, "", p.current().Line, p.current().Column)

	for !p.check(lexer.TokenEOF) {
		stmt, err := p.parseStatement()
		if err != nil {
			return nil, err
		}
		if stmt != nil {
			program.AddChild(stmt)
		}
	}

	return program, nil
}

func (p *JSParser) parseStatement() (*ast.Node, error) {
	if p.check(lexer.TokenComment) {
		return p.parseComment(), nil
	}

	if p.check(lexer.TokenImport) {
		return p.parseImport()
	}

	if p.check(lexer.TokenExport) {
		return p.parseExport()
	}

	if p.check(lexer.TokenFunction) {
		return p.parseFunctionDeclaration()
	}

	if p.check(lexer.TokenClass) {
		return p.parseClassDeclaration()
	}

	if p.check(lexer.TokenConst) || p.check(lexer.TokenLet) || p.check(lexer.TokenVar) {
		return p.parseVariableDeclaration()
	}

	if p.check(lexer.TokenIf) {
		return p.parseIfStatement()
	}

	if p.check(lexer.TokenFor) {
		return p.parseForStatement()
	}

	if p.check(lexer.TokenWhile) {
		return p.parseWhileStatement()
	}

	if p.check(lexer.TokenDo) {
		return p.parseDoWhileStatement()
	}

	if p.check(lexer.TokenSwitch) {
		return p.parseSwitchStatement()
	}

	if p.check(lexer.TokenReturn) {
		return p.parseReturnStatement()
	}

	if p.check(lexer.TokenBreak) {
		tok := p.advance()
		p.skipSemicolons()
		return ast.NewNode("BreakStatement", "", tok.Line, tok.Column), nil
	}

	if p.check(lexer.TokenContinue) {
		tok := p.advance()
		p.skipSemicolons()
		return ast.NewNode("ContinueStatement", "", tok.Line, tok.Column), nil
	}

	if p.check(lexer.TokenThrow) {
		return p.parseThrowStatement()
	}

	if p.check(lexer.TokenTry) {
		return p.parseTryStatement()
	}

	if p.check(lexer.TokenLBrace) {
		return p.parseBlockStatement()
	}

	if p.check(lexer.TokenSemicolon) {
		p.advance()
		return nil, nil
	}

	return p.parseExpressionStatement()
}

func (p *JSParser) parseComment() *ast.Node {
	tok := p.advance()
	text := tok.Literal
	text = strings.TrimPrefix(text, "//")
	text = strings.TrimPrefix(text, "/*")
	text = strings.TrimSuffix(text, "*/")
	text = strings.TrimSpace(text)
	node := ast.NewNode(ast.NodeComment, text, tok.Line, tok.Column)
	return node
}

func (p *JSParser) parseImport() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeImport, "", tok.Line, tok.Column)

	if p.check(lexer.TokenLParen) {
		return p.parseExpressionStatement()
	}

	if p.check(lexer.TokenString) {
		source := p.advance()
		sourceNode := ast.NewNode(ast.NodeString, source.Literal, source.Line, source.Column)
		node.AddChild(sourceNode)
		p.skipSemicolons()
		return node, nil
	}

	imports := make([]*ast.Node, 0)

	if p.check(lexer.TokenStar) {
		star := p.advance()
		starNode := ast.NewNode(ast.NodeIdentifier, "*", star.Line, star.Column)
		if p.check(lexer.TokenAs) {
			p.advance()
			alias, err := p.expect(lexer.TokenIdent)
			if err != nil {
				return nil, err
			}
			aliasNode := ast.NewNode(ast.NodeIdentifier, alias.Literal, alias.Line, alias.Column)
			starNode.AddChild(aliasNode)
		}
		imports = append(imports, starNode)
	} else if p.check(lexer.TokenLBrace) {
		p.advance()
		for !p.check(lexer.TokenRBrace) {
			spec, err := p.parseImportSpecifier()
			if err != nil {
				return nil, err
			}
			imports = append(imports, spec)
			if p.check(lexer.TokenComma) {
				p.advance()
			} else {
				break
			}
		}
		_, err := p.expect(lexer.TokenRBrace)
		if err != nil {
			return nil, err
		}
	} else {
		spec, err := p.parseImportSpecifier()
		if err != nil {
			return nil, err
		}
		imports = append(imports, spec)

		if p.check(lexer.TokenComma) {
			p.advance()
			if p.check(lexer.TokenLBrace) {
				p.advance()
				for !p.check(lexer.TokenRBrace) {
					spec, err := p.parseImportSpecifier()
					if err != nil {
						return nil, err
					}
					imports = append(imports, spec)
					if p.check(lexer.TokenComma) {
						p.advance()
					} else {
						break
					}
				}
				_, err := p.expect(lexer.TokenRBrace)
				if err != nil {
					return nil, err
				}
			}
		}
	}

	for _, imp := range imports {
		node.AddChild(imp)
	}

	_, err := p.expect(lexer.TokenFrom)
	if err != nil {
		return nil, err
	}

	source, err := p.expect(lexer.TokenString)
	if err != nil {
		return nil, err
	}
	sourceNode := ast.NewNode(ast.NodeString, source.Literal, source.Line, source.Column)
	node.AddChild(sourceNode)

	p.skipSemicolons()
	return node, nil
}

func (p *JSParser) parseImportSpecifier() (*ast.Node, error) {
	ident, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return nil, err
	}
	node := ast.NewNode(ast.NodeIdentifier, ident.Literal, ident.Line, ident.Column)

	if p.check(lexer.TokenAs) {
		p.advance()
		alias, err := p.expect(lexer.TokenIdent)
		if err != nil {
			return nil, err
		}
		aliasNode := ast.NewNode(ast.NodeIdentifier, alias.Literal, alias.Line, alias.Column)
		node.AddChild(aliasNode)
	}

	return node, nil
}

func (p *JSParser) parseExport() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeExport, "", tok.Line, tok.Column)

	if p.check(lexer.TokenDefault) {
		p.advance()
		node.Extra["default"] = "true"

		if p.check(lexer.TokenFunction) {
			fn, err := p.parseFunctionDeclaration()
			if err != nil {
				return nil, err
			}
			node.AddChild(fn)
			return node, nil
		}

		if p.check(lexer.TokenClass) {
			class, err := p.parseClassDeclaration()
			if err != nil {
				return nil, err
			}
			node.AddChild(class)
			return node, nil
		}

		expr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		node.AddChild(expr)
		p.skipSemicolons()
		return node, nil
	}

	if p.check(lexer.TokenConst) || p.check(lexer.TokenLet) || p.check(lexer.TokenVar) {
		decl, err := p.parseVariableDeclaration()
		if err != nil {
			return nil, err
		}
		node.AddChild(decl)
		return node, nil
	}

	if p.check(lexer.TokenFunction) {
		fn, err := p.parseFunctionDeclaration()
		if err != nil {
			return nil, err
		}
		node.AddChild(fn)
		return node, nil
	}

	if p.check(lexer.TokenClass) {
		class, err := p.parseClassDeclaration()
		if err != nil {
			return nil, err
		}
		node.AddChild(class)
		return node, nil
	}

	if p.check(lexer.TokenLBrace) {
		p.advance()
		for !p.check(lexer.TokenRBrace) {
			spec, err := p.parseImportSpecifier()
			if err != nil {
				return nil, err
			}
			node.AddChild(spec)
			if p.check(lexer.TokenComma) {
				p.advance()
			} else {
				break
			}
		}
		_, err := p.expect(lexer.TokenRBrace)
		if err != nil {
			return nil, err
		}

		if p.check(lexer.TokenFrom) {
			p.advance()
			source, err := p.expect(lexer.TokenString)
			if err != nil {
				return nil, err
			}
			sourceNode := ast.NewNode(ast.NodeString, source.Literal, source.Line, source.Column)
			node.AddChild(sourceNode)
		}

		p.skipSemicolons()
		return node, nil
	}

	if p.check(lexer.TokenStar) {
		star := p.advance()
		starNode := ast.NewNode(ast.NodeIdentifier, "*", star.Line, star.Column)
		node.AddChild(starNode)

		if p.check(lexer.TokenFrom) {
			p.advance()
			source, err := p.expect(lexer.TokenString)
			if err != nil {
				return nil, err
			}
			sourceNode := ast.NewNode(ast.NodeString, source.Literal, source.Line, source.Column)
			node.AddChild(sourceNode)
		}

		p.skipSemicolons()
		return node, nil
	}

	return node, nil
}

func (p *JSParser) parseFunctionDeclaration() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeFunction, "", tok.Line, tok.Column)

	if p.check(lexer.TokenAsync) && p.peek(1).Type == lexer.TokenFunction {
		tok = p.advance()
		p.advance()
		node = ast.NewNode(ast.NodeFunction, "async", tok.Line, tok.Column)
		node.Extra["async"] = "true"
	}

	name := ast.NewNode(ast.NodeIdentifier, "", tok.Line, tok.Column)
	if p.check(lexer.TokenIdent) {
		nameTok := p.advance()
		name.Value = nameTok.Literal
		node.Value = nameTok.Literal
	}
	node.AddChild(name)

	_, err := p.expect(lexer.TokenLParen)
	if err != nil {
		return nil, err
	}

	paramsNode := ast.NewNode(ast.NodeParams, "", tok.Line, tok.Column)
	for !p.check(lexer.TokenRParen) {
		param, err := p.parseParameter()
		if err != nil {
			return nil, err
		}
		paramsNode.AddChild(param)
		if p.check(lexer.TokenComma) {
			p.advance()
		} else {
			break
		}
	}
	node.AddChild(paramsNode)

	_, err = p.expect(lexer.TokenRParen)
	if err != nil {
		return nil, err
	}

	if p.check(lexer.TokenLBrace) {
		body, err := p.parseBlockStatement()
		if err != nil {
			return nil, err
		}
		bodyNode := ast.NewNode(ast.NodeBody, "", tok.Line, tok.Column)
		bodyNode.AddChild(body)
		node.AddChild(bodyNode)
	}

	return node, nil
}

func (p *JSParser) parseParameter() (*ast.Node, error) {
	if p.check(lexer.TokenSpread) {
		tok := p.advance()
		ident, err := p.expect(lexer.TokenIdent)
		if err != nil {
			return nil, err
		}
		node := ast.NewNode(ast.NodeSpread, "..."+ident.Literal, tok.Line, tok.Column)
		node.AddChild(ast.NewNode(ast.NodeIdentifier, ident.Literal, ident.Line, ident.Column))
		return node, nil
	}

	if p.check(lexer.TokenLBrace) {
		return p.parseObjectPattern()
	}

	if p.check(lexer.TokenLBracket) {
		return p.parseArrayPattern()
	}

	ident, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return nil, err
	}
	node := ast.NewNode(ast.NodeIdentifier, ident.Literal, ident.Line, ident.Column)

	if p.check(lexer.TokenAssign) {
		p.advance()
		defaultVal, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		defaultNode := ast.NewNode("DefaultValue", "", ident.Line, ident.Column)
		defaultNode.AddChild(defaultVal)
		node.AddChild(defaultNode)
	}

	return node, nil
}

func (p *JSParser) parseObjectPattern() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeObject, "", tok.Line, tok.Column)

	for !p.check(lexer.TokenRBrace) {
		if p.check(lexer.TokenSpread) {
			p.advance()
			ident, err := p.expect(lexer.TokenIdent)
			if err != nil {
				return nil, err
			}
			restNode := ast.NewNode(ast.NodeSpread, "..."+ident.Literal, ident.Line, ident.Column)
			restNode.AddChild(ast.NewNode(ast.NodeIdentifier, ident.Literal, ident.Line, ident.Column))
			node.AddChild(restNode)
			break
		}

		prop, err := p.parseProperty()
		if err != nil {
			return nil, err
		}
		node.AddChild(prop)

		if p.check(lexer.TokenComma) {
			p.advance()
		} else {
			break
		}
	}

	_, err := p.expect(lexer.TokenRBrace)
	if err != nil {
		return nil, err
	}

	return node, nil
}

func (p *JSParser) parseArrayPattern() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeArray, "", tok.Line, tok.Column)

	for !p.check(lexer.TokenRBracket) {
		if p.check(lexer.TokenComma) {
			p.advance()
			node.AddChild(ast.NewNode(ast.NodeIdentifier, "", tok.Line, tok.Column))
			continue
		}

		if p.check(lexer.TokenSpread) {
			p.advance()
			ident, err := p.expect(lexer.TokenIdent)
			if err != nil {
				return nil, err
			}
			restNode := ast.NewNode(ast.NodeSpread, "..."+ident.Literal, ident.Line, ident.Column)
			restNode.AddChild(ast.NewNode(ast.NodeIdentifier, ident.Literal, ident.Line, ident.Column))
			node.AddChild(restNode)
			break
		}

		param, err := p.parseParameter()
		if err != nil {
			return nil, err
		}
		node.AddChild(param)

		if p.check(lexer.TokenComma) {
			p.advance()
		} else {
			break
		}
	}

	_, err := p.expect(lexer.TokenRBracket)
	if err != nil {
		return nil, err
	}

	return node, nil
}

func (p *JSParser) parseClassDeclaration() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeClass, "", tok.Line, tok.Column)

	if p.check(lexer.TokenIdent) {
		nameTok := p.advance()
		node.Value = nameTok.Literal
		node.AddChild(ast.NewNode(ast.NodeIdentifier, nameTok.Literal, nameTok.Line, nameTok.Column))
	}

	if p.check(lexer.TokenIdent) && p.current().Literal == "extends" {
		p.advance()
		base, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		baseNode := ast.NewNode("SuperClass", "", tok.Line, tok.Column)
		baseNode.AddChild(base)
		node.AddChild(baseNode)
	}

	_, err := p.expect(lexer.TokenLBrace)
	if err != nil {
		return nil, err
	}

	bodyNode := ast.NewNode(ast.NodeBody, "", tok.Line, tok.Column)

	for !p.check(lexer.TokenRBrace) && !p.check(lexer.TokenEOF) {
		method, err := p.parseClassMember()
		if err != nil {
			return nil, err
		}
		if method != nil {
			bodyNode.AddChild(method)
		}
	}

	_, err = p.expect(lexer.TokenRBrace)
	if err != nil {
		return nil, err
	}

	node.AddChild(bodyNode)
	return node, nil
}

func (p *JSParser) parseClassMember() (*ast.Node, error) {
	if p.check(lexer.TokenComment) {
		return p.parseComment(), nil
	}

	if p.check(lexer.TokenSemicolon) {
		p.advance()
		return nil, nil
	}

	tok := p.current()
	isStatic := false
	isAsync := false
	isGenerator := false

	if p.check(lexer.TokenIdent) && p.current().Literal == "static" {
		p.advance()
		isStatic = true
	}

	if p.check(lexer.TokenAsync) {
		p.advance()
		isAsync = true
	}

	if p.check(lexer.TokenStar) {
		p.advance()
		isGenerator = true
	}

	name := ""
	methodType := "method"

	if p.check(lexer.TokenIdent) {
		nameTok := p.advance()
		name = nameTok.Literal
	} else if p.check(lexer.TokenString) {
		nameTok := p.advance()
		name = nameTok.Literal
	} else if p.check(lexer.TokenNumber) {
		nameTok := p.advance()
		name = nameTok.Literal
	} else if p.check(lexer.TokenLBracket) {
		p.advance()
		expr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		_, err = p.expect(lexer.TokenRBracket)
		if err != nil {
			return nil, err
		}
		name = "[" + expr.Value + "]"
	}

	node := ast.NewNode(ast.NodeMethod, name, tok.Line, tok.Column)
	if isStatic {
		node.Extra["static"] = "true"
	}
	if isAsync {
		node.Extra["async"] = "true"
	}
	if isGenerator {
		node.Extra["generator"] = "true"
	}

	if name == "get" || name == "set" {
		methodType = name
		node.Extra["kind"] = methodType
		if p.check(lexer.TokenIdent) {
			nameTok := p.advance()
			name = nameTok.Literal
			node.Value = methodType + " " + name
			node.AddChild(ast.NewNode(ast.NodeName, name, nameTok.Line, nameTok.Column))
		}
	} else {
		node.Value = name
		node.AddChild(ast.NewNode(ast.NodeName, name, tok.Line, tok.Column))
	}

	_, err := p.expect(lexer.TokenLParen)
	if err != nil {
		return nil, err
	}

	paramsNode := ast.NewNode(ast.NodeParams, "", tok.Line, tok.Column)
	for !p.check(lexer.TokenRParen) {
		param, err := p.parseParameter()
		if err != nil {
			return nil, err
		}
		paramsNode.AddChild(param)
		if p.check(lexer.TokenComma) {
			p.advance()
		} else {
			break
		}
	}
	node.AddChild(paramsNode)

	_, err = p.expect(lexer.TokenRParen)
	if err != nil {
		return nil, err
	}

	if p.check(lexer.TokenLBrace) {
		body, err := p.parseBlockStatement()
		if err != nil {
			return nil, err
		}
		bodyNode := ast.NewNode(ast.NodeBody, "", tok.Line, tok.Column)
		bodyNode.AddChild(body)
		node.AddChild(bodyNode)
	}

	return node, nil
}

func (p *JSParser) parseVariableDeclaration() (*ast.Node, error) {
	tok := p.advance()
	kind := tok.Literal
	node := ast.NewNode(ast.NodeVariableDecl, kind, tok.Line, tok.Column)

	for {
		decl, err := p.parseVariableDeclarator()
		if err != nil {
			return nil, err
		}
		node.AddChild(decl)

		if p.check(lexer.TokenComma) {
			p.advance()
		} else {
			break
		}
	}

	p.skipSemicolons()
	return node, nil
}

func (p *JSParser) parseVariableDeclarator() (*ast.Node, error) {
	tok := p.current()
	node := ast.NewNode(ast.NodeVariable, "", tok.Line, tok.Column)

	id, err := p.parseBindingPattern()
	if err != nil {
		return nil, err
	}
	node.Value = id.Value
	node.AddChild(id)

	if p.check(lexer.TokenAssign) {
		p.advance()
		init, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		initNode := ast.NewNode(ast.NodeValue, "", tok.Line, tok.Column)
		initNode.AddChild(init)
		node.AddChild(initNode)
	}

	return node, nil
}

func (p *JSParser) parseBindingPattern() (*ast.Node, error) {
	if p.check(lexer.TokenLBrace) {
		return p.parseObjectPattern()
	}
	if p.check(lexer.TokenLBracket) {
		return p.parseArrayPattern()
	}
	ident, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return nil, err
	}
	return ast.NewNode(ast.NodeIdentifier, ident.Literal, ident.Line, ident.Column), nil
}

func (p *JSParser) parseIfStatement() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeIf, "", tok.Line, tok.Column)

	_, err := p.expect(lexer.TokenLParen)
	if err != nil {
		return nil, err
	}

	test, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	testNode := ast.NewNode(ast.NodeTest, "", tok.Line, tok.Column)
	testNode.AddChild(test)
	node.AddChild(testNode)

	_, err = p.expect(lexer.TokenRParen)
	if err != nil {
		return nil, err
	}

	consequent, err := p.parseStatement()
	if err != nil {
		return nil, err
	}
	consNode := ast.NewNode(ast.NodeConsequence, "", tok.Line, tok.Column)
	if consequent != nil {
		consNode.AddChild(consequent)
	}
	node.AddChild(consNode)

	if p.check(lexer.TokenElse) {
		p.advance()
		alternate, err := p.parseStatement()
		if err != nil {
			return nil, err
		}
		altNode := ast.NewNode(ast.NodeAlternative, "", tok.Line, tok.Column)
		if alternate != nil {
			altNode.AddChild(alternate)
		}
		node.AddChild(altNode)
	}

	return node, nil
}

func (p *JSParser) parseForStatement() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeFor, "", tok.Line, tok.Column)

	_, err := p.expect(lexer.TokenLParen)
	if err != nil {
		return nil, err
	}

	if !p.check(lexer.TokenSemicolon) {
		if p.check(lexer.TokenVar) || p.check(lexer.TokenLet) || p.check(lexer.TokenConst) {
			initDecl, err := p.parseVariableDeclaration()
			if err != nil {
				return nil, err
			}
			initNode := ast.NewNode(ast.NodeInit, "", tok.Line, tok.Column)
			initNode.AddChild(initDecl)
			node.AddChild(initNode)

			if p.check(lexer.TokenIdent) && (p.current().Literal == "of" || p.current().Literal == "in") {
				kind := p.advance().Literal
				node.Type = "For" + strings.ToUpper(kind[:1]) + kind[1:] + "Statement"
				node.Extra["kind"] = kind

				right, err := p.parseExpression()
				if err != nil {
					return nil, err
				}
				rightNode := ast.NewNode(ast.NodeRight, "", tok.Line, tok.Column)
				rightNode.AddChild(right)
				node.AddChild(rightNode)

				_, err = p.expect(lexer.TokenRParen)
				if err != nil {
					return nil, err
				}

				body, err := p.parseStatement()
				if err != nil {
					return nil, err
				}
				bodyNode := ast.NewNode(ast.NodeBody, "", tok.Line, tok.Column)
				if body != nil {
					bodyNode.AddChild(body)
				}
				node.AddChild(bodyNode)

				return node, nil
			}
		} else {
			init, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			initNode := ast.NewNode(ast.NodeInit, "", tok.Line, tok.Column)
			initNode.AddChild(init)
			node.AddChild(initNode)
		}
	} else {
		p.advance()
	}

	if !p.check(lexer.TokenSemicolon) {
		test, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		testNode := ast.NewNode(ast.NodeTest, "", tok.Line, tok.Column)
		testNode.AddChild(test)
		node.AddChild(testNode)
	}
	_, _ = p.expect(lexer.TokenSemicolon)

	if !p.check(lexer.TokenRParen) {
		update, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		updateNode := ast.NewNode(ast.NodeUpdate, "", tok.Line, tok.Column)
		updateNode.AddChild(update)
		node.AddChild(updateNode)
	}

	_, err = p.expect(lexer.TokenRParen)
	if err != nil {
		return nil, err
	}

	body, err := p.parseStatement()
	if err != nil {
		return nil, err
	}
	bodyNode := ast.NewNode(ast.NodeBody, "", tok.Line, tok.Column)
	if body != nil {
		bodyNode.AddChild(body)
	}
	node.AddChild(bodyNode)

	return node, nil
}

func (p *JSParser) parseWhileStatement() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeWhile, "", tok.Line, tok.Column)

	_, err := p.expect(lexer.TokenLParen)
	if err != nil {
		return nil, err
	}

	test, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	testNode := ast.NewNode(ast.NodeTest, "", tok.Line, tok.Column)
	testNode.AddChild(test)
	node.AddChild(testNode)

	_, err = p.expect(lexer.TokenRParen)
	if err != nil {
		return nil, err
	}

	body, err := p.parseStatement()
	if err != nil {
		return nil, err
	}
	bodyNode := ast.NewNode(ast.NodeBody, "", tok.Line, tok.Column)
	if body != nil {
		bodyNode.AddChild(body)
	}
	node.AddChild(bodyNode)

	return node, nil
}

func (p *JSParser) parseDoWhileStatement() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode("DoWhileStatement", "", tok.Line, tok.Column)

	body, err := p.parseStatement()
	if err != nil {
		return nil, err
	}
	bodyNode := ast.NewNode(ast.NodeBody, "", tok.Line, tok.Column)
	if body != nil {
		bodyNode.AddChild(body)
	}
	node.AddChild(bodyNode)

	_, err = p.expect(lexer.TokenWhile)
	if err != nil {
		return nil, err
	}

	_, err = p.expect(lexer.TokenLParen)
	if err != nil {
		return nil, err
	}

	test, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	testNode := ast.NewNode(ast.NodeTest, "", tok.Line, tok.Column)
	testNode.AddChild(test)
	node.AddChild(testNode)

	_, err = p.expect(lexer.TokenRParen)
	if err != nil {
		return nil, err
	}

	p.skipSemicolons()
	return node, nil
}

func (p *JSParser) parseSwitchStatement() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeSwitch, "", tok.Line, tok.Column)

	_, err := p.expect(lexer.TokenLParen)
	if err != nil {
		return nil, err
	}

	discriminant, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	discNode := ast.NewNode("Discriminant", "", tok.Line, tok.Column)
	discNode.AddChild(discriminant)
	node.AddChild(discNode)

	_, err = p.expect(lexer.TokenRParen)
	if err != nil {
		return nil, err
	}

	_, err = p.expect(lexer.TokenLBrace)
	if err != nil {
		return nil, err
	}

	casesNode := ast.NewNode("Cases", "", tok.Line, tok.Column)

	for !p.check(lexer.TokenRBrace) && !p.check(lexer.TokenEOF) {
		if p.check(lexer.TokenCase) {
			caseNode, err := p.parseSwitchCase()
			if err != nil {
				return nil, err
			}
			casesNode.AddChild(caseNode)
		} else if p.check(lexer.TokenDefault) {
			caseNode, err := p.parseSwitchCase()
			if err != nil {
				return nil, err
			}
			casesNode.AddChild(caseNode)
		} else {
			break
		}
	}

	_, err = p.expect(lexer.TokenRBrace)
	if err != nil {
		return nil, err
	}

	node.AddChild(casesNode)
	return node, nil
}

func (p *JSParser) parseSwitchCase() (*ast.Node, error) {
	tok := p.advance()
	isDefault := tok.Type == lexer.TokenDefault
	node := ast.NewNode("SwitchCase", "", tok.Line, tok.Column)
	if isDefault {
		node.Value = "default"
	} else {
		test, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		testNode := ast.NewNode(ast.NodeTest, "", tok.Line, tok.Column)
		testNode.AddChild(test)
		node.AddChild(testNode)
	}

	_, err := p.expect(lexer.TokenColon)
	if err != nil {
		return nil, err
	}

	consequent := ast.NewNode(ast.NodeConsequence, "", tok.Line, tok.Column)
	for !p.check(lexer.TokenCase) && !p.check(lexer.TokenDefault) && !p.check(lexer.TokenRBrace) && !p.check(lexer.TokenEOF) {
		stmt, err := p.parseStatement()
		if err != nil {
			return nil, err
		}
		if stmt != nil {
			consequent.AddChild(stmt)
		}
	}

	node.AddChild(consequent)
	return node, nil
}

func (p *JSParser) parseReturnStatement() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeReturn, "", tok.Line, tok.Column)

	if !p.check(lexer.TokenSemicolon) && !p.check(lexer.TokenRBrace) && !p.check(lexer.TokenEOF) {
		val, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		node.AddChild(val)
	}

	p.skipSemicolons()
	return node, nil
}

func (p *JSParser) parseThrowStatement() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeThrow, "", tok.Line, tok.Column)

	val, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	node.AddChild(val)

	p.skipSemicolons()
	return node, nil
}

func (p *JSParser) parseTryStatement() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeTry, "", tok.Line, tok.Column)

	block, err := p.parseBlockStatement()
	if err != nil {
		return nil, err
	}
	blockNode := ast.NewNode(ast.NodeBody, "", tok.Line, tok.Column)
	blockNode.AddChild(block)
	node.AddChild(blockNode)

	if p.check(lexer.TokenCatch) {
		catch, err := p.parseCatchClause()
		if err != nil {
			return nil, err
		}
		node.AddChild(catch)
	}

	if p.check(lexer.TokenFinally) {
		p.advance()
		finally, err := p.parseBlockStatement()
		if err != nil {
			return nil, err
		}
		finallyNode := ast.NewNode("Finally", "", tok.Line, tok.Column)
		finallyNode.AddChild(finally)
		node.AddChild(finallyNode)
	}

	return node, nil
}

func (p *JSParser) parseCatchClause() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeCatch, "", tok.Line, tok.Column)

	if p.check(lexer.TokenLParen) {
		p.advance()
		param, err := p.parseBindingPattern()
		if err != nil {
			return nil, err
		}
		node.AddChild(param)
		_, err = p.expect(lexer.TokenRParen)
		if err != nil {
			return nil, err
		}
	}

	block, err := p.parseBlockStatement()
	if err != nil {
		return nil, err
	}
	node.AddChild(block)

	return node, nil
}

func (p *JSParser) parseBlockStatement() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeBlock, "", tok.Line, tok.Column)

	for !p.check(lexer.TokenRBrace) && !p.check(lexer.TokenEOF) {
		stmt, err := p.parseStatement()
		if err != nil {
			return nil, err
		}
		if stmt != nil {
			node.AddChild(stmt)
		}
	}

	_, err := p.expect(lexer.TokenRBrace)
	if err != nil {
		return nil, err
	}

	return node, nil
}

func (p *JSParser) parseExpressionStatement() (*ast.Node, error) {
	tok := p.current()

	if p.check(lexer.TokenLParen) {
		expr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		stmt := ast.NewNode(ast.NodeExpression, "", tok.Line, tok.Column)
		stmt.AddChild(expr)
		p.skipSemicolons()
		return stmt, nil
	}

	expr, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	stmt := ast.NewNode(ast.NodeExpression, "", tok.Line, tok.Column)
	stmt.AddChild(expr)
	p.skipSemicolons()
	return stmt, nil
}

func (p *JSParser) parseExpression() (*ast.Node, error) {
	return p.parseAssignment()
}

func (p *JSParser) parseAssignment() (*ast.Node, error) {
	left, err := p.parseConditional()
	if err != nil {
		return nil, err
	}

	assignOps := []lexer.TokenType{
		lexer.TokenAssign, lexer.TokenPlusAssign, lexer.TokenMinusAssign,
		lexer.TokenStarAssign, lexer.TokenSlashAssign, lexer.TokenPercentAssign,
	}

	if p.checkTypes(assignOps...) {
		op := p.advance()
		right, err := p.parseAssignment()
		if err != nil {
			return nil, err
		}
		node := ast.NewNode(ast.NodeAssign, op.Literal, op.Line, op.Column)
		node.AddChild(left)
		node.AddChild(right)
		return node, nil
	}

	return left, nil
}

func (p *JSParser) parseConditional() (*ast.Node, error) {
	test, err := p.parseOr()
	if err != nil {
		return nil, err
	}

	if p.check(lexer.TokenError) && p.current().Literal == "?" {
		p.advance()
		consequent, err := p.parseAssignment()
		if err != nil {
			return nil, err
		}
		_, err = p.expect(lexer.TokenColon)
		if err != nil {
			return nil, err
		}
		alternate, err := p.parseAssignment()
		if err != nil {
			return nil, err
		}
		node := ast.NewNode("ConditionalExpression", "", test.Line, test.Column)
		testNode := ast.NewNode(ast.NodeTest, "", test.Line, test.Column)
		testNode.AddChild(test)
		consNode := ast.NewNode(ast.NodeConsequence, "", test.Line, test.Column)
		consNode.AddChild(consequent)
		altNode := ast.NewNode(ast.NodeAlternative, "", test.Line, test.Column)
		altNode.AddChild(alternate)
		node.AddChild(testNode)
		node.AddChild(consNode)
		node.AddChild(altNode)
		return node, nil
	}

	return test, nil
}

func (p *JSParser) parseOr() (*ast.Node, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}

	for p.check(lexer.TokenOr) {
		op := p.advance()
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		node := ast.NewNode(ast.NodeBinaryExpr, op.Literal, op.Line, op.Column)
		node.AddChild(left)
		node.AddChild(right)
		left = node
	}

	return left, nil
}

func (p *JSParser) parseAnd() (*ast.Node, error) {
	left, err := p.parseBitOr()
	if err != nil {
		return nil, err
	}

	for p.check(lexer.TokenAnd) {
		op := p.advance()
		right, err := p.parseBitOr()
		if err != nil {
			return nil, err
		}
		node := ast.NewNode(ast.NodeBinaryExpr, op.Literal, op.Line, op.Column)
		node.AddChild(left)
		node.AddChild(right)
		left = node
	}

	return left, nil
}

func (p *JSParser) parseBitOr() (*ast.Node, error) {
	left, err := p.parseBitXor()
	if err != nil {
		return nil, err
	}

	for p.check(lexer.TokenBitOr) {
		op := p.advance()
		right, err := p.parseBitXor()
		if err != nil {
			return nil, err
		}
		node := ast.NewNode(ast.NodeBinaryExpr, op.Literal, op.Line, op.Column)
		node.AddChild(left)
		node.AddChild(right)
		left = node
	}

	return left, nil
}

func (p *JSParser) parseBitXor() (*ast.Node, error) {
	left, err := p.parseBitAnd()
	if err != nil {
		return nil, err
	}

	for p.check(lexer.TokenBitXor) {
		op := p.advance()
		right, err := p.parseBitAnd()
		if err != nil {
			return nil, err
		}
		node := ast.NewNode(ast.NodeBinaryExpr, op.Literal, op.Line, op.Column)
		node.AddChild(left)
		node.AddChild(right)
		left = node
	}

	return left, nil
}

func (p *JSParser) parseBitAnd() (*ast.Node, error) {
	left, err := p.parseEquality()
	if err != nil {
		return nil, err
	}

	for p.check(lexer.TokenBitAnd) {
		op := p.advance()
		right, err := p.parseEquality()
		if err != nil {
			return nil, err
		}
		node := ast.NewNode(ast.NodeBinaryExpr, op.Literal, op.Line, op.Column)
		node.AddChild(left)
		node.AddChild(right)
		left = node
	}

	return left, nil
}

func (p *JSParser) parseEquality() (*ast.Node, error) {
	left, err := p.parseRelational()
	if err != nil {
		return nil, err
	}

	for p.checkTypes(lexer.TokenEq, lexer.TokenNotEq) {
		op := p.advance()
		right, err := p.parseRelational()
		if err != nil {
			return nil, err
		}
		node := ast.NewNode(ast.NodeBinaryExpr, op.Literal, op.Line, op.Column)
		node.AddChild(left)
		node.AddChild(right)
		left = node
	}

	return left, nil
}

func (p *JSParser) parseRelational() (*ast.Node, error) {
	left, err := p.parseShift()
	if err != nil {
		return nil, err
	}

	for p.checkTypes(lexer.TokenLt, lexer.TokenGt, lexer.TokenLte, lexer.TokenGte, lexer.TokenIn) {
		op := p.advance()
		right, err := p.parseShift()
		if err != nil {
			return nil, err
		}
		node := ast.NewNode(ast.NodeBinaryExpr, op.Literal, op.Line, op.Column)
		node.AddChild(left)
		node.AddChild(right)
		left = node
	}

	return left, nil
}

func (p *JSParser) parseShift() (*ast.Node, error) {
	left, err := p.parseAdditive()
	if err != nil {
		return nil, err
	}

	for p.checkTypes(lexer.TokenLShift, lexer.TokenRShift) {
		op := p.advance()
		right, err := p.parseAdditive()
		if err != nil {
			return nil, err
		}
		node := ast.NewNode(ast.NodeBinaryExpr, op.Literal, op.Line, op.Column)
		node.AddChild(left)
		node.AddChild(right)
		left = node
	}

	return left, nil
}

func (p *JSParser) parseAdditive() (*ast.Node, error) {
	left, err := p.parseMultiplicative()
	if err != nil {
		return nil, err
	}

	for p.checkTypes(lexer.TokenPlus, lexer.TokenMinus) {
		op := p.advance()
		right, err := p.parseMultiplicative()
		if err != nil {
			return nil, err
		}
		node := ast.NewNode(ast.NodeBinaryExpr, op.Literal, op.Line, op.Column)
		node.AddChild(left)
		node.AddChild(right)
		left = node
	}

	return left, nil
}

func (p *JSParser) parseMultiplicative() (*ast.Node, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}

	for p.checkTypes(lexer.TokenStar, lexer.TokenSlash, lexer.TokenPercent) {
		op := p.advance()
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		node := ast.NewNode(ast.NodeBinaryExpr, op.Literal, op.Line, op.Column)
		node.AddChild(left)
		node.AddChild(right)
		left = node
	}

	return left, nil
}

func (p *JSParser) parseUnary() (*ast.Node, error) {
	if p.checkTypes(lexer.TokenPlus, lexer.TokenMinus, lexer.TokenNot, lexer.TokenBitNot, lexer.TokenDel, lexer.TokenAwait) {
		op := p.advance()
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		node := ast.NewNode(ast.NodeUnaryExpr, op.Literal, op.Line, op.Column)
		node.AddChild(right)
		return node, nil
	}

	if p.check(lexer.TokenIdent) && (p.current().Literal == "typeof" || p.current().Literal == "void") {
		op := p.advance()
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		node := ast.NewNode(ast.NodeUnaryExpr, op.Literal, op.Line, op.Column)
		node.AddChild(right)
		return node, nil
	}

	return p.parseExponentiation()
}

func (p *JSParser) parseExponentiation() (*ast.Node, error) {
	left, err := p.parsePostfix()
	if err != nil {
		return nil, err
	}

	if p.check(lexer.TokenPower) {
		op := p.advance()
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		node := ast.NewNode(ast.NodeBinaryExpr, op.Literal, op.Line, op.Column)
		node.AddChild(left)
		node.AddChild(right)
		return node, nil
	}

	return left, nil
}

func (p *JSParser) parsePostfix() (*ast.Node, error) {
	left, err := p.parseCallOrMember()
	if err != nil {
		return nil, err
	}

	return left, nil
}

func (p *JSParser) parseCallOrMember() (*ast.Node, error) {
	left, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}

	for {
		if p.check(lexer.TokenDot) {
			p.advance()
			if p.check(lexer.TokenIdent) {
				prop := p.advance()
				node := ast.NewNode(ast.NodeMember, "", prop.Line, prop.Column)
				node.AddChild(left)
				node.AddChild(ast.NewNode(ast.NodeIdentifier, prop.Literal, prop.Line, prop.Column))
				left = node
			} else {
				break
			}
		} else if p.check(lexer.TokenLBracket) {
			p.advance()
			property, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			_, err = p.expect(lexer.TokenRBracket)
			if err != nil {
				return nil, err
			}
			node := ast.NewNode(ast.NodeMember, "computed", left.Line, left.Column)
			node.AddChild(left)
			node.AddChild(property)
			left = node
		} else if p.check(lexer.TokenLParen) {
			call, err := p.parseCall(left)
			if err != nil {
				return nil, err
			}
			left = call
		} else if p.check(lexer.TokenTemplateLiteral) {
			tmpl := p.advance()
			node := ast.NewNode("TaggedTemplateExpression", "", left.Line, left.Column)
			node.AddChild(left)
			tmplNode := ast.NewNode(ast.NodeTemplateLit, tmpl.Literal, tmpl.Line, tmpl.Column)
			node.AddChild(tmplNode)
			left = node
		} else {
			break
		}
	}

	return left, nil
}

func (p *JSParser) parseCall(callee *ast.Node) (*ast.Node, error) {
	p.advance()

	node := ast.NewNode(ast.NodeCallExpr, "", callee.Line, callee.Column)
	node.AddChild(callee)

	argsNode := ast.NewNode(ast.NodeArguments, "", callee.Line, callee.Column)

	for !p.check(lexer.TokenRParen) {
		if p.check(lexer.TokenSpread) {
			p.advance()
			arg, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			spreadNode := ast.NewNode(ast.NodeSpread, "", arg.Line, arg.Column)
			spreadNode.AddChild(arg)
			argsNode.AddChild(spreadNode)
		} else {
			arg, err := p.parseAssignment()
			if err != nil {
				return nil, err
			}
			argsNode.AddChild(arg)
		}

		if p.check(lexer.TokenComma) {
			p.advance()
		} else {
			break
		}
	}

	_, err := p.expect(lexer.TokenRParen)
	if err != nil {
		return nil, err
	}

	node.AddChild(argsNode)
	return node, nil
}

func (p *JSParser) parsePrimary() (*ast.Node, error) {
	tok := p.current()

	switch tok.Type {
	case lexer.TokenIdent:
		return p.parseIdentifierOrArrowFunction()
	case lexer.TokenNumber:
		p.advance()
		return ast.NewNode(ast.NodeNumber, tok.Literal, tok.Line, tok.Column), nil
	case lexer.TokenString:
		p.advance()
		return ast.NewNode(ast.NodeString, tok.Literal, tok.Line, tok.Column), nil
	case lexer.TokenMultiString:
		p.advance()
		return ast.NewNode(ast.NodeMultiString, tok.Literal, tok.Line, tok.Column), nil
	case lexer.TokenTemplateLiteral:
		tmpl := p.advance()
		return ast.NewNode(ast.NodeTemplateLit, tmpl.Literal, tmpl.Line, tmpl.Column), nil
	case lexer.TokenTrue, lexer.TokenFalse:
		p.advance()
		return ast.NewNode(ast.NodeBoolean, tok.Literal, tok.Line, tok.Column), nil
	case lexer.TokenNull:
		p.advance()
		return ast.NewNode(ast.NodeNull, "null", tok.Line, tok.Column), nil
	case lexer.TokenUndefined:
		p.advance()
		return ast.NewNode(ast.NodeIdentifier, "undefined", tok.Line, tok.Column), nil
	case lexer.TokenThis:
		p.advance()
		return ast.NewNode(ast.NodeThis, "", tok.Line, tok.Column), nil
	case lexer.TokenSuper:
		p.advance()
		return ast.NewNode(ast.NodeSuper, "", tok.Line, tok.Column), nil
	case lexer.TokenNew:
		return p.parseNewExpression()
	case lexer.TokenLParen:
		return p.parseParenthesizedOrArrow()
	case lexer.TokenLBracket:
		return p.parseArrayLiteral()
	case lexer.TokenLBrace:
		return p.parseObjectLiteral()
	case lexer.TokenFunction:
		return p.parseFunctionExpression()
	case lexer.TokenClass:
		return p.parseClassExpression()
	case lexer.TokenAsync:
		if p.peek(1).Type == lexer.TokenFunction || p.peek(1).Type == lexer.TokenLParen || p.peek(1).Type == lexer.TokenIdent {
			return p.parseAsyncFunctionOrArrow()
		}
		p.advance()
		return ast.NewNode(ast.NodeIdentifier, tok.Literal, tok.Line, tok.Column), nil
	case lexer.TokenYield:
		return p.parseYieldExpression()
	default:
		return nil, fmt.Errorf("unexpected token %s at line %d", tok.Type, tok.Line)
	}
}

func (p *JSParser) parseIdentifierOrArrowFunction() (*ast.Node, error) {
	tok := p.advance()

	if p.check(lexer.TokenArrow) {
		p.advance()
		node := ast.NewNode(ast.NodeArrowFunction, "", tok.Line, tok.Column)
		paramsNode := ast.NewNode(ast.NodeParams, "", tok.Line, tok.Column)
		paramsNode.AddChild(ast.NewNode(ast.NodeIdentifier, tok.Literal, tok.Line, tok.Column))
		node.AddChild(paramsNode)

		body, err := p.parseConciseBody()
		if err != nil {
			return nil, err
		}
		bodyNode := ast.NewNode(ast.NodeBody, "", tok.Line, tok.Column)
		bodyNode.AddChild(body)
		node.AddChild(bodyNode)
		return node, nil
	}

	return ast.NewNode(ast.NodeIdentifier, tok.Literal, tok.Line, tok.Column), nil
}

func (p *JSParser) parseParenthesizedOrArrow() (*ast.Node, error) {
	tok := p.advance()

	if p.check(lexer.TokenRParen) {
		p.advance()
		if p.check(lexer.TokenArrow) {
			p.advance()
			node := ast.NewNode(ast.NodeArrowFunction, "", tok.Line, tok.Column)
			paramsNode := ast.NewNode(ast.NodeParams, "", tok.Line, tok.Column)
			node.AddChild(paramsNode)
			body, err := p.parseConciseBody()
			if err != nil {
				return nil, err
			}
			bodyNode := ast.NewNode(ast.NodeBody, "", tok.Line, tok.Column)
			bodyNode.AddChild(body)
			node.AddChild(bodyNode)
			return node, nil
		}
		return ast.NewNode(ast.NodeExpression, "()", tok.Line, tok.Column), nil
	}

	expr, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if p.check(lexer.TokenRParen) {
		p.advance()
		return expr, nil
	}

	if p.check(lexer.TokenComma) {
		params := []*ast.Node{expr}
		for p.check(lexer.TokenComma) {
			p.advance()
			if p.check(lexer.TokenRParen) {
				break
			}
			param, err := p.parseParameter()
			if err != nil {
				return nil, err
			}
			params = append(params, param)
		}

		_, err := p.expect(lexer.TokenRParen)
		if err != nil {
			return nil, err
		}

		if p.check(lexer.TokenArrow) {
			p.advance()
			node := ast.NewNode(ast.NodeArrowFunction, "", tok.Line, tok.Column)
			paramsNode := ast.NewNode(ast.NodeParams, "", tok.Line, tok.Column)
			for _, param := range params {
				paramsNode.AddChild(param)
			}
			node.AddChild(paramsNode)
			body, err := p.parseConciseBody()
			if err != nil {
				return nil, err
			}
			bodyNode := ast.NewNode(ast.NodeBody, "", tok.Line, tok.Column)
			bodyNode.AddChild(body)
			node.AddChild(bodyNode)
			return node, nil
		}

		seqNode := ast.NewNode("SequenceExpression", "", tok.Line, tok.Column)
		for _, param := range params {
			seqNode.AddChild(param)
		}
		return seqNode, nil
	}

	_, err = p.expect(lexer.TokenRParen)
	if err != nil {
		return nil, err
	}

	return expr, nil
}

func (p *JSParser) parseConciseBody() (*ast.Node, error) {
	if p.check(lexer.TokenLBrace) {
		return p.parseBlockStatement()
	}
	return p.parseAssignment()
}

func (p *JSParser) parseArrayLiteral() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeArray, "", tok.Line, tok.Column)

	for !p.check(lexer.TokenRBracket) {
		if p.check(lexer.TokenComma) {
			p.advance()
			node.AddChild(ast.NewNode(ast.NodeIdentifier, "", tok.Line, tok.Column))
			continue
		}

		if p.check(lexer.TokenSpread) {
			p.advance()
			expr, err := p.parseAssignment()
			if err != nil {
				return nil, err
			}
			spreadNode := ast.NewNode(ast.NodeSpread, "", expr.Line, expr.Column)
			spreadNode.AddChild(expr)
			node.AddChild(spreadNode)
		} else {
			elem, err := p.parseAssignment()
			if err != nil {
				return nil, err
			}
			node.AddChild(elem)
		}

		if p.check(lexer.TokenComma) {
			p.advance()
		} else {
			break
		}
	}

	_, err := p.expect(lexer.TokenRBracket)
	if err != nil {
		return nil, err
	}

	return node, nil
}

func (p *JSParser) parseObjectLiteral() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeObject, "", tok.Line, tok.Column)

	for !p.check(lexer.TokenRBrace) {
		if p.check(lexer.TokenSpread) {
			p.advance()
			expr, err := p.parseAssignment()
			if err != nil {
				return nil, err
			}
			spreadNode := ast.NewNode(ast.NodeSpread, "", expr.Line, expr.Column)
			spreadNode.AddChild(expr)
			node.AddChild(spreadNode)
		} else {
			prop, err := p.parseProperty()
			if err != nil {
				return nil, err
			}
			node.AddChild(prop)
		}

		if p.check(lexer.TokenComma) {
			p.advance()
		} else {
			break
		}
	}

	_, err := p.expect(lexer.TokenRBrace)
	if err != nil {
		return nil, err
	}

	return node, nil
}

func (p *JSParser) parseProperty() (*ast.Node, error) {
	tok := p.current()
	node := ast.NewNode(ast.NodeProperty, "", tok.Line, tok.Column)

	var key *ast.Node
	var isMethod bool
	var isShorthand bool

	if p.check(lexer.TokenLBracket) {
		p.advance()
		expr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		_, err = p.expect(lexer.TokenRBracket)
		if err != nil {
			return nil, err
		}
		key = expr
	} else if p.check(lexer.TokenIdent) || p.check(lexer.TokenString) || p.check(lexer.TokenNumber) {
		keyTok := p.advance()
		key = ast.NewNode(ast.NodeIdentifier, keyTok.Literal, keyTok.Line, keyTok.Column)

		if p.check(lexer.TokenLParen) {
			isMethod = true
			node.Extra["method"] = "true"
		} else if p.check(lexer.TokenComma) || p.check(lexer.TokenRBrace) {
			isShorthand = true
			node.Extra["shorthand"] = "true"
		}
	} else {
		return nil, fmt.Errorf("unexpected property key at line %d", tok.Line)
	}

	keyNode := ast.NewNode(ast.NodeKey, "", tok.Line, tok.Column)
	keyNode.AddChild(key)
	node.AddChild(keyNode)

	if isMethod {
		paramsNode := ast.NewNode(ast.NodeParams, "", tok.Line, tok.Column)
		p.advance()
		for !p.check(lexer.TokenRParen) {
			param, err := p.parseParameter()
			if err != nil {
				return nil, err
			}
			paramsNode.AddChild(param)
			if p.check(lexer.TokenComma) {
				p.advance()
			} else {
				break
			}
		}
		_, err := p.expect(lexer.TokenRParen)
		if err != nil {
			return nil, err
		}

		if p.check(lexer.TokenLBrace) {
			body, err := p.parseBlockStatement()
			if err != nil {
				return nil, err
			}
			bodyNode := ast.NewNode(ast.NodeBody, "", tok.Line, tok.Column)
			bodyNode.AddChild(body)

			fnNode := ast.NewNode(ast.NodeFunction, key.Value, tok.Line, tok.Column)
			fnNode.AddChild(paramsNode)
			fnNode.AddChild(bodyNode)

			valNode := ast.NewNode(ast.NodeValue, "", tok.Line, tok.Column)
			valNode.AddChild(fnNode)
			node.AddChild(valNode)
		}
	} else if !isShorthand {
		_, err := p.expect(lexer.TokenColon)
		if err != nil {
			return nil, err
		}

		value, err := p.parseAssignment()
		if err != nil {
			return nil, err
		}
		valNode := ast.NewNode(ast.NodeValue, "", tok.Line, tok.Column)
		valNode.AddChild(value)
		node.AddChild(valNode)
	}

	return node, nil
}

func (p *JSParser) parseNewExpression() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeNew, "", tok.Line, tok.Column)

	callee, err := p.parseCallOrMember()
	if err != nil {
		return nil, err
	}
	node.AddChild(callee)

	return node, nil
}

func (p *JSParser) parseFunctionExpression() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeFunction, "", tok.Line, tok.Column)

	if p.check(lexer.TokenIdent) {
		nameTok := p.advance()
		node.Value = nameTok.Literal
		node.AddChild(ast.NewNode(ast.NodeIdentifier, nameTok.Literal, nameTok.Line, nameTok.Column))
	}

	_, err := p.expect(lexer.TokenLParen)
	if err != nil {
		return nil, err
	}

	paramsNode := ast.NewNode(ast.NodeParams, "", tok.Line, tok.Column)
	for !p.check(lexer.TokenRParen) {
		param, err := p.parseParameter()
		if err != nil {
			return nil, err
		}
		paramsNode.AddChild(param)
		if p.check(lexer.TokenComma) {
			p.advance()
		} else {
			break
		}
	}
	node.AddChild(paramsNode)

	_, err = p.expect(lexer.TokenRParen)
	if err != nil {
		return nil, err
	}

	if p.check(lexer.TokenLBrace) {
		body, err := p.parseBlockStatement()
		if err != nil {
			return nil, err
		}
		bodyNode := ast.NewNode(ast.NodeBody, "", tok.Line, tok.Column)
		bodyNode.AddChild(body)
		node.AddChild(bodyNode)
	}

	return node, nil
}

func (p *JSParser) parseClassExpression() (*ast.Node, error) {
	return p.parseClassDeclaration()
}

func (p *JSParser) parseAsyncFunctionOrArrow() (*ast.Node, error) {
	tok := p.advance()

	if p.check(lexer.TokenFunction) {
		fn, err := p.parseFunctionDeclaration()
		if err != nil {
			return nil, err
		}
		fn.Extra["async"] = "true"
		fn.Value = "async " + fn.Value
		return fn, nil
	}

	if p.check(lexer.TokenLParen) {
		arrow, err := p.parseParenthesizedOrArrow()
		if err != nil {
			return nil, err
		}
		if arrow.Type == ast.NodeArrowFunction {
			arrow.Extra["async"] = "true"
		}
		return arrow, nil
	}

	if p.check(lexer.TokenIdent) {
		ident := p.advance()
		if p.check(lexer.TokenArrow) {
			p.advance()
			node := ast.NewNode(ast.NodeArrowFunction, "", tok.Line, tok.Column)
			node.Extra["async"] = "true"
			paramsNode := ast.NewNode(ast.NodeParams, "", tok.Line, tok.Column)
			paramsNode.AddChild(ast.NewNode(ast.NodeIdentifier, ident.Literal, ident.Line, ident.Column))
			node.AddChild(paramsNode)
			body, err := p.parseConciseBody()
			if err != nil {
				return nil, err
			}
			bodyNode := ast.NewNode(ast.NodeBody, "", tok.Line, tok.Column)
			bodyNode.AddChild(body)
			node.AddChild(bodyNode)
			return node, nil
		}
	}

	return ast.NewNode(ast.NodeIdentifier, "async", tok.Line, tok.Column), nil
}

func (p *JSParser) parseYieldExpression() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeYield, "", tok.Line, tok.Column)

	if p.check(lexer.TokenStar) {
		p.advance()
		node.Extra["delegate"] = "true"
	}

	if !p.check(lexer.TokenSemicolon) && !p.check(lexer.TokenRBrace) && !p.check(lexer.TokenEOF) {
		val, err := p.parseAssignment()
		if err != nil {
			return nil, err
		}
		node.AddChild(val)
	}

	return node, nil
}
