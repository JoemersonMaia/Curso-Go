package main

import "fmt"

func main() {
	n := 0
	fmt.Println("informe um numero")
	fmt.Scanf("%d", &n)

	primo := n > 1
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			primo = false
			break
		}
	}

	if primo {
		fmt.Println("numero primo")
	} else {
		fmt.Println("numero nao primo")
	}
}
