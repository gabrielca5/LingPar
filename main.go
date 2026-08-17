package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func ehChar(str string) bool {
	r := (str == "+" || str == "-" || str == "/" || str == "*")
	return r
}

func main() {
	input := strings.NewReplacer("+", " + ", "-", " - ", "*", " * ", "/", " / ").Replace(os.Args[1])
	inputList := strings.Fields(input)
	if len(inputList) == 0 {
		log.Fatal("Erro: expressão vazia")
	}
	if ehChar(inputList[0]) {
		log.Fatal("Erro: Não se pode começar com operador")
	}
	if ehChar(inputList[len(inputList)-1]) {
		log.Fatal("Erro: Não se pode finalizar com operador")
	}

	res := 0
	somar := true
	multiplicar := false
	subtrair := false
	dividir := false
	for j := 0; j < len(inputList); j++ {
		if j > 0 {
			atualOperador := ehChar(inputList[j])
			anteriorOperador := ehChar(inputList[j-1])

			if atualOperador == anteriorOperador {
				log.Fatal("Erro: Dois tipos Seguidos!")
			}
			if j == len(inputList)-1 && ehChar(inputList[j]) {
				log.Fatal("Erro: Não se pode finalizar com operando")
			}
		}

		switch inputList[j] {

		case "+":
			somar = true

			subtrair = false
			multiplicar = false
			dividir = false

		case "-":
			subtrair = true

			somar = false
			multiplicar = false
			dividir = false

		case "*":
			multiplicar = true

			subtrair = false
			somar = false
			dividir = false

		case "/":
			dividir = true

			multiplicar = false
			somar = false
			subtrair = false

		default:

			if j == 0 && ehChar(inputList[j]) {
				log.Fatal("Erro: Não se pode começar com operando")
			}
			n, err := strconv.Atoi(inputList[j])
			if err != nil {
				log.Fatal("Erro: ", err)
			}

			if somar {
				res += n
			}
			if subtrair {
				res -= n
			}
			if multiplicar {
				res *= n
			}
			if dividir {
				res /= n
			}
		}
	}
	fmt.Println(res)

}
