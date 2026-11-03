# LingPar

[![Compilation Status](https://compiler-tester.insper-comp.com.br/svg/gabrielca5/LingPar)](https://compiler-tester.insper-comp.com.br/svg/gabrielca5/LingPar)

Repositório para a matéria de LingPar

![Diagrama Sintático](https://compiler-tester.insper-comp.com.br/ds?version=v2.2)


## EBNF

```ebnf

PROGRAM = { STATEMENT } ;
BLOCK = "{", "\n", { STATEMENT }, "}" ;
STATEMENT = ("var", IDENTIFIER, TYPE, (ε | "=", BOOLEXPRESSION) | ("Println", "(", BOOLEXPRESSION, ")") | ("for", BOOLEXPRESSION, BLOCK) | ("if", BOOLEXPRESSION, BLOCK, (ε | "else", BLOCK) | ) | BLOCK | IDENTIFIER, "=", BOOLEXPRESSION | ε), "\n" ;
TYPE = "string" | "int" | "bool" | "float" ;
BOOLEXPRESSION = BOOLTERM, { "||", BOOLTERM } ;
BOOLTERM = RELEXPRESSION, { "&&", RELEXPRESSION } ;
RELEXPRESSION = EXPRESSION, { ( "==" | ">" | "<" ), EXPRESSION } ;
EXPRESSION = TERM, { ( "+" | "-" ), TERM } ;
TERM = FACTOR, { ( "*" | "/" ), FACTOR } ;
FACTOR = NUMBER | FLOAT | BOOLEAN | STRING | IDENTIFIER | ( "!" | "+" | "-" ), FACTOR | "(", TYPE, ")", FACTOR | "(", BOOLEXPRESSION, ")" | "Scanln", "(", ")" ;
IDENTIFIER = LETTER, { LETTER | DIGIT | "_" } ;
STRING = '"', { "..." }, '"' ;
BOOLEAN = "true" | "false" ;
NUMBER = DIGIT, { DIGIT } ;
FLOAT = DIGIT, { DIGIT }, ".", DIGIT, { DIGIT } ;
LETTER = "a" | "b" | ... | "z" | "A" | "B" | ... | "Z" ;
DIGIT = "0" | "1" | ... | "9" ;

```

`(TYPE) FACTOR` é o cast: converte o fator para o tipo entre parênteses e
tem precedência maior que os operadores binários (`(int) 2.4 + 0.5` vale
`2.5`). De float para int, arredonda para o inteiro mais próximo
(`(int) 1.6` vale `2`). Strings só viram número ou bool se o texto for válido.

Int e float operam livremente (`+ - * /`, comparações). Se houver um float
na operação, o resultado é float. Um int pode ser atribuído a uma variável
float, mas o contrário exige cast.

## Testes

Programas de teste em `testes/`: `1_tipos` (os três tipos, concatenação,
comparações), `2_antigos` (programas dos roteiros anteriores), `3_erro_*`
(cada um dispara um erro de tipo diferente) e `4_entrada_string`
(if/for com string lida do `Scanln()`) e `5_cast_float` (casts, operações
mistas int/float e precedência do cast).

```sh
go build -o LingPar.exe .
./LingPar.exe testes/1_tipos.go.txt
printf 'segredo\nana\nfim\n' | ./LingPar.exe testes/4_entrada_string.go.txt
```
