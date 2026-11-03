package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Run monta o Lexer e o Parser, e devolve a raiz da AST (um Block).
// A execução (Evaluate ou Generate) fica a cargo da main, que precisa
// criar a SymbolTable antes.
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
		fmt.Println("Uso: main <arquivo> [--asm]")
		os.Exit(1)
	}

	path := os.Args[1]
	content, err := os.ReadFile(path)
	if err != nil {
		panic("[IO] Could not read file: " + err.Error())
	}

	// Garante quebra de linha final, para que a última instrução
	// também seja fechada por um token END.
	source := string(content) + "\n"

	prepro := PrePro{}
	filtered := prepro.Filter(source)

	root := Run(filtered)
	st := NewSymbolTable(nil)

	// Geração de assembly (trilha 3.x) só com a flag --asm.
	if len(os.Args) > 2 && os.Args[2] == "--asm" {
		root.Generate(st)
		NewFuncCall("main").Generate(st)
		code.Dump(strings.TrimSuffix(path, filepath.Ext(path)) + ".asm")
		return
	}

	// Interpretação (trilha 2.x): registra variáveis globais e funções.
	// Na etapa 5 entra aqui a chamada da main().

	root.Evaluate(st)
	NewFuncCall("main").Evaluate(st)
}
