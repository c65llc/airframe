// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
)

// FigmaDriftDifference names one variable and context where a local Figma
// snapshot and the exported token projection disagree.
type FigmaDriftDifference struct {
	Token   string `json:"token"`
	Context string `json:"context"`
	Kind    string `json:"kind"`
	File    string `json:"file"`
	Detail  string `json:"detail"`
}

// FigmaDriftReport records the snapshot and the number of compared contextual
// variable values, including values present on only one side.
type FigmaDriftReport struct {
	Snapshot    string                 `json:"snapshot"`
	Files       int                    `json:"files"`
	Compared    int                    `json:"compared"`
	Differences []FigmaDriftDifference `json:"differences"`
}

type driftVariables map[string][]figmaMappedVariable

type driftBudget struct{ remaining int }

func (b *driftBudget) consume(count int) error {
	if count > b.remaining {
		return &FigmaError{Problem: "snapshot comparison exceeds 1000000 work units; split the snapshot or narrow the Figma platform"}
	}
	b.remaining -= count
	return nil
}

// FigmaDriftPlatform selects the project's unique Figma emitter or the same
// default projection as native export. A supplied name must emit Figma.
func FigmaDriftPlatform(cfg *config.Config, name string) (config.Platform, error) {
	candidates := []config.Platform{}
	for _, platform := range cfg.Platforms {
		if slices.Contains(platform.Emit, "figma") && (name == "" || name == platform.Name) {
			candidates = append(candidates, platform)
		}
	}
	if len(candidates) == 1 {
		return candidates[0], nil
	}
	if len(candidates) > 1 {
		return config.Platform{}, &FigmaError{File: config.File, Problem: "more than one platform emits figma; choose one with figma.platform"}
	}
	if name != "" {
		return config.Platform{}, &FigmaError{File: config.File, Problem: fmt.Sprintf("platform %q does not emit figma; choose a configured Figma platform", name)}
	}
	return config.Platform{Name: "figma", Emit: []string{"figma"}}, nil
}

// CompareFigmaSnapshot compares a configured platform's actual Figma output
// with an unzipped snapshot in the project's filesystem. It uses native import
// mapping and comparison tolerances. It reads no network resource, writes no
// files, and returns no partial report if the snapshot cannot be read or mapped.
func CompareFigmaSnapshot(p *project.Project, platform config.Platform, snapshot string) (FigmaDriftReport, error) {
	files, remBase, err := projectFigmaFiles(p, platform)
	if err != nil {
		return FigmaDriftReport{}, err
	}
	baseline, err := mapFigmaProjection(p, files)
	if err != nil {
		return FigmaDriftReport{}, err
	}
	document, err := readFigma(p.FS, snapshot)
	if err != nil {
		return FigmaDriftReport{}, err
	}
	mapping, err := mapFigma(p.Config, p.Tokens, document, figmaMappingOptions{})
	if err != nil {
		return FigmaDriftReport{}, err
	}
	expected, actual := driftVariables{}, driftVariables{}
	names := map[string]bool{}
	types := map[string]string{}
	if baseline != nil {
		for _, record := range baseline.Records {
			token := p.Tokens.Tokens[record.Token]
			if token == nil {
				return FigmaDriftReport{}, &FigmaError{File: record.File, Token: record.Token, Problem: "exported variable does not map to its canonical token; check the Figma platform naming"}
			}
			expected[record.Token] = append(expected[record.Token], record)
			names[record.Token], types[record.Token] = true, token.Type
		}
	}
	for _, record := range mapping.Records {
		actual[record.Token] = append(actual[record.Token], record)
		names[record.Token] = true
	}
	budget := driftBudget{remaining: 1000000}
	report := FigmaDriftReport{Snapshot: snapshot, Files: len(document.Modes), Differences: []FigmaDriftDifference{}}
	for _, name := range slices.Sorted(maps.Keys(names)) {
		axes, err := driftAxes(name, expected, actual, &budget)
		if err != nil {
			return FigmaDriftReport{}, err
		}
		count := 1
		for _, axis := range p.Config.Axes {
			if axes[axis.Name] && len(axis.Values) > 0 {
				if count > 4096/len(axis.Values) {
					return FigmaDriftReport{}, &FigmaError{Token: name, Problem: "snapshot comparison exceeds 4096 contexts; select a narrower Figma platform"}
				}
				count *= len(axis.Values)
			}
		}
		if err := budget.consume(count); err != nil {
			return FigmaDriftReport{}, err
		}
		for _, ctx := range p.Config.Contexts(slices.Sorted(maps.Keys(axes))) {
			want, err := driftMatch(expected[name], ctx, &budget)
			if err != nil {
				return FigmaDriftReport{}, err
			}
			got, err := driftMatch(actual[name], ctx, &budget)
			if err != nil {
				return FigmaDriftReport{}, err
			}
			if want == nil && got == nil {
				continue
			}
			report.Compared++
			difference := FigmaDriftDifference{Token: name, Context: driftContext(ctx, axes), File: snapshot}
			switch {
			case want == nil:
				difference.Kind, difference.File, difference.Detail = "extra", got.File, "Figma contains a variable Airframe does not export"
			case got == nil:
				difference.Kind, difference.Detail = "missing", "Figma is missing an exported Airframe variable in this context"
			default:
				difference.File = got.File
				detail, err := driftValue(want, got, expected, actual, ctx, types[name], remBase, &budget)
				if err != nil {
					return FigmaDriftReport{}, err
				}
				if detail != "" {
					difference.Kind, difference.Detail = "changed", detail
				}
			}
			if difference.Kind != "" {
				report.Differences = append(report.Differences, difference)
			}
		}
	}
	return report, nil
}

