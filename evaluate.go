package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

// evaluate.go concentra a passada de interpretação: todo método Evaluate
// e os helpers de tipo usados pela checagem semântica.
// A estrutura dos nós fica em ast.go; o Generate em codegen.go.

// ============================================================
// Helpers
// ============================================================
func intVar(value int) Variable    { return Variable{Value: value, Type: "int"} }
func strVar(value string) Variable { return Variable{Value: value, Type: "string"} }
func boolVar(value bool) Variable  { return Variable{Value: value, Type: "bool"} }

// nameOf extrai o nome do Identifier à esquerda de uma atribuição/declaração.
func nameOf(node Node, context string) string {
	target, ok := node.(Named)
	if !ok {
		panic("[Semantic] Left side of " + context + " is not a variable")
	}
	return target.Name()
}

// asString converte qualquer Variable para texto (concatenação e Println).
func asString(v Variable) string {
	switch value := v.Value.(type) {
	case int:
		return strconv.Itoa(value)
	case string:
		return value
	case bool:
		return strconv.FormatBool(value)
	case Instance:
		panic("[Semantic] Cannot convert struct '" + v.Type + "' to string")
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

// truthy resolve a condição de if/for, que precisa ser bool.
func truthy(v Variable, context string) bool {
	if v.Type != "bool" {
		panic("[Semantic] Condition of '" + context + "' must be bool, got " + v.Type)
	}
	return v.Value.(bool)
}

// ============================================================
// BaseNode
// ============================================================

func (b *BaseNode) Evaluate(st *SymbolTable) Variable { // ------------- BaseNode
	panic("[BaseNode] Evaluate not implemented for this node")
}

// ============================================================
// Valores
// ============================================================

func (i *IntVal) Evaluate(st *SymbolTable) Variable { // --------------- IntVal
	return intVar(i.Value.(int))
}

func (s *StrVal) Evaluate(st *SymbolTable) Variable { // --------------- StrVal
	return strVar(s.Value.(string))
}

func (b *BoolVal) Evaluate(st *SymbolTable) Variable { // -------------- BoolVal
	return boolVar(b.Value.(bool))
}

func (i *Identifier) Evaluate(st *SymbolTable) Variable { // ----------- Identifier
	variable := st.Get(i.Value.(string))
	if variable.IsFunction {
		panic("[Semantic] '" + i.Value.(string) + "' is a function, not a variable")
	}
	if variable.IsStruct {
		panic("[Semantic] '" + i.Value.(string) + "' is a type, not a variable")
	}
	return variable
}

var stdin = bufio.NewScanner(os.Stdin)

// Scan vira int quando o texto lido é numérico, string caso contrário.
func (s *Scan) Evaluate(st *SymbolTable) Variable { // ----------------- Scan
	if !stdin.Scan() {
		panic("[Semantic] Scanln expected a value")
	}
	text := stdin.Text()
	if value, err := strconv.Atoi(text); err == nil {
		return intVar(value)
	}
	return strVar(text)
}

// ============================================================
// Operadores
// ============================================================

func (u *UnOp) Evaluate(st *SymbolTable) Variable { // ----------------- UnOp
	value := u.Children[0].Evaluate(st)

	switch u.Value.(string) {
	case "PLUS":
		requireType("+", "int", value)
		return value
	case "MINUS":
		requireType("-", "int", value)
		return intVar(-value.Value.(int))
	case "NOT":
		requireType("!", "bool", value)
		return boolVar(!value.Value.(bool))
	default:
		panic("[UnOp] Unknown operator: " + u.Value.(string))
	}
}

func (b *BinOp) Evaluate(st *SymbolTable) Variable { // ---------------- BinOp
	left := b.Children[0].Evaluate(st)
	right := b.Children[1].Evaluate(st)
	operator := b.Value.(string)

	switch operator {

	// Relacionais: operandos do mesmo tipo, resultado bool.
	case "EQ", "LT", "GT":
		return compare(operator, left, right)

	// PLUS: soma de inteiros ou concatenação se algum lado for string.
	case "PLUS":
		if left.Type == "string" || right.Type == "string" {
			return strVar(asString(left) + asString(right))
		}
		requireType("+", "int", left, right)
		return intVar(left.Value.(int) + right.Value.(int))

	// Aritméticos e bitwise.
	case "MINUS":
		requireType("-", "int", left, right)
		return intVar(left.Value.(int) - right.Value.(int))
	case "MULT":
		requireType("*", "int", left, right)
		return intVar(left.Value.(int) * right.Value.(int))
	case "DIV":
		requireType("/", "int", left, right)
		if right.Value.(int) == 0 {
			panic("[Semantic] Division by zero")
		}
		return intVar(left.Value.(int) / right.Value.(int))
	case "XOR":
		requireType("^", "int", left, right)
		return intVar(left.Value.(int) ^ right.Value.(int))

	// Lógicos: bool -> bool.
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

// compare trata EQ, LT e GT do BinOp. int e string aceitam os três;
// bool só aceita igualdade.
func compare(operator string, left Variable, right Variable) Variable {
	if left.Type != right.Type {
		panic("[Semantic] Cannot compare " + left.Type + " with " + right.Type)
	}
	if _, isStruct := left.Value.(Instance); isStruct {
		panic("[Semantic] Cannot compare values of struct '" + left.Type + "'")
	}
	switch left.Type {
	case "int":
		return boolVar(ordered(operator, left.Value.(int), right.Value.(int)))
	case "string":
		return boolVar(ordered(operator, left.Value.(string), right.Value.(string)))
	default: // bool: só igualdade
		if operator != "EQ" {
			panic("[Semantic] Operator '" + operator + "' is not defined for bool")
		}
		return boolVar(left.Value.(bool) == right.Value.(bool))
	}
}

// ordered aplica EQ / LT / GT a qualquer tipo ordenável.
func ordered[T int | string](operator string, l T, r T) bool {
	switch operator {
	case "EQ":
		return l == r
	case "LT":
		return l < r
	default:
		return l > r
	}
}

// ============================================================
// Declarações e atribuição
// ============================================================

func (v *VarDec) Evaluate(st *SymbolTable) Variable { // --------------- VarDec
	name := nameOf(v.Children[0], "variable declaration")
	st.CreateVariable(name, v.Value.(string))
	if len(v.Children) > 1 {
		st.Set(name, v.Children[1].Evaluate(st))
	}
	return Variable{}
}

func (c *ConstDecl) Evaluate(st *SymbolTable) Variable { // ------------ ConstDecl
	name := nameOf(c.Children[0], "const declaration")
	st.Declare(name, c.Children[1].Evaluate(st), true)
	return Variable{}
}

func (a *Assignment) Evaluate(st *SymbolTable) Variable { // ----------- Assignment
	value := a.Children[1].Evaluate(st)
	if field, ok := a.Children[0].(*FieldAccess); ok {
		field.Assign(st, value)
		return Variable{}
	}
	st.Set(nameOf(a.Children[0], "assignment"), value)
	return Variable{}
}

// ============================================================
// Structs
// ============================================================

// StructDec só registra o molde; nenhuma memória é criada aqui. Os tipos dos
// atributos precisam ser primitivos ou structs declaradas antes, o que
// também impede uma struct de conter a si mesma.
func (s *StructDec) Evaluate(st *SymbolTable) Variable { // ------------ StructDec
	name := s.Value.(string)
	seen := map[string]bool{}
	for _, child := range s.Children {
		field := child.(*VarDec)
		fieldName := nameOf(field.Children[0], "field declaration")
		fieldType := field.Value.(string)
		if seen[fieldName] {
			panic("[Semantic] Field '" + fieldName + "' declared more than once in struct '" + name + "'")
		}
		seen[fieldName] = true
		if fieldType == name {
			panic("[Semantic] Struct '" + name + "' cannot contain itself")
		}
		if !st.isType(fieldType) {
			panic("[Semantic] Unknown type '" + fieldType + "' for field '" + fieldName + "' of struct '" + name + "'")
		}
	}
	st.CreateStruct(name, s)
	return Variable{}
}

// resolve avalia a expressão à esquerda do "." e devolve a variável base,
// a instância e o atributo pedido.
func (f *FieldAccess) resolve(st *SymbolTable) (Variable, Instance, Variable) {
	fieldName := f.Value.(string)
	base := f.Children[0].Evaluate(st)
	instance, ok := base.Value.(Instance)
	if !ok {
		panic("[Semantic] Cannot access field '" + fieldName + "' of non-struct type " + base.Type)
	}
	field, exists := instance[fieldName]
	if !exists {
		panic("[Semantic] Struct '" + base.Type + "' has no field '" + fieldName + "'")
	}
	return base, instance, field
}

// O atributo herda a imutabilidade da base: em "const c = x", c.a também é imutável.
func (f *FieldAccess) Evaluate(st *SymbolTable) Variable { // ---------- FieldAccess
	base, _, field := f.resolve(st)
	field.Immutable = base.Immutable
	return field
}

// Assign grava no atributo, checando o tipo declarado na struct.
func (f *FieldAccess) Assign(st *SymbolTable, value Variable) {
	fieldName := f.Value.(string)
	base, instance, field := f.resolve(st)
	if base.Immutable {
		panic("[Semantic] Cannot change field '" + fieldName + "': variable is immutable")
	}
	if field.Type != value.Type {
		panic("[Semantic] Cannot assign " + value.Type + " to field '" + fieldName + "' of type " + field.Type)
	}
	field.Value = copyValue(value.Value)
	instance[fieldName] = field
}

// ============================================================
// Comandos
// ============================================================

func (p *Print) Evaluate(st *SymbolTable) Variable { // ---------------- Print
	fmt.Println(asString(p.Children[0].Evaluate(st)))
	return Variable{}
}

func (n *NoOp) Evaluate(st *SymbolTable) Variable { // ----------------- NoOp
	return Variable{}
}

func (r *Return) Evaluate(st *SymbolTable) Variable { // --------------- Return
	return r.Child.Evaluate(st)
}

// ============================================================
// Controle de fluxo
// ============================================================

func (i *If) Evaluate(st *SymbolTable) Variable { // ------------------- If
	if truthy(i.Children[0].Evaluate(st), "if") {
		return i.Children[1].Evaluate(NewSymbolTable(st))
	}
	return Variable{}
}

func (ie *IfElse) Evaluate(st *SymbolTable) Variable { // -------------- IfElse
	if truthy(ie.Children[0].Evaluate(st), "if") {
		return ie.Children[1].Evaluate(NewSymbolTable(st))
	}
	return ie.Children[2].Evaluate(NewSymbolTable(st))
}

func (f *For) Evaluate(st *SymbolTable) Variable { // ------------------ For
	f.Children[0].Evaluate(st)
	for truthy(f.Children[1].Evaluate(st), "for") {
		if result := f.Children[3].Evaluate(NewSymbolTable(st)); result.Type != "" {
			return result
		}
		f.Children[2].Evaluate(st)
	}
	return Variable{}
}

func (b *Block) Evaluate(st *SymbolTable) Variable { // ---------------- Block
	for _, child := range b.Children {
		switch child.(type) {
		case *Return:
			return child.Evaluate(st)
		case *Block: // bloco solto: escopo novo encadeado
			if result := child.Evaluate(NewSymbolTable(st)); result.Type != "" {
				return result
			}
		case *If, *IfElse, *For: // podem conter um return lá dentro
			if result := child.Evaluate(st); result.Type != "" {
				return result
			}
		default:
			child.Evaluate(st)
		}
	}
	return Variable{}
}

func (f *FuncDec) Evaluate(st *SymbolTable) Variable { // -------------- FuncDec
	st.CreateFunction(nameOf(f.Children[0], "function declaration"), f)
	return Variable{}
}

func (f *FuncCall) Evaluate(st *SymbolTable) Variable { // ------------- FuncCall
	global := st.Root()
	function, exists := global.table[f.Name]
	if !exists || !function.IsFunction {
		panic("[Semantic] Function '" + f.Name + "' was not declared")
	}

	decl := function.Value.(*FuncDec)
	params := decl.Children[1 : len(decl.Children)-1] // entre o Identifier e o Block
	body := decl.Children[len(decl.Children)-1]

	if len(f.Children) != len(params) {
		panic(fmt.Sprintf("[Semantic] Function '%s' expects %d arguments, got %d",
			f.Name, len(params), len(f.Children)))
	}

	// Escopo da chamada encadeado na global, não em quem chamou:
	// a função não enxerga as variáveis locais do chamador.
	local := NewSymbolTable(global)
	for i, param := range params {
		value := f.Children[i].Evaluate(st)                                // argumento avaliado no escopo de quem chama
		param.Evaluate(local)                                              // VarDec declara o parâmetro
		local.Set(nameOf(param.(*VarDec).Children[0], "parameter"), value) // Set checa o tipo
	}

	result := body.Evaluate(local)

	if decl.ReturnType == "" {
		if result.Type != "" {
			panic("[Semantic] Function '" + f.Name + "' has no return type and cannot return a value")
		}
		return Variable{}
	}
	if result.Type == "" {
		panic("[Semantic] Function '" + f.Name + "' must return " + decl.ReturnType)
	}
	if result.Type != decl.ReturnType {
		panic("[Semantic] Function '" + f.Name + "' must return " + decl.ReturnType + ", got " + result.Type)
	}
	return Variable{Value: result.Value, Type: result.Type}
}
