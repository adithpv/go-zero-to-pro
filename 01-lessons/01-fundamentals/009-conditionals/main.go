package main

import "fmt"

func grade(score int) string {
	if score < 0 || score > 100 {
		return ""
	}

	if score >= 90 {
		return "A"
	} else if score >= 80 {
		return "B"
	} else if score >= 70 {
		return "C"
	} else if score >= 60 {
		return "D"
	}

	return "F"
}

func report(score int) {
	if letter := grade(score); letter == "" {
		fmt.Println(score, "Invalid score")
	} else {
		fmt.Println(score, letter)
	}
}

func main() {
	report(-1)
	report(0)
	report(89)
	report(90)
	report(100)
	report(101)
	report(59)
	report(60)
	report(69)
	report(70)
}
