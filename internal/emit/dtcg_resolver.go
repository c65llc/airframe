// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"encoding/hex"
	"fmt"
	"maps"
	"net/url"
	"path"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

const (
	resolverSchema       = "https://www.designtokens.org/schemas/2025.10/resolver.json"
	resolverCombined     = "airframe-combined"
	resolverContextLimit = 4096
)

type resolverBuilder struct {
	project *project.Project
	written map[string]*tokens.Token
	sets    map[string]*object
	keys    map[config.ModeKey]string
}

// Resolver exports a 2025.10 resolver document and its referenced DTCG token
// sets. The returned paths are relative to the project. Invalid projections
// return an error before any file is written.
func Resolver(p *project.Project, pl config.Platform) (map[string][]byte, error) {
	axes, err := resolverAxes(p.Config)
	if err != nil {
		return nil, err
	}
	b := &resolverBuilder{project: p, written: map[string]*tokens.Token{}, sets: map[string]*object{}, keys: map[config.ModeKey]string{}}
	for _, token := range selected(p, pl, "resolver") {
		if !token.Retired {
			b.written[token.Name] = token
		}
	}
	// Even projects with an empty projection have a valid first set.
	b.sets["base/primitive"] = &object{}
	for _, name := range slices.Sorted(maps.Keys(b.written)) {
		if err := b.add(b.written[name]); err != nil {
			return nil, err
		}
	}
	return b.documents(outPath(p, pl, "resolver"), pl.Name, axes)
}

func resolverAxes(c *config.Config) ([]config.Axis, error) {
	var axes []config.Axis
	count := 1
	for _, axis := range c.Axes {
		if axis.Deferred() {
			continue
		}
		if axis.Name == resolverCombined {
			return nil, fmt.Errorf("axis %q is reserved for combined resolver inputs", axis.Name)
		}
		if len(axis.Values) == 0 || count > resolverContextLimit/len(axis.Values) {
			return nil, fmt.Errorf("resolver requires between 1 and %d complete mode combinations", resolverContextLimit)
		}
		count *= len(axis.Values)
		axes = append(axes, axis)
	}
	// Airframe's equal-specificity resolution prefers the first sorted
	// selector. Later DTCG sets win, so reverse the equal-specificity order.
	slices.SortFunc(axes, func(a, b config.Axis) int { return strings.Compare(b.Name, a.Name) })
	return axes, nil
}

func (b *resolverBuilder) add(t *tokens.Token) error {
	if t.Default == nil {
		return fmt.Errorf("token %q needs an unconstrained fallback for resolver export", t.Name)
	}
	_, values := t.Values()
	for _, v := range values {
		if v.Derive != nil || v.Calculate != nil || slices.ContainsFunc(v.Refs(), func(r tokens.Ref) bool {
			return b.written[r.Target()] == nil
		}) {
			for _, key := range slices.Concat([]config.ModeKey{""}, modeKeys(b.project.Tokens, t)) {
				resolved, err := declaredValue(b.project.Tokens, t.Name, key)
				if err != nil {
					return fmt.Errorf("token %q: %w", t.Name, err)
				}
				if err := b.put(t, key, resolved); err != nil {
					return err
				}
			}
			return nil
		}
	}
	if err := b.put(t, "", t.Default); err != nil {
		return err
	}
	for _, key := range slices.SortedFunc(maps.Keys(t.Modes), compareKeys) {
		if err := b.put(t, key, t.Modes[key]); err != nil {
			return err
		}
	}
	return nil
}

func (b *resolverBuilder) put(t *tokens.Token, key config.ModeKey, value *tokens.Value) error {
	name := "base/" + baseSet(t)
	if t.Widget != "" {
		name = "base/widgets/" + resolverSegment(t.Widget)
	}
	if key != "" {
		name = resolverModeSet(key)
		b.keys[key] = name
	}
	ref := func(name string) string {
		return "{" + strings.Join(b.written[name].Path, ".") + "}"
	}
	var literal any
	switch {
	case value.Alias != "":
		literal = ref(value.Alias)
	case len(value.ShadowRefs) > 0:
		literal = ShadowValueDTCG(value, ref)
	default:
		literal = DTCGValueRefs(value.Lit, ref)
	}
	entry := &object{}
	entry.set("$type", t.Type)
	entry.set("$value", literal)
	if t.Description != "" {
		entry.set("$description", t.Description)
	}
	metadata := map[string]string{"tier": t.Tier}
	if t.Component != "" {
		metadata["component"] = t.Component
	}
	if t.Widget != "" {
		metadata["widget"] = t.Widget
	}
	entry.set("$extensions", map[string]any{"com.c65llc.airframe": metadata})
	if b.sets[name] == nil {
		b.sets[name] = &object{}
	}
	return nest(b.sets[name], t.Path, entry)
}

// resolverSegment encodes names outside a conservative portable path alphabet.
// The encoding is injective even on case-insensitive filesystems.
func resolverSegment(name string) string {
	if name != "" && !strings.ContainsFunc(name, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_' || r == '-')
	}) {
		return name
	}
	return "~" + hex.EncodeToString([]byte(name))
}

