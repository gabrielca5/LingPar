var g int = 10 // global lida e escrita dentro das funções

func sub3(a int, b int, c int) int {
	return a - b - c // ordem dos argumentos: 100 - 20 - 3
}

func mostra(x int) {
	Println(x)
	g = g + x
}

func ehPar(n int) bool {
	if n == 0 {
		return true
	}
	return impar(n - 1) // chama função declarada mais abaixo
}

func impar(n int) bool {
	if n == 0 {
		return false
	}
	return ehPar(n - 1)
}

func fib(n int) int {
	if n < 2 {
		return n
	}
	return fib(n-1) + fib(n-2)
}


func fat(n int) int {
	if n < 2 {
		return 1
	}
	return n * fat(n-1)
}

func main() {
	var x int = 7
	Println(sub3(100, 20, 3)) // 77
	mostra(5)                 // 5
	Println(g)                // 15
	Println(ehPar(10))        // 1
	Println(ehPar(7))         // 0
	Println(fib(15))          // 610
	Println(fat(12))          // 479001600 (cabe em 32 bits)
	Println(Scanln() - sub3(0, 0, 1)) // entrada + 1
	{
		var x int = 1
		var y int = 2
		Println(sub3(x, y, sub3(9, 4, 2))) // 1 - 2 - 3 = -4
	}
	Println(x) // 7
}
