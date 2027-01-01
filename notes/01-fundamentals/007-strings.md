# L007 · Strings, Bytes and Runes

## Bytes and runes

A Go string is an immutable sequence of bytes. For a UTF-8 string, each Unicode code point takes one to four bytes. A Go `rune` is an alias for `int32` used to represent a code point.

The rupee sign from [the calculator](../../01-lessons/01-fundamentals/006-types/main.go) is one code point, U+20B9. UTF-8 encodes it as three bytes, `E2 82 B9`. Each ASCII digit takes one byte. That gives `₹125` six bytes and four runes.

[String inspector source](../../01-lessons/01-fundamentals/007-strings/main.go)

```go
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
```

## Run from the repository root

```nu
cd 01-lessons/01-fundamentals/007-strings
go fmt .
go run .
```

```text
Go | bytes=2 | runes=2
₹ | bytes=3 | runes=1
₹125 | bytes=6 | runes=4
മഴ | bytes=6 | runes=2
മലയാളം | bytes=18 | runes=6
```

The helper prints one row per call. `%s` formats text and `%d` formats a decimal integer. `len(text)` reads the byte length. `utf8.RuneCountInString(text)` scans the text and counts decoded runes. Both Malayalam letters in `മഴ` use three bytes each.

A single visible character can combine several code points. For example, `കി` combines a consonant and a vowel sign. Counting runes alone does not always give the number of visible characters.

## Three ways to count മലയാളം

| Grapheme cluster | Unicode code points | Runes | UTF-8 bytes |
| --- | --- | ---: | ---: |
| മ | U+0D2E | 1 | 3 |
| ല | U+0D32 | 1 | 3 |
| യാ | U+0D2F + U+0D3E | 2 | 6 |
| ളം | U+0D33 + U+0D02 | 2 | 6 |
| **4 clusters** | | **6** | **18** |

The vowel sign in യാ and the final mark in ളം each count as a rune. They combine with the preceding letter to form a grapheme cluster. The program counts bytes and runes. Counting grapheme clusters requires a separate Unicode segmentation step.

**Recall** · Why do `Go` and `മഴ` have equal rune counts but different byte counts?

---

[L006 · Data Types and Conversions](006-types.md) · [All notes](../README.md) · [L008 · Operators and Comparisons](008-operators.md)
