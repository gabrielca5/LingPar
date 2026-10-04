package main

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
