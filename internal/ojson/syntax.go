// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package ojson

import (
	"bytes"
	"fmt"
	"strconv"
)

// checkSyntax reports the first place data is not one JSON value (RFC
// 8259, surrounding white space allowed), or nil. Its messages are
// Airframe's own, worded as encoding/json's classic scanner words them, so
// a json-syntax finding reads the same whichever encoding/json the binary
// links: the CLI links json/v2's, airframe.wasm the smaller classic one
// (GOEXPERIMENT=nojsonv2), and their decoders word errors differently.
// Parse runs it before decoding, so the decoder only ever meets valid JSON.
func checkSyntax(data []byte) *SyntaxError {
	s := syntax{data: data}
	s.space()
	if s.value() && s.space() && s.pos < len(data) {
		s.fail("after top-level value")
	}
	return s.err
}

// syntax is a recursive-descent check of one document. Each method
// returns false once err is set.
type syntax struct {
	data []byte
	pos  int
	err  *SyntaxError
}

// fail sets err for the byte at pos, or for the end of the input.
func (s *syntax) fail(context string) bool {
	if s.err != nil {
		return false
	}
	line := 1 + bytes.Count(s.data[:s.pos], []byte{'\n'})
	if s.pos >= len(s.data) {
		s.err = &SyntaxError{Line: line, Msg: "unexpected end of JSON input"}
	} else {
		s.err = &SyntaxError{Line: line, Msg: "invalid character " + quoteChar(s.data[s.pos]) + " " + context}
	}
	return false
}

// quoteChar is c quoted as encoding/json's classic scanner quotes it.
func quoteChar(c byte) string {
	switch c {
	case '\'':
		return `'\''`
	case '"':
		return `'"'`
	}
	q := strconv.Quote(string([]byte{c})) // a byte of a multi-byte rune as \xNN, not as a rune
	return "'" + q[1:len(q)-1] + "'"
}

func (s *syntax) space() bool {
	for s.pos < len(s.data) {
		switch s.data[s.pos] {
		case ' ', '\t', '\n', '\r':
			s.pos++
		default:
			return true
		}
	}
	return true
}

// peek is the byte at pos, or 0 at the end.
func (s *syntax) peek() byte {
	if s.pos < len(s.data) {
		return s.data[s.pos]
	}
	return 0
}

func (s *syntax) value() bool {
	switch c := s.peek(); {
	case c == '{':
		return s.object()
	case c == '[':
		return s.array()
	case c == '"':
		return s.str()
	case c == '-' || c >= '0' && c <= '9':
		return s.number()
	case c == 't':
		return s.literal("true")
	case c == 'f':
		return s.literal("false")
	case c == 'n':
		return s.literal("null")
	}
	return s.fail("looking for beginning of value")
}

func (s *syntax) object() bool {
	s.pos++ // {
	s.space()
	if s.peek() == '}' {
		s.pos++
		return true
	}
	for {
		if s.peek() != '"' {
			return s.fail("looking for beginning of object key string")
		}
		if !s.str() {
			return false
		}
		s.space()
		if s.peek() != ':' {
			return s.fail("after object key")
		}
		s.pos++
		s.space()
		if !s.value() {
			return false
		}
		s.space()
		switch s.peek() {
		case ',':
			s.pos++
			s.space()
		case '}':
			s.pos++
			return true
		default:
			return s.fail("after object key:value pair")
		}
	}
}

func (s *syntax) array() bool {
	s.pos++ // [
	s.space()
	if s.peek() == ']' {
		s.pos++
		return true
	}
	for {
		if !s.value() {
			return false
		}
		s.space()
		switch s.peek() {
		case ',':
			s.pos++
			s.space()
		case ']':
			s.pos++
			return true
		default:
			return s.fail("after array element")
		}
	}
}

func (s *syntax) str() bool {
	s.pos++ // "
	for s.pos < len(s.data) {
		switch c := s.data[s.pos]; {
		case c == '"':
			s.pos++
			return true
		case c < 0x20:
			return s.fail("in string literal")
		case c == '\\':
			s.pos++
			switch s.peek() {
			case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
				s.pos++
			case 'u':
				s.pos++
				for range 4 {
					if !isHex(s.peek()) {
						return s.fail(`in \u hexadecimal character escape`)
					}
					s.pos++
				}
			default:
				return s.fail("in string escape code")
			}
		default:
			s.pos++
		}
	}
	return s.fail("")
}

func isHex(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// number checks -?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?. What
// follows it is the caller's to judge.
func (s *syntax) number() bool {
	if s.peek() == '-' {
		s.pos++
	}
	digits := func() bool {
		if !isDigit(s.peek()) {
			return s.fail("in numeric literal")
		}
		for isDigit(s.peek()) {
			s.pos++
		}
		return true
	}
	if s.peek() == '0' {
		s.pos++
	} else if !digits() {
		return false
	}
	if s.peek() == '.' {
		s.pos++
		if !digits() {
			return false
		}
	}
	if c := s.peek(); c == 'e' || c == 'E' {
		s.pos++
		if c := s.peek(); c == '+' || c == '-' {
			s.pos++
		}
		return digits()
	}
	return true
}

func (s *syntax) literal(word string) bool {
	for i := range len(word) {
		if s.peek() != word[i] {
			if i == 0 {
				return s.fail("looking for beginning of value")
			}
			return s.fail(fmt.Sprintf("in literal %s (expecting %s)", word, quoteChar(word[i])))
		}
		s.pos++
	}
	return true
}
