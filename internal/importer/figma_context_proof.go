// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"fmt"
	"maps"
	"path"
	"reflect"
	"slices"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

// FigmaValueProof counts the tokens, contextual cells and native comparisons
// checked by CheckFigmaValues. It is value evidence, not write authorization.
type FigmaValueProof struct{ Tokens, Contexts, Comparisons int }

// CheckFigmaValues checks a loaded proposed project's authored definitions and
// actual Figma projection against the original project and sealed value draft.
// It preserves shared/partial declarations outside sealed planned edits, while
// allowing downstream alias effects.
// At most 4096 contexts/token and 1,000,000 estimated comparisons are examined.
// Errors return no proof and identify the offending source and corrective action.
// No input is mutated. Metadata, identity locks, build/lint and write conflicts
// require separate checks before writes. For example, call this after applying
// draft.Edits through the shared batch editor and loading its proposed sources.
func CheckFigmaValues(before, after *project.Project, platform config.Platform, draft *FigmaValueDraft) (*FigmaValueProof, error) {
	fail := func(name, problem string) (*FigmaValueProof, error) {
		return nil, &FigmaError{Token: name, Problem: problem + "; correct the proposed import and preview again"}
	}
	if before == nil || after == nil || before.Config == nil || after.Config == nil || before.Tokens == nil || after.Tokens == nil || draft == nil || len(draft.records) == 0 {
		return fail("", "value proof needs both loaded projects and a mapped value draft")
	}
	if !reflect.DeepEqual(before.Config, after.Config) {
		return fail("", "value import changed the project configuration")
	}
	groups := map[string][]figmaProjectedRecord{}
	for _, record := range draft.records {
		groups[record.Token] = append(groups[record.Token], record)
	}
	for name, old := range before.Tokens.Tokens {
		next := after.Tokens.Tokens[name]
		if next == nil {
			return fail(name, "value import removed an existing token")
		}
		if next.Type != old.Type || next.File != old.File || !slices.Equal(next.Path, old.Path) {
			return fail(name, "value import changed an existing token's type or source location")
		}
	}
	for name, next := range after.Tokens.Tokens {
		if before.Tokens.Tokens[name] == nil {
			if len(groups[name]) == 0 {
				return fail(name, "value import added an unselected token")
			}
			if next.File != path.Join(before.Config.Content, "tokens", "figma.tokens.json") || !slices.Equal(next.Path, []string{name}) {
				return fail(name, "new token is outside its planned flat source location")
			}
		}
	}
	for name := range groups {
		if after.Tokens.Tokens[name] == nil {
			return fail(name, "selected token is missing from the proposed project")
		}
	}
	// Refuse excessive work before the actual emitter enumerates contexts.
	if _, err := figmaProofContexts(before, after, groups, nil); err != nil {
		return nil, err
	}
	for name, next := range after.Tokens.Tokens {
		var want *tokens.Value
		if old := before.Tokens.Tokens[name]; old != nil {
			want = old.Default
		}
		if planned, exists := draft.defaults[name]; exists {
			want = planned
		}
		if !sameFigmaAuthoredValue(next.Default, want) {
			return fail(name, "shared fallback differs from the planned authored definition")
		}

		wantedModes := map[config.ModeKey]*tokens.Value{}
		if old := before.Tokens.Tokens[name]; old != nil {
			maps.Copy(wantedModes, old.Modes)
		}
		maps.Copy(wantedModes, draft.modeEdits[name])
		if len(wantedModes) != len(next.Modes) {
			return fail(name, "authored mode declarations were added or removed outside the planned edits")
		}
		for key, value := range wantedModes {
			if actual, exists := next.Modes[key]; !exists || !sameFigmaAuthoredValue(value, actual) {
				return fail(name, "authored mode "+string(key)+" differs from the planned definition")
			}
		}
	}
	exported, err := projectFigmaValues(after, platform)
	if err != nil {
		return nil, err
	}
	native := map[string][]figmaNormalizedRecord{}
	for _, record := range exported.records {
		native[record.Token] = append(native[record.Token], record)
	}
	axesByToken, err := figmaProofContexts(before, after, groups, native)
	if err != nil {
		return nil, err
	}
	proof := &FigmaValueProof{Tokens: len(after.Tokens.Tokens)}
	base := before.Config.Contexts(nil)[0]
	for _, name := range slices.Sorted(maps.Keys(after.Tokens.Tokens)) {
		var newBase *tokens.Value
		if before.Tokens.Tokens[name] == nil {
			for _, record := range groups[name] {
				if record.Context.Matches(base) {
					newBase = record.Value
					break
				}
			}
			if newBase == nil {
				return fail(name, "new token has no selected base definition")
			}
		}
		for _, ctx := range before.Config.Contexts(axesByToken[name]) {
			proof.Contexts++
			old, _ := before.Tokens.ValueFor(name, ctx)
			own, _ := after.Tokens.ValueFor(name, ctx)
			matched := false
			for _, record := range groups[name] {
				if !record.Context.Matches(ctx) {
					continue
				}
				matched = true
				want := record.Value
				if record.IsValueUnchanged {
					want = old
				}
				if after.Tokens.Tokens[name].Type != record.Type || !sameFigmaAuthoredValue(own, want) {
					return fail(name, fmt.Sprintf("selected authored definition differs in context %v", ctx))
				}
				found := false
				for _, candidate := range native[name] {
					if !candidate.Context.Matches(ctx) {
						continue
					}
					if found {
						return fail(name, "actual native projection has ambiguous contexts")
					}
					found = true
					equal, err := sameFigmaNativeValue(record.figmaMappedVariable, candidate.figmaMappedVariable, record.Type, exported.remBase, record.IsValueUnchanged)
					if err != nil {
						return nil, err
					}
					proof.Comparisons++
					if !equal {
						return nil, &FigmaError{File: record.File, Token: record.Source.Name, Problem: fmt.Sprintf("proposed native value differs in context %v; use a lossless type/unit mapping and preview again", ctx)}
					}
				}
				if !found {
					return fail(name, "selected value is absent from the actual native projection; check platform filters")
				}
			}
			if !matched {
				want := old
				if want == nil {
					want = newBase
				}
				if !sameFigmaAuthoredValue(own, want) {
					return fail(name, fmt.Sprintf("unselected authored definition changed in context %v", ctx))
				}
			}
		}
	}
	if findings := after.Tokens.Check(); len(findings) > 0 {
		return fail("", fmt.Sprintf("proposed token graph is invalid: %s", findings[0].Message))
	}
	return proof, nil
}

