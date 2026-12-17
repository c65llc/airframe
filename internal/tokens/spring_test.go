// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package tokens

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/schema"
)

func TestSpringMotion(t *testing.T) {
	under := Spring{Mass: 1, Stiffness: 300, Damping: 10}
	assert.Less(t, under.DampingRatio(), 1.0)
	assert.Equal(t, 0.0, under.At(0))
	peak := 0.0
	for ms := 0; ms < 1000; ms++ {
		peak = math.Max(peak, under.At(float64(ms)/1000))
	}
	assert.Greater(t, peak, 1.0, "an underdamped spring overshoots")

	critical := Spring{Mass: 1, Stiffness: 100, Damping: 20}
	assert.InDelta(t, 1.0, critical.DampingRatio(), 1e-9)
	over := Spring{Mass: 2, Stiffness: 100, Damping: 60}
	assert.Greater(t, over.DampingRatio(), 1.0)
	for _, s := range []Spring{critical, over} {
		prev := 0.0
		for ms := 1; ms < 2000; ms += 10 {
			x := s.At(float64(ms) / 1000)
			assert.GreaterOrEqual(t, x, prev, "a damped spring never goes back")
			assert.LessOrEqual(t, x, 1.0)
			prev = x
		}
	}

	settle := under.Settle()
	assert.Greater(t, settle, 0.2)
	assert.Less(t, settle, 2.0)
	for ms := settle * 1000; ms < settle*1000+500; ms++ {
		assert.InDelta(t, 1, under.At(ms/1000), settleTolerance, "settled at %v ms", ms)
	}
}

// stopsError is the largest gap between s and the straight lines through
// stops, checked every 0.1 ms over the settle time.
func stopsError(s Spring, stops []Stop) float64 {
	settle, worst := s.Settle(), 0.0
	j := 0
	for ms := 0.0; ms <= settle*1000; ms += 0.1 {
		f := ms / 1000 / settle
		for j < len(stops)-2 && stops[j+1].T < f {
			j++
		}
		a, b := stops[j], stops[j+1]
		line := a.X + (b.X-a.X)*(f-a.T)/(b.T-a.T)
		worst = math.Max(worst, math.Abs(s.At(ms/1000)-line))
	}
	return worst
}

func TestSpringStops(t *testing.T) {
	for _, s := range []Spring{
		{Mass: 1, Stiffness: 300, Damping: 20}, // the composites fixture's
		{Mass: 1, Stiffness: 300, Damping: 1},  // lightly damped: a 10 s window, peaks 180 ms apart
		{Mass: 1, Stiffness: 100, Damping: 20}, // critically damped
		{Mass: 1, Stiffness: 100, Damping: 60}, // overdamped
	} {
		stops := s.Stops(0.005)
		require.GreaterOrEqual(t, len(stops), 2, "%+v", s)
		assert.Equal(t, Stop{0, 0}, stops[0], "%+v", s)
		assert.Equal(t, 1.0, stops[len(stops)-1].T, "%+v", s)
		assert.Equal(t, 1.0, stops[len(stops)-1].X, "%+v", s)
		for i := 1; i < len(stops); i++ {
			assert.Greater(t, stops[i].T, stops[i-1].T, "%+v: stops in order", s)
		}
		// The thinning bounds the error at the dense samples; between
		// them the spring moves less than 1 ms allows.
		assert.Less(t, stopsError(s, stops), 0.01, "%+v", s)
	}
	light := Spring{Mass: 1, Stiffness: 300, Damping: 1}
	peak := 0.0
	for _, st := range light.Stops(0.005) {
		peak = math.Max(peak, st.X)
	}
	assert.InDelta(t, 1.91, peak, 0.01, "the first overshoot survives")
	assert.Less(t, len((Spring{Mass: 1, Stiffness: 100, Damping: 60}).Stops(0.005)), 40, "a smooth spring needs few stops")
}

func TestSpringParses(t *testing.T) {
	s := mustParse(t, map[string]string{"m.tokens.json": `{
  "bouncy": { "$type": "cubicBezier", "$value": [0.3, 1.4, 0.6, 1],
    "$extensions": { "com.c65llc.airframe": { "spring": { "stiffness": 300, "damping": 15 } } } },
  "pop": { "$type": "transition", "$value": { "duration": { "value": 400, "unit": "ms" }, "delay": { "value": 0, "unit": "ms" }, "timingFunction": [0.3, 1.4, 0.6, 1] },
    "$extensions": { "com.c65llc.airframe": { "spring": { "mass": 2, "stiffness": 200, "damping": 30 } } } }
}`})
	assert.Equal(t, &Spring{Mass: 1, Stiffness: 300, Damping: 15}, s.Tokens["bouncy"].Spring, "mass defaults to 1")
	assert.Equal(t, &Spring{Mass: 2, Stiffness: 200, Damping: 30}, s.Tokens["pop"].Spring)
}

