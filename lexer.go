package main

import (
	"fmt"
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

// reservedWords mapeia palavras reservadas para o tipo de Token correto.
// Um identificador só vira token IDEN se não estiver nessa lista.
var reservedWords = map[string]string{
	"Println": "PRINT",
	"Scanln":  "SCAN",
	"const":   "CONST",
	"for":     "FOR",
	"if":      "IF",
	"else":    "ELSE",
	"var":     "VAR",
	"true":    "BOOL",
	"false":   "BOOL",
	"string":  "TYPE",
	"int":     "TYPE",
	"bool":    "TYPE",
	"float":   "TYPE",
}

// peek devolve o caractere n posições à frente, ou 0 se passar do fim.
// Permite decidir entre tokens de 1 e 2 caracteres ("=" vs "==").
func (l *Lexer) peek(n int) byte {
	if l.pos+n >= len(l.source) {
		return 0
	}
	return l.source[l.pos+n]
}

// skipDigits avança enquanto houver dígitos.
func (l *Lexer) skipDigits() {
	for l.pos < len(l.source) && unicode.IsDigit(rune(l.source[l.pos])) {
		l.pos++
	}
}

// Função de selecionar proximo, dentro da estrutura Lexer
func (l *Lexer) selectNext() {
	// Limpa espaços e tabs em branco do inicio (quebras de linha SÃO significativas agora)
	for l.pos < len(l.source) && (l.source[l.pos] == ' ' || l.source[l.pos] == '\t') {
		l.pos++
	}
	if l.pos >= len(l.source) {
		l.next = Token{Type: "EOF", Value: ""}
		return // Final do Arquivo
	}
	charAtual := l.source[l.pos]
	switch {
	case charAtual == '\n': // END (fim de instrução)
		l.pos++
		l.next = Token{Type: "END", Value: "\n"}
	// Regra do casamento mais longo: "==" tem que ser testado antes de "=",
	// senão o lexer emite ASSIGN e deixa um "=" solto para trás.
	case charAtual == '=':
		if l.peek(1) == '=' { // EQ
			l.pos += 2
			l.next = Token{Type: "EQ", Value: "=="}
		} else { // ASSIGN
			l.pos++
			l.next = Token{Type: "ASSIGN", Value: "="}
		}
	// "||" e "&&" só existem em par: um "|" sozinho não é token nenhum.
	case charAtual == '|': // OR
		if l.peek(1) != '|' {
			panic(fmt.Sprintf("[Lexer] Expected '||' at position %d", l.pos))
		}
		l.pos += 2
		l.next = Token{Type: "OR", Value: "||"}
	case charAtual == '&': // AND
		if l.peek(1) != '&' {
			panic(fmt.Sprintf("[Lexer] Expected '&&' at position %d", l.pos))
		}
		l.pos += 2
		l.next = Token{Type: "AND", Value: "&&"}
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
	case charAtual == '{': // ABRE CHAVE (corpo do for)
		l.pos++
		l.next = Token{Type: "OPEN_BRACE", Value: "{"}
	case charAtual == '}': // FECHA CHAVE
		l.pos++
		l.next = Token{Type: "CLOSE_BRACE", Value: "}"}
	case charAtual == '<': // LT
		l.pos++
		l.next = Token{Type: "LT", Value: "<"}
	case charAtual == '>': // GT
		l.pos++
		l.next = Token{Type: "GT", Value: ">"}
	case charAtual == '&': // AND
		l.pos++
		l.next = Token{Type: "AND", Value: "&&"}
	case charAtual == '|': // OR
		l.pos++
		l.next = Token{Type: "OR", Value: "||"}
	case charAtual == '!': // NOT
		l.pos++
		l.next = Token{Type: "NOT", Value: "!"}
	case charAtual == '"': // STR: todo o conteúdo entre aspas
		l.pos++ // consome a aspa de abertura
		start := l.pos
		for l.pos < len(l.source) && l.source[l.pos] != '"' {
			if l.source[l.pos] == '\n' {
				panic(fmt.Sprintf("[Lexer] Unterminated string at position %d", start))
			}
			l.pos++
		}
		if l.pos >= len(l.source) {
			panic(fmt.Sprintf("[Lexer] Unterminated string at position %d", start))
		}
		value := l.source[start:l.pos]
		l.pos++ // consome a aspa de fechamento
		l.next = Token{Type: "STR", Value: value}
	case unicode.IsDigit(rune(charAtual)): // INT ou FLOAT ("1.6": dígitos, ponto, dígitos)
		start := l.pos
		l.skipDigits()
		if l.pos < len(l.source) && l.source[l.pos] == '.' && unicode.IsDigit(rune(l.peek(1))) {
			l.pos++ // consome o ponto
			l.skipDigits()
			value, _ := strconv.ParseFloat(l.source[start:l.pos], 64)
			l.next = Token{Type: "FLOAT", Value: value}
			return
		}
		value, _ := strconv.Atoi(string(l.source[start:l.pos]))
		l.next = Token{Type: "INT", Value: value}
	case unicode.IsLetter(rune(charAtual)):
		start := l.pos
		for l.pos < len(l.source) &&
			(unicode.IsLetter(rune(l.source[l.pos])) ||
				unicode.IsDigit(rune(l.source[l.pos])) ||
				l.source[l.pos] == '_') {
			l.pos++
		}
		word := l.source[start:l.pos]
		if tokenType, isReserved := reservedWords[word]; isReserved {
			if tokenType == "BOOL" {
				l.next = Token{Type: "BOOL", Value: word == "true"}
			} else {
				l.next = Token{Type: tokenType, Value: word}
			}
		} else {
			l.next = Token{Type: "IDEN", Value: word}
		}
	case charAtual == ';': // END (fim de instrução)
		l.pos++
		l.next = Token{Type: "SEMICOLON", Value: ";"}
	default:
		panic(fmt.Sprintf("[Lexer] Unknown character at position %d", l.pos))
	}
}
