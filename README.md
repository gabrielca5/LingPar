# LingPar

[![Compilation Status](https://compiler-tester.insper-comp.com.br/svg/gabrielca5/LingPar)](https://compiler-tester.insper-comp.com.br/svg/gabrielca5/LingPar)

Repositório para a matéria de LingPar

![Diagrama Sintático](https://compiler-tester.insper-comp.com.br/ds?version=v2.2)


## EBNF

```ebnf

PROGRAM = { STATEMENT } ;
BLOCK = "{", "\n", { STATEMENT }, "}" ;
STATEMENT = ("var", IDENTIFIER, TYPE, (ε | "=", BOOLEXPRESSION) | ("Println", "(", BOOLEXPRESSION, ")") | ("for", BOOLEXPRESSION, BLOCK) | ("if", BOOLEXPRESSION, BLOCK, (ε | "else", BLOCK) | ) | BLOCK | IDENTIFIER, "=", BOOLEXPRESSION | ε), "\n" ;
TYPE = "string" | "int" | "bool" ;
BOOLEXPRESSION = BOOLTERM, { "||", BOOLTERM } ;
BOOLTERM = RELEXPRESSION, { "&&", RELEXPRESSION } ;
RELEXPRESSION = EXPRESSION, { ( "==" | ">" | "<" ), EXPRESSION } ;
EXPRESSION = TERM, { ( "+" | "-" ), TERM } ;
TERM = FACTOR, { ( "*" | "/" ), FACTOR } ;
FACTOR = NUMBER | BOOLEAN | STRING | IDENTIFIER | ( "!" | "+" | "-" ), FACTOR | "(", BOOLEXPRESSION, ")" | "Scanln", "(", ")" ;
IDENTIFIER = LETTER, { LETTER | DIGIT | "_" } ;
STRING = '"', { "..." }, '"' ;
BOOLEAN = "true" | "false" ;
NUMBER = DIGIT, { DIGIT } ;
LETTER = "a" | "b" | ... | "z" | "A" | "B" | ... | "Z" ;
DIGIT = "0" | "1" | ... | "9" ;

```

## Testes

Programas de teste em `testes/`: `1_tipos` (os três tipos, concatenação,
comparações), `2_antigos` (programas dos roteiros anteriores), `3_erro_*`
(cada um dispara um erro de tipo diferente) e `4_entrada_string`
(if/for com string lida do `Scanln()`).

```sh
go build -o LingPar.exe .
./LingPar.exe testes/1_tipos.go.txt
printf 'segredo\nana\nfim\n' | ./LingPar.exe testes/4_entrada_string.go.txt
```
