package main

import (
	"fmt"
	"os"
	"strconv"
	"unicode"
)

// Diagrama Sintático: https://SEU-LINK-ATUALIZADO-AQUI (mesma figura, apenas atualize a URL)

type Token struct {
	Type  string
	Value any
}

type Lexer struct {
	pos    int
	source string
	next   Token
}

// Node é a "classe abstrata" da AST. Toda operação da linguagem implementa esta interface.
type Node interface {
	Evaluate() int
}

// BaseNode guarda os atributos comuns a todo nó: value e children.
// As classes concretas o embutem para herdar esses atributos.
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
func (b *BinOp) Evaluate() int {
	left := b.Children[0].Evaluate()
	right := b.Children[1].Evaluate()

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
func (u *UnOp) Evaluate() int {
	value := u.Children[0].Evaluate()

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
func (i *IntVal) Evaluate() int {
	return i.Value.(int)
}

type Parser struct {
	lexer *Lexer
}

// Função de selecionar proximo, dentro da estrutura Lexer
func (l *Lexer) selectNext() {
	// Limpa espaçoes em branco do inicio
	for l.pos < len(l.source) && l.source[l.pos] == ' ' {
		l.pos++
	}
	if l.pos >= len(l.source) {
		l.next = Token{Type: "EOF", Value: ""}
		return // Final do Arquivo
	}
	charAtual := l.source[l.pos]
	switch {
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
	default:
		panic(fmt.Sprintf("[Lexer] Unknown character at position %d", l.pos))
	}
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

// parsePrimary trata o nível de maior precedência: parênteses e valores INT.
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

func Run(source string) int {
	lexer := &Lexer{source: source}
	lexer.selectNext()

	parser := &Parser{lexer: lexer}
	root := parser.parseExpression()

	if lexer.next.Type != "EOF" {
		panic("[Parser] esperado EOF")
	}

	return root.Evaluate()
}

func main() {
	if len(os.Args) < 2 {
		os.Exit(1)
	}

	result := Run(os.Args[1])
	fmt.Println(result)
}
