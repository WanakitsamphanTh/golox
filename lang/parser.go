package lang

import "fmt"

type Parser struct {
	tokens  []Token
	current int
}

func NewParser(tokens []Token) *Parser {
	return &Parser{
		tokens:  tokens,
		current: 0,
	}
}

func (p *Parser) parse() ([]Statement, error) {
	var statements []Statement
	for !p.isAtEnd() {
		stmt, err := p.declaration()
		if err != nil {
			return nil, err
		}
		statements = append(statements, stmt)
	}

	return statements, nil
}

func (p *Parser) ifElse() (Statement, error) {
	_, err := p.consume(LEFT_PAREN, "Expect '(' after 'if'.")
	if err != nil {
		return nil, err
	}

	condition, err := p.expression()
	if err != nil {
		return nil, err
	}
	_, err = p.consume(RIGHT_PAREN, "Expect ')' after condition.")
	if err != nil {
		return nil, err
	}

	var thenBranch Statement
	var elseBranch Statement

	thenBranch, err = p.statement()
	if err != nil {
		return nil, err
	}

	if p.match(ELSE) {
		elseBranch, err = p.statement()
		if err != nil {
			return nil, err
		}
	}

	return &IfStatement{condition, thenBranch, elseBranch}, nil
}

func (p *Parser) declaration() (Statement, error) {
	if p.match(VAR) {
		return p.varDecl()
	}
	if p.match(FUN) {
		return p.fnDecl("function")
	}
	if p.match(CLASS) {
		return p.classDecl()
	}
	return p.statement()
}

func (p *Parser) classDecl() (Statement, error) {
	name, err := p.consume(IDENTIFIER, "Expect class name")
	if err != nil {
		return nil, err
	}

	var super *Variable = nil
	if p.match(COLON) {
		superClass, err := p.consume(IDENTIFIER, "Expect a class name after ':'.")
		if err != nil {
			return nil, err
		}
		super = &Variable{superClass}
	}

	_, err = p.consume(LEFT_BRACE, "Expect left bracket after class name or superclass")
	if err != nil {
		return nil, err
	}
	var methods []*FnDecl
	for !p.check(RIGHT_BRACE) {
		p.consume(FUN, "Expect fun keyword")
		methodDecl, err := p.fnDecl("function")
		if err != nil {
			return nil, err
		}
		method := methodDecl.(*FnDecl)
		methods = append(methods, method)
	}
	_, err = p.consume(RIGHT_BRACE, "Expect right bracket after class definition")
	if err != nil {
		return nil, err
	}
	return &ClassDecl{name, super, methods}, nil
}

func (p *Parser) fnDecl(kind string) (Statement, error) {
	name, err := p.consume(IDENTIFIER, "Expect "+kind+" name.")
	var params []Token
	if err != nil {
		return nil, err
	}

	_, err = p.consume(LEFT_PAREN, "Expected ( after function name")
	if err != nil {
		return nil, err
	}

	if !p.check(RIGHT_PAREN) {
		for {
			param, err := p.consume(IDENTIFIER, "Expect parameter name.")
			if err != nil {
				return nil, err
			}
			params = append(params, param)
			if !p.match(COMMA) {
				break
			}
		}
	}
	_, err = p.consume(RIGHT_PAREN, "Expected ) after function declaration")
	if err != nil {
		return nil, err
	}
	_, err = p.consume(LEFT_BRACE, "Expect '{' before "+kind+" body.")
	if err != nil {
		return nil, err
	}
	body, err := p.newBlock()
	if err != nil {
		p.consume(RIGHT_BRACE, "Expect '}' brace after function body")
		return nil, err
	}

	fnBody := body.(*Block)

	return &FnDecl{name, params, fnBody}, nil
}

func (p *Parser) expression() (Exp, error) {
	return p.assignment()
}

func (p *Parser) varDecl() (Statement, error) {
	name, err := p.consume(IDENTIFIER, "Expected variable name")
	var init Exp
	if p.match(EQUAL) {
		init, err = p.expression()
		if err != nil {
			return nil, err
		}
	}
	_, err = p.consume(SEMICOLON, "Expected ; after variable declaration.")
	return &Var{name, init}, err
}

func (p *Parser) statement() (Statement, error) {
	if p.match(LEFT_BRACE) {
		return p.newBlock()
	}
	if p.match(IF) {
		return p.ifElse()
	}
	if p.match(WHILE) {
		return p.whileLoop()
	}
	if p.match(FOR) {
		return p.forLoop()
	}
	if p.match(RETURN) {
		return p.returnStmt()
	}
	if p.match(SKIP) {
		return p.skipStmt()
	}
	if p.match(BREAK) {
		return p.breakStmt()
	}
	return p.newExpressionStatement()
}

