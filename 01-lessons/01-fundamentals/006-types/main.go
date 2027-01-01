package main

import "fmt"

func main() {
	item := "Notebook"
	total := 125
	quantity := 4

	whole := total / quantity
	unitPrice := float64(total) / float64(quantity)
	hasRemainder := total%quantity != 0

	fmt.Println("Item:", item)
	fmt.Println("Integer Division:", whole)
	fmt.Printf("Unit price: ₹%.2f\n", unitPrice)
	fmt.Println("Has remainder:", hasRemainder)

	quantity = 2
	unitPrice = float64(total) / float64(quantity)
	fmt.Printf("Updated unit price: ₹%.2f\n", unitPrice)
}
