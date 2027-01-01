# L008 · Operators and Comparisons

## Discount eligibility

Every cart must total at least ₹1,000. Once that minimum is met, either membership or a valid coupon qualifies the customer.

[Discount eligibility source](../../01-lessons/01-fundamentals/008-operators/main.go)

```go
package main

import "fmt"

func check(total int, member, coupon bool) {
	const minimum = 1000

	eligible := total >= minimum && (member || coupon)

	fmt.Printf("₹%d | member=%t | coupon=%t | eligible=%t\n", total, member, coupon, eligible)
}

func main() {
	check(999, true, false)
	check(1000, true, false)
	check(1001, true, false)
	check(1000, false, true)
	check(1000, false, false)
	check(999, false, true)
}
```

## Run from the repository root

```nu
cd 01-lessons/01-fundamentals/008-operators
go fmt .
go run .
```

```text
₹999 | member=true | coupon=false | eligible=false
₹1000 | member=true | coupon=false | eligible=true
₹1001 | member=true | coupon=false | eligible=true
₹1000 | member=false | coupon=true | eligible=true
₹1000 | member=false | coupon=false | eligible=false
₹999 | member=false | coupon=true | eligible=false
```

## Reading the rule

- Arithmetic operators include `+`, `-`, `*`, `/` and `%`. A cart of four ₹250 items has a total of `4 * 250`.
- Comparisons such as `>=`, `>`, `<`, `<=`, `==` and `!=` produce a boolean. Using `>=` includes the exact minimum.
- `&&` requires both conditions. `||` requires at least one. `!` reverses a boolean.
- `member, coupon bool` declares two boolean parameters. `%t` prints their values.

**Short-circuiting** means Go skips the right side when the left side decides the answer. A cart below ₹1,000 fails immediately. For a qualifying total, membership alone makes the OR expression true, so Go skips the coupon check for members.

**Precedence** determines grouping. Without parentheses, `total >= minimum && member || coupon` groups as `(total >= minimum && member) || coupon`. A coupon could then bypass the minimum.

**Boundary check** · Compare the fourth and sixth calls. Both customers have a coupon and neither is a member. At ₹999 the minimum check fails and Go skips the right side of `&&`. At ₹1,000 the minimum check passes and the coupon qualifies the customer.

**Recall** · What would happen to the sixth result if the parentheses were removed?

---

[L007 · Strings, Bytes and Runes](007-strings.md) · [All notes](../README.md) · [L009 · Conditionals](009-conditionals.md)
