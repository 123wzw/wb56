package python

import (
	"fmt"
	"strings"

	"astview/internal/ast"
	"astview/internal/lexer"
)

type PyParser struct {
	tokens []lexer.Token
	pos    int
}

func NewPyParser(tokens []lexer.Token) *PyParser {
	return &PyParser{
		tokens: tokens,
		pos:    0,
	}
}

func (p *PyParser) current() lexer.Token {
	if p.pos >= len(p.tokens) {
		return lexer.NewToken(lexer.TokenEOF, "", 0, 0)
	}
	return p.tokens[p.pos]
}

func (p *PyParser) peek(offset int) lexer.Token {
	pos := p.pos + offset
	if pos >= len(p.tokens) {
		return lexer.NewToken(lexer.TokenEOF, "", 0, 0)
	}
	return p.tokens[pos]
}

func (p *PyParser) advance() lexer.Token {
	tok := p.current()
	p.pos++
	return tok
}

func (p *PyParser) expect(typ lexer.TokenType) (lexer.Token, error) {
	tok := p.current()
	if tok.Type != typ {
		return tok, fmt.Errorf("expected %s, got %s at line %d", typ, tok.Type, tok.Line)
	}
	p.advance()
	return tok, nil
}

func (p *PyParser) check(typ lexer.TokenType) bool {
	return p.current().Type == typ
}

func (p *PyParser) checkTypes(types ...lexer.TokenType) bool {
	for _, t := range types {
		if p.current().Type == t {
			return true
		}
	}
	return false
}

func (p *PyParser) skipNewlines() {
	for p.check(lexer.TokenNewline) {
		p.advance()
	}
}

func (p *PyParser) Parse() (*ast.Node, error) {
	program := ast.NewNode(ast.NodeProgram, "", p.current().Line, p.current().Column)

	p.skipNewlines()

	for !p.check(lexer.TokenEOF) {
		stmt, err := p.parseStatement()
		if err != nil {
			return nil, err
		}
		if stmt != nil {
			program.AddChild(stmt)
		}
		p.skipNewlines()
	}

	return program, nil
}

func (p *PyParser) parseStatement() (*ast.Node, error) {
	if p.check(lexer.TokenComment) {
		return p.parseComment(), nil
	}

	if p.check(lexer.TokenImport) {
		return p.parseImport()
	}

	if p.check(lexer.TokenFrom) {
		return p.parseFromImport()
	}

	if p.check(lexer.TokenDef) {
		return p.parseFunctionDef()
	}

	if p.check(lexer.TokenClass) {
		return p.parseClassDef()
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

	if p.check(lexer.TokenReturn) {
		return p.parseReturnStatement()
	}

	if p.check(lexer.TokenTry) {
		return p.parseTryStatement()
	}

	if p.check(lexer.TokenWith) {
		return p.parseWithStatement()
	}

	if p.check(lexer.TokenPass) {
		tok := p.advance()
		return ast.NewNode("PassStatement", "", tok.Line, tok.Column), nil
	}

	if p.check(lexer.TokenBreak) {
		tok := p.advance()
		return ast.NewNode("BreakStatement", "", tok.Line, tok.Column), nil
	}

	if p.check(lexer.TokenContinue) {
		tok := p.advance()
		return ast.NewNode("ContinueStatement", "", tok.Line, tok.Column), nil
	}

	if p.check(lexer.TokenRaise) {
		return p.parseRaiseStatement()
	}

	if p.check(lexer.TokenAt) {
		return p.parseDecorator()
	}

	if p.check(lexer.TokenGlobal) || p.check(lexer.TokenNonlocal) {
		tok := p.advance()
		node := ast.NewNode(ast.NodeVariableDecl, tok.Literal, tok.Line, tok.Column)
		for p.check(lexer.TokenIdent) {
			ident := p.advance()
			node.AddChild(ast.NewNode(ast.NodeIdentifier, ident.Literal, ident.Line, ident.Column))
			if p.check(lexer.TokenComma) {
				p.advance()
			}
		}
		return node, nil
	}

	return p.parseExpressionStatement()
}

func (p *PyParser) parseComment() *ast.Node {
	tok := p.advance()
	commentText := strings.TrimSpace(strings.TrimPrefix(tok.Literal, "#"))
	node := ast.NewNode(ast.NodeComment, commentText, tok.Line, tok.Column)
	return node
}

func (p *PyParser) parseImport() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeImport, "", tok.Line, tok.Column)

	for {
		modulePath := ""
		first := true
		for {
			ident, err := p.expect(lexer.TokenIdent)
			if err != nil {
				return nil, err
			}
			if !first {
				modulePath += "."
			}
			modulePath += ident.Literal
			first = false
			if p.check(lexer.TokenDot) && p.peek(1).Type == lexer.TokenIdent {
				p.advance()
			} else {
				break
			}
		}

		moduleNode := ast.NewNode(ast.NodeIdentifier, modulePath, tok.Line, tok.Column)

		if p.check(lexer.TokenAs) {
			p.advance()
			alias, err := p.expect(lexer.TokenIdent)
			if err != nil {
				return nil, err
			}
			aliasNode := ast.NewNode(ast.NodeIdentifier, alias.Literal, alias.Line, alias.Column)
			moduleNode.AddChild(aliasNode)
		}

		node.AddChild(moduleNode)

		if p.check(lexer.TokenComma) {
			p.advance()
		} else {
			break
		}
	}

	return node, nil
}

