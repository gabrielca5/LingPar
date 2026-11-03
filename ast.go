package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

// Node agora recebe a SymbolTable em Evaluate e devolve uma Variable
// (valor + tipo), permitindo a checagem de tipos na etapa semântica.
type Node interface {
	Evaluate(st *SymbolTable) Variable
}

// Named é implementado pelos nós que possuem um nome referenciável
// (hoje, apenas Identifier). Usado pelo Assignment e pelo VarDec para
// descobrir em qual variável gravar, sem chamar Evaluate no primeiro filho.
type Named interface {
	Name() string
}

type BaseNode struct {
	Value    any
	Children []Node
}

// Construtores de Variable usados pelos retornos dos nós.
func intVar(value int) Variable    { return Variable{Value: value, Type: "int"} }
func strVar(value string) Variable { return Variable{Value: value, Type: "string"} }
func boolVar(value bool) Variable  { return Variable{Value: value, Type: "bool"} }
func floatVar(value float64) Variable {
	return Variable{Value: value, Type: "float"}
}

// isNumber diz se a variável é int ou float, que operam livremente entre si.
func isNumber(v Variable) bool {
	return v.Type == "int" || v.Type == "float"
}

// toFloat promove um número para float.
func toFloat(v Variable) float64 {
	if v.Type == "int" {
		return float64(v.Value.(int))
	}
	return v.Value.(float64)
}

// requireNumbers garante que os operandos são int ou float.
func requireNumbers(operator string, operands ...Variable) {
	for _, operand := range operands {
		if !isNumber(operand) {
			panic("[Semantic] Operator '" + operator + "' expects int or float, got " + operand.Type)
		}
	}
}

// nameOf extrai o nome do Identifier à esquerda de uma atribuição/declaração.
func nameOf(node Node, context string) string {
	target, ok := node.(Named)
	if !ok {
		panic("[Semantic] Left side of " + context + " is not a variable")
	}
	return target.Name()
}

// asString converte qualquer Variable para texto, usado na concatenação
// e no Println.
func asString(v Variable) string {
	switch value := v.Value.(type) {
	case int:
		return strconv.Itoa(value)
	case string:
		return value
	case bool:
		return strconv.FormatBool(value)
	case float64:
		return strconv.FormatFloat(value, 'g', -1, 64) // mesmo formato do Println do Go
	default:
		panic("[Semantic] Value of unknown type")
	}
}

// requireType garante que os operandos têm o tipo esperado pelo operador.
func requireType(operator string, expected string, operands ...Variable) {
	for _, operand := range operands {
		if operand.Type != expected {
			panic("[Semantic] Operator '" + operator + "' expects " + expected + ", got " + operand.Type)
		}
	}
}

// truthy resolve uma condição de if/for. A condição precisa ser bool:
// "if 1+1" é erro de tipo, não verdade por valor diferente de zero.
func truthy(v Variable, context string) bool {
	if v.Type != "bool" {
		panic("[Semantic] Condition of '" + context + "' must be bool, got " + v.Type)
	}
	return v.Value.(bool)
}

// BinOp - Binary Operation. Contém 2 filhos.
type BinOp struct {
	BaseNode
}

func NewBinOp(value string, left Node, right Node) *BinOp {
	return &BinOp{BaseNode{Value: value, Children: []Node{left, right}}}
}

