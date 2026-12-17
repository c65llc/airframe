// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package consumer

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func motionRaws(res Result, file string) []string {
	var out []string
	for _, p := range problemsIn(res, file) {
		if p.Kind == MotionLiteral {
			out = append(out, p.Raw)
		}
	}
	return out
}

func TestMotionLiterals(t *testing.T) {
	res := scan(t, fixture(t, false, map[string]string{
		"web/src/a.css": strings.Join([]string{
			".a { transition: opacity 200ms ease-in-out, transform .3s cubic-bezier(0.2, 0, 0, 1); }",
			".b { transition-duration: 0s; animation-delay: 0ms; width: 200px; }",
			".c { transition: opacity var(--motion-fast, 150ms) var(--ease-standard); }",
			"/* transition: opacity 999ms */ .d { animation: spin 1s steps(4) infinite; }",
			".e { margin: 10s; }",
		}, "\n") + "\n",
		"web/src/b.tsx": `el.style.transitionDuration = "x"; const s = { transitionDuration: "250ms" };` + "\n",
		"apple/Sources/A.swift": strings.Join([]string{
			"withAnimation(.easeInOut(duration: 0.2)) {}",
			"let a = Animation.linear(duration: 0)",
			"let b = Animation.timingCurve(0.2, 0, 0, 1, duration: 0.3)",
			"let c = Animation.interpolatingSpring(stiffness: 300, damping: 20)",
			"let d = DesignTokens.motionStandard.animation",
		}, "\n") + "\n",
		"android/src/A.kt": strings.Join([]string{
			"val a = tween<Float>(durationMillis = 200)",
			"val b = tween<Float>(0)",
			"val c = CubicBezierEasing(0.2f, 0f, 0f, 1f)",
			"val d = spring<Float>(dampingRatio = 0.8f)",
			"val e = spring<Float>(stiffness = Spring.StiffnessLow)",
		}, "\n") + "\n",
		"windows/App/A.xaml": `<DoubleAnimation Duration="0:0:0.2" BeginTime="0:0:0" /><SplineDoubleKeyFrame KeySpline="0.2,0 0,1" Duration="{StaticResource DesignMotion}" />` + "\n",
		"windows/App/A.cs":   `a.Duration = new Duration(TimeSpan.FromMilliseconds(200)); var k = new KeySpline();` + "\n",
	}))
	assert.Equal(t, []string{"200ms", ".3s", "cubic-bezier(", "1s", "steps("}, motionRaws(res, "web/src/a.css"))
	assert.Equal(t, []string{"250ms"}, motionRaws(res, "web/src/b.tsx"))
	assert.Equal(t, []string{"easeInOut(duration: 0.2", "timingCurve(0.2", "interpolatingSpring(stiffness: 300"}, motionRaws(res, "apple/Sources/A.swift"))
	assert.Equal(t, []string{"tween<Float>(durationMillis = 200", "CubicBezierEasing(0.2", "spring<Float>(dampingRatio = 0.8"}, motionRaws(res, "android/src/A.kt"))
	assert.Equal(t, []string{`Duration="0:0:0.2"`, `KeySpline="0`}, motionRaws(res, "windows/App/A.xaml"))
	assert.Equal(t, []string{"Duration = new Duration(TimeSpan.FromMilliseconds(200", "new KeySpline"}, motionRaws(res, "windows/App/A.cs"))
	assert.Positive(t, res.MotionChecks)
	for _, p := range res.Problems {
		if p.Kind == MotionLiteral && p.File == "web/src/a.css" && p.Raw == "200ms" {
			assert.Equal(t, 1, p.Line)
			assert.Equal(t, strings.Index(".a { transition: opacity 200ms", "200ms")+1, p.Col)
		}
	}
}

func TestIsZero(t *testing.T) {
	assert.True(t, isZero("0"))
	assert.True(t, isZero("0:0:0.0"))
	assert.False(t, isZero("0.2"))
	assert.False(t, isZero("0:0:0.2"))
	assert.False(t, isZero("x"))
}

func TestBlankVars(t *testing.T) {
	assert.Equal(t, "a              b", blankVars("a var(--x, 1s) b"))
	assert.Equal(t, "a              ", blankVars("a var(--x, f(1)"))
}
