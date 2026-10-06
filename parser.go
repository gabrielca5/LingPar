package main

type Parser struct {
	lexer *Lexer
}

// parseFactor agora monta e retorna o Node correspondente ao diagrama FACTOR.
// Trata os unários (+ / -), que têm a menor precedência deste nível.
func (p *Parser) parseFactor() Node {
	switch p.lexer.next.Type {

	case "PLUS":
		p.lexer.selectNext()
		return NewUnOp("PLUS", p.parseFactor())

	case "MINUS":
		p.lexer.selectNext()
		return NewUnOp("MINUS", p.parseFactor())
	case "NOT":
		p.lexer.selectNext()
		return NewUnOp("NOT", p.parseFactor())

	default:
		return p.parsePrimary()
	}
}

// parsePrimary trata o nível de maior precedência: parênteses, valores
// INT e agora também identificadores (variáveis).
func (p *Parser) parsePrimary() Node {
	switch p.lexer.next.Type {

	case "OPEN_PAR":
		p.lexer.selectNext()
		node := p.parseBExpr()
		if p.lexer.next.Type != "CLOSE_PAR" {
			panic("[Parser] Expected closing par")
		}
		p.lexer.selectNext()
		return node

	case "INT":
		node := NewIntVal(p.lexer.next.Value.(int))
		p.lexer.selectNext()
		return node // Caso "Base" -> Início e parada

	case "IDEN":
		node := NewIdentifier(p.lexer.next.Value.(string))
		p.lexer.selectNext()
		return node

	case "IF":
		return p.parseIfExpr()

	case "SCAN":
		p.lexer.selectNext()
		if p.lexer.next.Type != "OPEN_PAR" {
			panic("[Parser] Expected '(' after Scanln")
		}
		p.lexer.selectNext()
		if p.lexer.next.Type != "CLOSE_PAR" {
			panic("[Parser] Expected ')' to close Scanln")
		}
		p.lexer.selectNext()
		return NewScan()

	default:
		panic("[Parser] Expected factor, got " + p.lexer.next.Type)
	}
}

// parseIfExpr trata o "if" em posição de expressão. Cada ramo contém uma
// expressão (não um bloco de statements) e os dois são obrigatórios, porque
// o nó precisa devolver um valor.
// IFEXPR = "if", BEXPRESSION, "{", BEXPRESSION, "}", "else", "{", BEXPRESSION, "}" ;
func (p *Parser) parseIfExpr() Node {
	p.lexer.selectNext()

	condition := p.parseBExpr()
	thenValue := p.parseBracedExpr()

	if p.lexer.next.Type != "ELSE" {
		panic("[Parser] Expected 'else' in if expression")
	}
	p.lexer.selectNext()

	elseValue := p.parseBracedExpr()
	return NewIfExpr(condition, thenValue, elseValue)
}

// parseBracedExpr lê "{ EXPRESSAO }" na mesma linha, usado pelos ramos do
// if-expressão.
func (p *Parser) parseBracedExpr() Node {
	if p.lexer.next.Type != "OPEN_BRACE" {
		panic("[Parser] Expected '{' in if expression")
	}
	p.lexer.selectNext()

	value := p.parseBExpr()

	if p.lexer.next.Type != "CLOSE_BRACE" {
		panic("[Parser] Expected '}' in if expression")
	}
	p.lexer.selectNext()

	return value
}

// parseTerm agora monta e retorna o Node correspondente ao diagrama TERM.
func (p *Parser) parseTerm() Node {
	result := p.parseFactor()

	for p.lexer.next.Type == "MULT" || p.lexer.next.Type == "DIV" {
		operator := p.lexer.next.Type
		p.lexer.selectNext()
		right := p.parseFactor()
		result = NewBinOp(operator, result, right)
	}

	return result
}

// parseExpression agora monta e retorna o Node correspondente ao diagrama EXPRESSION.
func (p *Parser) parseExpression() Node {
	result := p.parseTerm()

	for p.lexer.next.Type == "PLUS" || p.lexer.next.Type == "MINUS" || p.lexer.next.Type == "XOR" {
		operator := p.lexer.next.Type
		p.lexer.selectNext()
		right := p.parseTerm()
		result = NewBinOp(operator, result, right)
	}

	return result
}

// BEXPR = (BTERM | or );
func (p *Parser) parseBExpr() Node {
	result := p.parseBTerm()
	for p.lexer.next.Type == "OR" {
		operator := p.lexer.next.Type
		p.lexer.selectNext()
		right := p.parseBTerm()
		result = NewBinOp(operator, result, right)
	}
	return result
}
func (p *Parser) parseBTerm() Node {
	result := p.parseRexpr()
	for p.lexer.next.Type == "AND" {
		operator := p.lexer.next.Type
		p.lexer.selectNext()
		right := p.parseRexpr()
		result = NewBinOp(operator, result, right)
	}
	return result
}
func (p *Parser) parseRexpr() Node {
	result := p.parseExpression()
	for p.lexer.next.Type == "EQ" || p.lexer.next.Type == "LT" || p.lexer.next.Type == "GT" {
		operator := p.lexer.next.Type
		p.lexer.selectNext()
		right := p.parseExpression()
		result = NewBinOp(operator, result, right)

	}
	return result
}
func (p *Parser) parseAssignment() Node {
	if p.lexer.next.Type != "IDEN" {
		panic("[Parser] Expected identifier in assignment")
	}

	name := p.lexer.next.Value.(string)
	identifier := NewIdentifier(name)
	p.lexer.selectNext()

	if p.lexer.next.Type != "ASSIGN" {
		panic("[Parser] Expected '=' in assignment")
	}

	p.lexer.selectNext()

	expression := p.parseBExpr()
	return NewAssignment(identifier, expression)
}

