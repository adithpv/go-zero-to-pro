# L009 · Conditionals

## Grade calculator

For this exercise, accept integer scores from 0 through 100. Award A for 90–100, B for 80–89, C for 70–79, D for 60–69 and F for 0–59.

[Grade calculator source](../../01-lessons/01-fundamentals/009-conditionals/main.go)

```go
package main

import "fmt"

func grade(score int) string {
	if score < 0 || score > 100 {
		return ""
	}

	if score >= 90 {
		return "A"
	} else if score >= 80 {
		return "B"
	} else if score >= 70 {
		return "C"
	} else if score >= 60 {
		return "D"
	}

	return "F"
}

func report(score int) {
	if letter := grade(score); letter == "" {
		fmt.Println(score, "Invalid score")
	} else {
		fmt.Println(score, letter)
	}
}

func main() {
	report(-1)
	report(0)
	report(89)
	report(90)
	report(100)
	report(101)
	report(59)
	report(60)
	report(69)
	report(70)
}
```

## Run from the repository root

```nu
cd 01-lessons/01-fundamentals/009-conditionals
go fmt .
go run .
```

```text
-1 Invalid score
0 F
89 B
90 A
100 A
101 Invalid score
59 F
60 D
69 D
70 C
```

## Trace the decisions

- **Early return.** The first condition rejects scores outside 0–100. Without it, 101 would satisfy the A threshold. Here the empty string signals invalid input, while F is a valid grade.
- **Branch order.** For 89, the first threshold fails and the second succeeds. Returning B exits the function before the C check. Test the highest threshold first.
- **Scope.** In `if letter := grade(score); letter == ""`, Go calls `grade` once. The semicolon separates initialization from the condition. Both branches can read `letter`. Its scope ends after the entire conditional.
- **Syntax.** Use braces around each branch. Put `else` on the same line as the preceding closing brace. Parentheses around the condition are optional.

## Check the boundaries of grade D

In the starting version, every valid score below 70 reached the final F. The D check now follows the C branch. Any score that reaches it is already below 70, so only the lower bound needs checking.

| Score | Starting version | With D |
| --- | --- | --- |
| 59 | F | F |
| 60 | F | D |
| 69 | F | D |
| 70 | C | C |

**Recall** · What would happen if the D threshold came before the C threshold?

---

[L008 · Operators and Comparisons](008-operators.md) · [All notes](../README.md) · [L010 · Loops](010-loops.md)
