// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package tokens

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
)

// valueFor picks t's value for ctx: the matching key with the most pairs,
// the default having none. Ties go to the first key in sort order; Check
// reports them as mode-ambiguous.
func (t *Token) valueFor(ctx config.Context) (*Value, config.ModeKey) {
	best, bestKey, bestN := t.Default, config.ModeKey(""), 0
	for _, k := range sortedKeys(t.Modes) {
		if n := k.Pairs(); k.Matches(ctx) && (n > bestN || best == nil) {
			best, bestKey, bestN = t.Modes[k], k, n
		}
	}
	return best, bestKey
}

// ValueFor is the named token's own value for ctx, one step (an alias is
// not followed), and the mode key that supplied it ("" for $value). It
// returns nil when the token is unknown or has no value for ctx.
func (s *Set) ValueFor(name string, ctx config.Context) (*Value, config.ModeKey) {
	t := s.Tokens[name]
	if t == nil {
		return nil, ""
	}
	return t.valueFor(s.withBaseContext(ctx))
}

// Resolve follows the named token's aliases in ctx down to a literal. A
// derived colour on the way (Value.Derive) is applied to the colour its
// source resolves to in the same ctx, innermost first, so a source that
// differs by mode gives a derived colour per mode. The result of a
// derivation is a new literal Value, the same pointer each time the same
// values produce it, so callers that dedupe by pointer still can.
func (s *Set) Resolve(name string, ctx config.Context) (*Value, error) {
	return s.resolve(name, s.withBaseContext(ctx))
}

// ResolveDeclared follows aliases using only the supplied constraints. Emitters
// use it to preserve the shared fallback beside explicit base-valued overrides.
func (s *Set) ResolveDeclared(name string, ctx config.Context) (*Value, error) {
	return s.resolve(name, ctx)
}

func (s *Set) resolve(name string, ctx config.Context) (*Value, error) {
	v, err := s.follow(name, ctx)
	if err != nil {
		return nil, err
	}
	if c, ok := v.Lit.(Composite); ok {
		return s.resolveParts(name, v, c, ctx)
	}
	if len(v.ShadowRefs) > 0 {
		return s.resolveShadows(name, v, ctx)
	}
	return v, nil
}

// resolveParts resolves each aliased part of c, the composite literal v
// that name resolved to, in ctx, and returns a composite with every part
// literal: v itself when none is an alias, else a new Value, the same
// pointer each time the same values produce it. A part's alias is
// followed to a literal of the part's type; a part does not reach into
// another composite's parts.
func (s *Set) resolveParts(name string, v *Value, c Composite, ctx config.Context) (*Value, error) {
	if !slices.ContainsFunc(c.Parts, func(p Part) bool { return p.V.Alias != "" }) {
		return v, nil
	}
	var key strings.Builder
	fmt.Fprintf(&key, "parts:%p", v)
	out := Composite{Type: c.Type, Parts: make([]Part, len(c.Parts))}
	for i, p := range c.Parts {
		pv := p.V
		if pv.Alias != "" {
			r, err := s.follow(pv.Alias, ctx)
			if err != nil {
				return nil, fmt.Errorf("token %q: %s: %v", name, p.Key, err)
			}
			if !litIs(p.Type, r.Lit) {
				return nil, fmt.Errorf("token %q: %s aliases %q, which resolves to no %s", name, p.Key, pv.Alias, p.Type)
			}
			pv = r
		}
		fmt.Fprintf(&key, ",%p", pv)
		out.Parts[i] = Part{Key: p.Key, Type: p.Type, V: pv}
	}
	return s.memo.store(key.String(), &Value{Lit: out, Line: v.Line}), nil
}

// follow is resolve without resolving a composite's parts: the alias chain
// followed to a literal (a derived colour applied).
func (s *Set) follow(name string, ctx config.Context) (*Value, error) {
	var chain []string
	var path []*Value // the values followed, for a derivation's memo key
	derived := false
	for {
		if slices.Contains(chain, name) {
			return nil, fmt.Errorf("alias cycle %s", strings.Join(append(chain, name), " → "))
		}
		t := s.Tokens[name]
		if t == nil {
			if len(chain) == 0 {
				return nil, fmt.Errorf("unknown token %q", name)
			}
			prev := path[len(path)-1]
			if prev.Derive != nil || prev.Calculate != nil {
				return nil, fmt.Errorf("token %q derives from %q, which is not defined", chain[len(chain)-1], name)
			}
			return nil, fmt.Errorf("token %q aliases %q, which is not defined", chain[len(chain)-1], name)
		}
		chain = append(chain, name)
		v, _ := t.valueFor(ctx)
		if v == nil {
			return nil, fmt.Errorf("token %q has no value for this context", name)
		}
		path = append(path, v)
		derived = derived || v.Derive != nil || v.Calculate != nil
		if v.Alias == "" {
			if !derived {
				return v, nil
			}
			return s.derive(chain, path)
		}
		name = v.Alias
	}
}

