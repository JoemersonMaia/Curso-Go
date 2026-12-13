package main

import "fmt"

func main() {
	for i := 0; i <= 100; i++ {
		if i%3 == 0 && i%5 == 0 {
			fmt.Println("fiiz e bazz", i)
		} else if i%3 == 0 {
			fmt.Println("fizz", i)
		} else {
			fmt.Println("buzz", i)
		}
	}
}
