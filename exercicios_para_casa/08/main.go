package main

import "fmt"

func main() {
	cnome := []string{}
	var fnome string
	var snome string
	fmt.Println("informe seu priemiro nome")
	fmt.Scanf("%s", &fnome)
	fmt.Println("informe o sobrenome")
	fmt.Scanf("%s", &snome)
	cnome = append(cnome, fnome, snome)
	fmt.Println(cnome)

}
