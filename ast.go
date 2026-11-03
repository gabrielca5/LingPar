package main

// ast.go define APENAS a estrutura da AST: interfaces, BaseNode, os nós e
// seus construtores. O comportamento de cada nó fica separado por passada:
//
//	evaluate.go → Evaluate (interpretação + checagem semântica)
//	codegen.go  → Generate (assembly x86)

// ============================================================
// Interfaces
// ============================================================

// Node é o contrato de todos os nós da AST: qualquer tipo com esses
// métodos pode ser tratado como Node.
type Node interface {
	Evaluate(st *SymbolTable) Variable
	Generate(st *SymbolTable)
}

// Named é implementado pelos nós que possuem um nome referenciável
// (hoje, apenas Identifier). Usado pelo Assignment, VarDec e ConstDecl
// para descobrir em qual variável gravar sem avaliar o primeiro filho.
type Named interface {
	Name() string
}

// ============================================================
// BaseNode
// ============================================================

// BaseNode é embutido em todos os nós: fornece Id, Value e Children.
// Os fallbacks de Evaluate e Generate ficam em evaluate.go e codegen.go.
type BaseNode struct {
	Id       int // identificador único, usado nos labels do assembly
	Value    any
	Children []Node
}

// nodeId equivale ao atributo estático "id" da classe Node.
var nodeId int

// newId incrementa o contador e devolve o novo valor.
func newId() int {
	nodeId++
	return nodeId
}

// newBase faz o papel do construtor de Node: todo NewX passa por aqui,
// garantindo um Id único por nó.
func newBase(value any, children ...Node) BaseNode {
	return BaseNode{Id: newId(), Value: value, Children: children}
}

// Declaraçao de funcao
type FuncDec struct {
	ReturnType string
	Children   []Node
}

func NewFuncDec(returnType string, children ...Node) *FuncDec {
	return &FuncDec{ReturnType: returnType, Children: children}
}
func (n *FuncDec) Generate(st *SymbolTable) {}

// Chamada de funcao
type FuncCall struct {
	Name     string
	Children []Node
}

func NewFuncCall(name string, children ...Node) *FuncCall {
	return &FuncCall{Name: name, Children: children}
}

func (n *FuncCall) AddChild(child Node) {
	n.Children = append(n.Children, child)
}
func (n *FuncCall) Generate(st *SymbolTable) {}

// StructDec - "type A struct { ... }". É só o molde: a instância concreta
// nasce no VarDec. Value: nome. Filhos: [VarDec…] (atributos, sem valor).
type StructDec struct{ BaseNode }

func NewStructDec(name string) *StructDec {
	return &StructDec{newBase(name)}
}

func (s *StructDec) AddChild(child Node) {
	s.Children = append(s.Children, child)
}

// FieldAccess - "expr.campo". Value: nome do campo. Filhos: [expr].
// Encadeia para structs aninhadas: "x.a.b" = FieldAccess(FieldAccess(x, a), b).
type FieldAccess struct{ BaseNode }

func NewFieldAccess(base Node, field string) *FieldAccess {
	return &FieldAccess{newBase(field, base)}
}

type Return struct {
	Child Node
}

func NewReturn(child Node) *Return         { return &Return{Child: child} }
func (n *Return) Generate(st *SymbolTable) {}

// ============================================================
// Valores
// ============================================================

// IntVal - literal inteiro. Sem filhos.
type IntVal struct{ BaseNode }

func NewIntVal(value int) *IntVal {
	return &IntVal{newBase(value)}
}

// StrVal - literal string. Sem filhos.
type StrVal struct{ BaseNode }

func NewStrVal(value string) *StrVal {
	return &StrVal{newBase(value)}
}

// BoolVal - literal bool. Sem filhos.
type BoolVal struct{ BaseNode }

func NewBoolVal(value bool) *BoolVal {
	return &BoolVal{newBase(value)}
}

// Identifier - referência a uma variável, buscada na SymbolTable.
type Identifier struct{ BaseNode }

func NewIdentifier(name string) *Identifier {
	return &Identifier{newBase(name)}
}

func (i *Identifier) Name() string {
	return i.Value.(string)
}

// Scan - leitura da entrada padrão (Scanln()). Sem filhos.
type Scan struct{ BaseNode }

func NewScan() *Scan {
	return &Scan{newBase(nil)}
}

// ============================================================
// Operadores
// ============================================================

// UnOp - operação unária. Value: operador. Filhos: [expr].
type UnOp struct{ BaseNode }

func NewUnOp(value string, child Node) *UnOp {
	return &UnOp{newBase(value, child)}
}

// BinOp - operação binária. Value: operador. Filhos: [esq, dir].
type BinOp struct{ BaseNode }

func NewBinOp(value string, left Node, right Node) *BinOp {
	return &BinOp{newBase(value, left, right)}
}

// ============================================================
// Declarações e atribuição
// ============================================================

// VarDec - "var x int" / "var x int = expr". Value: tipo.
// Filhos: [iden] ou [iden, expr].
type VarDec struct{ BaseNode }

func NewVarDec(varType string, identifier Node, expression Node) *VarDec {
	children := []Node{identifier}
	if expression != nil {
		children = append(children, expression)
	}
	return &VarDec{newBase(varType, children...)}
}

// ConstDecl - "const x = expr". Tipo inferido da expressão.
// Filhos: [iden, expr].
type ConstDecl struct{ BaseNode }

func NewConstDecl(identifier Node, expression Node) *ConstDecl {
	return &ConstDecl{newBase(nil, identifier, expression)}
}

// Assignment - "x = expr" / "x.a = expr". Filhos: [iden ou FieldAccess (não avaliado), expr].
type Assignment struct{ BaseNode }

func NewAssignment(identifier Node, expression Node) *Assignment {
	return &Assignment{newBase(nil, identifier, expression)}
}

// ============================================================
// Comandos
// ============================================================

// Print - Println(expr). Filhos: [expr].
type Print struct{ BaseNode }

func NewPrint(child Node) *Print {
	return &Print{newBase(nil, child)}
}

// NoOp - instrução vazia.
type NoOp struct{ BaseNode }

func NewNoOp() *NoOp {
	return &NoOp{newBase(nil)}
}

// ============================================================
// Controle de fluxo
// ============================================================

// If - "if cond { ... }". Filhos: [cond, bloco].
type If struct{ BaseNode }

func NewIf(condition Node, block Node) *If {
	return &If{newBase(nil, condition, block)}
}

// IfElse - "if cond { ... } else { ... }". Filhos: [cond, then, else].
type IfElse struct{ BaseNode }

func NewIfElse(condition Node, ifBlock Node, elseBlock Node) *IfElse {
	return &IfElse{newBase(nil, condition, ifBlock, elseBlock)}
}

// For - Filhos: [init, cond, inc, bloco].
type For struct{ BaseNode }

func NewFor(initialization Node, condition Node, increment Node, block Node) *For {
	return &For{newBase(nil, initialization, condition, increment, block)}
}

// Block - sequência de instruções. Filhos: [stmt…].
type Block struct{ BaseNode }

func NewBlock() *Block {
	return &Block{newBase(nil)}
}

func (b *Block) AddChild(child Node) {
	b.Children = append(b.Children, child)
}
