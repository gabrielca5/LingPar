package main

import (
	"fmt"
	"os"
	"strconv"
	"unicode"
)

type Token struct {
	Type  string
	Value any
}

type Lexer struct {
	pos    int
	source string
	next   Token
}

type Parser struct {
	lexer *Lexer
}

// Função de selecionar proximo, dentro da estrutura Lexer
func (l *Lexer) selectNext() {
	// Limpa espaçoes em branco do inicio
	for l.pos < len(l.source) && l.source[l.pos] == ' ' {
		l.pos++
	}
	if l.pos >= len(l.source) {
		l.next = Token{Type: "EOF", Value: ""}
		return // Final do Arquivo
	}
	charAtual := l.source[l.pos]
	switch {
	case charAtual == '^':
		l.pos++
		l.next = Token{Type: "XOR", Value: "^"}
	case charAtual == '+':
		l.pos++
		l.next = Token{Type: "PLUS", Value: "+"}
	case charAtual == '-':
		l.pos++
		l.next = Token{Type: "MINUS", Value: "-"}
	case unicode.IsDigit(rune(charAtual)):
		start := l.pos
		for l.pos < len(l.source) && unicode.IsDigit(rune(l.source[l.pos])) {
			l.pos++
		}
		value, _ := strconv.Atoi(string(l.source[start:l.pos]))
		l.next = Token{Type: "INT", Value: value}
	default:
		panic(fmt.Sprintf("[Lexer] Unknown character at position %d", l.pos))
	}
}

func Run(source string) int {
	lexer := &Lexer{source: source}
	lexer.selectNext()

	parser := &Parser{lexer: lexer}
	result := parser.parseExpression()

	if lexer.next.Type != "EOF" {
		panic("[Parser] esperado EOF")
	}

	return result
}

func (p *Parser) parseExpression() int {
	if p.lexer.next.Type != "INT" {
		panic("[Parser] expected INT")
	}
	result := p.lexer.next.Value.(int)
	p.lexer.selectNext()

	for p.lexer.next.Type == "PLUS" || p.lexer.next.Type == "MINUS" || p.lexer.next.Type == "XOR" {
		operator := p.lexer.next.Type
		p.lexer.selectNext()
		if p.lexer.next.Type != "INT" {
			panic("[Parser] expected INT")
		}
		value := p.lexer.next.Value.(int)

		switch operator {

		case "PLUS":
			result = result + value
		case "MINUS":
			result = result - value
		case "XOR":
			result = result ^ value
		}

		p.lexer.selectNext()
	}

	return result
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("uso: go run . \"1+1\"")
		os.Exit(1)
	}

	result := Run(os.Args[1])
	fmt.Println(result)
}
