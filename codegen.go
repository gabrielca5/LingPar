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
//
// Funções: quem chama empilha os argumentos de trás pra frente e faz
// "call func_<nome>"; a função zera EBP/ESP no início e os reestabelece antes
// do "ret". Dentro dela, [EBP+4] é o endereço de retorno e o 1º argumento
// fica em [EBP+8], o 2º em [EBP+12]... Locais ficam em [EBP-4], [EBP-8]...
// Variáveis globais viram labels na seção .data (global_<nome>), porque o
// EBP muda a cada chamada. O resultado de uma função volta em EAX.

// ============================================================
// Code
// ============================================================

// Code acumula as instruções geradas e as grava em arquivo.
type Code struct {
	instructions []string
	data         []string // variáveis globais, na seção .data
	labelCounter int
}

var code Code

const dataHeader = `section .data
  format_out: db "%d", 10, 0 ; format do printf
  format_in: db "%d", 0 ; format do scanf
  scan_int: dd 0 ; 32-bits integer
`

const header = `
section .text
  extern printf
  extern scanf
  extern fflush
  extern stdout
  global main ; início do programa

main:
  push ebp ; guarda o EBP
  mov ebp, esp ; zera a pilha

  ; aqui começa o codigo gerado (globais, funções e a chamada da main):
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

// AppendData declara uma variável global na seção .data.
func (c *Code) AppendData(declaration string) {
	c.data = append(c.data, "  "+declaration)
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

	file.WriteString(dataHeader)
	file.WriteString(strings.Join(c.data, "\n") + "\n")
	file.WriteString(header)
	file.WriteString(strings.Join(c.instructions, "\n") + "\n")
	file.WriteString(footer)
}

// address devolve o operando de memória de uma variável: label na .data
// para globais, [EBP-N] para locais e [EBP+N] para argumentos.
func address(st *SymbolTable, name string) string {
	variable, exists := st.table[name]
	if !exists {
		if st.parent == nil {
			panic("[Semantic] Variable '" + name + "' was not declared")
		}
		return address(st.parent, name)
	}
	if variable.IsFunction {
		panic("[Semantic] '" + name + "' is a function, not a variable")
	}
	if st.parent == nil {
		return "[global_" + name + "]"
	}
	return fmt.Sprintf("[ebp%+d]", -variable.Shift)
}

// allocate reserva o espaço de uma variável recém-criada na tabela e
// devolve seu endereço: na .data se for global, na pilha se for local.
func allocate(st *SymbolTable, name string, comment string) string {
	if st.parent == nil {
		code.AppendData(fmt.Sprintf("global_%s: dd 0 ; %s %s", name, comment, name))
	} else {
		code.Append(fmt.Sprintf("sub esp, 4 ; %s %s %s", comment, name, address(st, name)))
	}
	return address(st, name)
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
	code.Append(fmt.Sprintf("mov eax, %s", address(st, i.Name())))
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
	code.Append(fmt.Sprintf("mov %s, eax", address(st, name)))
}

func (v *VarDec) Generate(st *SymbolTable) { // ----------------------- VarDec
	name := nameOf(v.Children[0], "variable declaration")
	st.CreateVariable(name, v.Value.(string))
	target := allocate(st, name, "var")

	if len(v.Children) > 1 { // se houver inicialização, gera o código da expressão
		v.Children[1].Generate(st)
		code.Append(fmt.Sprintf("mov %s, eax ; initialize var %s", target, name))
	}
}

func (i *If) Generate(st *SymbolTable) {
	i.Children[0].Generate(st) // condição
	code.Append("cmp eax, 0")
	code.Append(fmt.Sprintf("je endif_%d", i.Id))
	i.Children[1].Generate(NewSymbolTable(st)) // bloco
	code.Append(fmt.Sprintf("endif_%d:", i.Id))
}

func (ie *IfElse) Generate(st *SymbolTable) {
	ie.Children[0].Generate(st) // condição
	code.Append("cmp eax, 0")
	code.Append(fmt.Sprintf("je else_%d", ie.Id))
	ie.Children[1].Generate(NewSymbolTable(st)) // bloco if
	code.Append(fmt.Sprintf("jmp endif_%d", ie.Id))
	code.Append(fmt.Sprintf("else_%d:", ie.Id))
	ie.Children[2].Generate(NewSymbolTable(st)) // bloco else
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
	f.Children[3].Generate(NewSymbolTable(st)) // bloco
	f.Children[2].Generate(st)                 // incremento
	code.Append(fmt.Sprintf("jmp loop_%d", f.Id))
	code.Append(fmt.Sprintf("exit_%d:", f.Id))
}

func (b *Block) Generate(st *SymbolTable) { // ------------------------ Block
	// No programa (tabela global), registra todas as funções antes de gerar:
	// assim uma função pode chamar outra declarada mais abaixo.
	if st.parent == nil {
		for _, child := range b.Children {
			if decl, ok := child.(*FuncDec); ok {
				st.CreateFunction(nameOf(decl.Children[0], "function declaration"), decl)
			}
		}
	}
	for _, child := range b.Children {
		if _, ok := child.(*Block); ok { // bloco solto: escopo novo encadeado
			child.Generate(NewSymbolTable(st))
			continue
		}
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
	target := allocate(st, name, "const")

	c.Children[1].Generate(st)
	code.Append(fmt.Sprintf("mov %s, eax", target))
}

// Strings estão fora do escopo da geração de código.
func (s *StrVal) Generate(st *SymbolTable) {
	panic("[Codegen] Strings are not supported in code generation")
}

// ============================================================
// Funções
// ============================================================

// FuncDec gera o procedimento func_<nome>. O "jmp" pula o corpo, já que as
// funções são geradas no meio do código de inicialização das globais.
// A função já foi registrada na tabela pelo Block do programa.
func (f *FuncDec) Generate(st *SymbolTable) { // ---------------------- FuncDec
	name := nameOf(f.Children[0], "function declaration")
	params := f.Children[1 : len(f.Children)-1] // entre o Identifier e o Block
	body := f.Children[len(f.Children)-1]

	code.Append(fmt.Sprintf("jmp end_func_%s ; pula o corpo da função", name))
	code.Append(fmt.Sprintf("func_%s:", name))
	code.Append("push ebp ; guarda o EBP de quem chamou")
	code.Append("mov ebp, esp ; zera a pilha da função")

	// Escopo encadeado na global, como no Evaluate. Os argumentos foram
	// empilhados de trás pra frente, então o i-ésimo está em [EBP+8+4i]
	// ([EBP] é o EBP salvo e [EBP+4] o endereço de retorno).
	local := NewSymbolTable(st)
	for i, param := range params {
		decl := param.(*VarDec)
		local.CreateArgument(nameOf(decl.Children[0], "parameter"), decl.Value.(string), 8+4*i)
	}
	body.Generate(local)

	// Saída para funções que terminam sem return.
	code.Append("mov esp, ebp ; reestabelece a pilha de quem chamou")
	code.Append("pop ebp")
	code.Append("ret")
	code.Append(fmt.Sprintf("end_func_%s:", name))
}

func (f *FuncCall) Generate(st *SymbolTable) { // --------------------- FuncCall
	function, exists := st.Root().table[f.Name]
	if !exists || !function.IsFunction {
		panic("[Semantic] Function '" + f.Name + "' was not declared")
	}
	decl := function.Value.(*FuncDec)
	if params := len(decl.Children) - 2; len(f.Children) != params {
		panic(fmt.Sprintf("[Semantic] Function '%s' expects %d arguments, got %d",
			f.Name, params, len(f.Children)))
	}

	// De trás pra frente: o 1º argumento fica no topo, perto do endereço de retorno.
	for i := len(f.Children) - 1; i >= 0; i-- {
		f.Children[i].Generate(st)
		code.Append(fmt.Sprintf("push eax ; argumento %d", i+1))
	}
	code.Append(fmt.Sprintf("call func_%s", f.Name))
	if len(f.Children) > 0 {
		code.Append(fmt.Sprintf("add esp, %d ; desempilha os argumentos", 4*len(f.Children)))
	}
}

// Return deixa o valor em EAX e sai da função na hora.
func (r *Return) Generate(st *SymbolTable) { // ----------------------- Return
	r.Child.Generate(st)
	code.Append("mov esp, ebp ; reestabelece a pilha de quem chamou")
	code.Append("pop ebp")
	code.Append("ret")
}
