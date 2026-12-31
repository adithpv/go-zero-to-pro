# L003 · Modules and Packages

A **module** groups packages under a common path. The lessons share [go.mod](../../01-lessons/go.mod), which declares `example.com/go-learning` and the minimum Go version. Go records checksums for downloaded module dependencies in `go.sum`. These examples use only the standard library, so there is no `go.sum` yet.

A **package** groups Go files compiled together. Both files below belong to the same package, so `main` can call `greeting` directly. Imports have file scope. Only the file that uses `fmt.Println` needs to import `fmt`.

[main.go](../../01-lessons/00-setup/003-packages/main.go)

```go
package main

import "fmt"

func main() {
	fmt.Println(greeting("Maya"))
}
```

[greeting.go](../../01-lessons/00-setup/003-packages/greeting.go)

```go
package main

func greeting(name string) string {
	return "Hello, " + name + "!"
}
```

## Compare the inputs to the compiler

```nu
cd 01-lessons/00-setup/003-packages
go list .
go run .
```

```text
example.com/go-learning/00-setup/003-packages
Hello, Maya!
```

The package path combines the module path and the directory relative to `go.mod`.

| Command | Files selected | Result |
| --- | --- | --- |
| `go run main.go` | Only `main.go` | `undefined: greeting` |
| `go run main.go greeting.go` | Both named files | `Hello, Maya!` |
| `go run .` | Eligible source files in this package | `Hello, Maya!` |

**Recall** · If you add a third helper file to the same package, which command automatically includes it?

---

[L002 · Go Toolchain](002-toolchain.md) · [All notes](../README.md) · [L004 · Compiler Errors](004-compiler-errors.md)
