// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package lint

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

func TestBezierAt(t *testing.T) {
	for _, x := range []float64{0, 0.25, 0.5, 1} {
		assert.InDelta(t, x, bezierAt([4]float64{0, 0, 1, 1}, x), 1e-9, "linear")
	}
	ease := [4]float64{0.2, 0, 0, 1}
	assert.InDelta(t, 0, bezierAt(ease, 0), 1e-9)
	assert.InDelta(t, 1, bezierAt(ease, 1), 1e-9)
	assert.Greater(t, bezierAt(ease, 0.5), 0.5, "an ease-out is past halfway at half time")
}

func TestSpringDrift(t *testing.T) {
	snappy := tokens.Spring{Mass: 1, Stiffness: 170, Damping: 26}
	near, _ := SpringDrift(snappy, [4]float64{0.2, 0, 0, 1})
	assert.Less(t, near, springDriftLimit, "an ease-out follows a critically damped spring")
	far, at := SpringDrift(snappy, [4]float64{0, 0, 0.58, 1})
	assert.Greater(t, far, springDriftLimit, "an ease-in lags it")
	assert.Greater(t, at, 0.0)
	assert.Less(t, at, 1.0)
}

func TestSpringFallbackDrift(t *testing.T) {
	p := load(t, map[string]string{"a.tokens.json": `{
  "near": { "$type": "cubicBezier", "$value": [0.2, 0, 0, 1], ` + ext(`"tier": "primitive", "spring": { "stiffness": 170, "damping": 26 }`) + ` },
  "far": { "$type": "cubicBezier", "$value": [0, 0, 0.58, 1], ` + ext(`"tier": "primitive", "spring": { "stiffness": 170, "damping": 26 }`) + ` },
  "pop": { "$type": "transition", "$value": { "duration": { "value": 300, "unit": "ms" }, "delay": { "value": 0, "unit": "ms" }, "timingFunction": "{far}" },
    ` + ext(`"tier": "primitive", "spring": { "stiffness": 170, "damping": 26 }`) + ` },
  "plain": { "$type": "cubicBezier", "$value": [0, 0, 0.58, 1], ` + ext(`"tier": "primitive"`) + ` }
}`})
	res := Run(p, nil, Options{})
	ds := byRule(res.Diagnostics, "spring-fallback-drift")
	require.Len(t, ds, 2, "%v", ds)
	assert.Contains(t, ds[0].Message, `token "far"'s fallback curve [0, 0, 0.58, 1] strays 32% of the travel from its spring`)
	assert.Contains(t, ds[1].Message, `token "pop"'s fallback curve`, "a transition's curve is its timingFunction, aliases followed")
	for _, tl := range res.Tallies {
		if tl.Rule == "spring-fallback-drift" {
			assert.Equal(t, 3, tl.Items, "the tokens with a spring")
		}
	}
}

// motionScale is primitives for the motion rules: durations and a curve.
const motionScale = `
  "d-none": { "$type": "duration", "$value": { "value": 0, "unit": "ms" }, ` + `"$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } },
  "d-fast": { "$type": "duration", "$value": { "value": 150, "unit": "ms" }, "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } },
  "d-slow": { "$type": "duration", "$value": { "value": 0.6, "unit": "s" }, "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } },
  "ease": { "$type": "cubicBezier", "$value": [0.2, 0, 0, 1], "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } },`

