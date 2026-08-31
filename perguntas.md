## Exercícios textuais do handout 


---
## Roteiro 02
1 - Nosso compilador é de 1 passagem ou múltiplas passagens? Justifique.

R: Nosso compilador é de passagem única (por enquanto), sendo 
um parser de cadeias, sua conversão pra tokens, e sua operação matemática,
tudo em uma única passagem.  

2 e 3 -  Esboce como você implementaria as operações de MULTIPLICAÇÃO e DIVISÃO. 
Veja os testes:
```
>> 4/2+3
>> 2 + 3 * 5
```
R: Ingenuamente, não mudaria tanto comparado com o que ja temos, nesse caso,
seria uma passagem única, sem levar em considerações regras matemáticas de 
prioridades de cálculos. Ou seja, ele sempre faria o cálculo da esquerda para
a direita. 

4 - Sugira a correção no diagrama sintático (não precisa implementar).
Uma forma ingênua seria percorrer anteriormente ao cálculo e aplicar uma lógica de
prioridades. O cálculo 2 + 3 * 5, seria reescrito como 3 * 5 + 2
---
