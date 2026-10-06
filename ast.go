package main

import (
	"fmt"
)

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

	case "EQ": // relacional
		if left == right {
			return 1
		}
		return 0
	case "LT": // relacional
		if left < right {
			return 1
		}
		return 0
	case "GT": // relacional
		if left > right {
			return 1
		}
		return 0
	case "PLUS": // aritmético
		return left + right
	case "MINUS": // aritmético
		return left - right
	case "MULT": // aritmético
		return left * right
	case "DIV": // aritmético
		if right == 0 {
			panic("[Semantic] Division by zero")
		}
		return left / right
	case "XOR": // bitwise
		return left ^ right
	case "AND": // bitwise
		return left & right
	case "OR": // bitwise
		return left | right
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
	case "NOT":
		return ^value // Not bitwise
	default:
		panic("[UnOp] Unknown operator: " + u.Value.(string))
	}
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

// If - nó condicional ("if BEXPR { ... } else { ... }"). 2 filhos: a condição
// e o Block do corpo. O else é opcional: se não houver, o segundo filho
// é um NoOp.
type If struct {
	BaseNode
}

func NewIf(condition Node, block Node) *If {
	return &If{BaseNode{Value: nil, Children: []Node{condition, block}}}
}

func (i *If) Evaluate(st *SymbolTable) int {
	// Condição verdadeira == diferente de 0, mesma convenção dos
	// relacionais e booleanos (que devolvem 1 ou 0).
	if i.Children[0].Evaluate(st) != 0 {
		i.Children[1].Evaluate(st)
	}
	return 0
}

// if else
type IfElse struct {
	BaseNode
}

func NewIfElse(condition Node, ifBlock Node, elseBlock Node) *IfElse {
	return &IfElse{BaseNode{Value: nil, Children: []Node{condition, ifBlock, elseBlock}}}
}

func (ie *IfElse) Evaluate(st *SymbolTable) int {
	if ie.Children[0].Evaluate(st) != 0 {
		ie.Children[1].Evaluate(st)
	} else {
		ie.Children[2].Evaluate(st)
	}
	return 0
}

// IfExpr - "if" em posição de expressão ("n = if c { 5 } else { 3 }").
// 3 filhos: condição, valor do ramo verdadeiro e valor do ramo falso.
// Diferente do If/IfElse, devolve um valor, então o else é obrigatório.
type IfExpr struct {
	BaseNode
}

func NewIfExpr(condition Node, thenValue Node, elseValue Node) *IfExpr {
	return &IfExpr{BaseNode{Value: nil, Children: []Node{condition, thenValue, elseValue}}}
}

func (e *IfExpr) Evaluate(st *SymbolTable) int {
	if e.Children[0].Evaluate(st) != 0 {
		return e.Children[1].Evaluate(st)
	}
	return e.Children[2].Evaluate(st)
}

// For - laço condicional ("for BEXPR { ... }"). 2 filhos: a condição,
// reavaliada a cada volta, e o Block do corpo.
type For struct {
	BaseNode
	// Children[0] = inicializacao , Children[1] = condicao , Children[2] = incremento , Children[3] = block
	// [initialization, condition, increment, block]
}

func NewFor(initialization Node, condition Node, increment Node, block Node) *For {
	return &For{BaseNode{Value: nil, Children: []Node{initialization, condition, increment, block}}}
}

func (f *For) Evaluate(st *SymbolTable) int {
	// Condição verdadeira == diferente de 0, mesma convenção dos
	// relacionais e booleanos (que devolvem 1 ou 0).
	f.Children[0].Evaluate(st)
	for f.Children[1].Evaluate(st) != 0 {
		f.Children[3].Evaluate(st)
		f.Children[2].Evaluate(st)
	}
	return 0
}

// Scan - leitura de um inteiro da entrada padrão (Scanln()). Sem filhos.
type Scan struct {
	BaseNode
}

func NewScan() *Scan {
	return &Scan{}
}

func (s *Scan) Evaluate(st *SymbolTable) int {
	var value int
	if _, err := fmt.Scan(&value); err != nil {
		panic("[Semantic] Scanln expected an integer")
	}
	return value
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
