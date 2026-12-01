package main

import (
	"fmt"
	"math"
)

func main() {
	numero := 0.
	potencia := 0.
	fmt.Println("informe o numero: ")
	fmt.Scanf("%f", &numero)
	fmt.Println("numero da potencia: ")
	fmt.Scanf("%f", &potencia)

	resultado := math.Pow(numero, potencia)

	fmt.Printf("a potencia %.2f de %.2f é %.2f\n", potencia, numero, resultado)
}
