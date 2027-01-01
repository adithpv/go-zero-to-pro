package main

import "fmt"

func check(total int, member, coupon bool) {
	const minimum = 1000

	eligible := total >= minimum && (member || coupon)

	fmt.Printf("₹%d | member=%t | coupon=%t | eligible=%t\n", total, member, coupon, eligible)
}

func main() {
	check(999, true, false)
	check(1000, true, false)
	check(1001, true, false)
	check(1000, false, true)
	check(1000, false, false)
	check(999, false, true)
}
