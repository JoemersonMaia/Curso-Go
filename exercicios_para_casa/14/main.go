package main

import "fmt"

func taboada(n int) {
	for i := 0; i <= 10; i++ {
		fmt.Printf("a tabuada de n %d é %d \n", i, n*i)
	}
}

func main() {
	taboada(2)
}