func TestSpringShapeErrors(t *testing.T) {
	for name, tc := range map[string]struct{ typ, value, spring, msg string }{
		"not a curve":       {"duration", `{ "value": 1, "unit": "ms" }`, `{ "stiffness": 1, "damping": 1 }`, `spring is for cubicBezier and transition tokens; "x" is a duration token`},
		"missing stiffness": {"cubicBezier", `[0, 0, 1, 1]`, `{ "damping": 1 }`, "a spring needs stiffness"},
		"zero mass":         {"cubicBezier", `[0, 0, 1, 1]`, `{ "mass": 0, "stiffness": 1, "damping": 1 }`, "spring mass must be a number above 0"},
		"negative damping":  {"cubicBezier", `[0, 0, 1, 1]`, `{ "stiffness": 1, "damping": -1 }`, "spring damping must be a number 0 or more"},
		"unknown key":       {"cubicBezier", `[0, 0, 1, 1]`, `{ "stiffness": 1, "damping": 1, "velocity": 0 }`, `unknown key "velocity"`},
		"not an object":     {"cubicBezier", `[0, 0, 1, 1]`, `"bouncy"`, "spring must be an object"},
	} {
		t.Run(name, func(t *testing.T) {
			_, ds := parse(t, map[string]string{"m.tokens.json": `{ "x": { "$type": "` + tc.typ + `", "$value": ` + tc.value + `,
  "$extensions": { "com.c65llc.airframe": { "spring": ` + tc.spring + ` } } } }`})
			d := only(t, ds, "schema-invalid")
			assert.Contains(t, d.Message, tc.msg)
		})
	}
}

func TestSpringFor(t *testing.T) {
	s := mustParse(t, map[string]string{"m.tokens.json": `{
  "bouncy": { "$type": "cubicBezier", "$value": [0.3, 1.4, 0.6, 1],
    "$extensions": { "com.c65llc.airframe": { "spring": { "stiffness": 300, "damping": 15 },
      "modes": { "density:compact": [0.2, 0, 0, 1] } } } },
  "springy": { "$type": "cubicBezier", "$value": "{bouncy}" },
  "flat": { "$type": "cubicBezier", "$value": [0.2, 0, 0, 1] },
  "pop": { "$type": "transition", "$value": { "duration": { "value": 400, "unit": "ms" }, "delay": { "value": 0, "unit": "ms" }, "timingFunction": "{springy}" },
    "$extensions": { "com.c65llc.airframe": { "modes": {
      "appearance:dark": { "duration": { "value": 0, "unit": "ms" }, "delay": { "value": 0, "unit": "ms" }, "timingFunction": "{bouncy}" },
      "app:wiki": { "duration": { "value": 400, "unit": "ms" }, "delay": { "value": 0, "unit": "ms" }, "timingFunction": "{flat}" } } } } },
  "own": { "$type": "transition", "$value": { "duration": { "value": 400, "unit": "ms" }, "delay": { "value": 0, "unit": "ms" }, "timingFunction": "{flat}" },
    "$extensions": { "com.c65llc.airframe": { "spring": { "stiffness": 100, "damping": 20 } } } },
  "copy": { "$type": "transition", "$value": "{own}" }
}`})
	bouncy := s.Tokens["bouncy"].Spring
	assert.Same(t, bouncy, s.SpringFor("bouncy", config.Context{}))
	assert.Nil(t, s.SpringFor("bouncy", config.Context{"density": "compact"}), "a mode value is a plain curve")
	assert.Same(t, bouncy, s.SpringFor("springy", config.Context{}), "an alias takes its target's spring")
	assert.Nil(t, s.SpringFor("flat", config.Context{}))
	assert.Same(t, bouncy, s.SpringFor("pop", config.Context{}), "a transition takes its curve's spring")
	assert.Nil(t, s.SpringFor("pop", config.Context{"appearance": "dark"}), "a zero-length transition is instant")
	assert.Nil(t, s.SpringFor("pop", config.Context{"app": "wiki"}), "a mode value on a plain curve has none")
	assert.Same(t, s.Tokens["own"].Spring, s.SpringFor("own", config.Context{}))
	assert.Same(t, s.Tokens["own"].Spring, s.SpringFor("copy", config.Context{}))
	assert.Nil(t, s.SpringFor("missing", config.Context{}))
}

func TestSpringSchema(t *testing.T) {
	var doc any
	require.NoError(t, json.Unmarshal([]byte(`{ "b": { "$type": "cubicBezier", "$value": [0.3, 1.4, 0.6, 1],
  "$extensions": { "com.c65llc.airframe": { "spring": { "mass": 1, "stiffness": 300, "damping": 15 } } } } }`), &doc))
	assert.Empty(t, schema.Validate("tokens", doc))
	require.NoError(t, json.Unmarshal([]byte(`{ "d": { "$type": "number", "$value": 1,
  "$extensions": { "com.c65llc.airframe": { "spring": { "stiffness": 300, "damping": 15 } } } } }`), &doc))
	assert.NotEmpty(t, schema.Validate("tokens", doc), "only curves have a spring")
}
