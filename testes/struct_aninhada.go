type Ponto struct {
  var x int
  var y int
}

type Retangulo struct {
  var nome string
  var visivel bool
  var origem Ponto
  var fim Ponto
}

type Cena struct {
  var r Retangulo
}

func area(r Retangulo) int {
  return (r.fim.x - r.origem.x) * (r.fim.y - r.origem.y)
}

func ponto(x int, y int) Ponto {
  var p Ponto
  p.x = x
  p.y = y
  return p
}

func main() {
  var c Cena
  Println(c.r.origem.x)
  Println(c.r.visivel)
  c.r.nome = "ret"
  c.r.visivel = true
  c.r.origem = ponto(1, 2)
  c.r.fim.x = 4
  c.r.fim.y = 6
  Println(c.r.nome + " " + c.r.origem.y)
  Println(area(c.r))
  Println(ponto(7, 8).y)

  var copia Retangulo = c.r
  copia.fim.x = 100
  Println(c.r.fim.x)
  Println(copia.fim.x)

  for c.r.origem.x = 0; c.r.origem.x < 3; c.r.origem.x = c.r.origem.x + 1 {
    Println(c.r.origem.x)
  }
}