// Evaluate faz o override: resolve os dois filhos, checa os tipos e
// aplica o operador.
func (b *BinOp) Evaluate(st *SymbolTable) Variable {
	left := b.Children[0].Evaluate(st)
	right := b.Children[1].Evaluate(st)
	operator := b.Value.(string)

	switch operator {

	// Relacionais: exigem operandos do mesmo tipo e devolvem bool.
	// int e float se comparam entre si, como números.
	case "EQ", "LT", "GT":
		if isNumber(left) && isNumber(right) && left.Type != right.Type {
			return boolVar(ordered(operator, toFloat(left), toFloat(right)))
		}
		if left.Type != right.Type {
			panic("[Semantic] Cannot compare " + left.Type + " with " + right.Type)
		}
		switch left.Type {
		case "int":
			return boolVar(ordered(operator, left.Value.(int), right.Value.(int)))
		case "float":
			return boolVar(ordered(operator, left.Value.(float64), right.Value.(float64)))
		case "string":
			return boolVar(ordered(operator, left.Value.(string), right.Value.(string)))
		default: // bool: só igualdade faz sentido
			if operator != "EQ" {
				panic("[Semantic] Operator '" + operator + "' is not defined for bool")
			}
			return boolVar(left.Value.(bool) == right.Value.(bool))
		}

	// PLUS é sobrecarregado: soma de números ou concatenação, quando
	// qualquer um dos lados é string.
	case "PLUS":
		if left.Type == "string" || right.Type == "string" {
			return strVar(asString(left) + asString(right))
		}
		return arithmetic(operator, left, right)

	case "MINUS", "MULT", "DIV": // aritméticos
		return arithmetic(operator, left, right)
	case "XOR": // bitwise
		requireType("^", "int", left, right)
		return intVar(left.Value.(int) ^ right.Value.(int))

	// Lógicos: exigem bool e devolvem bool.
	case "AND":
		requireType("&&", "bool", left, right)
		return boolVar(left.Value.(bool) && right.Value.(bool))
	case "OR":
		requireType("||", "bool", left, right)
		return boolVar(left.Value.(bool) || right.Value.(bool))

	default:
		panic("[BinOp] Unknown operator: " + operator)
	}
}

// ordered aplica EQ / LT / GT a qualquer tipo ordenável.
func ordered[T int | float64 | string](operator string, l T, r T) bool {
	switch operator {
	case "EQ":
		return l == r
	case "LT":
		return l < r
	default:
		return l > r
	}
}