// isAssignmentAhead olha dois tokens à frente (IDEN seguido de "=") para
// distinguir "for x = 0; ..." de "for x < 10 { ... }". O estado do lexer é
// copiado e restaurado, já que ele só guarda posição e token atual.
func (p *Parser) isAssignmentAhead() bool {
	if p.lexer.next.Type != "IDEN" {
		return false
	}
	saved := *p.lexer
	p.lexer.selectNext()
	isAssign := p.lexer.next.Type == "ASSIGN"
	*p.lexer = saved
	return isAssign
}

func (p *Parser) parseSemicolon() {
	if p.lexer.next.Type != "SEMICOLON" {
		panic("[Parser] Expected ';' after for initialization")
	}
	p.lexer.selectNext()
}

// parseStatement trata uma única instrução: atribuição, print ou linha vazia.
// STATEMENT = ( ε | ASSIGNMENT | PRINT ), EOL ;
func (p *Parser) parseStatement() Node {
	switch p.lexer.next.Type {

	case "IF":
		p.lexer.selectNext()
		condition := p.parseBExpr()
		block := p.parseBlock()
		// else opcional
		if p.lexer.next.Type == "ELSE" {
			p.lexer.selectNext()
			elseBlock := p.parseBlock()
			return NewIfElse(condition, block, elseBlock)
		}
		return NewIf(condition, block)
	case "OPEN_BRACE":
		// Bloco solto, sem if/for na frente.
		return p.parseBlock()

	case "FOR":
		p.lexer.selectNext()

		// "for (" pode abrir as três cláusulas entre parênteses ou apenas uma
		// condição parentetizada; só o primeiro caso começa com atribuição.
		parenthesized := false
		if p.lexer.next.Type == "OPEN_PAR" {
			saved := *p.lexer
			p.lexer.selectNext()
			if p.isAssignmentAhead() {
				parenthesized = true
			} else {
				*p.lexer = saved
			}
		}

		// Forma curta: "for CONDICAO { ... }", sem inicialização nem incremento.
		if !parenthesized && !p.isAssignmentAhead() {
			cond := p.parseBExpr()
			return NewFor(NewNoOp(), cond, NewNoOp(), p.parseBlock())
		}

		inic := p.parseAssignment() // inicializaçao
		p.parseSemicolon()
		cond := p.parseBExpr() // condição
		p.parseSemicolon()

		inc := p.parseAssignment() // incremento

		if parenthesized {
			if p.lexer.next.Type != "CLOSE_PAR" {
				panic("[Parser] Expected ')' to close for clauses")
			}
			p.lexer.selectNext()
		}

		block := p.parseBlock() // bloco de código do for

		return NewFor(inic, cond, inc, block)

	case "IDEN":
		return p.parseAssignment()

	case "CONST":
		p.lexer.selectNext()

		if p.lexer.next.Type != "IDEN" {
			panic("[Parser] Expected identifier after 'const'")
		}
		name := p.lexer.next.Value.(string)
		identifier := NewIdentifier(name)
		p.lexer.selectNext()

		if p.lexer.next.Type != "ASSIGN" {
			panic("[Parser] Expected '=' in const declaration")
		}
		p.lexer.selectNext()

		expression := p.parseExpression()
		return NewConstDecl(identifier, expression)

	case "PRINT":
		p.lexer.selectNext()

		if p.lexer.next.Type != "OPEN_PAR" {
			panic("[Parser] Expected '(' after Println")
		}
		p.lexer.selectNext()

		expression := p.parseExpression()

		if p.lexer.next.Type != "CLOSE_PAR" {
			panic("[Parser] Expected ')' to close Println")
		}
		p.lexer.selectNext()

		return NewPrint(expression)

	case "END":
		// Linha vazia
		return NewNoOp()

	default:
		panic("[Parser] Unexpected token in statement: " + p.lexer.next.Type)
	}
}

// parseProgram é o novo ponto de entrada da análise sintática.
// PROGRAM = { STATEMENT } ;
func (p *Parser) parseProgram() Node {
	block := NewBlock()

	for p.lexer.next.Type != "EOF" {
		statement := p.parseStatement()
		block.AddChild(statement)

		if p.lexer.next.Type != "END" {
			panic("[Parser] Expected end of line")
		}
		p.lexer.selectNext()
	}

	return block
}

// parseBlock
func (p *Parser) parseBlock() Node {
	if p.lexer.next.Type != "OPEN_BRACE" {
		panic("[Parser] Expected '{' to start block")
	}
	p.lexer.selectNext()

	// O "{" fecha a linha: "if x == 1 { }" numa única linha é erro.
	if p.lexer.next.Type != "END" {
		panic("[Parser] Expected end of line after '{'")
	}
	p.lexer.selectNext()

	block := NewBlock()

	for p.lexer.next.Type != "CLOSE_BRACE" {
		statement := p.parseStatement()
		block.AddChild(statement)

		if p.lexer.next.Type != "END" {
			panic("[Parser] Expected end of line in block")
		}
		p.lexer.selectNext()
	}

	if p.lexer.next.Type != "CLOSE_BRACE" {
		panic("[Parser] Expected '}' to close block")
	}
	p.lexer.selectNext()

	return block
}
