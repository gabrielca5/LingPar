package main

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
