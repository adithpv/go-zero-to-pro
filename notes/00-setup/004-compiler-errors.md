# L004 · Compiler Errors

Start with the first diagnostic. It gives you the file, line, column and a description of the problem.

```text
.\main.go:6:14: undefined: grete
```

At line 6, column 14, the call used `grete`. The declaration spells it `greet`. Correcting the call resolved the error. In [L003](003-packages.md), a similar error appeared because a file was missing from the build. Check both the spelling and the files included.

## Corrected program

[main.go](../../01-lessons/00-setup/004-compiler-errors/main.go)

```go
package main

import "fmt"

func main() {
	fmt.Println(greet("Maya"))
}

func greet(name string) string {
	return "Hello, " + name + "!"
}
```

```nu
cd 01-lessons/00-setup/004-compiler-errors
go run .
```

Expected output is `Hello, Maya!`.

## Two other errors to recognize

| Code | Why compilation fails | Fix |
| --- | --- | --- |
| `greet(42)` | The parameter requires a string. | Pass `greet("42")` if the intended name is the text 42. |
| `name := "Adith"` followed only by `fmt.Println("name")` | Quoted text leaves the local variable unused. | Use `fmt.Println(name)` to print `Adith`. |

Run `go doc fmt.Println` to check the function signature. An editor using `gopls` can highlight problems as you type. Save the fix and rerun `go run .` to check the result.

**Recall** · What would you inspect first if a correctly spelled helper were still reported as undefined?

---

[L003 · Modules and Packages](003-packages.md) · [All notes](../README.md) · [L005 · Variables and Constants](../01-fundamentals/005-variables.md)
