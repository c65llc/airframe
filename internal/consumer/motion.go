// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package consumer

import (
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// MotionLiteral is a duration or easing curve written as a literal in
// consumer code (200ms, cubic-bezier(…), .easeInOut(duration: 0.2),
// tween(200)) where a token could say it: Raw is the literal.
const MotionLiteral = "motion-literal"

// motionPattern finds one kind of motion literal. Group 1 is the literal
// reported; num, when set, is the group holding a number, and a match
// whose number is 0 is no literal: a zero duration is the absence of
// motion, not a choice a token makes.
type motionPattern struct {
	re   *regexp.Regexp
	num  int
	what string
}

var (
	// cssMotionDeclRE is the start of a transition or animation
	// declaration (or a script's camelCase property, its key quoted or
	// not), up to its value: cssValueEnd finds where that ends.
	cssMotionDeclRE = regexp.MustCompile(`(?i)(?:^|[^A-Za-z0-9_-])(?:transition|animation)(?:-(?:duration|delay|timing-function)|Duration|Delay|TimingFunction)?["'\x60]?\s*:\s*`)
	cssDurationRE   = regexp.MustCompile(`(?i)(?:^|[^A-Za-z0-9_.-])(-?(\d*\.?\d+)m?s)\b`)
	cssCurveRE      = regexp.MustCompile(`(?i)\b(cubic-bezier\(|linear\(|steps\()`)
)

// motionPatterns are each adapter's motion literals beyond CSS, whose
// declarations cssMotion reads.
var motionPatterns = map[string][]motionPattern{
	"swift": {
		{re: regexp.MustCompile(`\.((?:easeInOut|easeIn|easeOut|linear)\(\s*duration:\s*(\d*\.?\d+))`), num: 2, what: "a duration"},
		{re: regexp.MustCompile(`\.(timingCurve\(\s*-?\d*\.?\d+)`), what: "a curve"},
		{re: regexp.MustCompile(`\.((?:interpolatingSpring|spring|bouncy|smooth|snappy)\(\s*(?:mass|stiffness|damping|response|duration|bounce|dampingFraction)\s*:\s*-?\d*\.?\d+)`), what: "a spring"},
	},
	"kotlin": {
		{re: regexp.MustCompile(`\b(tween(?:<[^>]*>)?\(\s*(?:durationMillis\s*=\s*)?(\d+))`), num: 2, what: "a duration"},
		{re: regexp.MustCompile(`\b(CubicBezierEasing\(\s*-?\d*\.?\d+)`), what: "a curve"},
		{re: regexp.MustCompile(`\b(spring(?:<[^>]*>)?\(\s*(?:dampingRatio|stiffness)\s*=\s*\d*\.?\d+)`), what: "a spring"},
	},
	"xaml": {
		{re: regexp.MustCompile(`\b((?:Duration|BeginTime)\s*=\s*["']\s*([\d:.]+)\s*["'])`), num: 2, what: "a duration"},
		{re: regexp.MustCompile(`\b(KeySpline\s*=\s*["']\s*\d)`), what: "a curve"},
	},
	"cs": {
		{re: regexp.MustCompile(`\b((?:Duration|BeginTime)\s*=\s*(?:new\s+Duration\(\s*)?TimeSpan\.From(?:Milliseconds|Seconds)\(\s*(\d*\.?\d+))`), num: 2, what: "a duration"},
		{re: regexp.MustCompile(`\b(new\s+KeySpline\b)`), what: "a curve"},
	},
}

// motionLiterals reports every motion literal in f for adapter, over the
// whole of f's code (a stylesheet's comments blanked), so a declaration or
// call that is wrapped over several lines is read as one. A file whose
// adapter has motion patterns counts as one MotionChecks.
func (r *platformRun) motionLiterals(f *file, adapter string) {
	pats, css := motionPatterns[adapter], adapter == "css"
	if !css && len(pats) == 0 {
		return
	}
	r.res.MotionChecks++
	code := f.code
	if css {
		r.cssMotion(f, code)
		return
	}
	for _, p := range pats {
		for _, m := range p.re.FindAllStringSubmatchIndex(code, -1) {
			if p.num > 0 && isZero(code[m[2*p.num]:m[2*p.num+1]]) {
				continue
			}
			r.motionProblem(f, m[2], code[m[2]:m[3]], adapter, p.what)
		}
	}
}

// cssMotion reports the literal durations and curves in code's transition
// and animation declarations. A stylesheet is read as one; any other file
// (a component, a page, a script) has its <style> blocks read as
// stylesheet text and the rest as script, where a declaration is a
// property in an object or a style attribute.
func (r *platformRun) cssMotion(f *file, code string) {
	ext := strings.ToLower(path.Ext(f.path))
	if stylesheetExts[ext] {
		r.sheetMotion(f, code, ext == ".sass")
		return
	}
	sheet, script := splitStyleBlocks(code)
	if sheet != "" {
		r.sheetMotion(f, blankComments(sheet), false)
	}
	for _, d := range cssMotionDeclRE.FindAllStringIndex(script, -1) {
		start, end := cssValueEnd(script, d[1])
		r.motionValue(f, start, script[start:end])
	}
}

// sheetMotion reads stylesheet text. Its strings are blanked first, so a
// declaration spelled inside one (content: "transition: 200ms") is not
// found, and an animation name ("fade") is neither a literal nor the end
// of its value.
func (r *platformRun) sheetMotion(f *file, code string, indented bool) {
	code = blankStrings(code)
	for _, d := range cssMotionDeclRE.FindAllStringIndex(code, -1) {
		start, end := sheetValueEnd(code, d[1], indented)
		r.motionValue(f, start, code[start:end])
	}
}

// motionValue reports the literals in one declaration value that starts
// at offset start. A var() is blanked first: its fallback is
// fallback-literal's to judge, and its name is no literal.
func (r *platformRun) motionValue(f *file, start int, val string) {
	val = blankVars(val)
	for _, m := range cssDurationRE.FindAllStringSubmatchIndex(val, -1) {
		if !isZero(val[m[4]:m[5]]) {
			r.motionProblem(f, start+m[2], val[m[2]:m[3]], "css", "a duration")
		}
	}
	for _, m := range cssCurveRE.FindAllStringSubmatchIndex(val, -1) {
		r.motionProblem(f, start+m[2], val[m[2]:m[3]], "css", "a curve")
	}
}

var styleBlockRE = regexp.MustCompile(`(?is)<style\b[^>]*>(.*?)(?:</style\s*>|$)`)

// splitStyleBlocks splits code into its <style> blocks' contents (sheet)
// and everything else (script), each the length of code with the other
// part blanked, newlines kept, so offsets and lines still hold. sheet is
// "" when code has no style block.
func splitStyleBlocks(code string) (sheet, script string) {
	blocks := styleBlockRE.FindAllStringSubmatchIndex(code, -1)
	if len(blocks) == 0 {
		return "", code
	}
	sh, sc := []byte(code), []byte(code)
	in := make([]bool, len(code))
	for _, m := range blocks {
		for i := m[2]; i < m[3]; i++ {
			in[i] = true
		}
	}
	for i := range in {
		if code[i] == '\n' {
			continue
		}
		if in[i] {
			sc[i] = ' '
		} else {
			sh[i] = ' '
		}
	}
	return string(sh), string(sc)
}

// cssValueEnd is the span of the declaration value that starts at i. A
// value opened by a quote (a script's string) runs to its closing quote,
// so a neighbouring property in the same object is not read as part of
// it. Any other value runs to ; { or }, across lines, or to a quote
// that closes the string or attribute it sits in. Stylesheet text uses
// sheetValueEnd.
func cssValueEnd(code string, i int) (start, end int) {
	if i < len(code) && strings.ContainsRune("\"'\x60", rune(code[i])) {
		q := code[i]
		if j := strings.IndexByte(code[i+1:], q); j >= 0 {
			return i + 1, i + 1 + j
		}
		return i + 1, len(code)
	}
	if j := strings.IndexAny(code[i:], ";{}\"'\x60"); j >= 0 {
		return i, i + j
	}
	return i, len(code)
}

// sheetValueEnd is the span of a stylesheet declaration value that starts
// at i, in code whose strings are blanked: up to ; { or }, across lines.
// In indented Sass a newline outside parentheses ends it too, as a
// declaration there has no ;.
func sheetValueEnd(code string, i int, indented bool) (start, end int) {
	depth := 0
	for j := i; j < len(code); j++ {
		switch code[j] {
		case ';', '{', '}':
			return i, j
		case '(':
			depth++
		case ')':
			depth--
		case '\n':
			if indented && depth <= 0 {
				return i, j
			}
		}
	}
	return i, len(code)
}

// blankStrings is s with each quoted CSS string replaced by spaces,
// offsets kept: an animation name is no literal, whatever it spells. As in
// CSS, a backslash escapes the next byte and a string ends at its line
// (an unclosed one, such as an apostrophe in a // comment, goes no
// further).
func blankStrings(s string) string {
	b := []byte(s)
	for i := 0; i < len(b); i++ {
		q := b[i]
		if q != '"' && q != '\'' {
			continue
		}
		j := i + 1
		for ; j < len(b) && b[j] != q && b[j] != '\n'; j++ {
			if b[j] == '\\' {
				j++
			}
		}
		end := min(j+1, len(b))
		if j < len(b) && b[j] == '\n' {
			end = j
		}
		for k := i; k < end; k++ {
			b[k] = ' '
		}
		i = end - 1
	}
	return string(b)
}

func (r *platformRun) motionProblem(f *file, off int, raw, adapter, what string) {
	line, col := f.pos(off)
	r.res.Problems = append(r.res.Problems, Problem{
		Kind: MotionLiteral, Platform: r.pl.Name, File: f.path, Line: line, Col: col, Raw: raw,
		Detail: fmt.Sprintf("platform %s: %s writes %s as a literal (%s); read a duration, cubicBezier or transition token instead, so reduced motion and a retune reach it",
			r.pl.Name, raw, what, adapter),
	})
}

// blankVars is s with each var(…) replaced by spaces, offsets kept.
func blankVars(s string) string {
	b := []byte(s)
	for i := 0; ; {
		j := strings.Index(s[i:], "var(")
		if j < 0 {
			return string(b)
		}
		start, depth := i+j, 0
		end := len(s)
		for k := start + 3; k < len(s); k++ {
			if s[k] == '(' {
				depth++
			} else if s[k] == ')' {
				depth--
				if depth == 0 {
					end = k + 1
					break
				}
			}
		}
		for k := start; k < end; k++ {
			b[k] = ' '
		}
		i = end
	}
}

// isZero reports whether a duration's number (200, 0.2, 0:0:0.2) is 0.
func isZero(num string) bool {
	for _, part := range strings.Split(num, ":") {
		if v, err := strconv.ParseFloat(part, 64); err != nil || v != 0 {
			return false
		}
	}
	return true
}