// A dependent alias needs every context in which its target can vary, even
// when the alias itself resides in a single-mode collection.
func driftAxes(name string, expected, actual driftVariables, budget *driftBudget) (map[string]bool, error) {
	axes, seen := map[string]bool{}, map[string]bool{}
	pending := []string{name}
	for len(pending) > 0 {
		current := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if seen[current] {
			continue
		}
		seen[current] = true
		if err := budget.consume(1 + len(expected[current]) + len(actual[current])); err != nil {
			return nil, err
		}
		for _, side := range []driftVariables{expected, actual} {
			for _, record := range side[current] {
				for axis := range record.Context.Context() {
					axes[axis] = true
				}
				if record.Alias != "" {
					pending = append(pending, record.Alias)
				}
			}
		}
	}
	return axes, nil
}

func driftContext(ctx config.Context, axes map[string]bool) string {
	pairs := []string{}
	for _, axis := range slices.Sorted(maps.Keys(axes)) {
		pairs = append(pairs, axis+":"+ctx[axis])
	}
	if len(pairs) == 0 {
		return "base"
	}
	return strings.Join(pairs, "+")
}

func driftMatch(records []figmaMappedVariable, ctx config.Context, budget *driftBudget) (*figmaMappedVariable, error) {
	if err := budget.consume(len(records) + 1); err != nil {
		return nil, err
	}
	var selected *figmaMappedVariable
	for i := range records {
		record := &records[i]
		if record.Context.Matches(ctx) && (selected == nil || record.Context.Pairs() > selected.Context.Pairs()) {
			selected = record
		}
	}
	return selected, nil
}

type driftResolution struct {
	record  *figmaMappedVariable
	problem string
}

func driftResolve(record *figmaMappedVariable, records driftVariables, ctx config.Context, typ string, remBase float64, budget *driftBudget) (driftResolution, error) {
	seen := map[string]bool{}
	for record != nil && record.Alias != "" {
		if seen[record.Token] {
			return driftResolution{}, nil
		}
		seen[record.Token] = true
		// A valid target alone cannot prove that an alias variable still has
		// a compatible native type. Check every hop before resolving it.
		if _, err := normalizeFigmaScalar(*record, typ, "", remBase); err != nil {
			return driftResolution{problem: "Figma alias type is incompatible with the exported Airframe token: " + err.Error()}, nil
		}
		next, err := driftMatch(records[record.Alias], ctx, budget)
		if err != nil {
			return driftResolution{}, err
		}
		record = next
	}
	return driftResolution{record: record}, nil
}

func driftValue(want, got *figmaMappedVariable, expected, actual driftVariables, ctx config.Context, typ string, remBase float64, budget *driftBudget) (string, error) {
	if want.Alias != got.Alias {
		return "Figma and Airframe use different alias targets or literal values", nil
	}
	resolvedWant, err := driftResolve(want, expected, ctx, typ, remBase, budget)
	if err != nil {
		return "", err
	}
	resolvedGot, err := driftResolve(got, actual, ctx, typ, remBase, budget)
	if err != nil {
		return "", err
	}
	if resolvedGot.problem != "" {
		return resolvedGot.problem, nil
	}
	if resolvedWant.problem != "" {
		return resolvedWant.problem, nil
	}
	if resolvedWant.record == nil || resolvedGot.record == nil {
		return "a Figma or Airframe alias cannot resolve in this context; check the target variable and its modes", nil
	}
	same, err := sameFigmaNativeValue(*resolvedGot.record, *resolvedWant.record, typ, remBase, true)
	if err != nil {
		return "Figma value or type is incompatible with the exported Airframe token: " + err.Error(), nil
	}
	if !same {
		return "Figma's resolved value differs from the exported Airframe value", nil
	}
	return "", nil
}
