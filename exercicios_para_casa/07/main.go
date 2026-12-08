package main

import "fmt"

func main() {
	numero := 0
	fmt.Println("informe um valor: ")
	fmt.Scanf("%d", &numero)
	if numero%2 == 0 {
		fmt.Println("par")
	} else {
		fmt.Println("e impar")
	}

}
