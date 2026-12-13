// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"maps"
	"math/bits"
	"slices"

	"github.com/c65llc/airframe/internal/tokens"
)

// FigmaTypeChoice selects a supported canonical type and optional px/rem or ms/s unit.
// Existing tokens retain their type and contextual unit.
type FigmaTypeChoice struct{ Type, Unit string }

type figmaTypeChoice = FigmaTypeChoice
type figmaNormalizationOptions struct {
	Types   map[string]figmaTypeChoice
	RemBase float64
}
type figmaNormalizedRecord struct {
	figmaMappedVariable
	Type                           string
	Value                          *tokens.Value
	IsTypeInferred, IsUnitInferred bool
}
type figmaTypeNode struct {
	source            figmaMappedVariable
	hasSource         bool
	neighbors         []string
	mask              uint8
	hasFamilyEvidence bool
}

const (
	figmaNumberKind uint8 = 1 << iota
	figmaDimensionKind
	figmaDurationKind
	figmaWeightKind
	figmaColorKind
	figmaFamilyKind
	figmaAllKinds = (1 << iota) - 1
)

func figmaTypeMask(name string) uint8 {
	switch name {
	case "number":
		return figmaNumberKind
	case "dimension":
		return figmaDimensionKind
	case "duration":
		return figmaDurationKind
	case "fontWeight":
		return figmaWeightKind
	case "color":
		return figmaColorKind
	case "fontFamily":
		return figmaFamilyKind
	}
	return 0
}
func figmaNativeMask(name string) uint8 {
	switch name {
	case "number":
		return figmaNumberKind | figmaDimensionKind | figmaDurationKind | figmaWeightKind
	case "string":
		return figmaFamilyKind
	case "fontWeight":
		return 0
	default:
		return figmaTypeMask(name)
	}
}

// selectFigmaType receives a nonzero intersection of supported kind bits.
// Its lowest bit is number for an unconstrained FLOAT, otherwise the sole
// compatible canonical type. Zero intersections are rejected by the caller.
func selectFigmaType(mask uint8) string {
	return [...]string{"number", "dimension", "duration", "fontWeight", "color", "fontFamily"}[bits.TrailingZeros8(mask)]
}
func isFigmaUnitValid(typ, unit string) bool {
	return unit == "" || typ == "dimension" && (unit == "px" || unit == "rem") || typ == "duration" && (unit == "ms" || unit == "s")
}

