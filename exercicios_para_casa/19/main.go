package main

import "fmt"

func main() {
	frase := []string{}
	for {
		var InputTxt string
		fmt.Println("informe a frase")
		fmt.Scanf("%s", &InputTxt)

		if InputTxt == "" {
			break
		}

		frase = append(frase, InputTxt)
	}
	fmt.Println(frase)
}
