package main

import "fmt"

func main() {
	numeros := []int64{123, 435, 987, 1984, 2, 19, 423, -178, 320}
	menor := numeros[0]
	maior := numeros[0]
	for _, i := range numeros {
		if i < menor {
			menor = i
		}
		if i > maior {
			maior = i
		}
	}

	fmt.Println(menor)
	fmt.Println(maior)
}
