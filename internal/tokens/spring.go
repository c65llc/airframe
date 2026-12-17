// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package tokens

import (
	"math"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/ojson"
)

// Spring is a damped spring, as SwiftUI's interpolatingSpring and Figma's
// custom spring take it: Mass (default 1), Stiffness and Damping, all in
// SI-like units with time in seconds. DTCG has no spring type, so a spring
// rides on a cubicBezier or transition token as an extension, with the
// token's $value curve as the fallback (decision D1 in #183).
type Spring struct {
	Mass, Stiffness, Damping float64
}

// DampingRatio is ζ: below 1 the spring overshoots, at 1 it is critically
// damped, above 1 it creeps.
func (s Spring) DampingRatio() float64 {
	return s.Damping / (2 * math.Sqrt(s.Stiffness*s.Mass))
}

// At is the spring's progress from 0 to its target 1, starting at rest,
// t seconds in.
func (s Spring) At(t float64) float64 {
	if t <= 0 {
		return 0
	}
	w0 := math.Sqrt(s.Stiffness / s.Mass)
	z := s.DampingRatio()
	switch {
	case z < 1:
		wd := w0 * math.Sqrt(1-z*z)
		return 1 - math.Exp(-z*w0*t)*(math.Cos(wd*t)+z*w0/wd*math.Sin(wd*t))
	case z == 1:
		return 1 - math.Exp(-w0*t)*(1+w0*t)
	}
	r := w0 * math.Sqrt(z*z-1)
	r1, r2 := -z*w0+r, -z*w0-r
	// x(t) = 1 + A e^(r1 t) + B e^(r2 t), x(0) = 0, x'(0) = 0.
	a := r2 / (r1 - r2)
	b := -r1 / (r1 - r2)
	return 1 + a*math.Exp(r1*t) + b*math.Exp(r2*t)
}

// settleTolerance is how close to its target a spring must stay to have
// settled: 0.1% of the travel, below what a person sees.
const settleTolerance = 0.001

// Settle is the time in seconds after which the spring stays within
// settleTolerance of its target, found by stepping in milliseconds; at
// most 10 s.
func (s Spring) Settle() float64 {
	const step, limit = 0.001, 10.0
	last := 0.0
	for t := 0.0; t <= limit; t += step {
		if math.Abs(s.At(t)-1) > settleTolerance {
			last = t + step
		}
	}
	return math.Min(last, limit)
}

// Stop is one stop of a piecewise-linear easing: progress X at time T,
// T a share of the settle time from 0 to 1.
type Stop struct{ T, X float64 }

// stopStep is the spacing, in seconds, of the dense samples Stops thins:
// fine enough that no peak of a spring Airframe accepts falls between two.
const stopStep = 0.001

// Stops are the fewest stops whose straight lines stay within tolerance of
// the spring over its settle time, first {0, 0} and last {1, 1}. They are
// thinned from samples every stopStep (Ramer-Douglas-Peucker, measuring
// the progress error at each sample's time), so a lightly damped spring's
// every bounce keeps its peak while a smooth one needs only a few stops.
func (s Spring) Stops(tolerance float64) []Stop {
	settle := s.Settle()
	n := max(int(math.Ceil(settle/stopStep)), 1)
	dense := make([]Stop, n+1)
	for i := range dense {
		dense[i] = Stop{T: float64(i) / float64(n), X: s.At(settle * float64(i) / float64(n))}
	}
	dense[n].X = 1
	keep := make([]bool, n+1)
	keep[0], keep[n] = true, true
	type span struct{ a, b int }
	work := []span{{0, n}}
	for len(work) > 0 {
		sp := work[len(work)-1]
		work = work[:len(work)-1]
		worst, at := 0.0, -1
		a, b := dense[sp.a], dense[sp.b]
		for i := sp.a + 1; i < sp.b; i++ {
			line := a.X + (b.X-a.X)*(dense[i].T-a.T)/(b.T-a.T)
			if e := math.Abs(dense[i].X - line); e > worst {
				worst, at = e, i
			}
		}
		if worst > tolerance {
			keep[at] = true
			work = append(work, span{sp.a, at}, span{at, sp.b})
		}
	}
	var out []Stop
	for i, k := range keep {
		if k {
			out = append(out, dense[i])
		}
	}
	return out
}

// readSpring reads a spring extension: {mass?, stiffness, damping}, mass
// and stiffness above 0, damping at least 0. A bad field is reported and
// the spring dropped.
func (p *parser) readSpring(file, at string, n *ojson.Node) *Spring {
	if e := keys(n, at, "mass", "stiffness", "damping"); e != nil {
		p.invalid(file, e.path, e.line, "%s", e.msg)
		return nil
	}
	s := &Spring{Mass: 1}
	for _, f := range []struct {
		key      string
		into     *float64
		required bool
		zeroOK   bool
	}{{"mass", &s.Mass, false, false}, {"stiffness", &s.Stiffness, true, false}, {"damping", &s.Damping, true, true}} {
		v, ok := n.Fields[f.key]
		if !ok {
			if f.required {
				p.invalid(file, at, n.Line, "a spring needs %s", f.key)
				return nil
			}
			continue
		}
		x, isNum := number(v)
		if !isNum || x < 0 || (x == 0 && !f.zeroOK) {
			bound := "above 0"
			if f.zeroOK {
				bound = "0 or more"
			}
			p.invalid(file, at+"."+f.key, v.Line, "spring %s must be a number %s", f.key, bound)
			return nil
		}
		*f.into = x
	}
	return s
}

// SpringFor is the spring token name's curve stands for in context ctx,
// or nil. A token's own spring holds where its $value does (no mode value
// applies); otherwise, a value that aliases another token takes that
// token's spring, and a transition takes the spring of the curve token its
// timingFunction aliases. A transition whose duration resolves to zero
// (a reduced-motion value) is instant, so it has none.
func (s *Set) SpringFor(name string, ctx config.Context) *Spring {
	return s.springFor(name, ctx, map[string]bool{})
}

func (s *Set) springFor(name string, ctx config.Context, seen map[string]bool) *Spring {
	t := s.Tokens[name]
	if t == nil || seen[name] || (t.Type != "cubicBezier" && t.Type != "transition") {
		return nil
	}
	seen[name] = true
	if t.Type == "transition" {
		r, err := s.Resolve(name, ctx)
		if err != nil {
			return nil
		}
		c, ok := r.Lit.(Composite)
		if d, isDur := c.Part("duration").Lit.(Duration); !ok || !isDur || d.V == 0 {
			return nil
		}
	}
	v, key := s.ValueFor(name, ctx)
	if v == nil {
		return nil
	}
	if key == "" && t.Spring != nil {
		return t.Spring
	}
	if v.Alias != "" && v.Derive == nil && v.Calculate == nil {
		return s.springFor(v.Alias, ctx, seen)
	}
	if c, ok := v.Lit.(Composite); ok && c.Type == "transition" {
		if tf := c.Part("timingFunction"); tf != nil && tf.Alias != "" {
			return s.springFor(tf.Alias, ctx, seen)
		}
	}
	return nil
}