func (p *PyParser) parseFromImport() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeImport, "from", tok.Line, tok.Column)

	modulePath := ""
	first := true
	for {
		if p.check(lexer.TokenDot) {
			p.advance()
			modulePath += "."
			continue
		}
		ident, err := p.expect(lexer.TokenIdent)
		if err != nil {
			return nil, err
		}
		if !first && modulePath != "" && !strings.HasSuffix(modulePath, ".") {
			modulePath += "."
		}
		modulePath += ident.Literal
		first = false
		if p.check(lexer.TokenDot) && p.peek(1).Type == lexer.TokenIdent {
			p.advance()
		} else {
			break
		}
	}

	fromNode := ast.NewNode("Module", modulePath, tok.Line, tok.Column)
	node.AddChild(fromNode)

	_, err := p.expect(lexer.TokenImport)
	if err != nil {
		return nil, err
	}

	if p.check(lexer.TokenStar) {
		star := p.advance()
		node.AddChild(ast.NewNode(ast.NodeIdentifier, "*", star.Line, star.Column))
		return node, nil
	}

	if p.check(lexer.TokenLParen) {
		p.advance()
	}

	for {
		ident, err := p.expect(lexer.TokenIdent)
		if err != nil {
			return nil, err
		}
		nameNode := ast.NewNode(ast.NodeIdentifier, ident.Literal, ident.Line, ident.Column)

		if p.check(lexer.TokenAs) {
			p.advance()
			alias, err := p.expect(lexer.TokenIdent)
			if err != nil {
				return nil, err
			}
			aliasNode := ast.NewNode(ast.NodeIdentifier, alias.Literal, alias.Line, alias.Column)
			nameNode.AddChild(aliasNode)
		}

		node.AddChild(nameNode)

		if p.check(lexer.TokenComma) {
			p.advance()
			if p.check(lexer.TokenNewline) || p.check(lexer.TokenRParen) {
				continue
			}
		} else {
			break
		}
	}

	if p.check(lexer.TokenRParen) {
		p.advance()
	}

	return node, nil
}

func (p *PyParser) parseFunctionDef() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeFunction, "", tok.Line, tok.Column)

	if p.check(lexer.TokenAsync) && p.peek(1).Type == lexer.TokenDef {
		p.advance()
		tok = p.advance()
		node = ast.NewNode(ast.NodeFunction, "async", tok.Line, tok.Column)
		node.Extra["async"] = "true"
	}

	name, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return nil, err
	}
	node.Value = name.Literal
	node.AddChild(ast.NewNode(ast.NodeName, name.Literal, name.Line, name.Column))

	_, err = p.expect(lexer.TokenLParen)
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

	_, err = p.expect(lexer.TokenRParen)
	if err != nil {
		return nil, err
	}

	if p.check(lexer.TokenArrow) {
		p.advance()
		returnExpr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		returnTypeNode := ast.NewNode("ReturnType", "", tok.Line, tok.Column)
		returnTypeNode.AddChild(returnExpr)
		node.AddChild(returnTypeNode)
	}

	node.AddChild(paramsNode)

	_, err = p.expect(lexer.TokenColon)
	if err != nil {
		return nil, err
	}

	body, err := p.parseSuite()
	if err != nil {
		return nil, err
	}
	bodyNode := ast.NewNode(ast.NodeBody, "", tok.Line, tok.Column)
	for _, stmt := range body {
		bodyNode.AddChild(stmt)
	}
	node.AddChild(bodyNode)

	return node, nil
}

