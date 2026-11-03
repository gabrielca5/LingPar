package main

// Variable é um wrapper para as características de uma variável.
// Value agora é "any" (int, string ou bool) e Type guarda o tipo
// declarado, usado pela checagem de tipos da etapa semântica.
type Variable struct {
	Value      any
	Type       string
	Immutable  bool
	IsFunction bool // true quando Value guarda um *FuncDec
	IsStruct   bool // true quando Value guarda um *StructDec (o molde)
	Shift      int
}

// Instance é o valor concreto de uma struct: um Variable por atributo.
// Como map é referência em Go, "x.a.b = 1" altera a instância no lugar;
// cópias (atribuição, passagem de argumento) passam por copyValue.
type Instance map[string]Variable

// copyValue dá semântica de valor às structs: instâncias são clonadas
// recursivamente, os demais valores voltam como estão.
func copyValue(value any) any {
	instance, ok := value.(Instance)
	if !ok {
		return value
	}
	clone := make(Instance, len(instance))
	for name, field := range instance {
		field.Value = copyValue(field.Value)
		clone[name] = field
	}
	return clone
}

// SymbolTable armazena as variáveis do programa em execução.
type SymbolTable struct {
	table  map[string]Variable
	parent *SymbolTable // escopo de fora; nil na tabela global
	shift  int
}

func (st *SymbolTable) NextShift() int {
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
	if current.IsStruct {
		panic("[Semantic] Cannot assign to type '" + name + "'")
	}
	if current.Immutable {
		panic("[Semantic] Cannot change the value of '" + name + "': variable is immutable")
	}
	if current.Type != value.Type {
		panic("[Semantic] Cannot assign " + value.Type + " to variable '" + name + "' of type " + current.Type)
	}
	current.Value = copyValue(value.Value)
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
// Para structs, é aqui que o molde vira objeto: cria uma Instance nova com
// o valor zero de cada atributo (recursivamente, nas structs aninhadas).
func (st *SymbolTable) zeroValue(varType string) any {
	switch varType {
	case "int":
		return 0
	case "string":
		return ""
	case "bool":
		return false
	}
	decl := st.structDec(varType)
	if decl == nil {
		panic("[Semantic] Unknown type '" + varType + "'")
	}
	instance := Instance{}
	for _, child := range decl.Children {
		field := child.(*VarDec)
		fieldType := field.Value.(string)
		instance[nameOf(field.Children[0], "field declaration")] = Variable{Value: st.zeroValue(fieldType), Type: fieldType}
	}
	return instance
}

// structDec devolve o molde da struct com esse nome, ou nil se não existir.
// Structs só são declaradas no escopo global.
func (st *SymbolTable) structDec(name string) *StructDec {
	if definition, exists := st.Root().table[name]; exists && definition.IsStruct {
		return definition.Value.(*StructDec)
	}
	return nil
}

// isType diz se o nome é um tipo primitivo ou uma struct já declarada.
func (st *SymbolTable) isType(name string) bool {
	switch name {
	case "int", "string", "bool":
		return true
	}
	return st.structDec(name) != nil
}

// CreateVariable declara uma variável, reservando espaço na tabela com o
// valor zero do tipo. Dispara erro se ela já existir.
func (st *SymbolTable) CreateVariable(name string, varType string) {
	if _, exists := st.table[name]; exists {
		panic("[Semantic] Variable '" + name + "' already declared")
	}
	st.table[name] = Variable{Value: st.zeroValue(varType), Type: varType, Immutable: false, Shift: st.NextShift()}
}

// Declare cria uma variável já com valor, inferindo o tipo da expressão.
// Usado pelo "const x = expr", que declara e inicializa de uma vez.
func (st *SymbolTable) Declare(name string, value Variable, immutable bool) {
	if _, exists := st.table[name]; exists {
		panic("[Semantic] Variable '" + name + "' already declared")
	}
	st.table[name] = Variable{Value: copyValue(value.Value), Type: value.Type, Immutable: immutable, Shift: st.NextShift()}
}

// CreateFunction registra uma função; o valor é o próprio nó FuncDec.
func (st *SymbolTable) CreateFunction(name string, decl *FuncDec) {
	if _, exists := st.table[name]; exists {
		panic("[Semantic] '" + name + "' already declared")
	}
	st.table[name] = Variable{Value: decl, Type: decl.ReturnType, IsFunction: true}
}

// CreateStruct registra o molde de uma struct; o valor é o nó StructDec.
func (st *SymbolTable) CreateStruct(name string, decl *StructDec) {
	if _, exists := st.table[name]; exists {
		panic("[Semantic] '" + name + "' already declared")
	}
	st.table[name] = Variable{Value: decl, Type: name, IsStruct: true}
}

// Root sobe pelos pais até a tabela global.
func (st *SymbolTable) Root() *SymbolTable {
	for st.parent != nil {
		st = st.parent
	}
	return st
}
