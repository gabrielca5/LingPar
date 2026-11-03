package main

// Parser de descida recursiva. As funções seguem a ordem da gramática
// (docs/relatorio.md): estrutura → comandos → expressões, da menor para a
// maior precedência.
type Parser struct {
	lexer *Lexer
}

// ============================================================
// Helpers
// ============================================================

// is diz se o próximo token é do tipo informado.
func (p *Parser) is(tokenType string) bool {
	return p.lexer.next.Type == tokenType
}

// expect exige que o próximo token seja do tipo informado e o consome.
// Caso contrário, dispara erro sintático com a mensagem dada.
func (p *Parser) expect(tokenType string, message string) {
	if !p.is(tokenType) {
		panic("[Parser] " + message)
	}
	p.lexer.selectNext()
}

// isAssignmentAhead olha à frente (IDEN, { ".", IDEN }, "=") para distinguir
// "for x = 0; ..." de "for x < 10 { ... }" e "x.a = 1" de "f()". O estado do
// lexer é copiado e restaurado, já que ele só guarda posição e token atual.
func (p *Parser) isAssignmentAhead() bool {
	if !p.is("IDEN") {
		return false
	}
	saved := *p.lexer
	p.lexer.selectNext()
	for p.is("DOT") {
		p.lexer.selectNext()
		if !p.is("IDEN") {
			break
		}
		p.lexer.selectNext()
	}
	isAssign := p.is("ASSIGN")
	*p.lexer = saved
	return isAssign
}

// parseIdentifier consome um IDEN e devolve o nó Identifier.
func (p *Parser) parseIdentifier(message string) *Identifier {
	if !p.is("IDEN") {
		panic("[Parser] " + message)
	}
	identifier := NewIdentifier(p.lexer.next.Value.(string))
	p.lexer.selectNext()
	return identifier
}

// parseType consome um tipo: primitivo (TYPE) ou nome de struct (IDEN).
// Se a struct existe só é checado na semântica.
func (p *Parser) parseType(message string) string {
	if !p.isAny("TYPE", "IDEN") {
		panic("[Parser] " + message)
	}
	typeName := p.lexer.next.Value.(string)
	p.lexer.selectNext()
	return typeName
}

// FIELDS = { ".", IDEN } ;
// Envolve base em um FieldAccess por campo: "x.a.b" vira (x.a).b.
func (p *Parser) parseFields(base Node) Node {
	for p.is("DOT") {
		p.lexer.selectNext()
		if !p.is("IDEN") {
			panic("[Parser] Expected field name after '.'")
		}
		base = NewFieldAccess(base, p.lexer.next.Value.(string))
		p.lexer.selectNext()
	}
	return base
}

// ============================================================
// Estrutura
// ============================================================

// PROGRAM = { ( VARDEC | FUNCDEC | STRUCTDEC | ε ), END } ;
func (p *Parser) parseProgram() Node {
	block := NewBlock()

	for !p.is("EOF") {
		switch p.lexer.next.Type {
		case "VAR":
			block.AddChild(p.parseVarDec())
		case "FUNC":
			block.AddChild(p.parseFuncDeclaration())
		case "TYPEDEF":
			block.AddChild(p.parseStructDec())
		case "END": // linha vazia
		default:
			panic("[Parser] Only 'var', 'func' and 'type' are allowed at global scope, got " + p.lexer.next.Type)
		}
		if !p.is("EOF") {
			p.expect("END", "Expected end of line")
		}
	}

	return block
}

// STRUCTDEC = "type", IDEN, "struct", "{", END, { ( FIELD | ε ), END }, "}" ;
func (p *Parser) parseStructDec() Node {
	p.lexer.selectNext() // consome "type"
	identifier := p.parseIdentifier("Expected struct name after 'type'")
	p.expect("STRUCT", "Expected 'struct' after type name")
	p.expect("OPEN_BRACE", "Expected '{' to start struct")
	p.expect("END", "Expected new line after '{'")

	decl := NewStructDec(identifier.Name())
	for !p.is("CLOSE_BRACE") {
		switch p.lexer.next.Type {
		case "VAR":
			decl.AddChild(p.parseField())
		case "END": // linha vazia
		default:
			panic("[Parser] Only field declarations are allowed in struct, got " + p.lexer.next.Type)
		}
		p.expect("END", "Expected end of line in struct")
	}

	p.expect("CLOSE_BRACE", "Expected '}' to close struct")
	return decl
}

// FIELD = "var", IDEN, TYPE ;
// Sem inicialização: o valor inicial é sempre o zero do tipo.
func (p *Parser) parseField() Node {
	p.lexer.selectNext() // consome "var"
	identifier := p.parseIdentifier("Expected field name after 'var'")
	fieldType := p.parseType("Expected field type")
	if p.is("ASSIGN") {
		panic("[Parser] Struct fields cannot be initialized in declaration")
	}
	return NewVarDec(fieldType, identifier, nil)
}

