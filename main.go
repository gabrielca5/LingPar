package main

import (
	"fmt"
	"math"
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
	case charAtual == '*' && l.pos+1 < len(l.source) && l.source[l.pos+1] == '*':
		l.pos += 2
		l.next = Token{Type: "POWER", Value: "**"}

	case charAtual == '^': // XOR
		l.pos++
		l.next = Token{Type: "XOR", Value: "^"}
	case charAtual == '+': // PLUS
		l.pos++
		l.next = Token{Type: "PLUS", Value: "+"}
	case charAtual == '-': // MINUS
		l.pos++
		l.next = Token{Type: "MINUS", Value: "-"}
	case charAtual == '*': // MULTI
		l.pos++
		l.next = Token{Type: "MULT", Value: "*"}
	case charAtual == '/': // DIV
		l.pos++
		l.next = Token{Type: "DIV", Value: "/"}
	case charAtual == '(': // ABRE PAR
		l.pos++
		l.next = Token{Type: "OPEN_PAR", Value: "("}
	case charAtual == ')': // FECHA PAR
		l.pos++
		l.next = Token{Type: "CLOSE_PAR", Value: ")"}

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

func (p *Parser) parseTerm() int {
	// Implementa o diagrama TERM
	result := p.parseFactor()

	for p.lexer.next.Type == "MULT" || p.lexer.next.Type == "DIV" {
		operator := p.lexer.next.Type
		p.lexer.selectNext()
		next := p.parseFactor()

		switch operator {
		case "MULT":
			result *= next

		case "DIV":
			result /= next
		}

	}

	return result
}
func (p *Parser) parseFactor() int {
	switch p.lexer.next.Type {
	case "PLUS":
		p.lexer.selectNext()
		return p.parseFactor()
	case "MINUS":
		p.lexer.selectNext()
		return -p.parseFactor()
	default:
		return p.parsePower()
	}
}

func (p *Parser) parsePower() int {
	result := p.parseBase()

	if p.lexer.next.Type == "POWER" {
		p.lexer.selectNext()
		expoente := p.parseFactor()
		result = int(math.Pow(float64(result), float64(expoente)))
	}
	return result
}

func (p *Parser) parseBase() int {
	switch p.lexer.next.Type {
	case "OPEN_PAR":
		p.lexer.selectNext()
		res := p.parseExpression()
		if p.lexer.next.Type != "CLOSE_PAR" {
			panic("[Parser] Expected close par expression")
		}
		p.lexer.selectNext()
		return res
	case "INT":
		result := p.lexer.next.Value.(int)
		p.lexer.selectNext()
		return result
	default:
		panic(fmt.Sprintf("[Parser] Unknown operator %s", p.lexer.next.Type))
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
	result := p.parseTerm()

	for p.lexer.next.Type == "PLUS" || p.lexer.next.Type == "MINUS" || p.lexer.next.Type == "XOR" {
		operator := p.lexer.next.Type
		p.lexer.selectNext()
		value := p.parseTerm()

		switch operator {

		case "PLUS":
			result = result + value
		case "MINUS":
			result = result - value
		case "XOR":
			result = result ^ value
		}

	}

	return result
}

func main() {
	if len(os.Args) < 2 {
		os.Exit(1)
	}

	result := Run(os.Args[1])
	fmt.Println(result)
}
