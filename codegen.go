package main

import (
	"fmt"
	"os"
	"strings"
)

// codegen.go concentra a passada de geração de assembly: o buffer Code e
// todo método Generate. A estrutura dos nós fica em ast.go; o Evaluate em
// evaluate.go.
//
// Convenção: todo nó que retorna valor no Evaluate deixa o resultado em EAX.
// Assembly é case insensitive.

// ============================================================
// Code
// ============================================================

// Code acumula as instruções geradas e as grava em arquivo.
type Code struct {
	instructions []string
	labelCounter int
}

var code Code

const header = `section .data
  format_out: db "%d", 10, 0 ; format do printf
  format_in: db "%d", 0 ; format do scanf
  scan_int: dd 0 ; 32-bits integer

section .text
  extern printf
  extern scanf
  extern fflush
  extern stdout
  global main ; início do programa

main:
  push ebp ; guarda o EBP
  mov ebp, esp ; zera a pilha

  ; aqui começa o codigo gerado:
`

const footer = `
  ; aqui termina o código gerado

  push dword [stdout] ; força o printf a escrever
  call fflush
  add esp, 4

  mov esp, ebp ; reestabelece a pilha
  pop ebp

  ; chamada de saida
  mov eax, 1
  xor ebx, ebx
  int 0x80
`

func (c *Code) Append(instruction string) {
	c.instructions = append(c.instructions, instruction)
}

// NewLabel devolve um id novo, compartilhado pelos labels de um mesmo if/for.
func (c *Code) NewLabel() int {
	c.labelCounter++
	return c.labelCounter
}

func (c *Code) Dump(filename string) {
	file, err := os.Create(filename)
	if err != nil {
		panic("[Code] Could not open file: " + err.Error())
	}
	defer file.Close()

	file.WriteString(header)
	file.WriteString(strings.Join(c.instructions, "\n") + "\n")
	file.WriteString(footer)
}

// ============================================================
// BaseNode
// ============================================================

func (b *BaseNode) Generate(st *SymbolTable) { // --------------------- BaseNode
	panic("[BaseNode] Generate not implemented for this node")
}

// ============================================================
// Valores
// ============================================================
func (i *Identifier) Generate(st *SymbolTable) { // ------------------- Identifier
	code.Append(fmt.Sprintf("mov eax, [ebp-%d]", st.Get(i.Name()).Shift))
}

func (i *IntVal) Generate(st *SymbolTable) { // ----------------------- IntVal
	code.Append(fmt.Sprintf("mov eax, %d", i.Value.(int)))
}

func (b *BoolVal) Generate(st *SymbolTable) { // ---------------------- BoolVal
	if b.Value.(bool) {
		code.Append("mov eax, 1")
	} else {
		code.Append("mov eax, 0")
	}
}

// ============================================================
// Operadores
// ============================================================

func (u *UnOp) Generate(st *SymbolTable) { // ------------------------- UnOp
	u.Children[0].Generate(st)
	switch u.Value.(string) {
	case "PLUS":
		// + unário não muda o valor
	case "MINUS":
		code.Append("neg eax")
	case "NOT":
		code.Append("xor eax, 1")
	default:
		panic("[UnOp] Generate not implemented for operator: " + u.Value.(string))
	}
}

func (b *BinOp) Generate(st *SymbolTable) { // ------------------------- BinOp
	b.Children[1].Generate(st) // direita -> eax
	code.Append("push eax")    // guarda a direita
	b.Children[0].Generate(st) // esquerda -> eax
	code.Append("pop ecx")     // ecx = direita

	switch b.Value.(string) {
	case "PLUS":
		code.Append("add eax, ecx")
	case "MINUS":
		code.Append("sub eax, ecx")
	case "MULT":
		code.Append("imul ecx")
	case "DIV":
		code.Append("cdq")
		code.Append("idiv ecx")
	case "XOR":
		code.Append("xor eax, ecx")
	case "AND":
		code.Append("and eax, ecx")
	case "OR":
		code.Append("or eax, ecx")
	case "EQ", "LT", "GT":
		cmov := map[string]string{"EQ": "cmove", "LT": "cmovl", "GT": "cmovg"}[b.Value.(string)]
		code.Append("cmp eax, ecx")
		code.Append("mov eax, 0")
		code.Append("mov ecx, 1")
		code.Append(cmov + " eax, ecx")
	default:
		panic("[BinOp] Unknown operator: " + b.Value.(string))
	}
}

