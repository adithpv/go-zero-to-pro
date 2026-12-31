package main

import "fmt"

func main() {
	const language = "Go"
	name := "Adith"
	var projects int
	var available bool

	fmt.Println("Name:", name)
	fmt.Println("Learning:", language)
	fmt.Println("Projects before:", projects)
	fmt.Println("Available:", available)
	
	projects = 1
	fmt.Println("Projects after:", projects)

	available = true
	fmt.Println("Available after:", available)
}
