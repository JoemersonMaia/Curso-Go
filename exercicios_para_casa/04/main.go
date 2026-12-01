package main

import "fmt"

func main() {
	v1 := 0.
	v2 := 0.
	fmt.Println("informe um valor: ")
	fmt.Scanf("%f", &v1)
	fmt.Println("informe um valor: ")
	fmt.Scanf("%f", &v2)
	total := v1 + v2
	fmt.Println("total:", total)
}