func figmaProofContexts(before, after *project.Project, groups map[string][]figmaProjectedRecord, native map[string][]figmaNormalizedRecord) (map[string][]string, error) {
	axesByToken := map[string][]string{}
	work := 0
	for _, name := range slices.Sorted(maps.Keys(after.Tokens.Tokens)) {
		axes := figmaDependencyAxes(before.Tokens, name)
		maps.Copy(axes, figmaDependencyAxes(after.Tokens, name))
		for _, record := range groups[name] {
			for axis := range record.Context.Context() {
				axes[axis] = true
			}
		}
		for _, record := range native[name] {
			for axis := range record.Context.Context() {
				axes[axis] = true
			}
		}
		names := slices.Sorted(maps.Keys(axes))
		if err := before.Config.CheckAxes(names); err != nil {
			return nil, &FigmaError{Token: name, Problem: "proof context is invalid; correct the mode mapping", Cause: err}
		}
		count := 1
		for _, axis := range before.Config.Axes {
			if axes[axis.Name] {
				if len(axis.Values) == 0 || count > 4096/len(axis.Values) {
					return nil, &FigmaError{Token: name, Problem: "value proof exceeds 4096 contexts; narrow the import and preview again"}
				}
				count *= len(axis.Values)
			}
		}
		cost := len(groups[name]) + len(native[name]) + 2*len(after.Tokens.Tokens[name].Modes) + 4
		if old := before.Tokens.Tokens[name]; old != nil {
			cost += len(old.Modes)
		}
		if cost > (1000000-work)/count {
			return nil, &FigmaError{Token: name, Problem: "value proof exceeds 1000000 comparisons; split the import and preview again"}
		}
		work += count * cost
		axesByToken[name] = names
	}
	return axesByToken, nil
}
