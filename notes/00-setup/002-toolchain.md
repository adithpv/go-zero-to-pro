# L002 · Go Toolchain

An executable contains the code compiled at build time. Saving a change to `main.go` leaves the existing executable untouched.

[main.go](../../01-lessons/00-setup/002-toolchain/main.go)

```go
package main

import "fmt"

func main() {
	fmt.Println("Version 2")
}
```

## Build and run on Windows

```nu
cd 01-lessons/00-setup/002-toolchain
go version
go run .
go build -o hello.exe .
^./hello.exe
```

The two runs both print `Version 2` with the saved source. The dot selects the current package. The `-o` flag names the output file, and `^./hello.exe` runs it directly in Nushell.

## What changed during the experiment?

The first build printed `Version 1`. After editing the source to print `Version 2`, these commands gave different results.

| Command | Result | Reason |
| --- | --- | --- |
| `^./hello.exe` | Version 1 | Runs the previously built file |
| `go run .` | Version 2 | Builds and runs the current package without replacing `hello.exe` |
| `go build -o hello.exe .` | Usually silent | Replaces the executable on a successful build |
| `^./hello.exe` | Version 2 | Runs the rebuilt file |

Use `go help build` to look up build flags. Use `gofmt -l main.go` to check formatting or `go fmt .` to rewrite the package files in standard Go style.

**Recall** · If the source changes to Version 3, which command updates the saved executable?

---

[L001 · Hello Go](001-hello-go.md) · [All notes](../README.md) · [L003 · Modules and Packages](003-packages.md)
