package main

import "fmt"

func main() {
	frases := []string{}
	var frasecount string
	Qtdenumero := 0
	for {
		var InputTxt string
		fmt.Println("informe a frase")
		fmt.Scanf("%s", &InputTxt)

		if InputTxt == "" {
			break
		}

		frases = append(frases, InputTxt)
	}
	fmt.Println("informe qual franse gostaria de contar")
	fmt.Scanf("%s", &frasecount)

	for _, v := range frases {
		if v == frasecount {
			Qtdenumero += 1
		}
	}

	fmt.Println("frase escolhida foi", frasecount)
	fmt.Println("ela apareceu", Qtdenumero)
	fmt.Println("todas as frases \n", frases)
}
