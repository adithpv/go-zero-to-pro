# L010 · Loops

A `for` loop repeats a block while its condition holds. Each pass is an iteration. A counter makes the first and last multipliers explicit.

```go
package main

import "fmt"

func main() {
	number := 7
	total := 0

	for i := 1; i <= 10; i++ {
		product := number * i
		total += product
		fmt.Printf("%d x %d = %d\n", number, i, product)
	}

	fmt.Println("Total:", total)
}
```

Start `i` at 1 once. Check `i <= 10` before each pass. After the body runs, `i++` adds one. At 11 the check fails. Using `< 10` would skip the tenth row.

Declare `total` outside the loop so it keeps its value across passes. `total += product` means `total = total + product`. The first two totals are 7 and 21.

## Run from the repository root

See the [multiplication table in main.go](../../01-lessons/01-fundamentals/010-loops/main.go).

```nu
cd '01-lessons\01-fundamentals\010-loops'
go run .
```

## Expected output

```text
7 x 1 = 7
7 x 2 = 14
7 x 3 = 21
7 x 4 = 28
7 x 5 = 35
7 x 6 = 42
7 x 7 = 49
7 x 8 = 56
7 x 9 = 63
7 x 10 = 70
Total: 385
```

**Recall** · What happens to the total if you reset it to zero at the start of every pass?

---

[L009 · Conditionals](009-conditionals.md) · [All notes](../README.md)