func TestDurationAbove(t *testing.T) {
	p := load(t, map[string]string{"a.tokens.json": `{` + motionScale + `
  "wait": { "$type": "duration", "$value": "{d-slow}", "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } },
  "quick": { "$type": "duration", "$value": "{d-fast}", "$extensions": { "com.c65llc.airframe": { "tier": "semantic",
    "modes": { "density:compact": "{d-slow}" } } } },
  "sheet": { "$type": "transition", "$value": { "duration": "{d-slow}", "delay": "{d-none}", "timingFunction": "{ease}" },
    "$extensions": { "com.c65llc.airframe": { "tier": "semantic", "modes": { "motion:reduced": { "duration": "{d-none}", "delay": "{d-none}", "timingFunction": "{ease}" } } } } }
}`})
	ds := byRule(Run(p, nil, Options{}).Diagnostics, "duration-above")
	require.Len(t, ds, 3, "%v", ds)
	assert.Contains(t, ds[0].Message, `token "wait" lasts 600ms`, "the primitive it aliases is not reported itself")
	assert.Contains(t, ds[1].Message, `token "quick" (mode density:compact) lasts 600ms, more than 500ms`)
	assert.Contains(t, ds[2].Message, `token "sheet" lasts 600ms`, "a transition's duration counts")
}

func TestMotionReducedMissing(t *testing.T) {
	p := load(t, map[string]string{"a.tokens.json": `{` + motionScale + `
  "fade": { "$type": "transition", "$value": { "duration": "{d-fast}", "delay": "{d-none}", "timingFunction": "{ease}" },
    "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } },
  "sheet": { "$type": "transition", "$value": { "duration": "{d-fast}", "delay": "{d-none}", "timingFunction": "{ease}" },
    "$extensions": { "com.c65llc.airframe": { "tier": "semantic", "modes": { "motion:reduced": { "duration": "{d-none}", "delay": "{d-none}", "timingFunction": "{ease}" } } } } },
  "dialog": { "$type": "transition", "$value": "{sheet}", "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } },
  "snap": { "$type": "transition", "$value": { "duration": "{d-none}", "delay": "{d-none}", "timingFunction": "{ease}" },
    "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } }
}`})
	ds := byRule(Run(p, nil, Options{}).Diagnostics, "motion-reduced-missing")
	require.Len(t, ds, 1, "%v; an alias takes its target's reduced value, and an instant transition has nothing to reduce", ds)
	assert.Contains(t, ds[0].Message, `transition "fade" moves for 150ms and is the same under motion:reduced`)
}

// A value inherited through an alias varies by the alias's modes: a
// semantic token that aliases a primitive longer under density:compact is
// long there, though it keys no mode itself.
func TestDurationAboveThroughAliasModes(t *testing.T) {
	p := load(t, map[string]string{"a.tokens.json": `{` + motionScale + `
  "d-varies": { "$type": "duration", "$value": { "value": 150, "unit": "ms" }, "$extensions": { "com.c65llc.airframe": { "tier": "primitive",
    "modes": { "density:compact": { "value": 800, "unit": "ms" } } } } },
  "pause": { "$type": "duration", "$value": "{d-varies}", "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } },
  "slide": { "$type": "transition", "$value": { "duration": "{d-varies}", "delay": "{d-none}", "timingFunction": "{ease}" },
    "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } }
}`})
	ds := byRule(Run(p, nil, Options{}).Diagnostics, "duration-above")
	require.Len(t, ds, 2, "%v", ds)
	assert.Contains(t, ds[0].Message, `token "pause" (mode density:compact) lasts 800ms`)
	assert.Contains(t, ds[1].Message, `token "slide" (mode density:compact) lasts 800ms`, "through a composite part")
}

