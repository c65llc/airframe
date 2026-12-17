// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package lint

import (
	"fmt"
	"math"
	"slices"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

// springDriftLimit is how far, as a share of the travel, a spring's
// fallback curve may stray from the spring before spring-fallback-drift
// warns: past it, platforms with no spring animate visibly differently.
const springDriftLimit = 0.2

// ruleSpringFallbackDrift reports a token whose spring and $value curve
// (its fallback) part by more than springDriftLimit at some point, the
// spring's time scaled to its settle time and the curve's to 0..1.
func ruleSpringFallbackDrift(p *project.Project, c *Context) ([]diag.Diagnostic, diag.Tally) {
	const id = "spring-fallback-drift"
	var out []diag.Diagnostic
	var k counter
	eachToken(p, func(t *tokens.Token) {
		if t.Spring == nil {
			return
		}
		k.add(t)
		curve, ok := fallbackCurve(p.Tokens, t)
		if !ok {
			return
		}
		drift, at := SpringDrift(*t.Spring, curve)
		if drift <= springDriftLimit {
			return
		}
		msg := fmt.Sprintf("token %q's fallback curve [%s] strays %.0f%% of the travel from its spring at %.0f%% of the way (more than %.0f%%), so platforms with no spring animate it differently; fit the curve to the spring",
			t.Name, curveText(curve), drift*100, at*100, springDriftLimit*100)
		out = add(out, c.TokenFinding(id, t, t.File, t.Line, msg))
	})
	return out, k.tally()
}

// fallbackCurve is t's $value curve resolved at the base modes: the
// curve itself for a cubicBezier, the timingFunction for a transition.
func fallbackCurve(s *tokens.Set, t *tokens.Token) ([4]float64, bool) {
	v, err := s.Resolve(t.Name, config.Context{})
	if err != nil {
		return [4]float64{}, false
	}
	switch l := v.Lit.(type) {
	case [4]float64:
		return l, true
	case tokens.Composite:
		if tf := l.Part("timingFunction"); tf != nil {
			c, ok := tf.Lit.([4]float64)
			return c, ok
		}
	}
	return [4]float64{}, false
}

// SpringDrift is the largest gap between spring s and curve c, as a share
// of the travel, and where in the animation (0..1) it falls: the spring's
// time scaled to its settle time, the curve's to 0..1, sampled at 200
// steps.
func SpringDrift(s tokens.Spring, c [4]float64) (drift, at float64) {
	const steps = 200
	settle := s.Settle()
	for i := 0; i <= steps; i++ {
		x := float64(i) / steps
		if d := math.Abs(s.At(x*settle) - bezierAt(c, x)); d > drift {
			drift, at = d, x
		}
	}
	return drift, at
}

// bezierAt is the progress of CSS-style cubic Bézier c at time x (0..1):
// the curve's y where its x is x, found by bisection on the curve's
// parameter (x is monotonic, its control points' x being in 0..1).
func bezierAt(c [4]float64, x float64) float64 {
	coord := func(p1, p2, u float64) float64 {
		v := 1 - u
		return 3*v*v*u*p1 + 3*v*u*u*p2 + u*u*u
	}
	lo, hi := 0.0, 1.0
	for range 50 {
		mid := (lo + hi) / 2
		if coord(c[0], c[2], mid) < x {
			lo = mid
		} else {
			hi = mid
		}
	}
	return coord(c[1], c[3], (lo+hi)/2)
}

func curveText(c [4]float64) string {
	return fmt.Sprintf("%g, %g, %g, %g", c[0], c[1], c[2], c[3])
}

// maxDurationMs is the longest a semantic or component duration may be
// before duration-above warns: past half a second, interface motion reads
// as waiting.
const maxDurationMs = 500

// motionTiers are the tiers whose durations people see: a primitive is a
// scale step, judged where it is used.
func motionTier(t *tokens.Token) bool { return t.Tier == "semantic" || t.Tier == "component" }

// durationOf is the milliseconds of v, a resolved duration or
// transition, and whether it has one.
func durationOf(v *tokens.Value) (float64, bool) {
	if v == nil {
		return 0, false
	}
	lit := v.Lit
	if c, ok := lit.(tokens.Composite); ok && c.Type == "transition" {
		if d := c.Part("duration"); d != nil {
			lit = d.Lit
		}
	}
	d, ok := lit.(tokens.Duration)
	if !ok {
		return 0, false
	}
	if d.Unit == "s" {
		return d.V * 1000, true
	}
	return d.V, true
}

// ruleDurationAbove reports a semantic or component duration, or a
// transition's duration, longer than maxDurationMs in $value or a mode
// value.
func ruleDurationAbove(p *project.Project, c *Context) ([]diag.Diagnostic, diag.Tally) {
	const id = "duration-above"
	var out []diag.Diagnostic
	var k counter
	eachToken(p, func(t *tokens.Token) {
		if !motionTier(t) || (t.Type != "duration" && t.Type != "transition") {
			return
		}
		k.add(t)
		for _, kv := range valuesOf(t) {
			v, err := p.Tokens.Resolve(t.Name, kv.key.Context())
			if err != nil {
				continue
			}
			if ms, ok := durationOf(v); ok && ms > maxDurationMs {
				msg := fmt.Sprintf("token %q%s lasts %gms, more than %dms, so the interface waits on it; shorten it or exempt it with a reason",
					t.Name, inMode(kv.key), ms, maxDurationMs)
				out = add(out, c.TokenFinding(id, t, p.Tokens.FileOf(kv.v), kv.v.Line, msg))
				break
			}
		}
	})
	return out, k.tally()
}

// ruleMotionReducedMissing reports, when the config declares a motion
// axis with a reduced value, a semantic or component transition that
// moves (nonzero duration) and resolves to the same timing under
// motion:reduced as under the axis's base.
func ruleMotionReducedMissing(p *project.Project, c *Context) ([]diag.Diagnostic, diag.Tally) {
	const id = "motion-reduced-missing"
	var out []diag.Diagnostic
	var k counter
	var motion *config.Axis
	for i, a := range p.Config.Axes {
		if a.Name == "motion" && slices.Contains(a.Values, "reduced") {
			motion = &p.Config.Axes[i]
		}
	}
	if motion == nil {
		return nil, diag.Tally{NotApplicable: "no motion axis with a reduced value", Noun: tokensNoun}
	}
	eachToken(p, func(t *tokens.Token) {
		if !motionTier(t) || t.Type != "transition" {
			return
		}
		k.add(t)
		std, err1 := p.Tokens.Resolve(t.Name, config.Context{"motion": base(*motion)})
		reduced, err2 := p.Tokens.Resolve(t.Name, config.Context{"motion": "reduced"})
		if err1 != nil || err2 != nil {
			return
		}
		if ms, ok := durationOf(std); !ok || ms == 0 || !tokens.SameValue(std, reduced) {
			return
		}
		msg := fmt.Sprintf("transition %q moves for %gms and is the same under motion:reduced; give it a motion:reduced value (a zero duration, or a short fade) or exempt it with a reason",
			t.Name, mustMs(std))
		out = add(out, c.TokenFinding(id, t, t.File, t.Line, msg))
	})
	return out, k.tally()
}

// base is axis a's base value: its declared base, else its first value.
func base(a config.Axis) string {
	if a.Base != "" {
		return a.Base
	}
	return a.Values[0]
}

func mustMs(v *tokens.Value) float64 {
	ms, _ := durationOf(v)
	return ms
}
