# L005 · Variables and Constants

## Developer profile card

The [profile program](../../01-lessons/01-fundamentals/005-variables/main.go) prints the same two variables before and after assignment.

```go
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
```

## Run from the repository root

```nu
cd 01-lessons/01-fundamentals/005-variables
go fmt .
go run .
```

```text
Name: Adith
Learning: Go
Projects before: 0
Available: false
Projects after: 1
Available after: true
```

## Choosing a declaration

| Syntax | When to use it |
| --- | --- |
| `const language = "Go"` | The value is known at compile time and stays fixed. |
| `name := "Adith"` | Declare a local variable inside a function. Go infers the type `string` from the initial value. |
| `var projects int` | Declare the type and start with its zero value. |
| `projects = 1` | Update the variable you already declared. |

A **zero value** is the initial value Go supplies when you omit an initializer. For an `int` it is `0`, for a `bool` it is `false`, and for a `string` it is `""`.

The first print reads `false` because `var available bool` gives the variable its zero value. The assignment `available = true` updates that same variable. Its type stays `bool`.

## Declaration or assignment?

After `var available bool`, the name already exists in the current block, even before you set it to `true`. A short declaration with `:=` must introduce at least one new non-blank variable in that block. Writing `available := true` here gives `no new variables on left side of :=`. Use `available = true` to update it.

**Recall** · Why would replacing `projects = 1` with `projects := 1` fail in this function?

---

[L004 · Compiler Errors](../00-setup/004-compiler-errors.md) · [All notes](../README.md) · [L006 · Data Types and Conversions](006-types.md)