// arithmetic aplica + - * / a números: int com int dá int; se algum dos
// lados for float, os dois são promovidos e o resultado é float.
func arithmetic(operator string, left Variable, right Variable) Variable {
	symbol := map[string]string{"PLUS": "+", "MINUS": "-", "MULT": "*", "DIV": "/"}[operator]
	requireNumbers(symbol, left, right)

	if left.Type == "int" && right.Type == "int" {
		l, r := left.Value.(int), right.Value.(int)
		switch operator {
		case "PLUS":
			return intVar(l + r)
		case "MINUS":
			return intVar(l - r)
		case "MULT":
			return intVar(l * r)
		default:
			if r == 0 {
				panic("[Semantic] Division by zero")
			}
			return intVar(l / r)
		}
	}

	l, r := toFloat(left), toFloat(right)
	switch operator {
	case "PLUS":
		return floatVar(l + r)
	case "MINUS":
		return floatVar(l - r)
	case "MULT":
		return floatVar(l * r)
	default:
		if r == 0 {
			panic("[Semantic] Division by zero")
		}
		return floatVar(l / r)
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
func (u *UnOp) Evaluate(st *SymbolTable) Variable {
	value := u.Children[0].Evaluate(st)

	switch u.Value.(string) {
	case "PLUS":
		requireNumbers("+", value)
		return value
	case "MINUS":
		requireNumbers("-", value)
		if value.Type == "float" {
			return floatVar(-value.Value.(float64))
		}
		return intVar(-value.Value.(int))
	case "NOT":
		requireType("!", "bool", value)
		return boolVar(!value.Value.(bool))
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
func (i *IntVal) Evaluate(st *SymbolTable) Variable {
	return intVar(i.Value.(int))
}

// FloatVal - Float value ("1.6"). Não contém filhos. Análogo ao IntVal.
type FloatVal struct {
	BaseNode
}

func NewFloatVal(value float64) *FloatVal {
	return &FloatVal{BaseNode{Value: value, Children: nil}}
}

func (f *FloatVal) Evaluate(st *SymbolTable) Variable {
	return floatVar(f.Value.(float64))
}

// Cast - operador unário de conversão ("(int) y"). O tipo de destino fica
// no atributo Value; 1 filho, a expressão convertida.
type Cast struct {
	BaseNode
}

func NewCast(castType string, child Node) *Cast {
	return &Cast{BaseNode{Value: castType, Children: []Node{child}}}
}

// Evaluate converte o valor do filho para o tipo do cast. float → int
// arredonda para o inteiro mais próximo ((int) 1.6 == 2). Strings só viram
// número/bool se o texto for válido.
func (c *Cast) Evaluate(st *SymbolTable) Variable {
	value := c.Children[0].Evaluate(st)
	target := c.Value.(string)
	fail := func() {
		panic("[Semantic] Cannot cast " + value.Type + " '" + asString(value) + "' to " + target)
	}

	switch target {
	case "int":
		switch value.Type {
		case "int":
			return value
		case "float":
			return intVar(int(math.Round(value.Value.(float64))))
		case "bool":
			if value.Value.(bool) {
				return intVar(1)
			}
			return intVar(0)
		case "string":
			converted, err := strconv.Atoi(value.Value.(string))
			if err != nil {
				fail()
			}
			return intVar(converted)
		}
	case "float":
		switch value.Type {
		case "int", "float":
			return floatVar(toFloat(value))
		case "bool":
			if value.Value.(bool) {
				return floatVar(1)
			}
			return floatVar(0)
		case "string":
			converted, err := strconv.ParseFloat(value.Value.(string), 64)
			if err != nil {
				fail()
			}
			return floatVar(converted)
		}
	case "bool":
		switch value.Type {
		case "bool":
			return value
		case "int", "float":
			return boolVar(toFloat(value) != 0)
		case "string":
			converted, err := strconv.ParseBool(value.Value.(string))
			if err != nil {
				fail()
			}
			return boolVar(converted)
		}
	case "string":
		return strVar(asString(value))
	}
	panic("[Cast] Unknown cast to " + target)
}

// StrVal - String value. Não contém filhos. Análogo ao IntVal.
type StrVal struct {
	BaseNode
}

func NewStrVal(value string) *StrVal {
	return &StrVal{BaseNode{Value: value, Children: nil}}
}

func (s *StrVal) Evaluate(st *SymbolTable) Variable {
	return strVar(s.Value.(string))
}

// BoolVal - Boolean value ("true" / "false"). Não contém filhos.
type BoolVal struct {
	BaseNode
}

func NewBoolVal(value bool) *BoolVal {
	return &BoolVal{BaseNode{Value: value, Children: nil}}
}

func (b *BoolVal) Evaluate(st *SymbolTable) Variable {
	return boolVar(b.Value.(bool))
}

// Identifier - referência a uma variável. Não contém filhos; o valor
// é buscado na SymbolTable no momento da execução.
type Identifier struct {
	BaseNode
}

func NewIdentifier(name string) *Identifier {
	return &Identifier{BaseNode{Value: name, Children: nil}}
}

func (i *Identifier) Evaluate(st *SymbolTable) Variable {
	return st.Get(i.Value.(string))
}

// Name expõe o nome da variável (usado pelo Assignment e pelo VarDec).
func (i *Identifier) Name() string {
	return i.Value.(string)
}

// VarDec - declaração de variável ("var x int" / "var x int = expr").
// 1 ou 2 filhos: o Identifier e, opcionalmente, a expressão de
// inicialização. O tipo declarado fica no atributo Value.
type VarDec struct {
	BaseNode
}

func NewVarDec(varType string, identifier Node, expression Node) *VarDec {
	children := []Node{identifier}
	if expression != nil {
		children = append(children, expression)
	}
	return &VarDec{BaseNode{Value: varType, Children: children}}
}

func (v *VarDec) Evaluate(st *SymbolTable) Variable {
	name := nameOf(v.Children[0], "variable declaration")

	st.CreateVariable(name, v.Value.(string))

	if len(v.Children) > 1 {
		st.Set(name, v.Children[1].Evaluate(st))
	}
	return Variable{}
}

// If - nó condicional ("if BEXPR { ... }"). 2 filhos: a condição
// e o Block do corpo.
type If struct {
	BaseNode
}

func NewIf(condition Node, block Node) *If {
	return &If{BaseNode{Value: nil, Children: []Node{condition, block}}}
}

func (i *If) Evaluate(st *SymbolTable) Variable {
	if truthy(i.Children[0].Evaluate(st), "if") {
		i.Children[1].Evaluate(st)
	}
	return Variable{}
}

// if else
type IfElse struct {
	BaseNode
}

func NewIfElse(condition Node, ifBlock Node, elseBlock Node) *IfElse {
	return &IfElse{BaseNode{Value: nil, Children: []Node{condition, ifBlock, elseBlock}}}
}

func (ie *IfElse) Evaluate(st *SymbolTable) Variable {
	if truthy(ie.Children[0].Evaluate(st), "if") {
		ie.Children[1].Evaluate(st)
	} else {
		ie.Children[2].Evaluate(st)
	}
	return Variable{}
}

// For - laço condicional ("for BEXPR { ... }").
type For struct {
	BaseNode
	// [initialization, condition, increment, block]
}

func NewFor(initialization Node, condition Node, increment Node, block Node) *For {
	return &For{BaseNode{Value: nil, Children: []Node{initialization, condition, increment, block}}}
}

func (f *For) Evaluate(st *SymbolTable) Variable {
	f.Children[0].Evaluate(st)
	for truthy(f.Children[1].Evaluate(st), "for") {
		f.Children[3].Evaluate(st)
		f.Children[2].Evaluate(st)
	}
	return Variable{}
}

// Scan - leitura de um valor da entrada padrão (Scanln()). Sem filhos.
// O token lido vira int ou float quando é numérico, e string caso contrário,
// permitindo usar a entrada em comparações de texto.
type Scan struct {
	BaseNode
}

func NewScan() *Scan {
	return &Scan{}
}

var stdin = bufio.NewScanner(os.Stdin)

func (s *Scan) Evaluate(st *SymbolTable) Variable {
	if !stdin.Scan() {
		panic("[Semantic] Scanln expected a value")
	}
	text := stdin.Text()
	if value, err := strconv.Atoi(text); err == nil {
		return intVar(value)
	}
	// ParseFloat também aceita "inf"/"nan": sem dígito, continua sendo texto.
	if value, err := strconv.ParseFloat(text, 64); err == nil && strings.ContainsAny(text, "0123456789") {
		return floatVar(value)
	}
	return strVar(text)
}

// Print - nó de impressão (Println). 1 filho, sem retorno útil.
type Print struct {
	BaseNode
}

func NewPrint(child Node) *Print {
	return &Print{BaseNode{Children: []Node{child}}}
}

func (p *Print) Evaluate(st *SymbolTable) Variable {
	fmt.Println(asString(p.Children[0].Evaluate(st)))
	return Variable{}
}

// Assignment - nó de atribuição (x = expr). 2 filhos: o primeiro é o
// Identifier de destino (não é avaliado), o segundo é a expressão.
type Assignment struct {
	BaseNode
}

func NewAssignment(identifier Node, expression Node) *Assignment {
	return &Assignment{BaseNode{Children: []Node{identifier, expression}}}
}

func (a *Assignment) Evaluate(st *SymbolTable) Variable {
	st.Set(nameOf(a.Children[0], "assignment"), a.Children[1].Evaluate(st))
	return Variable{}
}

// ConstDecl - declaração de variável imutável ("const x = expr").
// O tipo é inferido da expressão.
type ConstDecl struct {
	BaseNode
}

func NewConstDecl(identifier Node, expression Node) *ConstDecl {
	return &ConstDecl{BaseNode{Children: []Node{identifier, expression}}}
}

func (c *ConstDecl) Evaluate(st *SymbolTable) Variable {
	name := nameOf(c.Children[0], "const declaration")
	st.Declare(name, c.Children[1].Evaluate(st), true)
	return Variable{}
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

func (b *Block) Evaluate(st *SymbolTable) Variable {
	for _, child := range b.Children {
		child.Evaluate(st)
	}
	return Variable{}
}

// NoOp - instrução vazia (dummy). Não faz nada.
type NoOp struct {
	BaseNode
}

func NewNoOp() *NoOp {
	return &NoOp{}
}

func (n *NoOp) Evaluate(st *SymbolTable) Variable {
	return Variable{}
}
