// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"maps"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

// figmaDependencyAxes follows authored references, not resolved values, so a
// dependency's contextual units and flattened derivations remain distinguishable.
func figmaDependencyAxes(existing *tokens.Set, name string) map[string]bool {
	axes := map[string]bool{}
	seen := map[string]bool{name: true}
	queue := []string{name}
	for i := 0; i < len(queue); i++ {
		token := existing.Tokens[queue[i]]
		if token == nil {
			continue
		}
		for key := range token.Modes {
			for axis := range key.Context() {
				axes[axis] = true
			}
		}
		_, values := token.Values()
		for _, value := range values {
			for _, reference := range value.Refs() {
				target := reference.Target()
				if !seen[target] {
					seen[target] = true
					queue = append(queue, target)
				}
			}
		}
	}
	return axes
}

// partitionFigmaContexts separates broad source modes before unchanged-value
// comparison. Literal unit conversion must follow each cell, not just its base.
func partitionFigmaContexts(p *project.Project, baseline *figmaProjection, records []figmaNormalizedRecord, options figmaNormalizationOptions) ([]figmaNormalizedRecord, error) {
	if p == nil || p.Config == nil || p.Tokens == nil || baseline == nil {
		return nil, &FigmaError{Problem: "context partition needs a loaded project and exporter baseline; load them before retrying"}
	}
	baselineAxes := map[string]map[string]bool{}
	for _, record := range baseline.records {
		if baselineAxes[record.Token] == nil {
			baselineAxes[record.Token] = map[string]bool{}
		}
		for axis := range record.Context.Context() {
			baselineAxes[record.Token][axis] = true
		}
	}
	cached := map[string]map[string]bool{}
	result := []figmaNormalizedRecord{}
	for _, record := range records {
		fail := func(problem string, cause error) ([]figmaNormalizedRecord, error) {
			return nil, &FigmaError{File: record.File, Token: record.Source.Name, Problem: problem, Cause: cause}
		}
		canonical, err := p.Config.ParseModeKey(string(record.Context))
		if err != nil || canonical != record.Context {
			return fail("invalid source context; correct its mode mapping", err)
		}
		axes, exists := cached[record.Token]
		if !exists {
			axes = figmaDependencyAxes(p.Tokens, record.Token)
			maps.Copy(axes, baselineAxes[record.Token])
			cached[record.Token] = axes
		}
		selected := maps.Clone(axes)
		constraints := record.Context.Context()
		for axis := range constraints {
			selected[axis] = true
		}
		names := slices.Sorted(maps.Keys(selected))
		if err := p.Config.CheckAxes(names); err != nil {
			return fail("cannot expand contextual values; load the named axis values", err)
		}
		count := 1
		var omitted []string
		for _, axis := range p.Config.Axes {
			if selected[axis.Name] {
				if _, fixed := constraints[axis.Name]; !fixed {
					if len(axis.Values) == 0 || count > 4096/len(axis.Values) {
						return fail("source mode exceeds 4096 contextual cells; narrow the selected modes", nil)
					}
					count *= len(axis.Values)
					omitted = append(omitted, axis.Name)
				}
			}
		}
		if count > 100000-len(result) {
			return fail("import exceeds 100000 contextual cells; split the selected import", nil)
		}
		for _, context := range p.Config.Contexts(omitted) {
			maps.Copy(context, constraints)
			pairs := make([]string, 0, len(names))
			for _, name := range names {
				pairs = append(pairs, name+":"+context[name])
			}
			cell := record
			cell.Context = config.ModeKey(strings.Join(pairs, "+"))
			cell.Mode = figmaSelector(p.Config, cell.Context)
			if p.Tokens.Tokens[record.Token] != nil && record.Value.Alias == "" && (record.Type == "dimension" || record.Type == "duration") {
				original, err := p.Tokens.Resolve(record.Token, context)
				if err != nil {
					return fail("cannot retain units in context "+string(cell.Context)+"; fix the token's alias graph", err)
				}
				unit := ""
				switch value := original.Lit.(type) {
				case tokens.Dim:
					if record.Type == "dimension" {
						unit = value.Unit
					}
				case tokens.Duration:
					if record.Type == "duration" {
						unit = value.Unit
					}
				}
				if unit == "" || !isFigmaUnitValid(record.Type, unit) {
					return fail("context "+string(cell.Context)+" has no compatible unit; fix the token's value", nil)
				}
				if choice := options.Types[record.Token].Unit; choice != "" && choice != unit {
					return fail("context "+string(cell.Context)+" must retain unit "+unit+"; remove its conflicting unit choice", nil)
				}
				cell.Value, err = normalizeFigmaScalar(cell.figmaMappedVariable, cell.Type, unit, options.RemBase)
				if err != nil {
					return fail("cannot normalize context "+string(cell.Context)+"; correct its value or units", err)
				}
			}
			result = append(result, cell)
		}
	}
	return result, nil
}
