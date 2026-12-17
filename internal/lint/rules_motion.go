// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package lint

import (
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/component"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/consumer"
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

// motionContexts are the contexts t's value can differ in: every
// combination of the axes that t, and the tokens it aliases in any mode,
// key modes by, with every other axis at its base (see Config.Contexts).
// A value inherited through an alias, such as a primitive that is longer
// under density:compact, is checked in the contexts where it applies.
func motionContexts(p *project.Project, t *tokens.Token, drop string) []config.Context {
	axes := slices.DeleteFunc(p.Tokens.ReachedAxes(t.Name), func(a string) bool { return a == drop })
	return p.Config.Contexts(axes)
}

// contextText names ctx's non-base values, as " (mode a:x+b:y)", or "".
func contextText(p *project.Project, ctx config.Context, skip string) string {
	var pairs []string
	for _, a := range p.Config.Axes {
		if v, ok := ctx[a.Name]; ok && a.Name != skip && len(a.Values) > 0 && v != base(a) {
			pairs = append(pairs, a.Name+":"+v)
		}
	}
	slices.Sort(pairs)
	return inMode(config.ModeKey(strings.Join(pairs, "+")))
}

// ruleDurationAbove reports a semantic or component duration, or a
// transition's duration, longer than maxDurationMs in some context its
// value, or a value it aliases, varies by. It reports each token once,
// at its first such context.
func ruleDurationAbove(p *project.Project, c *Context) ([]diag.Diagnostic, diag.Tally) {
	const id = "duration-above"
	var out []diag.Diagnostic
	var k counter
	eachToken(p, func(t *tokens.Token) {
		if !motionTier(t) || (t.Type != "duration" && t.Type != "transition") {
			return
		}
		k.add(t)
		for _, ctx := range motionContexts(p, t, "") {
			v, err := p.Tokens.Resolve(t.Name, ctx)
			if err != nil {
				continue
			}
			if ms, ok := durationOf(v); ok && ms > maxDurationMs {
				own, key := p.Tokens.ValueFor(t.Name, ctx)
				file, line := t.File, t.Line
				if own != nil && key != "" {
					file, line = p.Tokens.FileOf(own), own.Line
				}
				msg := fmt.Sprintf("token %q%s lasts %gms, more than %dms, so the interface waits on it; shorten it or exempt it with a reason",
					t.Name, contextText(p, ctx, ""), ms, maxDurationMs)
				out = add(out, c.TokenFinding(id, t, file, line, msg))
				return
			}
		}
	})
	return out, k.tally()
}

// ruleMotionReducedMissing reports, when the config declares a motion
// axis with a reduced value, a semantic or component transition that
// moves (nonzero duration) and resolves to the same timing under
// motion:reduced as under the axis's base, in some context of the other
// axes it, or a token it aliases, varies by. It reports each token once.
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
		for _, ctx := range motionContexts(p, t, motion.Name) {
			std, reduced := maps.Clone(ctx), maps.Clone(ctx)
			std[motion.Name], reduced[motion.Name] = base(*motion), "reduced"
			sv, err1 := p.Tokens.Resolve(t.Name, std)
			rv, err2 := p.Tokens.Resolve(t.Name, reduced)
			if err1 != nil || err2 != nil {
				continue
			}
			if ms, ok := durationOf(sv); !ok || ms == 0 || !sameTiming(sv, rv) {
				continue
			}
			msg := fmt.Sprintf("transition %q%s moves for %gms and is the same under motion:reduced; give it a motion:reduced value (a zero duration, or a short fade) or exempt it with a reason",
				t.Name, contextText(p, ctx, motion.Name), mustMs(sv))
			out = add(out, c.TokenFinding(id, t, t.File, t.Line, msg))
			return
		}
	})
	return out, k.tally()
}

