// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"math"
	"strings"

	"github.com/c65llc/airframe/internal/ojson"
	"github.com/c65llc/airframe/internal/tokens"
)

// normalizeFigmaScalar converts a source value after the planner selects
// its canonical type/unit. It does not replace authored values or prove
// contextual aliases; those decisions need the whole proposed project.
func normalizeFigmaScalar(record figmaMappedVariable, targetType, targetUnit string, remBase float64) (*tokens.Value, error) {
	fail := func(problem string, cause error) (*tokens.Value, error) {
		return nil, &FigmaError{File: record.File, Token: record.Source.Name, Problem: problem, Cause: cause}
	}
	isCompatible := false
	switch targetType {
	case "color":
		isCompatible = record.Source.Type == "color"
	case "number", "fontWeight":
		isCompatible = record.Source.Type == "number"
	case "dimension", "duration":
		isCompatible = record.Source.Type == "number" || record.Source.Type == targetType
	case "fontFamily":
		isCompatible = record.Source.Type == "string" || record.Source.Type == "fontFamily"
	default:
		return fail("unsupported canonical type "+targetType+"; select a supported token type", nil)
	}
	if !isCompatible {
		return fail("source type "+record.Source.Type+" cannot become "+targetType+"; correct the type mapping", nil)
	}
	if record.Alias != "" {
		return &tokens.Value{Alias: record.Alias}, nil
	}
	if targetType == "color" {
		value, err := tokens.ParseColor(record.Source.Value)
		if err != nil {
			return fail("invalid color value; correct its channels and alpha", err)
		}
		return &tokens.Value{Lit: value}, nil
	}
	node, err := ojson.Parse(record.Source.Value)
	if err != nil {
		return fail("cannot parse variable value", err)
	}
	if targetType == "fontFamily" {
		var families []string
		switch node.Kind {
		case ojson.String:
			families = []string{node.Str}
		case ojson.Array:
			if record.Source.Type == "string" {
				return fail("native string requires a single font family name", nil)
			}
			for _, item := range node.Items {
				if item.Kind != ojson.String {
					return fail("fontFamily requires a name or list of names", nil)
				}
				families = append(families, item.Str)
			}
		default:
			return fail("fontFamily requires a name or list of names", nil)
		}
		if len(families) == 0 {
			return fail("fontFamily requires at least one nonempty name", nil)
		}
		for _, family := range families {
			if strings.TrimSpace(family) == "" {
				return fail("fontFamily names must not be empty", nil)
			}
		}
		return &tokens.Value{Lit: families}, nil
	}
	sourceUnit := ""
	if targetType == "dimension" || targetType == "duration" {
		if targetType == "dimension" {
			sourceUnit = "px"
		} else {
			sourceUnit = "s"
		}
		if record.Source.Type != "number" {
			if node.Kind != ojson.Object || len(node.Keys) != 2 || node.Fields["value"] == nil || node.Fields["unit"] == nil || node.Fields["unit"].Kind != ojson.String {
				return fail(targetType+" requires an object with numeric value and named unit", nil)
			}
			sourceUnit = node.Fields["unit"].Str
			node = node.Fields["value"]
		}
	}
	if node.Kind != ojson.Number {
		return fail(targetType+" requires a numeric value", nil)
	}
	value := node.Num
	switch targetType {
	case "fontWeight":
		if value < 1 || value > 1000 {
			return fail("fontWeight must be between 1 and 1000", nil)
		}
	case "dimension":
		if (sourceUnit != "px" && sourceUnit != "rem") || (targetUnit != "px" && targetUnit != "rem") {
			return fail("dimension units must be px or rem; correct the unit mapping", nil)
		}
		if sourceUnit != targetUnit && (sourceUnit == "rem" || targetUnit == "rem") {
			if remBase <= 0 || math.IsNaN(remBase) || math.IsInf(remBase, 0) {
				return fail("rem conversion needs a finite positive remBase", nil)
			}
		}
		if sourceUnit != targetUnit {
			if sourceUnit == "rem" {
				value *= remBase
			} else {
				value /= remBase
			}
		}
	case "duration":
		if (sourceUnit != "ms" && sourceUnit != "s") || (targetUnit != "ms" && targetUnit != "s") {
			return fail("duration units must be ms or s; correct the unit mapping", nil)
		}
		if sourceUnit != targetUnit {
			if sourceUnit == "ms" {
				value /= 1000
			} else {
				value *= 1000
			}
		}
	}
	if node.Num != 0 && value == 0 {
		return fail("converted value underflows to zero; use a representable canonical unit", nil)
	}
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return fail("converted value exceeds the finite numeric range; correct the value or unit mapping", nil)
	}
	switch targetType {
	case "dimension":
		return &tokens.Value{Lit: tokens.Dim{V: value, Unit: targetUnit}}, nil
	case "duration":
		return &tokens.Value{Lit: tokens.Duration{V: value, Unit: targetUnit}}, nil
	default:
		return &tokens.Value{Lit: value}, nil
	}
}
