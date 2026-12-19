// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package schema

import (
	"encoding/json"
	"strconv"
	"strings"
)

// decimal is a JSON number held exactly, as digits × 10^exp with no leading
// or trailing zero digit; zero has no digits. Numbers compare by value, so
// 1, 1.0 and 10e-1 are all the same decimal. It does what math/big's Rat
// would, for a fraction of what Rat costs airframe.wasm.
type decimal struct {
	neg    bool
	digits string
	exp    int
}

// parseDecimal reads a JSON number; ok is false for anything else.
func parseDecimal(s string) (d decimal, ok bool) {
	rest := s
	if strings.HasPrefix(rest, "-") {
		d.neg, rest = true, rest[1:]
	}
	mant, expPart, hasExp := strings.Cut(strings.ToLower(rest), "e")
	whole, frac, _ := strings.Cut(mant, ".")
	if whole == "" || !allDigits(whole) || !allDigits(frac) {
		return decimal{}, false
	}
	if hasExp {
		digits := strings.TrimLeft(expPart, "+-")
		e, err := strconv.Atoi(expPart)
		if err != nil || len(expPart)-len(digits) > 1 || !allDigits(digits) {
			return decimal{}, false
		}
		d.exp = e
	}
	d.digits = strings.TrimLeft(whole+frac, "0")
	d.exp -= len(frac)
	trimmed := strings.TrimRight(d.digits, "0")
	d.exp += len(d.digits) - len(trimmed)
	d.digits = trimmed
	if d.digits == "" {
		return decimal{}, true
	}
	return d, true
}

func allDigits(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func numberOf(n json.Number) (decimal, bool) { return parseDecimal(n.String()) }

func (d decimal) isInt() bool { return d.digits == "" || d.exp >= 0 }

// cmp returns -1, 0 or 1 as d is less than, equal to or greater than e.
func (d decimal) cmp(e decimal) int {
	sign := func(x decimal) int {
		switch {
		case x.digits == "":
			return 0
		case x.neg:
			return -1
		}
		return 1
	}
	if sd, se := sign(d), sign(e); sd != se || sd == 0 {
		return compareInts(sd, se)
	}
	m := d.cmpMagnitude(e)
	if d.neg {
		return -m
	}
	return m
}

// cmpMagnitude compares |d| and |e|, both non-zero.
func (d decimal) cmpMagnitude(e decimal) int {
	// The position of the leading digit decides, then the digits in turn;
	// with no trailing zeros, the longer of two equal prefixes is larger.
	if c := compareInts(len(d.digits)+d.exp, len(e.digits)+e.exp); c != 0 {
		return c
	}
	if c := strings.Compare(d.digits, e.digits); c != 0 {
		return c
	}
	return 0
}

func compareInts(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// float is the float64 nearest a JSON number, which is what a message shows.
func float(n string) float64 {
	f, _ := strconv.ParseFloat(n, 64)
	return f
}

// NumberRoundTrips reports whether original and decoded retain the same decimal
// value after native numeric export. original must be JSON number text; equivalent
// fractions/exponents and signed zero compare by value. Invalid or rounded inputs
// return false. It reuses the schema evaluator's exact decimal representation.
func NumberRoundTrips(original string, decoded float64) bool {
	if !json.Valid([]byte(original)) {
		return false
	}
	// Zero remains exact even when its exponent exceeds the machine integer range.
	mantissa, _, _ := strings.Cut(strings.ToLower(original), "e")
	if decoded == 0 && strings.Trim(mantissa, "-0.") == "" {
		return true
	}
	authored, authoredOK := parseDecimal(original)
	emitted, emittedOK := parseDecimal(strconv.FormatFloat(decoded, 'g', -1, 64))
	return authoredOK && emittedOK && authored.cmp(emitted) == 0
}
