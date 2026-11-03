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

// ============================================================
// Tabelas de tokens
// ============================================================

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
	"func":    "FUNC",
	"return":  "RETURN",
	"type":    "TYPEDEF",
	"struct":  "STRUCT",
}

// singleCharTokens mapeia os tokens de 1 caractere que não dependem do
// caractere seguinte. Os de 2 caracteres ("==", "&&", "||") e os de
// tamanho variável (números, strings, identificadores) ficam no switch.
var singleCharTokens = map[byte]string{
	'\n': "END",       // quebras de linha são significativas (fim de instrução)
	';':  "SEMICOLON", // separador do for completo
	'+':  "PLUS",
	'-':  "MINUS",
	'*':  "MULT",
	'/':  "DIV",
	'^':  "XOR",
	'<':  "LT",
	'>':  "GT",
	'!':  "NOT",
	'(':  "OPEN_PAR",
	')':  "CLOSE_PAR",
	'{':  "OPEN_BRACE",
	'}':  "CLOSE_BRACE",
	'.':  "DOT", // acesso a atributo de struct
}

// ============================================================
// Lexer
// ============================================================

// peek devolve o caractere n posições à frente, ou 0 se passar do fim.
// Permite decidir entre tokens de 1 e 2 caracteres ("=" vs "==").
func (l *Lexer) peek(n int) byte {
	if l.pos+n >= len(l.source) {
		return 0
	}
	return l.source[l.pos+n]
}

// selectNext lê o próximo token do código e o guarda em l.next.
func (l *Lexer) selectNext() {
	// Pula espaços e tabs (quebras de linha NÃO: viram o token END).
	for l.pos < len(l.source) && (l.source[l.pos] == ' ' || l.source[l.pos] == '\t') {
		l.pos++
	}
	if l.pos >= len(l.source) {
		l.next = Token{Type: "EOF", Value: ""}
		return
	}

	char := l.source[l.pos]

	if tokenType, ok := singleCharTokens[char]; ok {
		l.pos++
		l.next = Token{Type: tokenType, Value: string(char)}
		return
	}

	switch {
	// Regra do casamento mais longo: "==" tem que ser testado antes de "=",
	// senão o lexer emite ASSIGN e deixa um "=" solto para trás.
	case char == '=':
		if l.peek(1) == '=' {
			l.pos += 2
			l.next = Token{Type: "EQ", Value: "=="}
		} else {
			l.pos++
			l.next = Token{Type: "ASSIGN", Value: "="}
		}

	// "||" e "&&" só existem em par: um "|" ou "&" sozinho não é token nenhum.
	case char == '|':
		l.readPair('|', "OR")
	case char == '&':
		l.readPair('&', "AND")

	case char == '"':
		l.readString()
	case unicode.IsDigit(rune(char)):
		l.readNumber()
	case unicode.IsLetter(rune(char)):
		l.readWord()
	case char == ',':
		l.pos++
		l.next = Token{Type: "COMMA", Value: ","}

	default:
		panic(fmt.Sprintf("[Lexer] Unknown character at position %d", l.pos))
	}
}

// readPair consome um operador de 2 caracteres iguais ("||", "&&").
func (l *Lexer) readPair(char byte, tokenType string) {
	pair := string([]byte{char, char})
	if l.peek(1) != char {
		panic(fmt.Sprintf("[Lexer] Expected '%s' at position %d", pair, l.pos))
	}
	l.pos += 2
	l.next = Token{Type: tokenType, Value: pair}
}

// readString consome todo o conteúdo entre aspas (STR), sem quebras de linha.
func (l *Lexer) readString() {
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
}

// readNumber consome uma sequência de dígitos (INT).
func (l *Lexer) readNumber() {
	start := l.pos
	for l.pos < len(l.source) && unicode.IsDigit(rune(l.source[l.pos])) {
		l.pos++
	}
	value, _ := strconv.Atoi(l.source[start:l.pos])
	l.next = Token{Type: "INT", Value: value}
}

// readWord consome letra seguida de letras, dígitos ou "_": vira palavra
// reservada (inclusive BOOL e TYPE) ou IDEN.
func (l *Lexer) readWord() {
	start := l.pos
	for l.pos < len(l.source) &&
		(unicode.IsLetter(rune(l.source[l.pos])) ||
			unicode.IsDigit(rune(l.source[l.pos])) ||
			l.source[l.pos] == '_') {
		l.pos++
	}
	word := l.source[start:l.pos]

	tokenType, isReserved := reservedWords[word]
	switch {
	case !isReserved:
		l.next = Token{Type: "IDEN", Value: word}
	case tokenType == "BOOL":
		l.next = Token{Type: "BOOL", Value: word == "true"}
	default:
		l.next = Token{Type: tokenType, Value: word}
	}
}
