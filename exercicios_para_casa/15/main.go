package main

import "fmt"

func main() {
	n := 0
	fmt.Println("informe um numero")
	fmt.Scanf("%d", &n)

	if n%n == 0 {
		fmt.Println("numero primo")
	} else {
		fmt.Println("numero nao primo")
	}
}
