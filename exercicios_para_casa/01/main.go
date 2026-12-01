package main

import "fmt"

func main() {
	nome := ""
	fmt.Println("Digite seu nome: ")
	fmt.Scanf("%s", &nome)

	fmt.Printf("Ola %s, cabuloso vc\n", nome)
}
