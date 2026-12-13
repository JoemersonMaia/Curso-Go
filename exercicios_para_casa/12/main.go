package main

import (
	"fmt"
	"math/big"
)

func fatorial(n int64) *big.Int {
	fac := new(big.Int)
	fac.MulRange(1, n)
	return fac
}

func main() {
	var numero int64
	fmt.Println("informe qual o  numero")
	fmt.Scanf("%d", &numero)
	fmt.Println(fatorial(numero))
}