// derive applies the derivations on path, a resolved alias chain whose
// last value is a literal, from the literal outwards, and memoises the
// result by the values on the chain.
func (s *Set) derive(chain []string, path []*Value) (*Value, error) {
	var key strings.Builder
	for _, v := range path {
		fmt.Fprintf(&key, "%p,", v)
	}
	if v := s.memo.load(key.String()); v != nil {
		return v, nil
	}
	result := path[len(path)-1].Lit
	top := 0
	for i := len(path) - 2; i >= 0; i-- {
		value := path[i]
		if value.Derive == nil && value.Calculate == nil {
			continue
		}
		var err error
		if value.Derive != nil {
			source, ok := result.(color.OKLCH)
			if !ok {
				return nil, fmt.Errorf("token %q derives a colour from %q, which resolves to no colour", chain[i], chain[i+1])
			}
			result, err = value.Derive.Apply(source)
		} else {
			result, err = value.Calculate.Apply(result)
		}
		if err != nil {
			return nil, fmt.Errorf("token %q: %w", chain[i], err)
		}
		top = i
	}
	return s.memo.store(key.String(), &Value{Lit: result, Line: path[top].Line}), nil
}

// memo holds derived colours by the values that produce them, safe for
// concurrent Resolves. A nil memo keeps nothing.
type memo struct {
	mu sync.Mutex
	m  map[string]*Value
}

func (m *memo) load(key string) *Value {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.m[key]
}