// BLOCK = "{", END, { STATEMENT, END }, "}" ;
func (p *Parser) parseBlock() Node {
	p.expect("OPEN_BRACE", "Expected '{' to start block")
	p.expect("END", "Expected new line after '{'")

	block := NewBlock()
	for !p.is("CLOSE_BRACE") {
		block.AddChild(p.parseStatement())
		p.expect("END", "Expected end of line in block")
	}

	p.expect("CLOSE_BRACE", "Expected '}' to close block")
	return block
}

// STATEMENT = ε | ASSIGNMENT | VARDEC | CONSTDEC | PRINT | IF | FOR | BLOCK ;
func (p *Parser) parseStatement() Node {
	switch p.lexer.next.Type {
	case "IDEN":
		if p.isAssignmentAhead() {
			return p.parseAssignment()
		}
		name := p.lexer.next.Value.(string)
		p.lexer.selectNext()
		return p.parseFuncCall(name)
	case "RETURN":
		p.lexer.selectNext()
		return NewReturn(p.parseBExpr())
	case "VAR":
		return p.parseVarDec()
	case "CONST":
		return p.parseConstDec()
	case "PRINT":
		return p.parsePrint()
	case "IF":
		return p.parseIf()
	case "FOR":
		return p.parseFor()
	case "OPEN_BRACE": // bloco solto, sem if/for na frente
		return p.parseBlock()
	case "END": // linha vazia
		return NewNoOp()
	default:
		panic("[Parser] Unexpected token in statement: " + p.lexer.next.Type)
	}
}

// ============================================================
// Comandos
// ============================================================

// ASSIGNMENT = IDEN, FIELDS, "=", BEXPR ;
func (p *Parser) parseAssignment() Node {
	target := p.parseFields(p.parseIdentifier("Expected identifier in assignment"))
	p.expect("ASSIGN", "Expected '=' in assignment")
	return NewAssignment(target, p.parseBExpr())
}

// VARDEC = "var", IDEN, TYPE, [ "=", BEXPR ] ;
// O tipo consumido fica no atributo Value do nó VarDec.
func (p *Parser) parseVarDec() Node {
	p.lexer.selectNext() // consome "var"
	identifier := p.parseIdentifier("Expected identifier after 'var'")

	varType := p.parseType("Expected type in variable declaration")

	// Atribuição na declaração é opcional.
	if !p.is("ASSIGN") {
		return NewVarDec(varType, identifier, nil)
	}
	p.lexer.selectNext()
	return NewVarDec(varType, identifier, p.parseBExpr())
}

// CONSTDEC = "const", IDEN, "=", BEXPR ;
func (p *Parser) parseConstDec() Node {
	p.lexer.selectNext() // consome "const"
	identifier := p.parseIdentifier("Expected identifier after 'const'")
	p.expect("ASSIGN", "Expected '=' in const declaration")
	return NewConstDecl(identifier, p.parseBExpr())
}

// PRINT = "Println", "(", BEXPR, ")" ;
func (p *Parser) parsePrint() Node {
	p.lexer.selectNext() // consome "Println"
	p.expect("OPEN_PAR", "Expected '(' after Println")
	expression := p.parseBExpr()
	p.expect("CLOSE_PAR", "Expected ')' to close Println")
	return NewPrint(expression)
}

// IF = "if", BEXPR, BLOCK, [ "else", BLOCK ] ;
func (p *Parser) parseIf() Node {
	p.lexer.selectNext() // consome "if"
	condition := p.parseBExpr()
	block := p.parseBlock()

	if !p.is("ELSE") {
		return NewIf(condition, block)
	}
	p.lexer.selectNext()
	return NewIfElse(condition, block, p.parseBlock())
}

// FOR = "for", ( BEXPR | ASSIGNMENT, ";", BEXPR, ";", ASSIGNMENT ), BLOCK ;
func (p *Parser) parseFor() Node {
	p.lexer.selectNext() // consome "for"

	// Forma curta: "for CONDICAO { ... }", sem inicialização nem incremento.
	if !p.isAssignmentAhead() {
		condition := p.parseBExpr()
		return NewFor(NewNoOp(), condition, NewNoOp(), p.parseBlock())
	}

	// Forma completa: "for INIT; COND; INC { ... }".
	initialization := p.parseAssignment()
	p.expect("SEMICOLON", "Expected ';' after for initialization")
	condition := p.parseBExpr()
	p.expect("SEMICOLON", "Expected ';' after for initialization")
	increment := p.parseAssignment()

	return NewFor(initialization, condition, increment, p.parseBlock())
}

// ============================================================
// Expressões (menor → maior precedência)
// ============================================================

// parseBinaryLevel monta os níveis binários associativos à esquerda:
// lê um operando com "next" e, enquanto vier um dos operadores, encadeia
// BinOp(op, acumulado, próximo operando).
func (p *Parser) parseBinaryLevel(next func() Node, operators ...string) Node {
	result := next()
	for p.isAny(operators...) {
		operator := p.lexer.next.Type
		p.lexer.selectNext()
		result = NewBinOp(operator, result, next())
	}
	return result
}

