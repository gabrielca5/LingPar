var a int = 10
var b int = 3
const c = 7
Println(a / b)
Println(a ^ b)
Println(-a + c)
if a > b && !(a == b) || false {
	Println(1)
}
var i int
var j int
for i = 0; i < 2; i = i + 1 {
	for j = 0; j < 2; j = j + 1 {
		Println(i*10 + j)
	}
}