func (p *PyParser) parseParameter() (*ast.Node, error) {
	tok := p.current()

	if p.check(lexer.TokenStar) && p.peek(1).Type != lexer.TokenIdent {
		p.advance()
		return ast.NewNode(ast.NodeIdentifier, "*args", tok.Line, tok.Column), nil
	}

	if p.check(lexer.TokenPower) {
		p.advance()
		ident, err := p.expect(lexer.TokenIdent)
		if err != nil {
			return nil, err
		}
		node := ast.NewNode(ast.NodeIdentifier, "**"+ident.Literal, ident.Line, ident.Column)
		return node, nil
	}

	ident, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return nil, err
	}

	node := ast.NewNode(ast.NodeIdentifier, ident.Literal, ident.Line, ident.Column)

	if p.check(lexer.TokenColon) {
		p.advance()
		typeExpr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		typeNode := ast.NewNode("TypeAnnotation", "", ident.Line, ident.Column)
		typeNode.AddChild(typeExpr)
		node.AddChild(typeNode)
	}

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

func (p *PyParser) parseClassDef() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeClass, "", tok.Line, tok.Column)

	name, err := p.expect(lexer.TokenIdent)
	if err != nil {
		return nil, err
	}
	node.Value = name.Literal

	if p.check(lexer.TokenLParen) {
		p.advance()
		basesNode := ast.NewNode("Bases", "", tok.Line, tok.Column)

		for !p.check(lexer.TokenRParen) {
			base, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			basesNode.AddChild(base)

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
		node.AddChild(basesNode)
	}

	_, err := p.expect(lexer.TokenColon)
	if err != nil {
		return nil, err
	}

	body, err := p.parseSuite()
	if err != nil {
		return nil, err
	}
	bodyNode := ast.NewNode(ast.NodeBody, "", tok.Line, tok.Column)
	for _, stmt := range body {
		bodyNode.AddChild(stmt)
	}
	node.AddChild(bodyNode)

	return node, nil
}

func (p *PyParser) parseSuite() ([]*ast.Node, error) {
	statements := make([]*ast.Node, 0)

	if p.check(lexer.TokenNewline) {
		p.advance()
		if p.check(lexer.TokenIndent) {
			p.advance()
			for !p.check(lexer.TokenDedent) && !p.check(lexer.TokenEOF) {
				if p.check(lexer.TokenNewline) {
					p.advance()
					continue
				}
				stmt, err := p.parseStatement()
				if err != nil {
					return nil, err
				}
				if stmt != nil {
					statements = append(statements, stmt)
				}
			}
			if p.check(lexer.TokenDedent) {
				p.advance()
			}
		}
	} else {
		stmt, err := p.parseStatement()
		if err != nil {
			return nil, err
		}
		if stmt != nil {
			statements = append(statements, stmt)
		}
	}

	return statements, nil
}

func (p *PyParser) parseIfStatement() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeIf, "", tok.Line, tok.Column)

	cond, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	condNode := ast.NewNode(ast.NodeTest, "", tok.Line, tok.Column)
	condNode.AddChild(cond)
	node.AddChild(condNode)

	_, err = p.expect(lexer.TokenColon)
	if err != nil {
		return nil, err
	}

	body, err := p.parseSuite()
	if err != nil {
		return nil, err
	}
	bodyNode := ast.NewNode(ast.NodeConsequence, "", tok.Line, tok.Column)
	for _, stmt := range body {
		bodyNode.AddChild(stmt)
	}
	node.AddChild(bodyNode)

	if p.check(lexer.TokenElif) {
		elifNode, err := p.parseIfStatement()
		if err != nil {
			return nil, err
		}
		altNode := ast.NewNode(ast.NodeAlternative, "", tok.Line, tok.Column)
		altNode.AddChild(elifNode)
		node.AddChild(altNode)
	} else if p.check(lexer.TokenElse) {
		p.advance()
		_, err := p.expect(lexer.TokenColon)
		if err != nil {
			return nil, err
		}

		elseBody, err := p.parseSuite()
		if err != nil {
			return nil, err
		}
		altNode := ast.NewNode(ast.NodeAlternative, "", tok.Line, tok.Column)
		for _, stmt := range elseBody {
			altNode.AddChild(stmt)
		}
		node.AddChild(altNode)
	}

	return node, nil
}

