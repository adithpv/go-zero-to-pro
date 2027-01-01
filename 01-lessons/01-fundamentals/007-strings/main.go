package main

import (
	"fmt"
	"unicode/utf8"
)

func inspect(text string) {
	fmt.Printf("%s | bytes=%d | runes=%d\n", text, len(text), utf8.RuneCountInString(text))
}

func main() {
	inspect("Go")
	inspect("₹")
	inspect("₹125")
	inspect("മഴ")
	inspect("മലയാളം")
}