func (p *Parser) skipStmt() (Statement, error) {
	keyword := p.previous()
	_, err := p.consume(SEMICOLON, "Expect ';' after skip statement.")
	return &SkipStmt{keyword}, err
}

func (p *Parser) breakStmt() (Statement, error) {
	keyword := p.previous()
	_, err := p.consume(SEMICOLON, "Expect ';' after break statement.")
	return &BreakStmt{keyword}, err
}

func (p *Parser) returnStmt() (Statement, error) {
	keyword := p.previous()
	var val Exp
	var err error
	if !p.check(SEMICOLON) {
		val, err = p.expression()
	}
	if err != nil {
		return nil, err
	}
	_, err = p.consume(SEMICOLON, "Expect ';' after return value.")
	return &Return{keyword, val}, err
}

func (p *Parser) forLoop() (Statement, error) {
	p.consume(LEFT_PAREN, "Expect '(' after 'for'.")
	var init Statement
	var err error

	if p.match(SEMICOLON) {
		init = nil
	} else if p.match(VAR) {
		init, err = p.varDecl()
	} else {
		init, err = p.newExpressionStatement()
	}

	if err != nil {
		return nil, err
	}

	var cond Exp
	if !p.check(SEMICOLON) {
		cond, err = p.expression()
	}
	if err != nil {
		return nil, err
	}
	p.consume(SEMICOLON, "Expect ';' after loop condition.")

	var increment Exp
	if !p.check(RIGHT_PAREN) {
		increment, err = p.expression()
	}
	if err != nil {
		return nil, err
	}
	p.consume(RIGHT_PAREN, "Expect ')' after condition.")

	body, err := p.statement()
	if err != nil {
		return nil, err
	}

	var incrementStmt Statement
	if increment != nil {
		incrementStmt = NewExpressionStatement(increment)
		body = &Block{[]Statement{body}}
	}

	if cond == nil {
		cond = &LiteralExp{true}
	}

	body = &WhileStatement{cond, body, incrementStmt}

	if init != nil {
		body = &Block{[]Statement{init, body}}
	}

	return body, nil
}

func (p *Parser) whileLoop() (Statement, error) {
	_, err := p.consume(LEFT_PAREN, "Expect '(' after 'while'.")
	if err != nil {
		return nil, err
	}

	cond, err := p.expression()
	if err != nil {
		return nil, err
	}

	_, err = p.consume(RIGHT_PAREN, "Expect ')' after while condition.")
	if err != nil {
		return nil, err
	}
	body, err := p.statement()
	return &WhileStatement{cond, body, nil}, err
}

func (p *Parser) newBlock() (Statement, error) {
	var statements []Statement
	for !p.check(RIGHT_BRACE) && !p.isAtEnd() {
		statement, err := p.declaration()
		if err != nil {
			return nil, err
		}
		statements = append(statements, statement)
	}
	_, err := p.consume(RIGHT_BRACE, "Expect '}' after block.")
	return &Block{statements}, err
}

func (p *Parser) newExpressionStatement() (Statement, error) {
	expr, err := p.expression()
	if err != nil {
		return nil, err
	}
	_, err = p.consume(SEMICOLON, "Expected ; after expression.")
	return NewExpressionStatement(expr), err
}

func (p *Parser) equality() (Exp, error) {
	expr, err := p.comparison()
	if err != nil {
		return nil, err
	}

	for p.match(BANG_EQUAL, EQUAL_EQUAL) {
		op := p.previous()
		right, err := p.comparison()
		if err != nil {
			return nil, err
		}
		expr = &BinaryExp{expr, op, right}
	}

	return expr, nil
}

func (p *Parser) assignment() (Exp, error) {
	expr, err := p.or()
	if err != nil {
		return nil, err
	}
	if p.match(EQUAL) {
		equals := p.previous()
		val, err := p.assignment()
		if err != nil {
			return nil, err
		}
		switch var_expr := expr.(type) {
		case *Variable:
			return &Assignment{var_expr.name, val}, nil
		case *Get:
			return &Set{var_expr.obj, var_expr.name, val}, nil
		default:
			return nil, raiseError(equals, "Invalid assignment target")
		}
	}
	return expr, nil
}

func (p *Parser) comparison() (Exp, error) {
	expr, err := p.term()
	if err != nil {
		return nil, err
	}

	for p.match(GREATER, GREATER_EQUAL, LESS, LESS_EQUAL) {
		op := p.previous()
		right, err := p.term()
		if err != nil {
			return nil, err
		}
		expr = &BinaryExp{expr, op, right}
	}

	return expr, nil
}

func (p *Parser) term() (Exp, error) {
	expr, err := p.factor()
	if err != nil {
		return nil, err
	}

	for p.match(PLUS, MINUS) {
		op := p.previous()
		right, err := p.factor()
		if err != nil {
			return nil, err
		}
		expr = &BinaryExp{expr, op, right}
	}
	return expr, nil
}

