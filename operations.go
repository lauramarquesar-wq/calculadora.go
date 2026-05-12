package mathutils

import (
	"fmt"
)

func Soma(a float64, b float64) float64 {
	return a + b
}
func Subtracao(a float64, b float64) float64 {
	return a - b
}
func Multiplicacao(a float64, b float64) float64 {
	return a * b
}
func Divisao(a float64, b float64) float64 {
	if b == 0 {
		fmt.Println("Tá errado")
	}
	return a / b
}
