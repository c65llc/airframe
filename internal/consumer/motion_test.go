// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package consumer

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

// A script's quoted value ends at its closing quote: a neighbouring
// property's string is not part of the transition.
func TestMotionLiteralScriptValueEndsAtItsQuote(t *testing.T) {
	res := scan(t, fixture(t, false, map[string]string{
		"web/src/c.tsx": `const styles = { transitionDuration: "var(--fast)", content: '"200ms"' };` + "\n" +
			`const more = { transition: "opacity 300ms", width: "200ms" };` + "\n" +
			`<div style="transition: opacity 400ms" title="500ms" />` + "\n",
	}))
	assert.Equal(t, []string{"300ms", "400ms"}, motionRaws(res, "web/src/c.tsx"))
}

// A declaration or call wrapped over several lines is read as one, and
// each literal is reported where it is.
func TestMotionLiteralAcrossLines(t *testing.T) {
	res := scan(t, fixture(t, false, map[string]string{
		"web/src/d.css":         ".a {\n  transition: opacity\n    200ms cubic-bezier(0.2, 0, 0, 1);\n}\n",
		"apple/Sources/B.swift": "withAnimation(.easeInOut(\n  duration: 0.3\n)) {}\n",
		"android/src/B.kt":      "val a = tween<Float>(\n    durationMillis = 250\n)\n",
	}))
	ps := problemsIn(res, "web/src/d.css")
	require.Len(t, ps, 2)
	assert.Equal(t, []string{"200ms", "cubic-bezier("}, motionRaws(res, "web/src/d.css"))
	assert.Equal(t, 3, ps[0].Line)
	assert.Equal(t, 5, ps[0].Col)
	assert.Len(t, motionRaws(res, "apple/Sources/B.swift"), 1)
	assert.Len(t, motionRaws(res, "android/src/B.kt"), 1)
}

// In a stylesheet a quote opens an animation name, not a script value:
// the literals beside it are still read, and the name is never reported.
func TestMotionLiteralSheetSkipsAnimationNames(t *testing.T) {
	res := scan(t, fixture(t, false, map[string]string{
		"web/src/e.css": `.a { animation: "fade" 200ms steps(4); }` + "\n" +
			`.b { animation: "200ms" var(--fast); }` + "\n" +
			`.c { animation: 'a;b' 300ms; }` + "\n",
	}))
	assert.Equal(t, []string{"200ms", "steps(", "300ms"}, motionRaws(res, "web/src/e.css"))
	assert.Equal(t, "    x  ", blankStrings(`"a" x "`))
}

// XAML attributes may be single-quoted or spaced around =, and a CSS
// delay may be negative: formatting alone does not hide a literal.
func TestMotionLiteralFormattingVariants(t *testing.T) {
	res := scan(t, fixture(t, false, map[string]string{
		"web/src/f.css": ".a { animation-delay: -150ms; transition-delay: -0.2s; }\n.b { transition-delay: -0s; transition: opacity 200MS; animation-duration: .3S; }\n",
		"windows/App/F.xaml": `<DoubleAnimation Duration='0:0:0.2' />` + "\n" +
			`<DoubleAnimation BeginTime = "0:0:0.1" />` + "\n" +
			`<SplineDoubleKeyFrame KeySpline = '0.2,0 0,1' />` + "\n",
	}))
	assert.Equal(t, []string{"-150ms", "-0.2s", "200MS", ".3S"}, motionRaws(res, "web/src/f.css"))
	assert.Len(t, motionRaws(res, "windows/App/F.xaml"), 3)
}

// An indented Sass declaration ends at its line, unless a parenthesis is
// still open: the next property's time is not part of the transition.
func TestMotionLiteralSassEndsAtLine(t *testing.T) {
	fsys := fixture(t, false, map[string]string{
		"web/src/g.sass": ".a\n  transition: opacity 200ms\n  --unrelated-time: 900ms\n  transition-timing-function: cubic-bezier(0.2,\n    0, 0, 1)\n",
	})
	fsys["airframe.yaml"] = strings.Replace(fsys["airframe.yaml"], `"web/src/**/*.css"`, `"web/src/**/*.sass"`, 1)
	res := scan(t, fsys)
	assert.Equal(t, []string{"200ms", "cubic-bezier("}, motionRaws(res, "web/src/g.sass"))
}

// A declaration spelled inside a CSS string is text, not motion.
func TestMotionLiteralSheetIgnoresStrings(t *testing.T) {
	res := scan(t, fixture(t, false, map[string]string{
		"web/src/h.css": `.a::before { content: "transition: 200ms"; }` + "\n" +
			`.b::after { content: 'it\'s'; transition: opacity 300ms; }` + "\n",
	}))
	assert.Equal(t, []string{"300ms"}, motionRaws(res, "web/src/h.css"))
}

// A component's <style> block is stylesheet text, read like a .css file;
// the rest of the file is still script.
func TestMotionLiteralStyleBlocks(t *testing.T) {
	src := "<template><div style=\"transition: opacity 100ms\" /></template>\n" +
		"<script>const s = { transition: \"opacity 150ms\" };</script>\n" +
		"<style scoped>\n/* transition: 900ms */\n.a { animation: \"fade\" 200ms steps(4); content: \"transition: 1s\"; }\n</style>\n"
	res := scan(t, fixture(t, false, map[string]string{"web/src/i.tsx": src}))
	assert.Equal(t, []string{"100ms", "150ms", "200ms", "steps("}, motionRaws(res, "web/src/i.tsx"))
	ps := problemsIn(res, "web/src/i.tsx")
	require.Len(t, ps, 4)
	assert.Equal(t, 5, ps[2].Line)
	sheet, script := splitStyleBlocks("a<style>b\nc</style>d")
	assert.Equal(t, "        b\nc         ", sheet)
	assert.Equal(t, "a<style> \n </style>d", script)
}