// normalizeFigmaMapping unifies types across aliases, then converts records.
// It deliberately does not impose a global alias order: contextual graph
// proof follows later, before any source-file edits can be offered.
func normalizeFigmaMapping(existing *tokens.Set, mapping *figmaMapping, options figmaNormalizationOptions) ([]figmaNormalizedRecord, error) {
	fail := func(record figmaMappedVariable, problem string, cause error) ([]figmaNormalizedRecord, error) {
		return nil, &FigmaError{File: record.File, Token: record.Source.Name, Problem: problem, Cause: cause}
	}
	if mapping == nil || len(mapping.Records) == 0 {
		return fail(figmaMappedVariable{}, "normalization needs mapped variables", nil)
	}
	known := map[string]*tokens.Token{}
	if existing != nil {
		known = existing.Tokens
	}
	nodes := map[string]*figmaTypeNode{}
	var order []string
	add := func(name string, source figmaMappedVariable) *figmaTypeNode {
		if node := nodes[name]; node != nil {
			return node
		}
		node := &figmaTypeNode{source: source, mask: figmaAllKinds}
		nodes[name] = node
		order = append(order, name)
		return node
	}
	for _, record := range mapping.Records {
		node := add(record.Token, record)
		mask := figmaNativeMask(record.Source.Type)
		if mask == 0 {
			return fail(record, "unsupported native type "+record.Source.Type+"; select a supported variable type", nil)
		}
		node.mask &= mask
		node.hasSource = true
		node.hasFamilyEvidence = node.hasFamilyEvidence || record.Source.Type == "fontFamily" || slices.Contains(record.Source.Metadata.Scopes, "FONT_FAMILY")
		if record.Alias != "" {
			target := add(record.Alias, record)
			node.neighbors = append(node.neighbors, record.Alias)
			target.neighbors = append(target.neighbors, record.Token)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(options.Types)) {
		if nodes[name] == nil || !nodes[name].hasSource {
			return fail(figmaMappedVariable{}, "unknown type mapping "+name+"; select a token in the mapped import", nil)
		}
	}
	for _, name := range order {
		node := nodes[name]
		choice := options.Types[name]
		if !node.hasSource && known[name] == nil {
			return fail(node.source, "alias target "+name+" is missing; include its variables or existing token", nil)
		}
		if token := known[name]; token != nil {
			if choice.Type != "" && choice.Type != token.Type {
				return fail(node.source, "existing token "+name+" must retain type "+token.Type+"; remove its conflicting type choice", nil)
			}
			node.mask &= figmaTypeMask(token.Type)
			node.hasFamilyEvidence = node.hasFamilyEvidence || token.Type == "fontFamily"
		}
		if choice.Type != "" {
			mask := figmaTypeMask(choice.Type)
			if mask == 0 {
				return fail(node.source, "unsupported canonical type "+choice.Type+"; correct the type mapping", nil)
			}
			node.mask &= mask
			node.hasFamilyEvidence = node.hasFamilyEvidence || choice.Type == "fontFamily"
		}
	}
	selected := map[string]string{}
	seen := map[string]bool{}
	for _, root := range order {
		if seen[root] {
			continue
		}
		component := []string{root}
		seen[root] = true
		mask := uint8(figmaAllKinds)
		hasFamilyEvidence := false
		for index := 0; index < len(component); index++ {
			name := component[index]
			node := nodes[name]
			mask &= node.mask
			if mask == 0 {
				return fail(node.source, "type constraints for "+root+" conflict with "+name+"; correct the type or alias mapping", nil)
			}
			hasFamilyEvidence = hasFamilyEvidence || node.hasFamilyEvidence
			for _, neighbor := range node.neighbors {
				if !seen[neighbor] {
					seen[neighbor] = true
					component = append(component, neighbor)
				}
			}
		}
		typ := selectFigmaType(mask)
		if typ == "fontFamily" && !hasFamilyEvidence {
			return fail(nodes[root].source, "native string needs an explicit fontFamily type choice or FONT_FAMILY scope; review its meaning", nil)
		}
		for _, name := range component {
			selected[name] = typ
		}
	}
	var result []figmaNormalizedRecord
	for _, record := range mapping.Records {
		typ := selected[record.Token]
		choice := options.Types[record.Token]
		if !isFigmaUnitValid(typ, choice.Unit) {
			return fail(record, "unit choice for "+record.Token+" is incompatible with "+typ+"; correct the unit mapping", nil)
		}
		unit := choice.Unit
		token := known[record.Token]
		hasUnits := typ == "dimension" || typ == "duration"
		if hasUnits {
			if token != nil {
				value, err := existing.Resolve(record.Token, record.Context.Context())
				if err != nil {
					return fail(record, "cannot obtain existing units for "+record.Token+"; fix the project alias graph", err)
				}
				switch literal := value.Lit.(type) {
				case tokens.Dim:
					unit = literal.Unit
				case tokens.Duration:
					unit = literal.Unit
				default:
					return fail(record, "existing token "+record.Token+" has no compatible unit; fix its value", nil)
				}
				if !isFigmaUnitValid(typ, unit) || unit == "" {
					return fail(record, "existing token "+record.Token+" has an invalid unit; fix its value", nil)
				}
				if choice.Unit != "" && choice.Unit != unit {
					return fail(record, "existing token "+record.Token+" must retain unit "+unit+"; remove its conflicting unit choice", nil)
				}
			} else if unit == "" {
				if typ == "dimension" {
					unit = "px"
				} else {
					unit = "ms"
				}
			}
		}
		value, err := normalizeFigmaScalar(record, typ, unit, options.RemBase)
		if err != nil {
			return nil, err
		}
		result = append(result, figmaNormalizedRecord{figmaMappedVariable: record, Type: typ, Value: value,
			IsTypeInferred: token == nil && choice.Type == "" && (record.Source.Type != typ || typ == "number"),
			IsUnitInferred: token == nil && hasUnits && choice.Unit == "" && record.Alias == ""})
	}
	return result, nil
}