func (p *PyParser) parseForStatement() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeFor, "", tok.Line, tok.Column)

	target, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	targetNode := ast.NewNode(ast.NodeLeft, "", tok.Line, tok.Column)
	targetNode.AddChild(target)
	node.AddChild(targetNode)

	_, err = p.expect(lexer.TokenIn)
	if err != nil {
		return nil, err
	}

	iter, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	iterNode := ast.NewNode(ast.NodeRight, "", tok.Line, tok.Column)
	iterNode.AddChild(iter)
	node.AddChild(iterNode)

	_, err = p.expect(lexer.TokenColon)
	if err != nil {
		return nil, err
	}

	body, err := p.parseSuite()
	if err != nil {
		return nil, err
	}
	bodyNode := ast.NewNode(ast.NodeBody, "", tok.Line, tok.Column)
	for _, stmt := range body {
		bodyNode.AddChild(stmt)
	}
	node.AddChild(bodyNode)

	return node, nil
}

func (p *PyParser) parseWhileStatement() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeWhile, "", tok.Line, tok.Column)

	cond, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	condNode := ast.NewNode(ast.NodeTest, "", tok.Line, tok.Column)
	condNode.AddChild(cond)
	node.AddChild(condNode)

	_, err = p.expect(lexer.TokenColon)
	if err != nil {
		return nil, err
	}

	body, err := p.parseSuite()
	if err != nil {
		return nil, err
	}
	bodyNode := ast.NewNode(ast.NodeBody, "", tok.Line, tok.Column)
	for _, stmt := range body {
		bodyNode.AddChild(stmt)
	}
	node.AddChild(bodyNode)

	return node, nil
}

func (p *PyParser) parseReturnStatement() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeReturn, "", tok.Line, tok.Column)

	if !p.check(lexer.TokenNewline) && !p.check(lexer.TokenDedent) && !p.check(lexer.TokenEOF) && !p.check(lexer.TokenSemicolon) {
		val, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		node.AddChild(val)
	}

	return node, nil
}

func (p *PyParser) parseTryStatement() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeTry, "", tok.Line, tok.Column)

	_, err := p.expect(lexer.TokenColon)
	if err != nil {
		return nil, err
	}

	tryBody, err := p.parseSuite()
	if err != nil {
		return nil, err
	}
	tryNode := ast.NewNode(ast.NodeBody, "", tok.Line, tok.Column)
	for _, stmt := range tryBody {
		tryNode.AddChild(stmt)
	}
	node.AddChild(tryNode)

	for p.check(lexer.TokenExcept) {
		catchNode, err := p.parseExceptClause()
		if err != nil {
			return nil, err
		}
		node.AddChild(catchNode)
	}

	if p.check(lexer.TokenFinallyPy) {
		p.advance()
		_, err := p.expect(lexer.TokenColon)
		if err != nil {
			return nil, err
		}
		finallyBody, err := p.parseSuite()
		if err != nil {
			return nil, err
		}
		finallyNode := ast.NewNode("Finally", "", tok.Line, tok.Column)
		for _, stmt := range finallyBody {
			finallyNode.AddChild(stmt)
		}
		node.AddChild(finallyNode)
	}

	return node, nil
}

func (p *PyParser) parseExceptClause() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeCatch, "", tok.Line, tok.Column)

	if p.check(lexer.TokenIdent) {
		excType, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		node.AddChild(excType)

		if p.check(lexer.TokenAs) {
			p.advance()
			name, err := p.expect(lexer.TokenIdent)
			if err != nil {
				return nil, err
			}
			node.AddChild(ast.NewNode(ast.NodeIdentifier, name.Literal, name.Line, name.Column))
		}
	}

	_, err := p.expect(lexer.TokenColon)
	if err != nil {
		return nil, err
	}

	body, err := p.parseSuite()
	if err != nil {
		return nil, err
	}
	for _, stmt := range body {
		node.AddChild(stmt)
	}

	return node, nil
}

