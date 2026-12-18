package main

import "fmt"

func main() {
	var fnome string
	var snome string
	fmt.Println("informe seu priemiro nome")
	fmt.Scanf("%s", &fnome)
	fmt.Println("informe o sobrenome")
	fmt.Scanf("%s", &snome)
	nome_completo := fnome + "  " + snome
	fmt.Println(nome_completo)
}
