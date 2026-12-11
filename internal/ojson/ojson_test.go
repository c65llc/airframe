// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package ojson

import (
	"errors"
	"strings"
	"testing"
)

func TestRoundTripPreservesOrder(t *testing.T) {
	n, err := Parse([]byte(`{"b":1,"a":{"z":true,"y":null}}`))
	if err != nil {
		t.Fatal(err)
	}
	got := string(Marshal(n, "  "))
	want := "{\n  \"b\": 1,\n  \"a\": {\n    \"z\": true,\n    \"y\": null\n  }\n}\n"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestLineNumbers(t *testing.T) {
	n, err := Parse([]byte("{\n\"a\": 1,\n\"b\": 2\n}"))
	if err != nil {
		t.Fatal(err)
	}
	if n.Line != 1 || n.Fields["a"].Line != 2 || n.Fields["b"].Line != 3 {
		t.Fatalf("lines: %d %d %d", n.Line, n.Fields["a"].Line, n.Fields["b"].Line)
	}
}

func TestDuplicateKeyIsError(t *testing.T) {
	_, err := Parse([]byte(`{"a":1,"a":2}`))
	if err == nil || !strings.Contains(err.Error(), `duplicate key "a"`) || !strings.Contains(err.Error(), "line 1") {
		t.Fatalf("err = %v", err)
	}
	var se *SyntaxError
	if !errors.As(err, &se) || se.Line != 1 {
		t.Fatalf("not a SyntaxError with line: %v", err)
	}
}

func TestNumbersRoundTrip(t *testing.T) {
	n, err := Parse([]byte(`[0.13, 36, 1e-3]`))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(Marshal(n, "")), "[0.13,36,0.001]\n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestEmptyContainersAndEscapes(t *testing.T) {
	n, err := Parse([]byte(`{"o":{},"a":[],"s":"a<b\n\"x\""}`))
	if err != nil {
		t.Fatal(err)
	}
	got := string(Marshal(n, "  "))
	want := "{\n  \"o\": {},\n  \"a\": [],\n  \"s\": \"a<b\\n\\\"x\\\"\"\n}\n"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestSyntaxErrors(t *testing.T) {
	for _, in := range []string{"", "{", "{\"a\":}", "[1,]", "{} {}", "{\n\n\"a\" 1}"} {
		if _, err := Parse([]byte(in)); err == nil {
			t.Errorf("%q: expected error", in)
		}
	}
	_, err := Parse([]byte("{\n\n\"a\" 1}"))
	var se *SyntaxError
	if !errors.As(err, &se) || se.Line != 3 {
		t.Fatalf("want line 3, got %v", err)
	}
}

// TestSyntaxMessages: a syntax error is worded and placed by checkSyntax,
// not by the decoder, so the CLI (json/v2's decoder) and airframe.wasm
// (the classic one) report it alike.
func TestSyntaxMessages(t *testing.T) {
	for in, want := range map[string]string{
		"":                       "line 1: unexpected end of JSON input",
		" \n ":                   "line 2: unexpected end of JSON input",
		"{":                      "line 1: unexpected end of JSON input",
		`{"a": }`:                `line 1: invalid character '}' looking for beginning of value`,
		"{\n  \"a\": 1,\n}":      `line 3: invalid character '}' looking for beginning of object key string`,
		"[1,]":                   `line 1: invalid character ']' looking for beginning of value`,
		"[1 2]":                  `line 1: invalid character '2' after array element`,
		"{} {}":                  `line 1: invalid character '{' after top-level value`,
		"{\n\n\"a\" 1}":          `line 3: invalid character '1' after object key`,
		`{"a": 1 "b": 2}`:        `line 1: invalid character '"' after object key:value pair`,
		`{'a': 1}`:               `line 1: invalid character '\'' looking for beginning of object key string`,
		"\xff":                   `line 1: invalid character '\xff' looking for beginning of value`,
		`{"a": tru}`:             `line 1: invalid character '}' in literal true (expecting 'e')`,
		`{"a": nul`:              "line 1: unexpected end of JSON input",
		`{"a": "x` + "\t" + `"}`: `line 1: invalid character '\t' in string literal`,
		`{"a": "\x"}`:            `line 1: invalid character 'x' in string escape code`,
		`{"a": "\u12g4"}`:        `line 1: invalid character 'g' in \u hexadecimal character escape`,
		`{"a": 01}`:              `line 1: invalid character '1' after object key:value pair`,
		`{"a": -}`:               `line 1: invalid character '}' in numeric literal`,
		`{"a": 1.}`:              `line 1: invalid character '}' in numeric literal`,
		`{"a": 1e+}`:             `line 1: invalid character '}' in numeric literal`,
		`{"a": .5}`:              `line 1: invalid character '.' looking for beginning of value`,
		`{"a": "unterminated`:    "line 1: unexpected end of JSON input",
	} {
		_, err := Parse([]byte(in))
		var se *SyntaxError
		if !errors.As(err, &se) || err.Error() != want {
			t.Errorf("%q: got %v, want %s", in, err, want)
		}
	}
	for _, in := range []string{`{}`, ` [ ] `, `{"a": [1, -0.5e+3, 2E7, true, false, null, "\"\\\/\b\f\n\r\té"]}`, "\"\xff\""} {
		if err := checkSyntax([]byte(in)); err != nil {
			t.Errorf("%q: %v", in, err)
		}
	}
}