// isAny diz se o próximo token é de algum dos tipos informados.
func (p *Parser) isAny(tokenTypes ...string) bool {
	for _, tokenType := range tokenTypes {
		if p.is(tokenType) {
			return true
		}
	}
	return false
}

// BEXPR = BTERM, { "||", BTERM } ;
func (p *Parser) parseBExpr() Node {
	return p.parseBinaryLevel(p.parseBTerm, "OR")
}

// BTERM = REXPR, { "&&", REXPR } ;
func (p *Parser) parseBTerm() Node {
	return p.parseBinaryLevel(p.parseRexpr, "AND")
}

// REXPR = EXPR, { ( "==" | "<" | ">" ), EXPR } ;
func (p *Parser) parseRexpr() Node {
	return p.parseBinaryLevel(p.parseExpression, "EQ", "LT", "GT")
}

// EXPR = TERM, { ( "+" | "-" | "^" ), TERM } ;
func (p *Parser) parseExpression() Node {
	return p.parseBinaryLevel(p.parseTerm, "PLUS", "MINUS", "XOR")
}

// TERM = FACTOR, { ( "*" | "/" ), FACTOR } ;
func (p *Parser) parseTerm() Node {
	return p.parseBinaryLevel(p.parseFactor, "MULT", "DIV")
}

// FACTOR = ( "+" | "-" | "!" ), FACTOR | PRIMARY ;
func (p *Parser) parseFactor() Node {
	if p.isAny("PLUS", "MINUS", "NOT") {
		operator := p.lexer.next.Type
		p.lexer.selectNext()
		return NewUnOp(operator, p.parseFactor())
	}
	return p.parsePrimary()
}

// PRIMARY = INT | STR | BOOL | IDEN, [ FUNCCALL ], FIELDS | "(", BEXPR, ")" | "Scanln", "(", ")" ;
func (p *Parser) parsePrimary() Node {
	token := p.lexer.next

	switch token.Type {
	case "INT":
		p.lexer.selectNext()
		return NewIntVal(token.Value.(int))

	case "STR":
		p.lexer.selectNext()
		return NewStrVal(token.Value.(string))

	case "BOOL":
		p.lexer.selectNext()
		return NewBoolVal(token.Value.(bool))
	case "IDEN":
		p.lexer.selectNext()
		if p.is("OPEN_PAR") {
			return p.parseFields(p.parseFuncCall(token.Value.(string)))
		}
		return p.parseFields(NewIdentifier(token.Value.(string)))

	case "OPEN_PAR":
		p.lexer.selectNext()
		node := p.parseBExpr()
		p.expect("CLOSE_PAR", "Expected closing par")
		return node

	case "SCAN":
		p.lexer.selectNext()
		p.expect("OPEN_PAR", "Expected '(' after Scanln")
		p.expect("CLOSE_PAR", "Expected ')' to close Scanln")
		return NewScan()

	default:
		panic("[Parser] Expected factor, got " + token.Type)
	}
}

// FUNCDEC = "func", IDEN, "(", [ IDEN, TYPE, { ",", IDEN, TYPE } ], ")", [ TYPE ], BLOCK ;
func (p *Parser) parseFuncDeclaration() Node {
	p.lexer.selectNext() // consome "func"
	children := []Node{p.parseIdentifier("Expected function name after 'func'")}

	p.expect("OPEN_PAR", "Expected '(' after function name")
	if !p.is("CLOSE_PAR") {
		children = append(children, p.parseParameter())
		for p.is("COMMA") {
			p.lexer.selectNext()
			children = append(children, p.parseParameter())
		}
	}
	p.expect("CLOSE_PAR", "Expected ')' to close parameter list")

	returnType := ""
	if p.isAny("TYPE", "IDEN") {
		returnType = p.parseType("Expected return type")
	}

	children = append(children, p.parseBlock())
	return NewFuncDec(returnType, children...)
}

// PARAM = IDEN, TYPE ;
func (p *Parser) parseParameter() Node {
	identifier := p.parseIdentifier("Expected parameter name")
	paramType := p.parseType("Expected parameter type")
	return NewVarDec(paramType, identifier, nil)
}

// FUNCCALL = IDEN, "(", [ BEXPR, { ",", BEXPR } ], ")" ;
func (p *Parser) parseFuncCall(name string) Node {
	p.expect("OPEN_PAR", "Expected '(' in function call")
	call := NewFuncCall(name)
	if !p.is("CLOSE_PAR") {
		call.AddChild(p.parseBExpr())
		for p.is("COMMA") {
			p.lexer.selectNext()
			call.AddChild(p.parseBExpr())
		}
	}
	p.expect("CLOSE_PAR", "Expected ')' to close function call")
	return call
}
