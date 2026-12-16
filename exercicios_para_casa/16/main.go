package main

import "fmt"

func fibonacci(n int) {
	a, b := 0, 1

	for i := 0; i < n; i++ {
		fmt.Println(a, " ")
		a, b = b, a+b
	}
	fmt.Println()
}

func main() {
	numero := 0
	fmt.Println("informe qual o numero gostaria")
	fmt.Scanf("%d", &numero)
	fibonacci(numero)
}