// A transition that moves only in another axis's mode still needs a
// reduced value there.
func TestMotionReducedMissingInOtherModes(t *testing.T) {
	p := load(t, map[string]string{"a.tokens.json": `{` + motionScale + `
  "d-varies": { "$type": "duration", "$value": { "value": 0, "unit": "ms" }, "$extensions": { "com.c65llc.airframe": { "tier": "primitive",
    "modes": { "density:compact": { "value": 150, "unit": "ms" } } } } },
  "glide": { "$type": "transition", "$value": { "duration": "{d-none}", "delay": "{d-none}", "timingFunction": "{ease}" },
    "$extensions": { "com.c65llc.airframe": { "tier": "semantic", "modes": { "density:compact": { "duration": "{d-fast}", "delay": "{d-none}", "timingFunction": "{ease}" } } } } },
  "drift": { "$type": "transition", "$value": { "duration": "{d-varies}", "delay": "{d-none}", "timingFunction": "{ease}" },
    "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } },
  "calm": { "$type": "transition", "$value": { "duration": "{d-varies}", "delay": "{d-none}", "timingFunction": "{ease}" },
    "$extensions": { "com.c65llc.airframe": { "tier": "semantic", "modes": { "motion:reduced": { "duration": "{d-none}", "delay": "{d-none}", "timingFunction": "{ease}" } } } } }
}`})
	ds := byRule(Run(p, nil, Options{}).Diagnostics, "motion-reduced-missing")
	require.Len(t, ds, 2, "%v; calm has a reduced value in every density", ds)
	assert.Contains(t, ds[0].Message, `transition "glide" (mode density:compact) moves for 150ms`, "through its own mode")
	assert.Contains(t, ds[1].Message, `transition "drift" (mode density:compact) moves for 150ms`, "through an alias's mode")
}

// A reduced value that says the same timing in other units reduces
// nothing.
func TestMotionReducedMissingComparesInMs(t *testing.T) {
	p := load(t, map[string]string{"a.tokens.json": `{` + motionScale + `
  "d-fast-s": { "$type": "duration", "$value": { "value": 0.15, "unit": "s" }, "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } },
  "same": { "$type": "transition", "$value": { "duration": "{d-fast}", "delay": "{d-none}", "timingFunction": "{ease}" },
    "$extensions": { "com.c65llc.airframe": { "tier": "semantic", "modes": { "motion:reduced": { "duration": "{d-fast-s}", "delay": "{d-none}", "timingFunction": "{ease}" } } } } }
}`})
	ds := byRule(Run(p, nil, Options{}).Diagnostics, "motion-reduced-missing")
	require.Len(t, ds, 1, "%v", ds)
	assert.Contains(t, ds[0].Message, `transition "same" moves for 150ms`)
	assert.True(t, sameTiming(&tokens.Value{Lit: tokens.Duration{V: 1, Unit: "s"}}, &tokens.Value{Lit: tokens.Duration{V: 1, Unit: "s"}}), "a non-composite falls back to SameValue")
}

func TestMotionReducedMissingNeedsTheAxis(t *testing.T) {
	cfg := strings.Replace(testConfig, "  motion:     { values: [standard, reduced], base: standard }\n", "", 1)
	res := Run(loadWith(t, cfg, map[string]string{"a.tokens.json": `{` + motionScale + `
  "fade": { "$type": "transition", "$value": { "duration": "{d-fast}", "delay": "{d-none}", "timingFunction": "{ease}" },
    "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } }
}`}), nil, Options{})
	assert.Empty(t, byRule(res.Diagnostics, "motion-reduced-missing"))
	for _, tl := range res.Tallies {
		if tl.Rule == "motion-reduced-missing" {
			assert.Equal(t, "no motion axis with a reduced value", tl.NotApplicable)
		}
	}
}

// motionConsumerTokens is consumerTokens with a semantic duration that
// consumers may read.
var motionConsumerTokens = strings.Replace(consumerTokens, `"accent":`,
	`"fast": { "$type": "duration", "$value": { "value": 150, "unit": "ms" }, "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } },
  "accent":`, 1)