func (p *PyParser) parseWithStatement() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode("WithStatement", "", tok.Line, tok.Column)

	item, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	itemNode := ast.NewNode("ContextExpr", "", tok.Line, tok.Column)
	itemNode.AddChild(item)
	node.AddChild(itemNode)

	if p.check(lexer.TokenAs) {
		p.advance()
		target, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		targetNode := ast.NewNode("ContextVar", "", tok.Line, tok.Column)
		targetNode.AddChild(target)
		node.AddChild(targetNode)
	}

	_, err = p.expect(lexer.TokenColon)
	if err != nil {
		return nil, err
	}

	body, err := p.parseSuite()
	if err != nil {
		return nil, err
	}
	bodyNode := ast.NewNode(ast.NodeBody, "", tok.Line, tok.Column)
	for _, stmt := range body {
		bodyNode.AddChild(stmt)
	}
	node.AddChild(bodyNode)

	return node, nil
}

func (p *PyParser) parseRaiseStatement() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeThrow, "", tok.Line, tok.Column)

	if !p.check(lexer.TokenNewline) && !p.check(lexer.TokenDedent) && !p.check(lexer.TokenEOF) {
		exc, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		node.AddChild(exc)
	}

	return node, nil
}

func (p *PyParser) parseDecorator() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeDecorator, "", tok.Line, tok.Column)

	expr, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	node.Value = expr.Value
	node.AddChild(expr)

	p.skipNewlines()

	if p.check(lexer.TokenDef) || (p.check(lexer.TokenAsync) && p.peek(1).Type == lexer.TokenDef) || p.check(lexer.TokenClass) {
		decorated, err := p.parseStatement()
		if err != nil {
			return nil, err
		}
		if decorated != nil {
			decorated.PrependChild(node)
		}
		return decorated, nil
	}

	return node, nil
}

func (p *PyParser) parseExpressionStatement() (*ast.Node, error) {
	expr, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if p.check(lexer.TokenAssign) {
		assignTok := p.advance()
		node := ast.NewNode(ast.NodeAssign, "=", assignTok.Line, assignTok.Column)
		node.AddChild(expr)

		right, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		node.AddChild(right)
		return node, nil
	}

	if p.checkTypes(lexer.TokenPlusAssign, lexer.TokenMinusAssign, lexer.TokenStarAssign,
		lexer.TokenSlashAssign, lexer.TokenPercentAssign) {
		assignTok := p.advance()
		node := ast.NewNode(ast.NodeAssign, assignTok.Literal, assignTok.Line, assignTok.Column)
		node.AddChild(expr)

		right, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		node.AddChild(right)
		return node, nil
	}

	exprStmt := ast.NewNode(ast.NodeExpression, "", expr.Line, expr.Column)
	exprStmt.AddChild(expr)
	return exprStmt, nil
}

func (p *PyParser) parseExpression() (*ast.Node, error) {
	return p.parseOr()
}

