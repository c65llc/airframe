// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package tokens

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/schema"
)

// motionScale is a scale for transitions to alias: two durations (short
// varying by motion) and an easing curve.
const motionScale = `{
  "short": { "$type": "duration", "$value": { "value": 150, "unit": "ms" },
    "$extensions": { "com.c65llc.airframe": { "modes": { "density:compact": { "value": 0, "unit": "ms" } } } } },
  "none": { "$type": "duration", "$value": { "value": 0, "unit": "ms" } },
  "standard": { "$type": "cubicBezier", "$value": [0.2, 0, 0, 1] }
}`

func TestTransitionParsesAsComposite(t *testing.T) {
	s := mustParse(t, map[string]string{
		"scale.tokens.json": motionScale,
		"t.tokens.json": `{
  "sheet-enter": { "$type": "transition", "$value": {
    "duration": "{short}", "delay": { "value": 40, "unit": "ms" }, "timingFunction": "{standard}" } },
  "fade": { "$type": "transition", "$value": {
    "duration": { "value": 0.2, "unit": "s" }, "delay": "{none}", "timingFunction": [0.4, 0, 1, 1] } }
}`,
	})
	assert.True(t, IsComposite("transition"))
	c, ok := s.Tokens["sheet-enter"].Default.Lit.(Composite)
	require.True(t, ok)
	assert.Equal(t, "transition", c.Type)
	var keys []string
	for _, p := range c.Parts {
		keys = append(keys, p.Key+":"+p.Type)
	}
	assert.Equal(t, []string{"duration:duration", "delay:duration", "timingFunction:cubicBezier"}, keys)
	assert.Equal(t, "short", c.Part("duration").Alias)
	assert.Equal(t, Duration{40, "ms"}, c.Part("delay").Lit)

	refs := s.Tokens["sheet-enter"].Default.Refs()
	require.Len(t, refs, 2, "each aliased part is an edge")
	assert.Equal(t, "duration", refs[0].Part)
	assert.Equal(t, "short", refs[0].Target())
	assert.Equal(t, "timingFunction", refs[1].Part)
	assert.Equal(t, "cubicBezier", refs[1].Type)

	f := s.Tokens["fade"].Default.Lit.(Composite)
	assert.Equal(t, [4]float64{0.4, 0, 1, 1}, f.Part("timingFunction").Lit)
	assert.Empty(t, s.Check())
}

func TestTransitionResolvesPartsInMode(t *testing.T) {
	s := mustParse(t, map[string]string{
		"scale.tokens.json": motionScale,
		"t.tokens.json": `{
  "sheet-enter": { "$type": "transition", "$value": { "duration": "{short}", "delay": "{none}", "timingFunction": "{standard}" } },
  "dialog-enter": { "$type": "transition", "$value": "{sheet-enter}" }
}`,
	})
	std, err := s.Resolve("dialog-enter", config.Context{"density": "standard"})
	require.NoError(t, err)
	c := std.Lit.(Composite)
	assert.Equal(t, Duration{150, "ms"}, c.Part("duration").Lit)
	assert.Equal(t, [4]float64{0.2, 0, 0, 1}, c.Part("timingFunction").Lit)
	compact, err := s.Resolve("dialog-enter", config.Context{"density": "compact"})
	require.NoError(t, err)
	assert.Equal(t, Duration{0, "ms"}, compact.Lit.(Composite).Part("duration").Lit, "a part follows its target's mode")
}

func TestTransitionShapeErrors(t *testing.T) {
	for name, tc := range map[string]struct{ value, msg string }{
		"missing delay":   {`{ "duration": "{short}", "timingFunction": "{standard}" }`, "a transition needs delay"},
		"unknown key":     {`{ "duration": "{short}", "delay": "{none}", "timingFunction": "{standard}", "property": "opacity" }`, `unknown key "property"`},
		"bare number":     {`{ "duration": 200, "delay": "{none}", "timingFunction": "{standard}" }`, "a duration must be {value, unit}"},
		"bad curve":       {`{ "duration": "{short}", "delay": "{none}", "timingFunction": [1.2, 0, 0, 1] }`, "x values must be between 0 and 1"},
		"keyword curve":   {`{ "duration": "{short}", "delay": "{none}", "timingFunction": "ease-in" }`, "cubicBezier"},
		"not an object":   {`"200ms"`, "a transition must be an alias or an object with duration, delay, timingFunction"},
		"calculated part": {`{ "duration": { "from": "{short}", "expression": "value * 2" }, "delay": "{none}", "timingFunction": "{standard}" }`, "composite parts must be literals or aliases"},
	} {
		t.Run(name, func(t *testing.T) {
			_, ds := parse(t, map[string]string{
				"scale.tokens.json": motionScale,
				"t.tokens.json":     `{ "t": { "$type": "transition", "$value": ` + tc.value + ` } }`,
			})
			d := only(t, ds, "schema-invalid")
			assert.Contains(t, d.Message, tc.msg)
		})
	}
}

func TestTransitionPartTypeChecked(t *testing.T) {
	s := mustParse(t, map[string]string{
		"scale.tokens.json": motionScale,
		"t.tokens.json":     `{ "t": { "$type": "transition", "$value": { "duration": "{standard}", "delay": "{none}", "timingFunction": "{short}" } } }`,
	})
	assert.Equal(t, []string{"alias-type-mismatch", "alias-type-mismatch"}, rules(s.Check()))
}

func TestTransitionSchema(t *testing.T) {
	var doc any
	require.NoError(t, json.Unmarshal([]byte(`{
  "t": { "$type": "transition", "$value": { "duration": "{short}", "delay": { "value": 0, "unit": "ms" }, "timingFunction": [0.2, 0, 0, 1] } },
  "a": { "$type": "transition", "$value": "{t}" }
}`), &doc))
	assert.Empty(t, schema.Validate("tokens", doc))
	require.NoError(t, json.Unmarshal([]byte(`{ "t": { "$type": "transition", "$value": { "duration": "{short}", "timingFunction": "{standard}" } } }`), &doc))
	assert.NotEmpty(t, schema.Validate("tokens", doc), "every part is required")
}