func (p *Parser) factor() (Exp, error) {
	expr, err := p.unary()
	if err != nil {
		return nil, err
	}

	for p.match(STAR, SLASH) {
		op := p.previous()
		right, err := p.unary()
		if err != nil {
			return nil, err
		}
		expr = &BinaryExp{expr, op, right}
	}

	return expr, nil
}

func (p *Parser) or() (Exp, error) {
	expr, err := p.and()
	if err != nil {
		return nil, err
	}
	for p.match(OR) {
		op := p.previous()
		right, err := p.and()
		return &LogicalExpression{op, expr, right}, err
	}
	return expr, nil
}

func (p *Parser) and() (Exp, error) {
	expr, err := p.equality()
	if err != nil {
		return nil, err
	}
	for p.match(AND) {
		op := p.previous()
		right, err := p.equality()
		return &LogicalExpression{op, expr, right}, err
	}
	return expr, nil
}

func (p *Parser) unary() (Exp, error) {
	if p.match(BANG, MINUS) {
		op := p.previous()
		right, err := p.unary()
		if err != nil {
			return nil, err
		}
		return &UnaryExp{op, right}, nil
	}
	return p.call()
}

func (p *Parser) call() (Exp, error) {
	expr, err := p.primary()
	if err != nil {
		return nil, err
	}
	for {
		if p.match(LEFT_PAREN) {
			expr, err = p.finishCall(expr)
			if err != nil {
				return nil, err
			}
		} else if p.match(DOT) {
			name, err := p.consume(IDENTIFIER, "Expect field/method name")
			if err != nil {
				return nil, err
			}
			expr = &Get{expr, name}
		} else {
			break
		}
	}
	return expr, nil
}

func (p *Parser) finishCall(callee Exp) (Exp, error) {
	var params []Exp
	if !p.check(RIGHT_PAREN) {
		for {
			if len(params) >= 255 {
				return nil, raiseError(p.peek(), "No more than 255 parameters")
			}
			param, err := p.expression()
			if err != nil {
				return nil, err
			}
			params = append(params, param)
			if !p.match(COMMA) {
				break
			}
		}
	}
	paren, err := p.consume(RIGHT_PAREN, "Expect ')' after arguments.")
	return &FnCall{callee, paren, params}, err
}

func (p *Parser) primary() (Exp, error) {
	if p.match(FALSE) {
		return &LiteralExp{false}, nil
	}
	if p.match(TRUE) {
		return &LiteralExp{true}, nil
	}
	if p.match(NIL) {
		return &LiteralExp{nil}, nil
	}
	if p.match(NUMBER, STRING) {
		return &LiteralExp{p.previous().Literal}, nil
	}
	if p.match(LEFT_PAREN) {
		expr, err := p.expression()
		if err != nil {
			return nil, err
		}
		_, err = p.consume(RIGHT_PAREN, "Expect ')' after expression.")
		if err != nil {
			return nil, err
		}
		return &GroupingExp{expr}, nil
	}
	if p.match(THIS) {
		return &This{p.previous()}, nil
	}
	if p.match(IDENTIFIER) {
		return &Variable{p.previous()}, nil
	}
	if p.match(SUPER) {
		keyword := p.previous()
		if _, err := p.consume(DOT, "Expect dot after `super`"); err != nil {
			return nil, err
		}
		method, err := p.consume(IDENTIFIER, "Expect method name")
		if err != nil {
			return nil, err
		}
		return &Super{keyword, method}, nil
	}
	return nil, raiseError(p.peek(), "Expect expression")
}

func (p *Parser) match(tokenType ...Keyword) bool {
	for _, t := range tokenType {
		if p.check(t) {
			p.advance()
			return true
		}
	}
	return false
}

func (p *Parser) check(tokenType Keyword) bool {
	if p.isAtEnd() {
		return false
	}
	return p.peek().Type == tokenType
}

func (p *Parser) peek() Token {
	return p.tokens[p.current]
}

func (p *Parser) previous() Token {
	return p.tokens[p.current-1]
}

func (p *Parser) advance() Token {
	if !p.isAtEnd() {
		p.current++
	}
	return p.previous()
}

func (p *Parser) isAtEnd() bool {
	return p.tokens[p.current].Type == EOF
}

func (p *Parser) consume(tokenType Keyword, msg string) (Token, error) {
	if p.check(tokenType) {
		return p.advance(), nil
	}
	return p.peek(), raiseError(p.peek(), msg) // ?
}

func raiseError(token Token, msg string) error {
	msg = fmt.Sprintf("%v : %v", token.Lexeme, msg)
	return &SyntaxError{token.Line, msg}
}
