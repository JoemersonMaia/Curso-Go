package main

import "fmt"

func main() {
	nome := ""
	idade := 0
	fmt.Println("informe seu nome: ")
	fmt.Scanf("%s", &nome)
	fmt.Println("informe sua idade: ")
	fmt.Scanf("%d", &idade)

	fmt.Printf("Ola %s, tu tem %d anos, esta velho\nss", nome, idade)
}
