package main

import "fmt"

func main() {
	raio := 0.
	fmt.Println("informe o raio da circuferencia: ")
	fmt.Scanf("%f", &raio)

	diametro := float64(raio) * float64(raio)
	perimetro := float64(raio) * float64(raio) * float64(raio)

	fmt.Printf("diametro= %f \n perimetro= %f", diametro, perimetro)
}