func resolverModeSet(key config.ModeKey) string {
	var parts []string
	for _, pair := range pairsOf(key) {
		parts = append(parts, resolverSegment(pair[0])+"/"+resolverSegment(pair[1]))
	}
	return "mode/" + strings.Join(parts, "+")
}

type resolverReference struct {
	Ref string `json:"$ref"`
}

func resolverRef(kind, name string) resolverReference {
	pointer := strings.NewReplacer("~", "~0", "/", "~1").Replace(name)
	return resolverReference{Ref: "#/" + kind + "/" + url.PathEscape(pointer)}
}

func (b *resolverBuilder) documents(out, name string, axes []config.Axis) (map[string][]byte, error) {
	files := map[string][]byte{}
	fixedAxes := map[string]map[string]string{}
	for _, axis := range axes {
		if len(axis.Values) == 1 {
			key := config.ModeKey(axis.Name + ":" + axis.Values[0])
			set := resolverModeSet(key)
			if b.sets[set] == nil {
				b.sets[set] = &object{}
			}
			b.keys[key] = set
			fixedAxes[set] = map[string]string{"axis": axis.Name, "value": axis.Values[0]}
		}
	}
	keysBySet := map[string]config.ModeKey{}
	for key, set := range b.keys {
		keysBySet[set] = key
	}
	sets := map[string]any{}
	modifiers := map[string]any{}
	order := []resolverReference{}
	for _, set := range slices.Sorted(maps.Keys(b.sets)) {
		filename := resolverSegment(strings.TrimSuffix(path.Base(out), ".resolver.json")) + ".sets/" + set + ".json"
		data, err := encodeTS(b.sets[set])
		if err != nil {
			return nil, err
		}
		files[path.Join(path.Dir(out), filename)] = data
		definition := map[string]any{"sources": []resolverReference{{Ref: filename}}}
		if set == "base/primitive" && len(b.project.Tokens.Widgets) > 0 {
			definition["$extensions"] = map[string]any{"com.c65llc.airframe": map[string]any{"widgets": b.project.Tokens.Widgets}}
		}
		if strings.HasPrefix(set, "mode/") {
			metadata := map[string]any{"modeKey": string(keysBySet[set])}
			if axis := fixedAxes[set]; axis != nil {
				metadata["fixedAxis"] = axis
			}
			definition["$extensions"] = map[string]any{"com.c65llc.airframe": metadata}
		}
		sets[set] = definition
		if strings.HasPrefix(set, "base/") {
			order = append(order, resolverRef("sets", set))
		}
	}
	for _, axis := range axes {
		contexts := map[string][]resolverReference{}
		for _, value := range axis.Values {
			sources := []resolverReference{}
			if set := b.keys[config.ModeKey(axis.Name+":"+value)]; set != "" {
				sources = append(sources, resolverRef("sets", set))
			}
			contexts[value] = sources
		}
		if len(axis.Values) == 1 {
			order = append(order, contexts[axis.Values[0]]...)
			continue
		}
		base := axis.Base
		if base == "" {
			base = axis.Values[0]
		}
		modifiers[axis.Name] = map[string]any{"contexts": contexts, "default": base}
		order = append(order, resolverRef("modifiers", axis.Name))
	}
	combined := b.combinedContexts(axes)
	if len(combined) == 1 {
		for _, sources := range combined {
			order = append(order, sources...)
		}
	} else if len(combined) > 1 {
		modifiers[resolverCombined] = map[string]any{"contexts": combined, "description": "Select the canonical combination of the independently selected axis values."}
		order = append(order, resolverRef("modifiers", resolverCombined))
	}
	doc := map[string]any{"$schema": resolverSchema, "version": "2025.10", "name": name, "sets": sets, "modifiers": modifiers, "resolutionOrder": order}
	data, err := encodeTS(doc)
	if err != nil {
		return nil, err
	}
	files[out] = data
	return files, nil
}

func (b *resolverBuilder) combinedContexts(axes []config.Axis) map[string][]resolverReference {
	var keys []config.ModeKey
	for key := range b.keys {
		if key.Pairs() > 1 {
			keys = append(keys, key)
		}
	}
	if len(keys) == 0 {
		return nil
	}
	slices.SortFunc(keys, func(a, b config.ModeKey) int {
		if a.Pairs() != b.Pairs() {
			return a.Pairs() - b.Pairs()
		}
		return strings.Compare(string(b), string(a))
	})
	names := make([]string, 0, len(axes))
	for _, axis := range axes {
		names = append(names, axis.Name)
	}
	contexts := map[string][]resolverReference{}
	for _, ctx := range b.project.Config.Contexts(names) {
		pairs := []string{}
		for _, axis := range slices.Sorted(maps.Keys(ctx)) {
			pairs = append(pairs, axis+":"+ctx[axis])
		}
		sources := []resolverReference{}
		for _, key := range keys {
			if key.Matches(ctx) {
				sources = append(sources, resolverRef("sets", b.keys[key]))
			}
		}
		contexts[strings.Join(pairs, "+")] = sources
	}
	return contexts
}
