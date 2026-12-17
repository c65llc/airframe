// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package lint

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
