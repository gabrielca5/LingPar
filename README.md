# LingPar

[![Compilation Status](https://compiler-tester.insper-comp.com.br/svg/gabrielca5/LingPar)](https://compiler-tester.insper-comp.com.br/svg/gabrielca5/LingPar)

Repositório para a matéria de LingPar

![Diagrama Sintático](https://compiler-tester.insper-comp.com.br/ds?version=v1.1)


## EBNF

```ebnf
EXPRESSION = TERM, { ("+" | "-"), TERM } ;
TERM = FACTOR, { ("*" | "/"), FACTOR } ;
FACTOR = NUMBER | ("+" | "-"), FACTOR | "(", EXPRESSION, ")" ;
NUMBER = DIGIT, { DIGIT } ;
DIGIT = "0" | "1" | ... | "9" 
```