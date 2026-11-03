package main

// Variable é um wrapper para as características de uma variável.
// Value agora é "any" (int, string ou bool) e Type guarda o tipo
// declarado, usado pela checagem de tipos da etapa semântica.
type Variable struct {
	Value      any
	Type       string
	Immutable  bool
	IsFunction bool // true quando Value guarda um *FuncDec
	Shift      int  // no assembly: endereço = EBP - Shift (argumentos têm Shift negativo)
}

// SymbolTable armazena as variáveis do programa em execução.
type SymbolTable struct {
	table  map[string]Variable
	parent *SymbolTable // escopo de fora; nil na tabela global
	shift  int
}

// NextShift reserva 4 bytes no frame da função. Escopos de bloco (if, for,
// bloco solto) não têm frame próprio: delegam ao escopo da função, filho
// direto da tabela global, para os deslocamentos não se sobreporem.
func (st *SymbolTable) NextShift() int {
	if st.parent != nil && st.parent.parent != nil {
		return st.parent.NextShift()
	}
	st.shift += 4 // cada variável ocupa 4 bytes na pilha
	return st.shift
}

// CurrentShift devolve quanto da pilha já foi usado, sem alterar nada.
func (st *SymbolTable) CurrentShift() int {
	return st.shift
}

func NewSymbolTable(parent *SymbolTable) *SymbolTable {
	return &SymbolTable{table: make(map[string]Variable), parent: parent}
}

// GetTable / SetTable funcionam como o getter/setter do atributo "table".
func (st *SymbolTable) GetTable() map[string]Variable {
	return st.table
}

func (st *SymbolTable) SetTable(table map[string]Variable) {
	st.table = table
}

// Set atualiza a variável no escopo onde ela foi declarada.
func (st *SymbolTable) Set(name string, value Variable) {
	current, exists := st.table[name]
	if !exists {
		if st.parent != nil {
			st.parent.Set(name, value)
			return
		}
		panic("[Semantic] Variable '" + name + "' was not declared")
	}
	if current.IsFunction {
		panic("[Semantic] Cannot assign to function '" + name + "'")
	}
	if current.Immutable {
		panic("[Semantic] Cannot change the value of '" + name + "': variable is immutable")
	}
	if current.Type != value.Type {
		panic("[Semantic] Cannot assign " + value.Type + " to variable '" + name + "' of type " + current.Type)
	}
	current.Value = value.Value
	st.table[name] = current
}

// Get procura no escopo atual e, se não achar, sobe pelos pais.
func (st *SymbolTable) Get(name string) Variable {
	if variable, exists := st.table[name]; exists {
		return variable
	}
	if st.parent != nil {
		return st.parent.Get(name)
	}
	panic("[Semantic] Variable '" + name + "' was not declared")
}

// zeroValue devolve o valor inicial de uma variável declarada sem atribuição.
func zeroValue(varType string) any {
	switch varType {
	case "int":
		return 0
	case "string":
		return ""
	case "bool":
		return false
	default:
		panic("[Semantic] Unknown type '" + varType + "'")
	}
}

// CreateVariable declara uma variável, reservando espaço na tabela com o
// valor zero do tipo. Dispara erro se ela já existir.
func (st *SymbolTable) CreateVariable(name string, varType string) {
	if _, exists := st.table[name]; exists {
		panic("[Semantic] Variable '" + name + "' already declared")
	}
	st.table[name] = Variable{Value: zeroValue(varType), Type: varType, Immutable: false, Shift: st.NextShift()}
}

// CreateArgument declara um parâmetro de função no assembly. Ele já está
// na pilha (empilhado por quem chamou), acima do EBP: [EBP+offset].
func (st *SymbolTable) CreateArgument(name string, varType string, offset int) {
	if _, exists := st.table[name]; exists {
		panic("[Semantic] Variable '" + name + "' already declared")
	}
	st.table[name] = Variable{Type: varType, Shift: -offset}
}

// Declare cria uma variável já com valor, inferindo o tipo da expressão.
// Usado pelo "const x = expr", que declara e inicializa de uma vez.
func (st *SymbolTable) Declare(name string, value Variable, immutable bool) {
	if _, exists := st.table[name]; exists {
		panic("[Semantic] Variable '" + name + "' already declared")
	}
	st.table[name] = Variable{Value: value.Value, Type: value.Type, Immutable: immutable, Shift: st.NextShift()}
}

// CreateFunction registra uma função; o valor é o próprio nó FuncDec.
func (st *SymbolTable) CreateFunction(name string, decl *FuncDec) {
	if _, exists := st.table[name]; exists {
		panic("[Semantic] '" + name + "' already declared")
	}
	st.table[name] = Variable{Value: decl, Type: decl.ReturnType, IsFunction: true}
}

// Root sobe pelos pais até a tabela global.
func (st *SymbolTable) Root() *SymbolTable {
	for st.parent != nil {
		st = st.parent
	}
	return st
}
