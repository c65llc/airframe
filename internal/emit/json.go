// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

// JSON writes the neutral token contract:
//
//	{ "$comment": header, "version": 1, "modes": {axis: {values, base}},
//	  "tokens": {name: {type, tier, component, widget, value, modes: {key: value}}},
//	  "widgets": [id] }
//
// widgets, present only when there are any, lists the Starboard widgets a
// token file's root marks as its own (tokens.Set.Widgets).
// Every axis is listed with its values ([] for a deferred axis, whose values
// a later stage loads) and its base. A token's "value" is its unconstrained shared fallback.
// component and widget are present only when the token has one. derived,
// present only when the token's own $value is a derived colour, records
// the derivation (DerivedDTCG, from naming the source token); value and
// modes still hold the colours it resolves to.
// Tokens are sorted by name, mode keys by (pair count, key). Every value is
// resolved to its DTCG literal. A token lists every mode key that can change
// its value: its own, those of the tokens it reaches through aliases, and
// every compatible union of them, so a reader applying the most-pairs rule
// to this file alone gets the same answer Airframe does.
func JSON(p *project.Project, pl config.Platform) (map[string][]byte, error) {
	modes := &object{}
	for _, a := range p.Config.Axes {
		axis := &object{}
		axis.set("values", append([]string{}, a.Values...)) // [] for a deferred axis
		if a.Base != "" {
			axis.set("base", a.Base)
		}
		modes.set(a.Name, axis)
	}
	toks := &object{}
	for _, t := range emitted(p, pl, "json") {
		entry := &object{}
		entry.set("type", t.Type)
		if t.Tier != "" {
			entry.set("tier", t.Tier)
		}
		if t.Component != "" {
			entry.set("component", t.Component)
		}
		if t.Widget != "" {
			entry.set("widget", t.Widget)
		}
		v, err := resolvedJSON(p.Tokens, t.Name, "")
		if err != nil {
			return nil, err
		}
		entry.set("value", v)
		if d := t.Default; d != nil && d.Derive != nil {
			entry.set("derived", DerivedDTCG(d.Derive, d.Alias))
		}
		byKey := &object{}
		for _, k := range modeKeys(p.Tokens, t) {
			v, err := resolvedJSON(p.Tokens, t.Name, k)
			if err != nil {
				return nil, err
			}
			byKey.set(string(k), v)
		}
		if len(byKey.keys) > 0 {
			entry.set("modes", byKey)
		}
		toks.set(t.Name, entry)
	}
	doc := &object{}
	doc.set("$comment", header(p))
	doc.set("version", 1)
	doc.set("modes", modes)
	doc.set("tokens", toks)
	if len(p.Tokens.Widgets) > 0 {
		doc.set("widgets", p.Tokens.Widgets)
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	return map[string][]byte{outPath(p, pl, "json"): buf.Bytes()}, nil
}

// resolvedJSON preserves the unconstrained fallback in the portable contract.
func resolvedJSON(s *tokens.Set, name string, key config.ModeKey) (any, error) {
	ctx := config.Context{}
	for _, pair := range pairsOf(key) {
		ctx[pair[0]] = pair[1]
	}
	value, err := s.ResolveDeclared(name, ctx)
	if err != nil {
		if key != "" {
			return nil, fmt.Errorf("%v (mode %s)", err, key)
		}
		return nil, err
	}
	return DTCGValue(value.Lit), nil
}

// resolved is the named token's literal in the context key sets, in DTCG form.
func resolved(s *tokens.Set, name string, key config.ModeKey) (any, error) {
	v, err := resolvedValue(s, name, key)
	if err != nil {
		return nil, err
	}
	return DTCGValue(v.Lit), nil
}

// resolvedValue is the named token's literal value in the context key sets.
func resolvedValue(s *tokens.Set, name string, key config.ModeKey) (*tokens.Value, error) {
	ctx := config.Context{}
	for _, pr := range pairsOf(key) {
		ctx[pr[0]] = pr[1]
	}
	v, err := s.Resolve(name, ctx)
	if err != nil {
		if key != "" {
			return nil, fmt.Errorf("%v (mode %s)", err, key)
		}
		return nil, err
	}
	return v, nil
}

// DTCGValue is a literal in its DTCG JSON form, the encoding the json
// emitter writes and the importer reuses for token files. An aliased
// composite part is written "{name}"; DTCGValueRefs spells it otherwise.
func DTCGValue(lit any) any { return DTCGValueRefs(lit, nil) }

// DTCGValueRefs is DTCGValue with ref spelling an aliased composite
// part's target as a token file writes it ("{dotted.path}").
func DTCGValueRefs(lit any, ref func(name string) string) any {
	switch l := lit.(type) {
	case color.OKLCH:
		c := &object{}
		c.set("colorSpace", "oklch")
		c.set("components", []float64{zero(l.L), zero(l.C), zero(l.H)})
		if l.Alpha != 1 {
			c.set("alpha", zero(l.Alpha))
		}
		return c
	case tokens.Dim:
		return unit(l.V, l.Unit)
	case tokens.Duration:
		return unit(l.V, l.Unit)
	case float64:
		return zero(l)
	case []string:
		return l
	case [4]float64:
		return []float64{zero(l[0]), zero(l[1]), zero(l[2]), zero(l[3])}
	case tokens.StrokeStyle:
		return string(l)
	case tokens.Composite:
		o := &object{}
		for _, part := range l.Parts {
			switch {
			case part.V.Alias != "" && ref != nil:
				o.set(part.Key, ref(part.V.Alias))
			case part.V.Alias != "":
				o.set(part.Key, "{"+part.V.Alias+"}")
			default:
				o.set(part.Key, DTCGValue(part.V.Lit))
			}
		}
		return o
	case []tokens.Shadow:
		return ShadowValueDTCG(&tokens.Value{Lit: l}, ref)
	}
	return nil
}

// DerivedDTCG is a derived colour in DTCG form: colorSpace, from (as
// written, or source when the derivation records none), components (a
// number or an expression each) and alpha when it sets one.
func DerivedDTCG(d *tokens.Derive, source string) any {
	o := &object{}
	o.set("colorSpace", "oklch")
	from := d.From
	if from == "" {
		from = "{" + source + "}"
	}
	o.set("from", from)
	lch, alpha := d.Components()
	o.set("components", lch[:])
	if alpha != nil {
		o.set("alpha", alpha)
	}
	return o
}

func unit(v float64, u string) *object {
	o := &object{}
	o.set("value", zero(v))
	o.set("unit", u)
	return o
}

// zero turns -0 into 0 so it never prints as "-0".
func zero(v float64) float64 {
	if v == 0 {
		return 0
	}
	return v
}

// object is a JSON object that keeps its keys in insertion order.
type object struct {
	keys []string
	vals []any
}

func (o *object) set(k string, v any) {
	o.keys = append(o.keys, k)
	o.vals = append(o.vals, v)
}

// MarshalJSON writes the object compactly, keys in insertion order and
// without HTML escaping; the caller's encoder indents it.
func (o *object) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	out := []byte{'{'}
	for i, k := range o.keys {
		buf.Reset()
		if err := enc.Encode(k); err != nil {
			return nil, err
		}
		if i > 0 {
			out = append(out, ',')
		}
		out = append(out, bytes.TrimSuffix(buf.Bytes(), []byte("\n"))...)
		out = append(out, ':')
		buf.Reset()
		if err := enc.Encode(o.vals[i]); err != nil {
			return nil, err
		}
		out = append(out, bytes.TrimSuffix(buf.Bytes(), []byte("\n"))...)
	}
	return append(out, '}'), nil
}

// ShadowValueDTCG writes shadow source layers, retaining property aliases.
// ref spells a target's source path; nil uses its joined name. Non-shadow
// values return nil. Resolved values contain ordinary literal properties.
func ShadowValueDTCG(v *tokens.Value, ref func(string) string) any {
	if v == nil {
		return nil
	}
	layers, ok := v.Lit.([]tokens.Shadow)
	if !ok {
		return nil
	}
	out := make([]any, len(layers))
	for i, layer := range layers {
		item := &object{}
		for _, key := range []string{"color", "offsetX", "offsetY", "blur", "spread"} {
			part := v.ShadowPart(i, key)
			if part.Alias != "" {
				alias := "{" + part.Alias + "}"
				if ref != nil {
					alias = ref(part.Alias)
				}
				item.set(key, alias)
			} else {
				item.set(key, DTCGValue(part.Lit))
			}
		}
		if layer.Inset {
			item.set("inset", true)
		}
		out[i] = item
	}
	return out
}
