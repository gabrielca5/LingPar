# LingPar: guia do compilador

Compilador de um subconjunto de Go, escrito em Go (`go 1.26.5`).
Hoje **interpreta** a AST (`Evaluate`) e está migrando para **gerar assembly x86** (`Generate`).

**Índice:** [Status](#status) · [Mapa do código](#mapa-do-código) · [Receita: nova feature](#receita-adicionar-uma-feature) · [Gramática](#gramática) · [AST](#ast) · [Geração de código](#geração-de-código) · [Erros semânticos](#erros-semânticos) · [Pendências](#pendências)

---

## Status

```
Evaluate  ████████████████████  16/16 nós   ✅ completo
Generate  ██████████▒▒░░░░░░░░   8/16 nós   🚧 em andamento  (+2 provisórios)
```

| Legenda | |
|:-:|---|
| ✅ | pronto |
| ⚠️ | existe, mas é provisório |
| ❌ | não implementado |

---

## Mapa do código

```
                ┌───────────┐   ┌─────────┐   ┌──────────────┐   ┌────────────┐
 arquivo .go ─▶ │  PrePro   │ ─▶│  Lexer  │ ─▶│    Parser    │ ─▶│ AST (Block)│
                │  Filter   │   │selectNext│  │ parseProgram │   └─────┬──────┘
                └───────────┘   └─────────┘   └──────────────┘         │
                 prepro.go       lexer.go        parser.go             │
                                                         ┌─────────────┴─────────────┐
                                                         ▼                           ▼
                                                  Evaluate(st)               Generate(st)
                                                  interpreta                 code.Dump → .asm
                                                  evaluate.go                codegen.go
```

| Arquivo | Responsabilidade | Onde mexer quando… |
|---|---|---|
| [main.go](../main.go) | Lê o arquivo, pré-processa, chama `Run`, avalia a raiz | …mudar a entrada/saída do compilador |
| [prepro.go](../prepro.go) | Remove `//` e resolve `define NOME = VALOR` por substituição | …mexer em comentários/macros |
| [lexer.go](../lexer.go) | Texto → tokens (`selectNext`, `peek` para tokens de 2 chars) | …criar um token ou palavra reservada |
| [parser.go](../parser.go) | Descida recursiva; monta a AST | …mudar a gramática |
| [ast.go](../ast.go) | **Só a estrutura**: interfaces, `BaseNode`, nós e construtores | …criar um nó novo |
| [evaluate.go](../evaluate.go) | Todos os `Evaluate` + helpers de tipo (`requireType`, `truthy`, …) | …mudar a semântica/execução |
| [codegen.go](../codegen.go) | `Code` (buffer), `Dump` e todos os `Generate` | …gerar assembly |
| [symboltable.go](../symboltable.go) | `Variable` e `SymbolTable` | …mudar como variáveis são guardadas |

---

## Receita: adicionar uma feature

Siga o fluxo do pipeline, um arquivo por vez:

- [ ] **1. Token**: em [lexer.go](../lexer.go), adicione em `singleCharTokens` (1 caractere), `reservedWords` (palavra) ou um `case` em `selectNext` (2+ caracteres).
- [ ] **2. Gramática**: atualize o EBNF [abaixo](#gramática) *antes* de codar o parser.
- [ ] **3. Parser**: em [parser.go](../parser.go), crie uma função `parseX` e chame-a no `switch` de [`parseStatement`](../parser.go#L86) (comandos), ou acrescente o token no nível certo de precedência (operadores). Use `p.expect(TOKEN, msg)` para exigir e consumir tokens.
- [ ] **4. Nó**: em [ast.go](../ast.go), crie a struct embutindo `BaseNode` + construtor.
- [ ] **5. Evaluate**: em [evaluate.go](../evaluate.go), implemente a semântica e as checagens de tipo (`panic("[Semantic] ...")`).
- [ ] **6. Generate**: em [codegen.go](../codegen.go), siga a [convenção de registradores](#convenções).
- [ ] **7. Docs**: atualize a [tabela da AST](#ast) e o [Status](#status).

> [!TIP]
> Esqueceu o passo 5 ou 6? O `BaseNode` dá `panic` com o nome do método faltante, então o erro aparece logo no primeiro teste.

---

## Gramática

```ebnf
(* ---------- estrutura ---------- *)
PROGRAM    = { STATEMENT, END } ;
BLOCK      = "{", END, { STATEMENT, END }, "}" ;
STATEMENT  = ε | ASSIGNMENT | VARDEC | CONSTDEC | PRINT | IF | FOR | BLOCK ;

(* ---------- comandos ---------- *)
ASSIGNMENT = IDEN, "=", BEXPR ;
VARDEC     = "var", IDEN, TYPE, [ "=", BEXPR ] ;
CONSTDEC   = "const", IDEN, "=", BEXPR ;
PRINT      = "Println", "(", BEXPR, ")" ;
IF         = "if", BEXPR, BLOCK, [ "else", BLOCK ] ;
FOR        = "for", ( BEXPR | ASSIGNMENT, ";", BEXPR, ";", ASSIGNMENT ), BLOCK ;

(* ---------- expressões (menor → maior precedência) ---------- *)
BEXPR      = BTERM, { "||", BTERM } ;
BTERM      = REXPR, { "&&", REXPR } ;
REXPR      = EXPR, { ( "==" | "<" | ">" ), EXPR } ;
EXPR       = TERM, { ( "+" | "-" | "^" ), TERM } ;
TERM       = FACTOR, { ( "*" | "/" ), FACTOR } ;
FACTOR     = ( "+" | "-" | "!" ), FACTOR | PRIMARY ;
PRIMARY    = INT | STR | BOOL | IDEN | "(", BEXPR, ")" | "Scanln", "(", ")" ;
```

### Regra → função do parser

| Regra | Função | Operadores |
|---|---|---|
| `BEXPR` | [`parseBExpr`](../parser.go#L218) | `\|\|` |
| `BTERM` | [`parseBTerm`](../parser.go#L223) | `&&` |
| `REXPR` | [`parseRexpr`](../parser.go#L228) | `==` `<` `>` |
| `EXPR` | [`parseExpression`](../parser.go#L233) | `+` `-` `^` |
| `TERM` | [`parseTerm`](../parser.go#L238) | `*` `/` |
| `FACTOR` | [`parseFactor`](../parser.go#L243) | unários `+` `-` `!` |
| `PRIMARY` | [`parsePrimary`](../parser.go#L253) | literais, `IDEN`, `( )`, `Scanln()` |
| `STATEMENT` | [`parseStatement`](../parser.go#L86) | |
| `VARDEC` | [`parseVarDec`](../parser.go#L122) | |
| `ASSIGNMENT` | [`parseAssignment`](../parser.go#L114) | |
| `BLOCK` | [`parseBlock`](../parser.go#L69) | |
| `PROGRAM` | [`parseProgram`](../parser.go#L57) | |
| `CONSTDEC` | [`parseConstDec`](../parser.go#L141) | |
| `PRINT` | [`parsePrint`](../parser.go#L149) | |
| `IF` | [`parseIf`](../parser.go#L158) | |
| `FOR` | [`parseFor`](../parser.go#L171) | |

> Os 5 níveis binários (`BEXPR`…`TERM`) usam o mesmo helper [`parseBinaryLevel`](../parser.go#L197): para mudar precedência, basta trocar a lista de operadores de um nível.

> [!NOTE]
> - **Quebras de linha contam**: viram o token `END`.
> - **`for` curto vs. completo**: [`isAssignmentAhead`](../parser.go#L31) copia o estado do lexer e olha dois tokens à frente (`IDEN` seguido de `=`?).

### Tokens

| Grupo | Tokens |
|---|---|
| Literais | `INT` `STR` `BOOL` `IDEN` `TYPE` |
| Aritméticos | `PLUS` `MINUS` `MULT` `DIV` `XOR` |
| Relacionais | `EQ` `LT` `GT` |
| Lógicos | `AND` `OR` `NOT` |
| Pontuação | `ASSIGN` `OPEN_PAR` `CLOSE_PAR` `OPEN_BRACE` `CLOSE_BRACE` `SEMICOLON` |
| Controle | `END` `EOF` |
| Reservadas | `PRINT` `SCAN` `VAR` `CONST` `IF` `ELSE` `FOR` |

---

## AST

Todo nó é um ponteiro para uma struct que embute `BaseNode` (`Value any`, `Children []Node`):

```go
type Node interface {
	Evaluate(st *SymbolTable) Variable
	Generate(st *SymbolTable)
}
```

- `BaseNode` tem fallbacks com `panic` para os dois métodos.
- A interface `Named` (implementada por `Identifier`) permite que `nameOf` pegue o nome do lado esquerdo de atribuições/declarações.

### Nós

| Nó | `Children` | `Evaluate` | `Generate` |
|---|---|---|---|
| **Valores** | | | |
| `IntVal` | — | valor `int` | ✅ `mov eax, N` |
| `BoolVal` | — | valor `bool` | ✅ `mov eax, 0/1` |
| `StrVal` | — | valor `string` | ❌ |
| `Identifier` | — | `st.Get` | ⚠️ usa `[nome]` |
| `Scan` | — | stdin → `int` se numérico, senão `string` | ❌ |
| **Operadores** | | | |
| `UnOp` | `[expr]` | `+` `-` (int), `!` (bool) | ✅ `neg` / `xor eax, 1` |
| `BinOp` | `[esq, dir]` | aritméticos, relacionais, lógicos; `+` concatena strings | ✅ `push`/`pop` + op |
| **Comandos** | | | |
| `VarDec` | `[iden]` ou `[iden, expr]` | `CreateVariable` + `Set` opcional | ⚠️ usa `[nome]` |
| `ConstDecl` | `[iden, expr]` | `Declare(..., immutable=true)` | ❌ |
| `Assignment` | `[iden, expr]` | `Set` | ❌ |
| `Print` | `[expr]` | `fmt.Println` | ❌ |
| **Controle de fluxo** | | | |
| `If` | `[cond, bloco]` | executa se `true` | ✅ `cmp` + `je` |
| `IfElse` | `[cond, then, else]` | um dos dois blocos | ✅ `je` / `jmp` |
| `For` | `[init, cond, inc, bloco]` | loop | ✅ labels `for_start`/`for_end` |
| `Block` | `[stmt…]` | avalia cada filho | ✅ gera cada filho |
| `NoOp` | — | nada | ❌ (deve gerar nada) |

### Exemplo: `x = 1 + 2 * 3`

```
Assignment
├── Identifier "x"
└── BinOp "PLUS"
    ├── IntVal 1
    └── BinOp "MULT"
        ├── IntVal 2
        └── IntVal 3
```

---

## Tabela de símbolos

```go
type Variable struct { Value any; Type string; Immutable bool }
type SymbolTable struct { table map[string]Variable }
```

| Método | Faz | Erro se… |
|---|---|---|
| `Get(nome)` | lê a variável | não declarada |
| `CreateVariable(nome, tipo)` | declara com valor zero (`0`, `""`, `false`) | já existe |
| `Declare(nome, valor, imut)` | declara já com valor (usado por `const`) | já existe |
| `Set(nome, valor)` | atualiza | não declarada · imutável · tipo diferente |

---

## Geração de código

### Convenções

| Regra | Detalhe |
|---|---|
| Resultado | Todo nó que retorna valor deixa o resultado em **`eax`** |
| Binários | `eax` = esquerdo, `ebx` = direito |
| Booleanos | `0` = false, `1` = true |
| Saída | `code.Append(...)` acumula; `code.Dump(arquivo)` grava `header + instruções + footer` |

### Templates de referência

<details>
<summary><b>BinOp</b>: avaliar os dois lados</summary>

```nasm
; <gera esquerdo>       → eax
push eax
; <gera direito>        → eax
mov ebx, eax
pop eax
add eax, ebx            ; ou sub / imul / and / or / xor
; DIV:  cdq  +  idiv ebx
; EQ/LT/GT: cmp eax, ebx  +  sete/setl/setg al  +  movzx eax, al
```
</details>

<details>
<summary><b>If / IfElse</b></summary>

```nasm
; <gera condição>       → eax
cmp eax, 0
je else_N               ; If simples: je endif_N
; <bloco then>
jmp endif_N
else_N:
; <bloco else>
endif_N:
```
</details>

<details>
<summary><b>For</b></summary>

```nasm
; <init>
for_start_N:
; <condição>            → eax
cmp eax, 0
je for_end_N
; <bloco>
; <incremento>
jmp for_start_N
for_end_N:
```
</details>

<details>
<summary><b>Variáveis (proposta, ainda não implementada)</b></summary>

```nasm
; VarDec      → push dword 0            ; reserva 4 bytes, Offset += 4
; Identifier  → mov eax, [ebp-Offset]
; Assignment  → <expr> ; mov [ebp-Offset], eax
```
</details>

---

## Erros semânticos

Detectados no `Evaluate`, sempre com `panic("[Semantic] ...")`.

| Situação | Exemplo que falha |
|---|---|
| Condição não-`bool` em `if`/`for` | `if 1 { ... }` |
| Comparação entre tipos diferentes | `1 == "a"` |
| `<` / `>` com `bool` | `true < false` |
| Aritmética (exceto `+`) fora de `int` | `"a" * 2` |
| Divisão por zero | `x = 1 / 0` |
| Variável não declarada | `y = 3` sem `var y` |
| Redeclaração | `var x int` duas vezes |
| Tipo incompatível na atribuição | `var x int` → `x = "a"` |
| Escrita em `const` | `const c = 1` → `c = 2` |

> `+` com **qualquer** lado `string` concatena, então `"a" + 1` é válido.

---

## Pendências

### 🔴 Bloqueia o Generate

- [ ] **Modelo de memória das variáveis** (pilha com `ebp`)
  - [ ] Adicionar `Offset int` em `Variable` e um contador em `SymbolTable`
  - [ ] `VarDec` → `push dword 0`
  - [ ] `Identifier` → `mov eax, [ebp-Offset]`
  - [ ] `Assignment` → `mov [ebp-Offset], eax`
- [ ] `VarDec.Generate` deve chamar `st.CreateVariable` em vez de depender do `Evaluate`
- [ ] Usar `SymbolTable`s **separadas** para `Evaluate` e `Generate`
- [ ] Preencher `header` / `footer` conforme o roteiro ([codegen.go:28-32](../codegen.go#L28-L32))

### 🟡 Generate faltando

- [ ] `Print`
- [ ] `Assignment`
- [ ] `ConstDecl`
- [ ] `Scan`
- [ ] `StrVal`
- [ ] `NoOp` (método vazio)

### 🟢 Ajustes no codegen

- [ ] `Dump` separa instruções com `"\n\n"`; trocar por `"\n"` com quebra final ([codegen.go:52](../codegen.go#L52))
- [ ] Considerar `ecx` no lugar de `ebx` no `BinOp` (`ebx` é callee-saved no cdecl)

### ⚪ Limpeza

- [x] ~~Unificar os contadores de label~~ (só `code.NewLabel`, um id por if/for)
- [x] ~~`main.go`: variável local `code` sombreava a global~~ (renomeada para `source`)
- [x] ~~`lexer.go`: corrigir o comentário do `;`~~
- [x] ~~`lexer.go`: remover `case` duplicados de `&` e `|`~~
- [x] ~~`lexer.go`: identificadores não podem começar com `_`~~ (já garantido por `unicode.IsLetter`)
