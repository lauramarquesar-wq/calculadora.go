package main

import (
	"calculadora/internal/mathutils"
	"fmt"
)

func main() {
	a := 10.0
	b := 20.0
	operation := 1

	switch operation {
	case 1:
		result := mathutils.Soma(a, b)
		fmt.Println("A soma é", result)
	case 2:
		fmt.Println("A subtração é", mathutils.Subtracao(a, b))
	case 3:
		fmt.Println("A multiplicação é", mathutils.Multiplicacao(a, b))
	case 4:
		fmt.Println("A divisão é", mathutils.Divisao(a, b))
	default:
		fmt.Println("operação invalida")
	}
}
