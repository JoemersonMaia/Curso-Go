package main

import "fmt"

func main() {
	segundos := 0
	fmt.Println("informe os segundo: ")
	fmt.Scanf("%d", &segundos)

	Horas := segundos / 3600
	restos := segundos % 3600
	minutos := restos / 60
	segundo := restos % 60

	fmt.Printf("o horario é : %.2d:%.2d:%.2d\n", Horas, minutos, segundo)
}
