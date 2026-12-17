// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package consumer

import (
	"fmt"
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
	// cssMotionDeclRE is a transition or animation declaration (or a
	// script's camelCase property) and its value, up to ; or } or a quote
	// closing a script string.
	cssMotionDeclRE = regexp.MustCompile(`(?i)(?:^|[^A-Za-z0-9_-])(?:transition|animation)(?:-(?:duration|delay|timing-function)|Duration|Delay|TimingFunction)?["']?\s*:\s*([^;{}]*)`)
	cssDurationRE   = regexp.MustCompile(`(?:^|[^A-Za-z0-9_.-])((\d*\.?\d+)m?s)\b`)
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
		{re: regexp.MustCompile(`\b((?:Duration|BeginTime)="\s*([\d:.]+)\s*")`), num: 2, what: "a duration"},
		{re: regexp.MustCompile(`\b(KeySpline="\s*\d)`), what: "a curve"},
	},
	"cs": {
		{re: regexp.MustCompile(`\b((?:Duration|BeginTime)\s*=\s*(?:new\s+Duration\(\s*)?TimeSpan\.From(?:Milliseconds|Seconds)\(\s*(\d*\.?\d+))`), num: 2, what: "a duration"},
		{re: regexp.MustCompile(`\b(new\s+KeySpline\b)`), what: "a curve"},
	},
}

// motionLiterals reports every motion literal in f for adapter, line by
// line over f's code, so a stylesheet comment never matches. A file whose
// adapter has motion patterns counts as one MotionChecks.
func (r *platformRun) motionLiterals(f *file, adapter string) {
	pats, css := motionPatterns[adapter], adapter == "css"
	if !css && len(pats) == 0 {
		return
	}
	r.res.MotionChecks++
	for n := 1; n <= len(f.starts); n++ {
		code := f.codeLine(n)
		if css {
			r.cssMotion(f, n, code)
			continue
		}
		for _, p := range pats {
			for _, m := range p.re.FindAllStringSubmatchIndex(code, -1) {
				if p.num > 0 && isZero(code[m[2*p.num]:m[2*p.num+1]]) {
					continue
				}
				r.motionProblem(f, n, m[2], code[m[2]:m[3]], adapter, p.what)
			}
		}
	}
}

// cssMotion reports the literal durations and curves in line's transition
// and animation declarations. A var() is blanked first: its fallback is
// fallback-literal's to judge, and its name is no literal.
func (r *platformRun) cssMotion(f *file, n int, code string) {
	for _, d := range cssMotionDeclRE.FindAllStringSubmatchIndex(code, -1) {
		start := d[2]
		val := blankVars(code[start:d[3]])
		for _, m := range cssDurationRE.FindAllStringSubmatchIndex(val, -1) {
			if !isZero(val[m[4]:m[5]]) {
				r.motionProblem(f, n, start+m[2], val[m[2]:m[3]], "css", "a duration")
			}
		}
		for _, m := range cssCurveRE.FindAllStringSubmatchIndex(val, -1) {
			r.motionProblem(f, n, start+m[2], val[m[2]:m[3]], "css", "a curve")
		}
	}
}

func (r *platformRun) motionProblem(f *file, line, at int, raw, adapter, what string) {
	r.res.Problems = append(r.res.Problems, Problem{
		Kind: MotionLiteral, Platform: r.pl.Name, File: f.path, Line: line, Col: at + 1, Raw: raw,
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