// ============================================================
// Declarações e atribuição
// ============================================================
func (a *Assignment) Generate(st *SymbolTable) {
	name := nameOf(a.Children[0], "assignment")
	variable := st.Get(name)
	if variable.Immutable {
		panic("[Semantic] Cannot change the value of '" + name + "': variable is immutable")
	}

	a.Children[1].Generate(st)
	code.Append(fmt.Sprintf("mov [ebp-%d], eax", variable.Shift))
}

func (v *VarDec) Generate(st *SymbolTable) { // ----------------------- VarDec
	name := nameOf(v.Children[0], "variable declaration")
	st.CreateVariable(name, v.Value.(string))
	shift := st.Get(name).Shift
	code.Append(fmt.Sprintf("sub esp, 4 ; var %s [ebp-%d]", name, shift))

	if len(v.Children) > 1 { // se houver inicialização, gera o código da expressão
		v.Children[1].Generate(st)
		code.Append(fmt.Sprintf("mov [ebp-%d], eax ; initialize var %s", shift, name))
	}
}

func (i *If) Generate(st *SymbolTable) {
	i.Children[0].Generate(st) // condição
	code.Append("cmp eax, 0")
	code.Append(fmt.Sprintf("je endif_%d", i.Id))
	i.Children[1].Generate(st) // bloco
	code.Append(fmt.Sprintf("endif_%d:", i.Id))
}

func (ie *IfElse) Generate(st *SymbolTable) {
	ie.Children[0].Generate(st) // condição
	code.Append("cmp eax, 0")
	code.Append(fmt.Sprintf("je else_%d", ie.Id))
	ie.Children[1].Generate(st) // bloco if
	code.Append(fmt.Sprintf("jmp endif_%d", ie.Id))
	code.Append(fmt.Sprintf("else_%d:", ie.Id))
	ie.Children[2].Generate(st) // bloco else
	code.Append(fmt.Sprintf("endif_%d:", ie.Id))
}

// ============================================================
// Controle de fluxo
// ============================================================

func (f *For) Generate(st *SymbolTable) {
	f.Children[0].Generate(st) // inicialização
	code.Append(fmt.Sprintf("loop_%d:", f.Id))
	f.Children[1].Generate(st) // condição
	code.Append("cmp eax, 0")
	code.Append(fmt.Sprintf("je exit_%d", f.Id))
	f.Children[3].Generate(st) // bloco
	f.Children[2].Generate(st) // incremento
	code.Append(fmt.Sprintf("jmp loop_%d", f.Id))
	code.Append(fmt.Sprintf("exit_%d:", f.Id))
}

func (b *Block) Generate(st *SymbolTable) { // ------------------------ Block
	for _, child := range b.Children {
		child.Generate(st)
	}
}

func (p *Print) Generate(st *SymbolTable) {
	p.Children[0].Generate(st)     // valor -> eax
	code.Append("push eax")        // 2º argumento: o valor
	code.Append("push format_out") // 1º argumento: "%d\n"
	code.Append("call printf")
	code.Append("add esp, 8") // remove os 2 argumentos
}

func (s *Scan) Generate(st *SymbolTable) {
	code.Append("push scan_int")  // 2º argumento: endereço de destino
	code.Append("push format_in") // 1º argumento: "%d"
	code.Append("call scanf")
	code.Append("add esp, 8")
	code.Append("mov eax, dword [scan_int]") // valor lido -> eax
}

// NoOp não gera instrução nenhuma.
func (n *NoOp) Generate(st *SymbolTable) {}

// ConstDecl funciona como um VarDec com valor obrigatório; a variável
// é marcada como imutável na tabela.
func (c *ConstDecl) Generate(st *SymbolTable) {
	name := nameOf(c.Children[0], "const declaration")
	st.Declare(name, Variable{}, true)
	shift := st.Get(name).Shift

	code.Append(fmt.Sprintf("sub esp, 4 ; const %s [ebp-%d]", name, shift))
	c.Children[1].Generate(st)
	code.Append(fmt.Sprintf("mov [ebp-%d], eax", shift))
}

// Strings estão fora do escopo da geração de código.
func (s *StrVal) Generate(st *SymbolTable) {
	panic("[Codegen] Strings are not supported in code generation")
}