func TestMotionLiteral(t *testing.T) {
	files := map[string]string{
		"web/src/a.css": ".a { transition: opacity 200ms ease; }\n" +
			"/* airframe-exempt motion-literal: matches the platform sheet */\n.b { transition: opacity 300ms; }\n" +
			".c { transition: opacity var(--fast); }\n",
		"web/src/b.ts": "const b = theme.space.small\n",
	}
	fsys := consumerFS(consumerConfig, files)
	fsys["design-system/tokens.tokens.json"] = motionConsumerTokens
	res := lintLoaded(t, fsys)
	ds := byRule(res.Diagnostics, "motion-literal")
	require.Len(t, ds, 1)
	assert.Equal(t, diag.Warn, ds[0].Severity)
	assert.Equal(t, "web/src/a.css", ds[0].File)
	assert.Equal(t, 1, ds[0].Line)
	assert.Contains(t, ds[0].Message, "200ms writes a duration as a literal")
	tl := tallyOf(res, "motion-literal")
	assert.Equal(t, diag.Tally{Rule: "motion-literal", Noun: "files", Files: 2, Items: 2}, tl)
	assert.Len(t, res.Exemptions, 1)

	// With no motion token consumers may read, there is nothing to read
	// instead: the rule is n/a.
	res = lintLoaded(t, consumerFS(consumerConfig, files))
	assert.Empty(t, byRule(res.Diagnostics, "motion-literal"))
	assert.Equal(t, "no duration, cubicBezier or transition token consumers may read", tallyOf(res, "motion-literal").NotApplicable)

	// With no consumers, the scan's own reason.
	res = lintLoaded(t, project.MemFS{
		"airframe.yaml":                    "version: 1\ncontent: design-system\nplatforms:\n  web: {emit: [css]}\n",
		"design-system/tokens.tokens.json": motionConsumerTokens,
	})
	assert.Equal(t, "no platform declares consumers", tallyOf(res, "motion-literal").NotApplicable)
}

// A component's motion token is a token to read only where the component
// may be read: in the files its owners match, or anywhere when shared.
func TestMotionLiteralComponentOwners(t *testing.T) {
	tokens := strings.Replace(consumerTokens, `"button": { "bg":`, `"button": { "speed": { "$type": "duration", "$value": { "value": 150, "unit": "ms" }, "$extensions": { "com.c65llc.airframe": { "tier": "component", "component": "button" } } }, "bg":`, 1)
	files := map[string]string{
		"web/src/button/b.css": ".b { transition: opacity 200ms; }\n",
		"web/src/other.css":    ".o { transition: opacity 300ms; }\n",
	}
	fsys := consumerFS(consumerConfig, files)
	fsys["design-system/tokens.tokens.json"] = tokens
	fsys["design-system/components/button.yaml"] = "id: button\ntokens: [button-bg, button-speed]\nowners: [web/src/button/**]\n"
	ds := byRule(lintLoaded(t, fsys).Diagnostics, "motion-literal")
	require.Len(t, ds, 1)
	assert.Equal(t, "web/src/button/b.css", ds[0].File)

	fsys["design-system/components/button.yaml"] = "id: button\ntokens: [button-bg, button-speed]\nshared: true\n"
	assert.Len(t, byRule(lintLoaded(t, fsys).Diagnostics, "motion-literal"), 2)
}

// A motion token that never reaches the platform (another format's, or
// filtered out) gives its consumers nothing to read instead.
func TestMotionLiteralNeedsTokenOnPlatform(t *testing.T) {
	files := map[string]string{"web/src/a.css": ".a { transition: opacity 200ms; }\n"}
	fsys := consumerFS(consumerConfig, files)
	fsys["design-system/tokens.tokens.json"] = strings.Replace(motionConsumerTokens, `"tier": "semantic" } } },
  "accent":`, `"tier": "semantic", "emit": ["swift"] } } },
  "accent":`, 1)
	assert.Empty(t, byRule(lintLoaded(t, fsys).Diagnostics, "motion-literal"))

	fsys = consumerFS(strings.Replace(consumerConfig, "    emit: [css]\n", "    emit: [css]\n    tokens: {exclude: [fast]}\n", 1), files)
	fsys["design-system/tokens.tokens.json"] = motionConsumerTokens
	assert.Empty(t, byRule(lintLoaded(t, fsys).Diagnostics, "motion-literal"))
}
