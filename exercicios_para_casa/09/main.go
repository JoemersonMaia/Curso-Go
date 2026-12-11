package main

import (
	"fmt"
)

func main() {
	total := 0.
	for {
		frutas := map[string]float64{
			"maca":   1.2,
			"banana": 2.5,
		}

		var fruta string
		fmt.Println("qual a fruta")
		fmt.Scanln(&fruta)

		preco, ok := frutas[fruta]
		if !ok && fruta != "" {
			fmt.Println("nao tem essa fruta")
			return
		}

		total = total + preco

		if fruta == "" {
			fmt.Println(total)
			return
		}
	}
}
