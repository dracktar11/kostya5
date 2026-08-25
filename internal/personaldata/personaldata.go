package personaldata

import "fmt"

type Personal struct {
	Name   string
	Weight float64
	Height float64
}

func (p Personal) Print() {
	fmt.Printlf("Имя: %s\n", p.Name)
	fmt.Printlf("Вес: %.2f\n", p.Weight)
	fmt.Printlf("Рост: %.2f\n", p.Height)
}
