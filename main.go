package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	input := strings.NewReplacer("+", " + ", "-", " - ").Replace(os.Args[1])
	inputList := strings.Split(input, " ")
	res := 0

	somar := true // o que fazer com o próximo número

	for j := 0; j < len(inputList); j++ {
		switch inputList[j] {

		case "+":
			somar = true

		case "-":
			somar = false

		default:
			n, err := strconv.Atoi(inputList[j])
			if err != nil {
				log.Fatal(err)
				os.Exit(1)
			}
			if somar {
				res += n
			} else {
				res -= n
			}

		}
	}

	fmt.Println(res)
}
