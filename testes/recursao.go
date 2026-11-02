func fat(n int) int {
	if n < 2 {
		return 1
	}
	return n * fat(n-1)
}

func main() {
	Println(fat(20))
}
