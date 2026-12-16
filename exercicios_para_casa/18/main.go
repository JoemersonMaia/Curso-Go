package main

import "fmt"

func Palindromo(s string) bool {
	letras := []rune(s)

	for i, j := 0, len(letras)-1; i < j; i, j = i+1, j-1 {
		if letras[i] != letras[j] {
			return false
		}
	}
	return true
}

func main() {
	var palavra string
	fmt.Println("informe uma palavra")
	fmt.Scanf("%s", &palavra)

	if Palindromo(palavra) == true {
		fmt.Println("é")
	} else {
		fmt.Println("é nao")
	}
}
