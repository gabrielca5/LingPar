# LingPar

[![Compilation Status](https://compiler-tester.insper-comp.com.br/svg/gabrielca5/LingPar)](https://compiler-tester.insper-comp.com.br/svg/gabrielca5/LingPar)

Repositório para a matéria de LingPar

![Diagrama Sintático](https://compiler-tester.insper-comp.com.br/ds?version=v2.3)


## EBNF

```ebnf
PROGRAM = { ( VARDEC | FUNCDEC | ε ), "\n" } ;
FUNCDEC = "func", IDENTIFIER, "(", ( IDENTIFIER, TYPE, { ",", IDENTIFIER, TYPE } | ε ), ")", ( TYPE | ε ), BLOCK ;
BLOCK = "{", "\n", { STATEMENT, }, "}" ;
STATEMENT = ( "return", BOOLEXPRESSION | ( "Println", "(", BOOLEXPRESSION, ")" ) | ( "for", BOOLEXPRESSION, STATEMENT ) | ( "if", BOOLEXPRESSION, BLOCK, ( ε | "else", BLOCK ) ) | ( IDENTIFIER, ( "=", BOOLEXPRESSION | "(", ( BOOLEXPRESSION, { ",", BOOLEXPRESSION } | ε ), ")" ) ) | BLOCK | VARDEC | ε ), "\n" ;
VARDEC = "var", IDENTIFIER, TYPE, ( "=", BOOLEXPRESSION | ε ) ;
TYPE = "string" | "int" | "bool" ;
BOOLEXPRESSION = BOOLTERM, { "||", BOOLTERM } ;
BOOLTERM = RELEXPRESSION, { "&&", RELEXPRESSION } ;
RELEXPRESSION = EXPRESSION, { ( "==" | ">" | "<" ), EXPRESSION } ;
EXPRESSION = TERM, { ( "+" | "-" ), TERM } ;
TERM = FACTOR, { ( "*" | "/" ), FACTOR } ;
FACTOR = NUMBER | STRING | BOOLEAN | IDENTIFIER, ( "(", ( BOOLEXPRESSION, { ",", BOOLEXPRESSION } | ε ), ")" | ε ) | ( "!" | "+" | "-" ), FACTOR | "(", BOOLEXPRESSION, ")" | "Scanln", "(", ")" ;
IDENTIFIER = LETTER, { LETTER | DIGIT | "_" } ;
STRING = '"', { "..." }, '"' ;
BOOLEAN = "true" | "false" ;
NUMBER = DIGIT, { DIGIT } ;
LETTER = "a" | ... | "z" | "A" | ... | "Z" ;
DIGIT = "0" | ... | "9" ;
```

No nível global só são aceitas declarações de variáveis e funções. A função
`main` é obrigatória e é chamada automaticamente. Funções sem tipo de retorno
não podem usar `return`.

## Uso

```sh
go build -o LingPar.exe .
./LingPar.exe programa.go          # interpreta (v2.x)
./LingPar.exe programa.go --asm    # gera assembly NASM (v3.x)
```

No assembly (sem strings), cada função vira o procedimento `func_<nome>`.
Quem chama empilha os argumentos de trás pra frente e faz `call`. A função
salva e zera o EBP/ESP no início e os reestabelece antes do `ret`. Dentro
dela, `[EBP+4]` é o endereço de retorno e os argumentos ficam em `[EBP+8]`,
`[EBP+12]`, ..., na ordem da declaração. As locais ficam em `[EBP-4]`,
`[EBP-8]`, ... O retorno volta em EAX. As globais ficam na seção `.data`
(`global_<nome>`), já que o EBP muda a cada chamada.

```sh
./LingPar.exe testes/asm_funcoes.go --asm
nasm -f elf32 testes/asm_funcoes.asm -o prog.o && gcc -m32 -no-pie prog.o -o prog && ./prog
```

## Testes

Programas de teste em `testes/`:

- `1_tipos`: os três tipos, concatenação, comparações
- `2_antigos`: programas dos roteiros anteriores
- `3_erro_*`: cada um dispara um erro de tipo diferente
- `4_entrada_string`: if/for com string lida do `Scanln()`
- `basico`: exemplo do roteiro 9 (escopo global, local e de bloco)
- `recursao`: fatorial recursivo
- `asm_funcoes`: geração de código de funções (ordem dos argumentos, globais, recursão, chamada adiante, escopo de bloco)
- `erro_nargs`, `erro_tipo_arg`, `erro_func_inexistente`, `erro_escopo`: erros de chamada de função e escopo

```sh
./LingPar.exe testes/basico.go
printf 'segredo\nana\nfim\n' | ./LingPar.exe testes/4_entrada_string.go.txt
```
