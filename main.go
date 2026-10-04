package main

import (
	"fmt"
	"os"
)

// Run monta o Lexer e o Parser, e devolve a raiz da AST (um Block).
// A execução (Evaluate) fica a cargo da main, que precisa criar a
// SymbolTable antes.
func Run(source string) Node {
	lexer := &Lexer{source: source}
	lexer.selectNext()

	parser := &Parser{lexer: lexer}
	root := parser.parseProgram()

	if lexer.next.Type != "EOF" {
		panic("[Parser] esperado EOF")
	}

	return root
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Uso: main <arquivo>")
		os.Exit(1)
	}

	content, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic("[IO] Could not read file: " + err.Error())
	}

	// Garante quebra de linha final, para que a última instrução
	// também seja fechada por um token END.
	code := string(content) + "\n"

	prepro := PrePro{}
	filtered := prepro.Filter(code)

	root := Run(filtered)

	st := NewSymbolTable()
	root.Evaluate(st)
}
