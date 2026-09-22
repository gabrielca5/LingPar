package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// ============================================================
// PrePro
// ============================================================

// PrePro representa a etapa de pré-processamento, executada antes
// da análise léxica. Trata comentários inline e a resolução de
// constantes ("define"), ambos via substituição textual.
type PrePro struct{}

var commentRegex = regexp.MustCompile(`//[^\n]*`)

// defineRegex captura "define NOME = VALOR" até o fim da linha.
// O valor é resolvido por substituição direta: o símbolo NOME
// desaparece completamente antes da etapa léxica.
var defineRegex = regexp.MustCompile(`\bdefine\b[ \t]+([A-Za-z_][A-Za-z0-9_]*)[ \t]*=[ \t]*([^\n]*)`)

// Filter remove comentários (//...) e resolve constantes (define ...),
// preservando as quebras de linha em ambos os casos.
func (PrePro) Filter(code string) string {
	code = commentRegex.ReplaceAllString(code, "")
	code = resolveConstants(code)
	return code
}

// resolveConstants processa cada "define NOME = VALOR" encontrado:
// remove a declaração do código (mantendo a quebra de linha) e
// substitui, por substituição direta, todas as ocorrências de NOME
// pelo texto de VALOR no restante do código.
func resolveConstants(code string) string {
	for {
		loc := defineRegex.FindStringSubmatchIndex(code)
		if loc == nil {
			break
		}

		name := code[loc[2]:loc[3]]
		value := strings.TrimSpace(code[loc[4]:loc[5]])

		// Remove a declaração em si, preservando o "\n" que vem depois.
		code = code[:loc[0]] + code[loc[1]:]

		// "$" tem significado especial em ReplaceAllString; escapamos por segurança.
		safeValue := strings.ReplaceAll(value, "$", "$$")

		nameRegex := regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\b`)
		code = nameRegex.ReplaceAllString(code, safeValue)
	}
	return code
}

// ============================================================
// Tabela de Símbolos
// ============================================================

// Variable é um wrapper para as características de uma variável.
type Variable struct {
	Value     int
	Immutable bool
}

// SymbolTable armazena as variáveis do programa em execução.
type SymbolTable struct {
	table map[string]Variable
}

func NewSymbolTable() *SymbolTable {
	return &SymbolTable{table: make(map[string]Variable)}
}

// GetTable / SetTable funcionam como o getter/setter do atributo "table".
func (st *SymbolTable) GetTable() map[string]Variable {
	return st.table
}

func (st *SymbolTable) SetTable(table map[string]Variable) {
	st.table = table
}

// Get retorna o valor de uma variável. Dispara erro semântico se ela
// não existir na tabela.
func (st *SymbolTable) Get(name string) int {
	variable, exists := st.table[name]
	if !exists {
		panic("[Semantic] Variable '" + name + "' does not exist")
	}
	return variable.Value
}

// Set cria ou atualiza o valor de uma variável comum (atribuição "x = expr").
// Dispara erro semântico se a variável já existir como imutável.
func (st *SymbolTable) Set(name string, value int) {
	if variable, exists := st.table[name]; exists && variable.Immutable {
		panic("[Semantic] Cannot change the value of '" + name + "': variable is immutable")
	}
	st.table[name] = Variable{Value: value, Immutable: false}
}

// Declare cria uma variável marcando se ela é imutável ("const x = expr").
// Diferente de Set, não valida imutabilidade prévia: é usado apenas na
// declaração, que já exige inicialização.
func (st *SymbolTable) Declare(name string, value int, immutable bool) {
	st.table[name] = Variable{Value: value, Immutable: immutable}
}

// ============================================================
// Lexer
// ============================================================

type Token struct {
	Type  string
	Value any
}

type Lexer struct {
	pos    int
	source string
	next   Token
}

// reservedWords mapeia palavras reservadas para o tipo de Token correto.
// Um identificador só vira token IDEN se não estiver nessa lista.
var reservedWords = map[string]string{
	"Println": "PRINT",
	"const":   "CONST",
}

// Função de selecionar proximo, dentro da estrutura Lexer
func (l *Lexer) selectNext() {
	// Limpa espaços e tabs em branco do inicio (quebras de linha SÃO significativas agora)
	for l.pos < len(l.source) && (l.source[l.pos] == ' ' || l.source[l.pos] == '\t') {
		l.pos++
	}
	if l.pos >= len(l.source) {
		l.next = Token{Type: "EOF", Value: ""}
		return // Final do Arquivo
	}
	charAtual := l.source[l.pos]
	switch {
	case charAtual == '\n': // END (fim de instrução)
		l.pos++
		l.next = Token{Type: "END", Value: "\n"}
	case charAtual == '=': // ASSIGN
		l.pos++
		l.next = Token{Type: "ASSIGN", Value: "="}
	case charAtual == '^': // XOR
		l.pos++
		l.next = Token{Type: "XOR", Value: "^"}
	case charAtual == '+': // PLUS
		l.pos++
		l.next = Token{Type: "PLUS", Value: "+"}
	case charAtual == '-': // MINUS
		l.pos++
		l.next = Token{Type: "MINUS", Value: "-"}
	case charAtual == '*': // MULTI
		l.pos++
		l.next = Token{Type: "MULT", Value: "*"}
	case charAtual == '/': // DIV
		l.pos++
		l.next = Token{Type: "DIV", Value: "/"}
	case charAtual == '(': // ABRE PAR
		l.pos++
		l.next = Token{Type: "OPEN_PAR", Value: "("}
	case charAtual == ')': // FECHA PAR
		l.pos++
		l.next = Token{Type: "CLOSE_PAR", Value: ")"}
	case charAtual == '!': // FACT
		l.pos++
		l.next = Token{Type: "FACT", Value: "!"}
	case unicode.IsDigit(rune(charAtual)):
		start := l.pos
		for l.pos < len(l.source) && unicode.IsDigit(rune(l.source[l.pos])) {
			l.pos++
		}
		value, _ := strconv.Atoi(string(l.source[start:l.pos]))
		l.next = Token{Type: "INT", Value: value}
	case unicode.IsLetter(rune(charAtual)):
		start := l.pos
		for l.pos < len(l.source) &&
			(unicode.IsLetter(rune(l.source[l.pos])) ||
				unicode.IsDigit(rune(l.source[l.pos])) ||
				l.source[l.pos] == '_') {
			l.pos++
		}
		word := l.source[start:l.pos]
		if tokenType, isReserved := reservedWords[word]; isReserved {
			l.next = Token{Type: tokenType, Value: word}
		} else {
			l.next = Token{Type: "IDEN", Value: word}
		}
	default:
		panic(fmt.Sprintf("[Lexer] Unknown character at position %d", l.pos))
	}
}

// ============================================================
// AST - Node
// ============================================================

// Node agora recebe a SymbolTable em Evaluate, para permitir leitura
// e escrita de variáveis durante a execução.
type Node interface {
	Evaluate(st *SymbolTable) int
}

// Named é implementado pelos nós que possuem um nome referenciável
// (hoje, apenas Identifier). Usado pelo Assignment para descobrir em
// qual variável gravar, sem precisar chamar Evaluate no primeiro filho.
type Named interface {
	Name() string
}

type BaseNode struct {
	Value    any
	Children []Node
}

// BinOp - Binary Operation. Contém 2 filhos.
type BinOp struct {
	BaseNode
}

func NewBinOp(value string, left Node, right Node) *BinOp {
	return &BinOp{BaseNode{Value: value, Children: []Node{left, right}}}
}

// Evaluate faz o override: resolve os dois filhos e aplica o operador.
func (b *BinOp) Evaluate(st *SymbolTable) int {
	left := b.Children[0].Evaluate(st)
	right := b.Children[1].Evaluate(st)

	switch b.Value.(string) {
	case "PLUS":
		return left + right
	case "MINUS":
		return left - right
	case "MULT":
		return left * right
	case "DIV":
		if right == 0 {
			panic("[Semantic] Division by zero")
		}
		return left / right
	case "XOR":
		return left ^ right
	default:
		panic("[BinOp] Unknown operator: " + b.Value.(string))
	}
}

// UnOp - Unary Operation. Contém 1 filho.
type UnOp struct {
	BaseNode
}

func NewUnOp(value string, child Node) *UnOp {
	return &UnOp{BaseNode{Value: value, Children: []Node{child}}}
}

// Evaluate faz o override: resolve o filho e aplica o operador unário.
func (u *UnOp) Evaluate(st *SymbolTable) int {
	value := u.Children[0].Evaluate(st)

	switch u.Value.(string) {
	case "PLUS":
		return value
	case "MINUS":
		return -value
	case "FACT":
		return factorial(value)
	default:
		panic("[UnOp] Unknown operator: " + u.Value.(string))
	}
}

// factorial calcula o fatorial de n. Números negativos são um erro semântico.
func factorial(n int) int {
	if n < 0 {
		panic("[Semantic] Factorial of negative number")
	}
	result := 1
	for i := 2; i <= n; i++ {
		result *= i
	}
	return result
}

// IntVal - Integer value. Não contém filhos.
type IntVal struct {
	BaseNode
}

func NewIntVal(value int) *IntVal {
	return &IntVal{BaseNode{Value: value, Children: nil}}
}

// Evaluate faz o override: retorna o próprio valor inteiro.
func (i *IntVal) Evaluate(st *SymbolTable) int {
	return i.Value.(int)
}

// Identifier - referência a uma variável. Não contém filhos; o valor
// é buscado na SymbolTable no momento da execução.
type Identifier struct {
	BaseNode
}

func NewIdentifier(name string) *Identifier {
	return &Identifier{BaseNode{Value: name, Children: nil}}
}

func (i *Identifier) Evaluate(st *SymbolTable) int {
	return st.Get(i.Value.(string))
}

// Name expõe o nome da variável (usado pelo Assignment).
func (i *Identifier) Name() string {
	return i.Value.(string)
}

// Print - nó de impressão (Println). 1 filho, sem retorno útil.
type Print struct {
	BaseNode
}

func NewPrint(child Node) *Print {
	return &Print{BaseNode{Children: []Node{child}}}
}

func (p *Print) Evaluate(st *SymbolTable) int {
	fmt.Println(p.Children[0].Evaluate(st))
	return 0
}

// Assignment - nó de atribuição (x = expr). 2 filhos: o primeiro é o
// Identifier de destino (não é avaliado), o segundo é a expressão.
type Assignment struct {
	BaseNode
}

func NewAssignment(identifier Node, expression Node) *Assignment {
	return &Assignment{BaseNode{Children: []Node{identifier, expression}}}
}

func (a *Assignment) Evaluate(st *SymbolTable) int {
	target, ok := a.Children[0].(Named)
	if !ok {
		panic("[Semantic] Left side of assignment is not a variable")
	}
	value := a.Children[1].Evaluate(st)
	st.Set(target.Name(), value)
	return 0
}

// ConstDecl - nó de declaração de variável imutável ("const x = expr").
// Mesma forma do Assignment (2 filhos: Identifier + expressão), mas
// registra a variável na SymbolTable como imutável via Declare.
type ConstDecl struct {
	BaseNode
}

func NewConstDecl(identifier Node, expression Node) *ConstDecl {
	return &ConstDecl{BaseNode{Children: []Node{identifier, expression}}}
}

func (c *ConstDecl) Evaluate(st *SymbolTable) int {
	target, ok := c.Children[0].(Named)
	if !ok {
		panic("[Semantic] Left side of const declaration is not a variable")
	}
	value := c.Children[1].Evaluate(st)
	st.Declare(target.Name(), value, true)
	return 0
}

// Block - nó de bloco de instruções. N filhos, um por instrução.
type Block struct {
	BaseNode
}

func NewBlock() *Block {
	return &Block{BaseNode{Children: []Node{}}}
}

func (b *Block) AddChild(child Node) {
	b.Children = append(b.Children, child)
}

func (b *Block) Evaluate(st *SymbolTable) int {
	for _, child := range b.Children {
		child.Evaluate(st)
	}
	return 0
}

// NoOp - instrução vazia (dummy). Não faz nada.
type NoOp struct {
	BaseNode
}

func NewNoOp() *NoOp {
	return &NoOp{}
}

func (n *NoOp) Evaluate(st *SymbolTable) int {
	return 0
}

// ============================================================
// Parser
// ============================================================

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

	default:
		return p.parseFactPrimary()
	}
}

// parseFactPrimary trata o fatorial (!), que tem precedência maior que os
// unários, porém menor que os parênteses. Permite encadear "!" (ex: 3!!).
func (p *Parser) parseFactPrimary() Node {
	node := p.parsePrimary()

	for p.lexer.next.Type == "FACT" {
		p.lexer.selectNext()
		node = NewUnOp("FACT", node)
	}

	return node
}

// parsePrimary trata o nível de maior precedência: parênteses, valores
// INT e agora também identificadores (variáveis).
func (p *Parser) parsePrimary() Node {
	switch p.lexer.next.Type {

	case "OPEN_PAR":
		p.lexer.selectNext()
		node := p.parseExpression()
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

	default:
		panic("[Parser] Expected factor, got " + p.lexer.next.Type)
	}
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

// parseStatement trata uma única instrução: atribuição, print ou linha vazia.
// STATEMENT = ( ε | ASSIGNMENT | PRINT ), EOL ;
func (p *Parser) parseStatement() Node {
	switch p.lexer.next.Type {

	case "IDEN":
		name := p.lexer.next.Value.(string)
		identifier := NewIdentifier(name)
		p.lexer.selectNext()

		if p.lexer.next.Type != "ASSIGN" {
			panic("[Parser] Expected '=' in assignment")
		}
		p.lexer.selectNext()

		expression := p.parseExpression()
		return NewAssignment(identifier, expression)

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

// ============================================================
// Run / main
// ============================================================

// Run monta o Lexer e o Parser, e devolve a raiz da AST (um Block).
// A execução (Evaluate) fica a cargo da main, que precisa criar a
// SymbolTable antes.
func Run(source string) Node {
	lexer := &Lexer{source: source}
	lexer.selectNext()

	parser := &Parser{lexer: lexer}
	root := parser.parseProgram()

	if lexer.next.Type != "EOF" {
		panic("[Parser] esperado EOF")
	}

	return root
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Uso: main <arquivo>")
		os.Exit(1)
	}

	content, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic("[IO] Could not read file: " + err.Error())
	}

	// Garante quebra de linha final, para que a última instrução
	// também seja fechada por um token END.
	code := string(content) + "\n"

	prepro := PrePro{}
	filtered := prepro.Filter(code)

	root := Run(filtered)

	st := NewSymbolTable()
	root.Evaluate(st)
}
