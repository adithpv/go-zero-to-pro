# L006 · Data Types and Conversions

## Unit-price calculator

Four notebooks cost ₹125 together. Dividing two integers gives the whole-number part of the price. Convert both operands to `float64` before dividing to keep the fraction.

Compare the worked example below with [the calculator source](../../01-lessons/01-fundamentals/006-types/main.go).

```go
package main

import "fmt"

func main() {
	item := "Notebook"
	total := 125
	quantity := 4

	whole := total / quantity
	unitPrice := float64(total) / float64(quantity)
	hasRemainder := total%quantity != 0

	fmt.Println("Item:", item)
	fmt.Println("Integer Division:", whole)
	fmt.Printf("Unit price: ₹%.2f\n", unitPrice)
	fmt.Println("Has remainder:", hasRemainder)

	quantity = 2
	unitPrice = float64(total) / float64(quantity)
	fmt.Printf("Updated unit price: ₹%.2f\n", unitPrice)
}
```

## Run from the repository root

```nu
cd 01-lessons/01-fundamentals/006-types
go fmt .
go run .
```

```text
Item: Notebook
Integer Division: 31
Unit price: ₹31.25
Has remainder: true
Updated unit price: ₹62.50
```

## Check the input and the output separately

| Total | Quantity | Integer result | Unit price | Remainder | Has remainder |
| --- | --- | --- | --- | --- | --- |
| ₹124 | 4 | 31 | ₹31.00 | 0 | false |
| ₹125 | 4 | 31 | ₹31.25 | 1 | true |
| ₹125 | 2 | 62 | ₹62.50 | 1 | true |

If the output contains the characters `%.2f`, check the print function. `fmt.Println` prints the string literally and adds spaces between arguments. A `\n` inside the string puts the next argument on a new line. Use `fmt.Printf("Unit price: ₹%.2f\n", unitPrice)` to format the value. Run `go vet .` to catch this mix-up.

## Why the order matters for four notebooks

| Expression | Type | Result |
| --- | --- | --- |
| `item` | `string` | `"Notebook"` |
| `total / quantity` | `int` | `31` |
| `float64(total / quantity)` | `float64` | `31.0` |
| `float64(total) / float64(quantity)` | `float64` | `31.25` |
| `total%quantity != 0` | `bool` | `true` |

Integer division truncates toward zero. Converting the result afterward cannot recover the discarded fraction. Go requires compatible numeric operands, so convert both integer variables. The original variables keep their types.

The `%` operator gives the remainder. Here it is 1, so the comparison with zero is true. Keep the quantity positive. In the format string, `%.2f` shows two decimal places and `\n` ends the line. Formatting changes the display only. For exact monetary calculations, use integer minor units such as paise and decide how to handle any remainder.

**Overflow** happens when a result exceeds a type’s range. A `uint8` holds 0 through 255. Incrementing a `uint8` variable holding 255 wraps it to 0. Assigning the constant 256 directly to a `uint8` fails at compile time.

## Recalculate after changing an input

| Step | `quantity` | `unitPrice` |
| --- | --- | --- |
| Calculate the first price | 4 | ₹31.25 |
| Run `quantity = 2` | 2 | ₹31.25 |
| Run `unitPrice = float64(total) / float64(quantity)` | 2 | ₹62.50 |

The variable stores the result of the last calculation. If both prices print as ₹31.25, check that the division runs again after the quantity changes.

**Recall** · Which operator updates an existing variable in this block, `=` or `:=`?

---

[L005 · Variables and Constants](005-variables.md) · [All notes](../README.md) · [L007 · Strings, Bytes and Runes](007-strings.md)
