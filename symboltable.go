package main

// Variable é um wrapper para as características de uma variável.
// Value agora é "any" (int, string ou bool) e Type guarda o tipo
// declarado, usado pela checagem de tipos da etapa semântica.
type Variable struct {
	Value     any
	Type      string
	Immutable bool
	Shift     int // deslocamento da variável na pilha (para o código assembly)
}

// SymbolTable armazena as variáveis do programa em execução.
type SymbolTable struct {
	table map[string]Variable
	shift int // deslocamento atual da pilha (para o código assembly)
}

func (st *SymbolTable) NextShift() int {
	st.shift += 4 // cada variável ocupa 4 bytes na pilha
	return st.shift
}

// CurrentShift devolve quanto da pilha já foi usado, sem alterar nada.
func (st *SymbolTable) CurrentShift() int {
	return st.shift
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

// Get retorna a variável completa (valor + tipo). Dispara erro semântico
// se ela não tiver sido declarada.
func (st *SymbolTable) Get(name string) Variable {
	variable, exists := st.table[name]
	if !exists {
		panic("[Semantic] Variable '" + name + "' was not declared")
	}
	return variable
}

// CreateVariable declara uma variável, reservando espaço na tabela com o
// valor zero do tipo. Dispara erro se ela já existir.
func (st *SymbolTable) CreateVariable(name string, varType string) {
	if _, exists := st.table[name]; exists {
		panic("[Semantic] Variable '" + name + "' already declared")
	}
	st.table[name] = Variable{Value: zeroValue(varType), Type: varType, Immutable: false, Shift: st.NextShift()}
}

// Declare cria uma variável já com valor, inferindo o tipo da expressão.
// Usado pelo "const x = expr", que declara e inicializa de uma vez.
func (st *SymbolTable) Declare(name string, value Variable, immutable bool) {
	if _, exists := st.table[name]; exists {
		panic("[Semantic] Variable '" + name + "' already declared")
	}
	st.table[name] = Variable{Value: value.Value, Type: value.Type, Immutable: immutable, Shift: st.NextShift()}
}

// Set atualiza o valor de uma variável já declarada. Valida declaração
// prévia, imutabilidade e compatibilidade de tipos.
func (st *SymbolTable) Set(name string, value Variable) {
	current, exists := st.table[name]
	if !exists {
		panic("[Semantic] Variable '" + name + "' was not declared")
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