func (p *PyParser) parseOr() (*ast.Node, error) {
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

func (p *PyParser) parseAnd() (*ast.Node, error) {
	left, err := p.parseNot()
	if err != nil {
		return nil, err
	}

	for p.check(lexer.TokenAnd) {
		op := p.advance()
		right, err := p.parseNot()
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

func (p *PyParser) parseNot() (*ast.Node, error) {
	if p.check(lexer.TokenNot) {
		op := p.advance()
		right, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		node := ast.NewNode(ast.NodeUnaryExpr, op.Literal, op.Line, op.Column)
		node.AddChild(right)
		return node, nil
	}
	return p.parseComparison()
}

func (p *PyParser) parseComparison() (*ast.Node, error) {
	left, err := p.parseBitOr()
	if err != nil {
		return nil, err
	}

	compOps := []lexer.TokenType{
		lexer.TokenEq, lexer.TokenNotEq, lexer.TokenLt, lexer.TokenGt,
		lexer.TokenLte, lexer.TokenGte, lexer.TokenIn, lexer.TokenNotIn,
		lexer.TokenIs, lexer.TokenIsNot,
	}

	for p.checkTypes(compOps...) {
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

func (p *PyParser) parseBitOr() (*ast.Node, error) {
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

func (p *PyParser) parseBitXor() (*ast.Node, error) {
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

func (p *PyParser) parseBitAnd() (*ast.Node, error) {
	left, err := p.parseShift()
	if err != nil {
		return nil, err
	}

	for p.check(lexer.TokenBitAnd) {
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

func (p *PyParser) parseShift() (*ast.Node, error) {
	left, err := p.parseArithmetic()
	if err != nil {
		return nil, err
	}

	for p.checkTypes(lexer.TokenLShift, lexer.TokenRShift) {
		op := p.advance()
		right, err := p.parseArithmetic()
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

func (p *PyParser) parseArithmetic() (*ast.Node, error) {
	left, err := p.parseTerm()
	if err != nil {
		return nil, err
	}

	for p.checkTypes(lexer.TokenPlus, lexer.TokenMinus) {
		op := p.advance()
		right, err := p.parseTerm()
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

func (p *PyParser) parseTerm() (*ast.Node, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}

	for p.checkTypes(lexer.TokenStar, lexer.TokenSlash, lexer.TokenPercent, lexer.TokenFloorDiv) {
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

func (p *PyParser) parseUnary() (*ast.Node, error) {
	if p.checkTypes(lexer.TokenPlus, lexer.TokenMinus, lexer.TokenBitNot) {
		op := p.advance()
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		node := ast.NewNode(ast.NodeUnaryExpr, op.Literal, op.Line, op.Column)
		node.AddChild(right)
		return node, nil
	}
	return p.parsePower()
}

func (p *PyParser) parsePower() (*ast.Node, error) {
	base, err := p.parsePostfix()
	if err != nil {
		return nil, err
	}

	if p.check(lexer.TokenPower) {
		op := p.advance()
		exp, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		node := ast.NewNode(ast.NodeBinaryExpr, op.Literal, op.Line, op.Column)
		node.AddChild(base)
		node.AddChild(exp)
		return node, nil
	}

	return base, nil
}

func (p *PyParser) parsePostfix() (*ast.Node, error) {
	left, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}

	for {
		if p.check(lexer.TokenDot) {
			p.advance()
			member, err := p.expect(lexer.TokenIdent)
			if err != nil {
				return nil, err
			}
			node := ast.NewNode(ast.NodeMember, "", member.Line, member.Column)
			node.AddChild(left)
			node.AddChild(ast.NewNode(ast.NodeIdentifier, member.Literal, member.Line, member.Column))
			left = node
		} else if p.check(lexer.TokenLParen) {
			call, err := p.parseCall(left)
			if err != nil {
				return nil, err
			}
			left = call
		} else if p.check(lexer.TokenLBracket) {
			subscript, err := p.parseSubscript(left)
			if err != nil {
				return nil, err
			}
			left = subscript
		} else {
			break
		}
	}

	return left, nil
}

func (p *PyParser) parseCall(callee *ast.Node) (*ast.Node, error) {
	p.advance()

	node := ast.NewNode(ast.NodeCallExpr, "", callee.Line, callee.Column)
	node.AddChild(callee)

	argsNode := ast.NewNode(ast.NodeArguments, "", callee.Line, callee.Column)

	for !p.check(lexer.TokenRParen) {
		arg, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		argsNode.AddChild(arg)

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

func (p *PyParser) parseSubscript(left *ast.Node) (*ast.Node, error) {
	p.advance()

	node := ast.NewNode("Subscript", "", left.Line, left.Column)
	node.AddChild(left)

	index, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	node.AddChild(index)

	_, err = p.expect(lexer.TokenRBracket)
	if err != nil {
		return nil, err
	}

	return node, nil
}

func (p *PyParser) parsePrimary() (*ast.Node, error) {
	tok := p.current()

	switch tok.Type {
	case lexer.TokenIdent:
		return p.parseIdentifierOrLambda()
	case lexer.TokenNumber:
		p.advance()
		return ast.NewNode(ast.NodeNumber, tok.Literal, tok.Line, tok.Column), nil
	case lexer.TokenString:
		p.advance()
		return ast.NewNode(ast.NodeString, tok.Literal, tok.Line, tok.Column), nil
	case lexer.TokenMultiString:
		p.advance()
		return ast.NewNode(ast.NodeMultiString, tok.Literal, tok.Line, tok.Column), nil
	case lexer.TokenTrue, lexer.TokenFalse:
		p.advance()
		return ast.NewNode(ast.NodeBoolean, tok.Literal, tok.Line, tok.Column), nil
	case lexer.TokenNone:
		p.advance()
		return ast.NewNode(ast.NodeNull, "None", tok.Line, tok.Column), nil
	case lexer.TokenLParen:
		return p.parseParenthesizedOrTuple()
	case lexer.TokenLBracket:
		return p.parseList()
	case lexer.TokenLBrace:
		return p.parseDictOrSet()
	case lexer.TokenLambda:
		return p.parseLambda()
	case lexer.TokenAwait:
		p.advance()
		expr, err := p.parsePrimary()
		if err != nil {
			return nil, err
		}
		node := ast.NewNode(ast.NodeAwait, "", tok.Line, tok.Column)
		node.AddChild(expr)
		return node, nil
	case lexer.TokenYield:
		p.advance()
		node := ast.NewNode(ast.NodeYield, "", tok.Line, tok.Column)
		if !p.check(lexer.TokenNewline) && !p.check(lexer.TokenDedent) && !p.check(lexer.TokenEOF) {
			expr, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			node.AddChild(expr)
		}
		return node, nil
	default:
		return nil, fmt.Errorf("unexpected token %s at line %d", tok.Type, tok.Line)
	}
}

func (p *PyParser) parseIdentifierOrLambda() (*ast.Node, error) {
	tok := p.current()
	p.advance()
	return ast.NewNode(ast.NodeIdentifier, tok.Literal, tok.Line, tok.Column), nil
}

func (p *PyParser) parseParenthesizedOrTuple() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeExpression, "", tok.Line, tok.Column)

	if p.check(lexer.TokenRParen) {
		p.advance()
		return ast.NewNode(ast.NodeArray, "()", tok.Line, tok.Column), nil
	}

	expr, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if p.check(lexer.TokenComma) {
		p.advance()
		tupleNode := ast.NewNode(ast.NodeArray, "", tok.Line, tok.Column)
		tupleNode.AddChild(expr)
		for !p.check(lexer.TokenRParen) {
			item, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			tupleNode.AddChild(item)
			if p.check(lexer.TokenComma) {
				p.advance()
			} else {
				break
			}
		}
		_, err = p.expect(lexer.TokenRParen)
		if err != nil {
			return nil, err
		}
		return tupleNode, nil
	}

	_, err = p.expect(lexer.TokenRParen)
	if err != nil {
		return nil, err
	}

	return expr, nil
}

func (p *PyParser) parseList() (*ast.Node, error) {
	tok := p.advance()

	if p.check(lexer.TokenRBracket) {
		p.advance()
		return ast.NewNode(ast.NodeArray, "[]", tok.Line, tok.Column), nil
	}

	firstExpr, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if p.check(lexer.TokenFor) {
		return p.parseListComprehension(firstExpr, tok)
	}

	node := ast.NewNode(ast.NodeArray, "", tok.Line, tok.Column)
	node.AddChild(firstExpr)

	for p.check(lexer.TokenComma) {
		p.advance()
		if p.check(lexer.TokenRBracket) {
			break
		}
		item, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		node.AddChild(item)
	}

	_, err = p.expect(lexer.TokenRBracket)
	if err != nil {
		return nil, err
	}

	return node, nil
}

func (p *PyParser) parseListComprehension(first *ast.Node, startTok lexer.Token) (*ast.Node, error) {
	node := ast.NewNode(ast.NodeListComp, "", startTok.Line, startTok.Column)
	exprNode := ast.NewNode(ast.NodeExpression, "", startTok.Line, startTok.Column)
	exprNode.AddChild(first)
	node.AddChild(exprNode)

	for p.check(lexer.TokenFor) {
		p.advance()
		forNode := ast.NewNode(ast.NodeFor, "", startTok.Line, startTok.Column)

		target, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		leftNode := ast.NewNode(ast.NodeLeft, "", startTok.Line, startTok.Column)
		leftNode.AddChild(target)
		forNode.AddChild(leftNode)

		_, err = p.expect(lexer.TokenIn)
		if err != nil {
			return nil, err
		}

		iterable, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		rightNode := ast.NewNode(ast.NodeRight, "", startTok.Line, startTok.Column)
		rightNode.AddChild(iterable)
		forNode.AddChild(rightNode)

		node.AddChild(forNode)
	}

	for p.check(lexer.TokenIf) {
		p.advance()
		cond, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		ifNode := ast.NewNode(ast.NodeIf, "", startTok.Line, startTok.Column)
		testNode := ast.NewNode(ast.NodeTest, "", startTok.Line, startTok.Column)
		testNode.AddChild(cond)
		ifNode.AddChild(testNode)
		node.AddChild(ifNode)
	}

	_, err := p.expect(lexer.TokenRBracket)
	if err != nil {
		return nil, err
	}

	return node, nil
}

func (p *PyParser) parseDictOrSet() (*ast.Node, error) {
	tok := p.advance()

	if p.check(lexer.TokenRBrace) {
		p.advance()
		return ast.NewNode(ast.NodeObject, "{}", tok.Line, tok.Column), nil
	}

	firstExpr, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if p.check(lexer.TokenColon) {
		return p.parseDict(firstExpr, tok)
	}

	node := ast.NewNode(ast.NodeObject, "", tok.Line, tok.Column)
	setNode := ast.NewNode("SetExpression", "", tok.Line, tok.Column)
	setNode.AddChild(firstExpr)

	for p.check(lexer.TokenComma) {
		p.advance()
		if p.check(lexer.TokenRBrace) {
			break
		}
		item, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		setNode.AddChild(item)
	}

	_, err = p.expect(lexer.TokenRBrace)
	if err != nil {
		return nil, err
	}

	_ = node
	return setNode, nil
}

func (p *PyParser) parseDict(firstKey *ast.Node, startTok lexer.Token) (*ast.Node, error) {
	node := ast.NewNode(ast.NodeObject, "", startTok.Line, startTok.Column)

	p.advance()

	firstValue, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	propNode := ast.NewNode(ast.NodeProperty, "", startTok.Line, startTok.Column)
	keyNode := ast.NewNode(ast.NodeKey, "", startTok.Line, startTok.Column)
	keyNode.AddChild(firstKey)
	valNode := ast.NewNode(ast.NodeValue, "", startTok.Line, startTok.Column)
	valNode.AddChild(firstValue)
	propNode.AddChild(keyNode)
	propNode.AddChild(valNode)
	node.AddChild(propNode)

	for p.check(lexer.TokenComma) {
		p.advance()
		if p.check(lexer.TokenRBrace) {
			break
		}

		key, err := p.parseExpression()
		if err != nil {
			return nil, err
		}

		_, err = p.expect(lexer.TokenColon)
		if err != nil {
			return nil, err
		}

		val, err := p.parseExpression()
		if err != nil {
			return nil, err
		}

		prop := ast.NewNode(ast.NodeProperty, "", startTok.Line, startTok.Column)
		kNode := ast.NewNode(ast.NodeKey, "", startTok.Line, startTok.Column)
		kNode.AddChild(key)
		vNode := ast.NewNode(ast.NodeValue, "", startTok.Line, startTok.Column)
		vNode.AddChild(val)
		prop.AddChild(kNode)
		prop.AddChild(vNode)
		node.AddChild(prop)
	}

	_, err = p.expect(lexer.TokenRBrace)
	if err != nil {
		return nil, err
	}

	return node, nil
}

func (p *PyParser) parseLambda() (*ast.Node, error) {
	tok := p.advance()
	node := ast.NewNode(ast.NodeLambda, "", tok.Line, tok.Column)

	paramsNode := ast.NewNode(ast.NodeParams, "", tok.Line, tok.Column)
	for !p.check(lexer.TokenColon) {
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

	_, err := p.expect(lexer.TokenColon)
	if err != nil {
		return nil, err
	}

	body, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	bodyNode := ast.NewNode(ast.NodeBody, "", tok.Line, tok.Column)
	bodyNode.AddChild(body)
	node.AddChild(bodyNode)

	return node, nil
}
