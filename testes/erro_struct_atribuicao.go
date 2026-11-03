type A struct {
  var b int
}

type B struct {
  var b int
}

func main() {
  var x A
  var y B
  x = y
}
