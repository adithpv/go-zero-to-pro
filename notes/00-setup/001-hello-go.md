# L001 · Hello Go

After Go initializes the packages, it calls `func main()` in `package main`. The statements in that function run in order.

[main.go](../../01-lessons/00-setup/001-hello-go/main.go)

```go
package main

import "fmt"

func main() {
	fmt.Println("Hello Go!")
	fmt.Println("I am learning Go.")
	fmt.Println("I am a MERN Stack Developer.")
}
```

## Run the program

```nu
cd 01-lessons/00-setup/001-hello-go
go run .
```

```text
Hello Go!
I am learning Go.
I am a MERN Stack Developer.
```

The file imports `fmt` from the standard library. Each call to `fmt.Println` writes its arguments to standard output and ends the line. Swapping two calls changes the order of the printed lines.

**Recall** · Which part tells Go this package builds an executable, and which function does Go call?

---

[All notes](../README.md) · [L002 · Go Toolchain](002-toolchain.md)