// sameTiming reports whether two resolved transitions move the same:
// equal duration and delay once both are in ms (150ms and 0.15s are one
// timing), and the same curve.
func sameTiming(a, b *tokens.Value) bool {
	ca, ok1 := a.Lit.(tokens.Composite)
	cb, ok2 := b.Lit.(tokens.Composite)
	if !ok1 || !ok2 {
		return tokens.SameValue(a, b)
	}
	for _, part := range []string{"duration", "delay"} {
		ma, okA := msOf(ca.Part(part))
		mb, okB := msOf(cb.Part(part))
		if !okA || !okB || ma != mb {
			return false
		}
	}
	return tokens.SameValue(ca.Part("timingFunction"), cb.Part("timingFunction"))
}

// msOf is a resolved duration in ms.
func msOf(v *tokens.Value) (float64, bool) {
	if v == nil {
		return 0, false
	}
	d, ok := v.Lit.(tokens.Duration)
	if !ok {
		return 0, false
	}
	if d.Unit == "s" {
		return d.V * 1000, true
	}
	return d.V, true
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

// ruleMotionLiteral reports each duration or easing curve that consumer
// code writes as a literal, once the project has a motion token consumers
// may read to write it with instead: until then there is nothing to read.
// It examines every consumer file whose adapter has motion patterns.
func ruleMotionLiteral(p *project.Project, c *Context) ([]diag.Diagnostic, diag.Tally) {
	const id = "motion-literal"
	tally := diag.Tally{Noun: "files"}
	s, na := c.consumerScan(p)
	if s == nil {
		tally.NotApplicable = na
		return nil, tally
	}
	readable := motionReadable(p)
	if readable == nil {
		tally.NotApplicable = "no duration, cubicBezier or transition token consumers may read"
		return nil, tally
	}
	tally.Files = consumerFiles(s)
	tally.Items = s.MotionChecks
	var out []diag.Diagnostic
	for _, pr := range s.Problems {
		if pr.Kind == consumer.MotionLiteral && readable(pr.Platform, pr.File) {
			out = add(out, c.problemFinding(s, id, pr))
		}
	}
	return out, tally
}

// motionReadable says which consumer files of which platform may read
// some duration, cubicBezier or transition token, so that a literal there
// has a token to be written with instead. The token must reach the
// platform (its tokens filter allows it, and its emit list, if any, names
// one of the platform's formats) and the file: its tier is one consumers
// may read, or its component is shared or has owners matching the file.
// It is nil when no motion token is readable at all.
func motionReadable(p *project.Project) func(platform, file string) bool {
	if p.Tokens == nil {
		return nil
	}
	type reader struct {
		t    *tokens.Token
		comp *component.Component // nil: readable by every file
	}
	var readers []reader
	for _, name := range p.Tokens.Order {
		t := p.Tokens.Tokens[name]
		if !motionTypes[t.Type] || t.Retired || t.Tier == "" {
			continue
		}
		if t.Tier != tierComponent {
			if slices.Contains(p.Config.Tiers[t.Tier].ReadableBy, "consumers") {
				readers = append(readers, reader{t: t})
			}
			continue
		}
		switch comp := p.Components[t.Component]; {
		case comp == nil:
		case comp.Shared:
			readers = append(readers, reader{t: t})
		case len(comp.Owners) > 0:
			readers = append(readers, reader{t: t, comp: comp})
		}
	}
	if len(readers) == 0 {
		return nil
	}
	return func(platform, file string) bool {
		i := slices.IndexFunc(p.Config.Platforms, func(pl config.Platform) bool { return pl.Name == platform })
		if i < 0 {
			return false
		}
		pl := p.Config.Platforms[i]
		return slices.ContainsFunc(readers, func(r reader) bool {
			if !pl.Tokens.Allows(r.t.Name, r.t.Tier) {
				return false
			}
			if len(r.t.Emit) > 0 && !slices.ContainsFunc(pl.Emit, func(f string) bool { return slices.Contains(r.t.Emit, f) }) {
				return false
			}
			if r.comp == nil {
				return true
			}
			_, ok := ownerGlob(r.comp, file)
			return ok
		})
	}
}

var motionTypes = map[string]bool{"duration": true, "cubicBezier": true, "transition": true}
