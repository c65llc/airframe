// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package schema

import (
	"strconv"
	"strings"
)

// Numbers in schema messages are written the way they always have been,
// in English: integers with thousands separators (1,000), and other numbers
// in their shortest decimal form with the integer part grouped (1,234.5),
// or, when Go would write an exponent, as a mantissa times a power of ten
// with a superscript exponent of at least two digits (1.5 × 10⁰⁶, the
// spaces narrow and unbreakable).

// groupInt writes i with a comma between each group of three digits.
func groupInt(i int) string {
	s := strconv.Itoa(i)
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	s = groupDigits(s)
	if neg {
		return "-" + s
	}
	return s
}

func groupDigits(digits string) string {
	if len(digits) <= 3 {
		return digits
	}
	var b strings.Builder
	head := len(digits) % 3
	if head > 0 {
		b.WriteString(digits[:head])
	}
	for i := head; i < len(digits); i += 3 {
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		b.WriteString(digits[i : i+3])
	}
	return b.String()
}

var superscript = map[rune]string{
	'0': "⁰", '1': "¹", '2': "²", '3': "³", '4': "⁴",
	'5': "⁵", '6': "⁶", '7': "⁷", '8': "⁸", '9': "⁹", '-': "⁻",
}

func formatFloat(f float64) string {
	if f == 0 {
		return "0" // negative zero loses its sign too
	}
	s := strconv.FormatFloat(f, 'g', -1, 64)
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	if mant, exp, ok := strings.Cut(s, "e"); ok {
		var b strings.Builder
		if neg {
			b.WriteByte('-')
		}
		b.WriteString(mant)
		b.WriteString("\u202f×\u202f10") // narrow no-break spaces
		for _, c := range strings.TrimPrefix(exp, "+") {
			b.WriteString(superscript[c])
		}
		return b.String()
	}
	whole, frac, hasFrac := strings.Cut(s, ".")
	out := groupDigits(whole)
	if hasFrac {
		out += "." + frac
	}
	if neg {
		return "-" + out
	}
	return out
}
