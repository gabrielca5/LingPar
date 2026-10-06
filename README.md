# LingPar

[![Compilation Status](https://compiler-tester.insper-comp.com.br/svg/gabrielca5/LingPar)](https://compiler-tester.insper-comp.com.br/svg/gabrielca5/LingPar)

Repositório para a matéria de LingPar

![Diagrama Sintático](https://compiler-tester.insper-comp.com.br/ds?version=v2.1)


## EBNF

```ebnf
PROGR = { STMT } ;
BLOCK = "{", "EOL", { STMT }, "}" ;
STMT = [ "IDEN", "=", BEXPR
       | "CONST", "IDEN", "=", EXPR
       | "PRINT", "(", EXPR, ")"
       | "IF", BEXPR, BLOCK, [ "ELSE", BLOCK ]
       | "FOR", "IDEN", "=", BEXPR, ";", BEXPR, ";", "IDEN", "=", BEXPR, BLOCK
       ], "EOL" ;
BEXPR = BTERM, { "OR", BTERM } ;
BTERM = REXPR, { "AND", REXPR } ;
REXPR = EXPR, { ( "EQ" | ">" | "<" ), EXPR } ;
EXPR = TERM, { ( "+" | "-" | "^" ), TERM } ;
TERM = FACTOR, { ( "*" | "/" ), FACTOR } ;
FACTOR = "INT"
       | "IDEN"
       | ( "+" | "-" | "NOT" ), FACTOR
       | "(", BEXPR, ")" ;
```
