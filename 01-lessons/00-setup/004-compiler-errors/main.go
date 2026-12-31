package main

import "fmt"

func main() {
	fmt.Println(greet("Maya"))
}

func greet(name string) string {
	return "Hello, " + name + "!"
}
