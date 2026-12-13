package main

import (
	"fmt"
	"strconv"
)

func main() {
	numeros := []float64{}
	numerocount := 0.
	Qtdenumero := 0
	for {
		var InputTxt string
		fmt.Println("digite um nuemro")
		fmt.Scanf("%s", &InputTxt)

		if InputTxt == "" {
			break
		}

		numero, err := strconv.ParseFloat(InputTxt, 64)
		if err != nil {
			fmt.Println("entre com um valor valido")
		}
		numeros = append(numeros, numero)
	}

	fmt.Println("informe qual gostaria de contar")
	fmt.Scanf("%f", &numerocount)

	for _, v := range numeros {
		if v == numerocount {
			Qtdenumero += 1
		}
	}

	fmt.Println("o nuemro escolhido foi", numerocount)
	fmt.Println("ele apareceu", Qtdenumero)
	fmt.Println("nessa lista", numeros)
}