// store keeps v under key unless a Value is there already, and returns the
// one kept.
func (m *memo) store(key string, v *Value) *Value {
	if m == nil {
		return v
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if prev := m.m[key]; prev != nil {
		return prev
	}
	m.m[key] = v
	return v
}

func finding(rule, file, path string, line int, format string, a ...any) diag.Diagnostic {
	return diag.Diagnostic{
		Rule: rule, Severity: diag.Error, File: file, Path: path, Line: line,
		Message: fmt.Sprintf(format, a...), Docs: diag.DocsURL(rule),
	}
}

// inMode is " (mode <key>)" for an override and "" for $value.
func inMode(k config.ModeKey) string {
	if k == "" {
		return ""
	}
	return " (mode " + string(k) + ")"
}

// Check reports what is wrong across tokens: aliases to unknown tokens
// (alias-unresolved) or to a token of another $type (alias-type-mismatch),
// alias cycles that some context reaches (alias-cycle), and mode keys that
// tie for a context with different values (mode-ambiguous). Findings come
// in token order.
func (s *Set) Check() []diag.Diagnostic {
	var out []diag.Diagnostic
	for _, name := range s.Order {
		t := s.Tokens[name]
		keys, vals := t.values()
		for i, val := range vals {
			for _, r := range val.Refs() {
				v := r.V
				target := s.Tokens[v.Alias]
				verb := "aliases"
				if v.Derive != nil || v.Calculate != nil {
					verb = "derives from"
				}
				who, want := fmt.Sprintf("token %q", name), t.Type
				if r.Part != "" {
					who, want = fmt.Sprintf("token %q %s", name, r.Part), r.Type
				}
				switch {
				case target == nil:
					out = append(out, finding("alias-unresolved", s.FileOf(r.Owner), name, v.Line,
						"%s %s %q, which is not defined%s", who, verb, v.Alias, inMode(keys[i])))
				case target.Type != want:
					out = append(out, finding("alias-type-mismatch", s.FileOf(r.Owner), name, v.Line,
						"%s (%s) %s %q (%s, %s:%d)%s", who, want, verb, target.Name, target.Type,
						target.File, target.Line, inMode(keys[i])))
				}
			}
		}
	}
	out = append(out, s.cycles()...)
	for _, name := range s.Order {
		out = append(out, s.ambiguities(s.Tokens[name])...)
	}
	return append(out, s.calculationProblems()...)
}

// union merges mode keys; ok is false when two of them set one axis to
// different values, so no context matches them all.
func union(keys ...config.ModeKey) (config.Context, bool) {
	ctx := config.Context{}
	for _, k := range keys {
		if k == "" {
			continue
		}
		for _, p := range strings.Split(string(k), "+") {
			axis, val, _ := strings.Cut(p, ":")
			if prev, ok := ctx[axis]; ok && prev != val {
				return nil, false
			}
			ctx[axis] = val
		}
	}
	return ctx, true
}

// keyOf renders a partial context as a canonical mode key.
func keyOf(ctx config.Context) config.ModeKey {
	pairs := make([]string, 0, len(ctx))
	for _, axis := range sortedKeys(ctx) {
		pairs = append(pairs, axis+":"+ctx[axis])
	}
	return config.ModeKey(strings.Join(pairs, "+"))
}

// axesOf lists the axes the tokens' mode keys mention.
func axesOf(ts ...*Token) map[string]bool {
	out := map[string]bool{}
	for _, t := range ts {
		for k := range t.Modes {
			c, _ := union(k)
			for axis := range c {
				out[axis] = true
			}
		}
	}
	return out
}

// extend returns base extended by every combination of values of the
// named axes that base leaves open, in config axis order.
func (s *Set) extend(base config.Context, axes map[string]bool) []config.Context {
	out := []config.Context{base}
	for _, a := range s.axes {
		if _, set := base[a.Name]; set || !axes[a.Name] || len(a.Values) == 0 {
			continue
		}
		next := make([]config.Context, 0, len(out)*len(a.Values))
		for _, c := range out {
			for _, v := range a.Values {
				n := config.Context{a.Name: v}
				for k, x := range c {
					n[k] = x
				}
				next = append(next, n)
			}
		}
		out = next
	}
	return out
}

// ReachedAxes are the axes that the mode keys of name, or of any token it
// reaches through an alias in any mode (a composite's parts included),
// mention, sorted: the axes name's resolved value can vary by.
func (s *Set) ReachedAxes(name string) []string {
	var ts []*Token
	for _, n := range s.reach(name) {
		if t := s.Tokens[n]; t != nil {
			ts = append(ts, t)
		}
	}
	return sortedKeys(axesOf(ts...))
}

// reach lists the tokens reachable from name through any alias in any
// mode, name first, then in discovery order.
func (s *Set) reach(name string) []string {
	seen := map[string]bool{name: true}
	queue := []string{name}
	for i := 0; i < len(queue); i++ {
		t := s.Tokens[queue[i]]
		if t == nil {
			continue
		}
		_, vals := t.values()
		for _, v := range vals {
			for _, r := range v.Refs() {
				if a := r.Target(); !seen[a] {
					seen[a] = true
					queue = append(queue, a)
				}
			}
		}
	}
	return queue
}

// onCycle reports whether some chain of aliases, in any modes, leads from
// name back to name.
func (s *Set) onCycle(name string) bool {
	for _, n := range s.reach(name) {
		if t := s.Tokens[n]; t != nil {
			_, vals := t.values()
			for _, v := range vals {
				if v.Alias == name {
					return true
				}
			}
		}
	}
	return false
}

// cycles reports each alias cycle some context actually follows, once.
// A static cycle (an alias path back to the start through any modes) is a
// candidate; it is reported only if a context over the axes its tokens
// vary on picks every alias on it at once.
func (s *Set) cycles() []diag.Diagnostic {
	index := map[string]int{}
	for i, n := range s.Order {
		index[n] = i
	}
	reported := map[string]bool{}
	var out []diag.Diagnostic
	for _, start := range s.Order {
		if !s.onCycle(start) {
			continue
		}
		var reach []*Token
		for _, n := range s.reach(start) {
			if t := s.Tokens[n]; t != nil {
				reach = append(reach, t)
			}
		}
		for _, ctx := range s.extend(config.Context{}, axesOf(reach...)) {
			var names []string
			var used []config.ModeKey
			var lines []*Value
			name := start
			for {
				t := s.Tokens[name]
				if t == nil {
					break
				}
				if at := slices.Index(names, name); at >= 0 {
					names, used, lines = names[at:], used[at:], lines[at:]
					// Rotate so the cycle starts at its first token in Order.
					first := 0
					for i, n := range names {
						if index[n] < index[names[first]] {
							first = i
						}
					}
					names = slices.Concat(names[first:], names[:first])
					used = slices.Concat(used[first:], used[:first])
					lines = slices.Concat(lines[first:], lines[:first])
					path := strings.Join(append(slices.Clone(names), names[0]), " → ")
					if reported[path] {
						break
					}
					// A token that aliases its own name is, for a
					// duplicated name, one twin aliasing the other:
					// token-duplicate already reports it.
					if len(names) == 1 && s.dups[names[0]] {
						reported[path] = true
						break
					}
					reported[path] = true
					when := ""
					if c, _ := union(used...); len(c) > 0 {
						when = " when " + string(keyOf(c))
					}
					out = append(out, finding("alias-cycle", s.FileOf(lines[0]), names[0], lines[0].Line,
						"alias cycle %s%s", path, when))
					break
				}
				v, key := t.valueFor(ctx)
				if v == nil || v.Alias == "" {
					break
				}
				names, used, lines = append(names, name), append(used, key), append(lines, v)
				name = v.Alias
			}
		}
	}
	return out
}

func sameValue(a, b *Value) bool {
	if (a.Calculate == nil) != (b.Calculate == nil) || (a.Calculate != nil && a.Calculate.Expression() != b.Calculate.Expression()) {
		return false
	}
	if len(a.ShadowRefs) != len(b.ShadowRefs) {
		return false
	}
	for i, ref := range a.ShadowRefs {
		other := b.ShadowRefs[i]
		if ref.Layer != other.Layer || ref.Key != other.Key || !sameValue(ref.V, other.V) {
			return false
		}
	}

	if (a.Derive == nil) != (b.Derive == nil) || (a.Derive != nil && a.Derive.String() != b.Derive.String()) {
		return false
	}
	if a.Alias != b.Alias {
		return false
	}
	ca, okA := a.Lit.(Composite)
	cb, okB := b.Lit.(Composite)
	if !okA || !okB {
		return reflect.DeepEqual(a.Lit, b.Lit)
	}
	if ca.Type != cb.Type || len(ca.Parts) != len(cb.Parts) {
		return false
	}
	for i := range ca.Parts {
		if ca.Parts[i].Key != cb.Parts[i].Key || !sameValue(ca.Parts[i].V, cb.Parts[i].V) {
			return false
		}
	}
	return true
}

// SameValue reports whether a and b are the same value as written: the
// same alias or derivation, or equal literals (a composite's parts
// compared the same way, wherever they were written).
func SameValue(a, b *Value) bool { return sameValue(a, b) }

// ambiguities reports each pair of t's mode keys that tie with different
// values in some context. Only pairs that can match together are
// considered (their shared axes agree), and a pair is ambiguous only when
// some context matching both is not settled by a more specific key.
func (s *Set) ambiguities(t *Token) []diag.Diagnostic {
	keys := sortedKeys(t.Modes)
	axes := axesOf(t)
	var out []diag.Diagnostic
	for i, a := range keys {
		for _, b := range keys[i+1:] {
			if a.Pairs() != b.Pairs() || sameValue(t.Modes[a], t.Modes[b]) {
				continue
			}
			both, ok := union(a, b)
			if !ok {
				continue
			}
			for _, ctx := range s.extend(both, axes) {
				if _, won := t.valueFor(ctx); won.Pairs() != a.Pairs() {
					continue
				}
				v := t.Modes[b]
				out = append(out, finding("mode-ambiguous", s.FileOf(v), t.Name, v.Line,
					"token %q: mode keys %s and %s both match %s with different values; add a value for %s",
					t.Name, a, b, keyOf(both), keyOf(both)))
				break
			}
		}
	}
	return out
}

// Partial authoring/inspection contexts mean configured base values for omitted
// axes. Copy rather than mutate the caller's map; alias chains use the same context.
func (s *Set) withBaseContext(ctx config.Context) config.Context {
	full := make(config.Context, len(ctx)+len(s.axes))
	for name, value := range ctx {
		full[name] = value
	}
	for _, axis := range s.axes {
		if _, given := full[axis.Name]; !given && axis.Base != "" {
			full[axis.Name] = axis.Base
		}
	}
	return full
}
