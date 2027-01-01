package main

import "fmt"

func main() {
	number := 7
	total := 0

	for i := 1; i <= 10; i++ {
		product := number * i
		total += product
		fmt.Printf("%d x %d = %d\n", number, i, product)
	}

	fmt.Println("Total:", total)
}
