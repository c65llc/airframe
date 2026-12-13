// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"maps"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/tokens"
)

type figmaValuePlan struct {
	Default    *tokens.Value
	HasDefault bool
	Modes      map[config.ModeKey]*tokens.Value
}

// sameFigmaAuthoredValue compares definitions without resolving alias or derive
// edges. Source locations and advisory hex notes do not affect a definition.
func sameFigmaAuthoredValue(a, b *tokens.Value) bool {
	if a == nil || b == nil {
		return a == b
	}
	return tokens.SameValue(a, b)
}

// planFigmaValues plans one token's value deltas without changing its source.
// Guard cells preserve authored values outside the imported constraints.
func planFigmaValues(cfg *config.Config, old *tokens.Token, records []figmaProjectedRecord) (*figmaValuePlan, error) {
	source := figmaMappedVariable{}
	if len(records) > 0 {
		source = records[0].figmaMappedVariable
	}
	fail := func(problem string) (*figmaValuePlan, error) {
		return nil, &FigmaError{File: source.File, Token: source.Source.Name, Problem: problem}
	}
	if cfg == nil || len(records) == 0 || source.Token == "" {
		return fail("value planning needs configured mapped records; load and map the export first")
	}
	axes := map[string]bool{}
	addKey := func(key config.ModeKey) bool {
		parsed, err := cfg.ParseModeKey(string(key))
		if err != nil || parsed != key {
			return false
		}
		for axis := range key.Context() {
			axes[axis] = true
		}
		return true
	}
	if old != nil {
		if old.Name != source.Token {
			return fail("value records name a different token; correct the mapping")
		}
		for key := range old.Modes {
			if !addKey(key) {
				return fail("existing mode is invalid; fix the project before importing")
			}
		}
	}
	for _, record := range records {
		if record.Token != source.Token || record.Value == nil || !addKey(record.Context) {
			return fail("value records need one token, valid contexts and values; correct the mapping")
		}
	}
	count := 1
	var names []string
	for _, axis := range cfg.Axes {
		if axes[axis.Name] {
			if len(axis.Values) == 0 || count > 4096/len(axis.Values) {
				return fail("value planning exceeds 4096 contexts; reduce the selected axes")
			}
			count *= len(axis.Values)
			names = append(names, axis.Name)
		}
	}
	work := len(records) + 2*count
	if old != nil {
		work += 3 * len(old.Modes)
	}
	if work > 65536/(count+1) {
		return fail("value planning exceeds 65536 comparisons; split the selected variables or modes")
	}
	original := &tokens.Set{Tokens: map[string]*tokens.Token{}}
	if old != nil {
		original.Tokens[source.Token] = old
	}
	desired := func(ctx config.Context) (*tokens.Value, bool) {
		before, _ := original.ValueFor(source.Token, ctx)
		var value *tokens.Value
		hasMatch := false
		for _, record := range records {
			if record.Context.Matches(ctx) {
				next := record.Value
				if record.IsValueUnchanged {
					next = before
				}
				if hasMatch && !sameFigmaAuthoredValue(value, next) {
					return nil, false
				}
				value = next
				hasMatch = true
			}
		}
		if !hasMatch {
			return before, true
		}
		return value, true
	}
	base := cfg.Contexts(nil)[0]
	baseValue, ok := desired(base)
	if !ok || baseValue == nil {
		return fail("base-context value is missing or conflicting; include a consistent base value")
	}
	keyOf := func(ctx config.Context) config.ModeKey {
		var pairs []string
		for _, axis := range cfg.Axes {
			if axes[axis.Name] && (ctx[axis.Name] != base[axis.Name] || axis.AllowsBaseConstraint()) {
				pairs = append(pairs, axis.Name+":"+ctx[axis.Name])
			}
		}
		slices.Sort(pairs)
		return config.ModeKey(strings.Join(pairs, "+"))
	}
	proposed := &tokens.Token{Name: source.Token, Modes: map[config.ModeKey]*tokens.Value{}}
	if old != nil {
		*proposed = *old
		proposed.Modes = maps.Clone(old.Modes)
		if proposed.Modes == nil {
			proposed.Modes = map[config.ModeKey]*tokens.Value{}
		}
	}
	plan := &figmaValuePlan{Modes: map[config.ModeKey]*tokens.Value{}}
	if old == nil || keyOf(base) == "" && !sameFigmaAuthoredValue(proposed.Default, baseValue) {
		plan.Default = baseValue
		plan.HasDefault = true
		proposed.Default = baseValue
	}
	contexts := cfg.Contexts(names)
	slices.SortStableFunc(contexts, func(a, b config.Context) int { return keyOf(a).Pairs() - keyOf(b).Pairs() })
	working := &tokens.Set{Tokens: map[string]*tokens.Token{source.Token: proposed}}
	for _, ctx := range contexts {
		want, ok := desired(ctx)
		if !ok {
			return fail("overlapping source contexts disagree; select nonconflicting mode mappings")
		}
		if want == nil {
			if old != nil {
				return fail("an existing context has no authored value; fix the project before importing")
			}
			want = baseValue
		}
		have, winner := working.ValueFor(source.Token, ctx)
		isUnambiguous := true
		for key, value := range proposed.Modes {
			if key.Pairs() == winner.Pairs() && key.Matches(ctx) && !sameFigmaAuthoredValue(have, value) {
				isUnambiguous = false
				break
			}
		}
		if sameFigmaAuthoredValue(have, want) && isUnambiguous {
			continue
		}
		key := keyOf(ctx)
		if key == "" {
			plan.Default = want
			plan.HasDefault = true
			proposed.Default = want
		} else {
			plan.Modes[key] = want
			proposed.Modes[key] = want
		}
	}
	if old != nil && old.Layer == tokens.LayerBase && (plan.HasDefault || len(plan.Modes) > 0) {
		return fail("token belongs to an extended base; edit its owning project before retrying")
	}
	return plan, nil
}
