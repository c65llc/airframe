// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/c65llc/airframe/internal/cssvalue"
	"github.com/c65llc/airframe/internal/emit"
)

var studioMathReferences = regexp.MustCompile(`\{[^{}]+\}`)
var studioMathNames = regexp.MustCompile(`[A-Za-z_][A-Za-z_0-9]*`)

var studioTypes = map[string]string{
	"color": "color", "dimension": "dimension", "spacing": "dimension", "sizing": "dimension", "borderRadius": "dimension", "borderWidth": "dimension", "fontSizes": "dimension", "fontSize": "dimension", "letterSpacing": "dimension",
	"number": "number", "opacity": "number", "alpha": "number", "lineHeights": "number", "lineHeight": "number",
	"fontFamilies": "fontFamily", "fontFamily": "fontFamily", "fontWeights": "fontWeight", "fontWeight": "fontWeight",
	"typography": "typography", "border": "border", "boxShadow": "shadow", "shadow": "shadow", "duration": "duration", "cubicBezier": "cubicBezier", "strokeStyle": "strokeStyle",
}

func normalizeStudioToken(t studioToken) (map[string]any, error) {
	typ, ok := studioTypes[t.Type]
	if !ok {
		return nil, fmt.Errorf("unsupported token type %q", t.Type)
	}
	for _, value := range t.Extensions {
		if ext, ok := value.(map[string]any); ok && ext["modify"] != nil {
			return nil, fmt.Errorf("color modifiers need evaluation; export resolved colors before importing")
		}
	}
	value, err := normalizeStudioValue(typ, t.Type, t.Value)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"$type": typ, "$value": value}
	if t.Description != "" {
		out["$description"] = t.Description
	}
	return out, nil
}

func studioWholeReference(value any) (string, bool) {
	text, ok := value.(string)
	text = strings.TrimSpace(text)
	return text, ok && strings.HasPrefix(text, "{") && strings.HasSuffix(text, "}") && strings.Count(text, "{") == 1
}

func normalizeStudioValue(typ, sourceType string, value any) (any, error) {
	if reference, ok := studioWholeReference(value); ok {
		return reference, nil
	}
	if text, ok := value.(string); ok && slices.Contains([]string{"number", "dimension", "duration"}, typ) && strings.ContainsAny(text, "{}") {
		references := studioMathReferences.FindAllString(text, -1)
		if len(references) == 0 {
			return nil, fmt.Errorf("arithmetic needs a complete source reference; use {token.path} * 2")
		}
		source := references[0]
		for _, reference := range references {
			if reference != source {
				return nil, fmt.Errorf("arithmetic has multiple sources; export a resolved value or split it into single-source recipes")
			}
		}
		for _, name := range studioMathNames.FindAllString(strings.ReplaceAll(text, source, "0"), -1) {
			if !slices.Contains([]string{"min", "max", "clamp", "calc"}, name) {
				return nil, fmt.Errorf("unsupported arithmetic name %q; reference a token with {token.path} or export a resolved value", name)
			}
		}
		expression := strings.ReplaceAll(text, source, "value")
		if strings.ContainsAny(expression, "{}") {
			return nil, fmt.Errorf("arithmetic has an incomplete reference; fix its braces and retry")
		}
		return map[string]any{"from": source, "expression": expression}, nil
	}
	switch typ {
	case "color":
		if s, ok := value.(string); ok {
			parsed, v, _, err := cssvalue.Parse("color", s)
			if err != nil || parsed != "color" {
				return nil, fmt.Errorf("unsupported color %q", s)
			}
			return emit.DTCGValue(roundColors(v.Lit)), nil
		}
		return value, nil
	case "dimension", "duration":
		if _, ok := value.(map[string]any); ok {
			return value, nil
		}
		s := fmt.Sprint(value)
		if n, err := strconv.ParseFloat(s, 64); err == nil && !math.IsNaN(n) && !math.IsInf(n, 0) {
			unit := "px"
			if typ == "duration" {
				unit = "ms"
			}
			return map[string]any{"value": n, "unit": unit}, nil
		}
		parsed, v, _, err := cssvalue.Parse("dimension", s)
		if err != nil || parsed != typ {
			return nil, fmt.Errorf("unsupported %s value %q; use a single px/rem dimension or reference", typ, s)
		}
		return emit.DTCGValue(roundColors(v.Lit)), nil
	case "number":
		if n, ok := value.(float64); ok {
			return n, nil
		}
		s, ok := value.(string)
		if !ok {
			return nil, fmt.Errorf("number must be numeric")
		}
		divisor := float64(1)
		if strings.HasSuffix(s, "%") && (sourceType == "opacity" || sourceType == "alpha" || sourceType == "lineHeight" || sourceType == "lineHeights") {
			s = strings.TrimSuffix(s, "%")
			divisor = 100
		}
		n, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return nil, fmt.Errorf("unsupported numeric value %q", value)
		}
		return n / divisor, nil
	case "fontFamily":
		// Penpot serializes a whole-family alias as a one-element array,
		// while literal families also use arrays. Preserve reference semantics
		// without guessing how an alias list mixed with fallback names expands.
		if families, ok := value.([]any); ok {
			for _, family := range families {
				if reference, ok := studioWholeReference(family); ok {
					if len(families) != 1 {
						return nil, fmt.Errorf("font family references mixed with fallback names need a resolved family list")
					}
					return reference, nil
				}
			}
		}
		if s, ok := value.(string); ok {
			parsed, v, _, err := cssvalue.Parse("font-family", s)
			if err != nil || parsed != "fontFamily" {
				return nil, fmt.Errorf("unsupported font family %q", s)
			}
			return v.Lit, nil
		}
		return value, nil
	case "fontWeight":
		if s, ok := value.(string); ok {
			if n, err := strconv.ParseFloat(s, 64); err == nil && !math.IsNaN(n) && !math.IsInf(n, 0) {
				return n, nil
			}
		}
		return value, nil
	case "typography", "border":
		fields := map[string]string{"color": "color", "width": "dimension", "style": "strokeStyle"}
		if typ == "typography" {
			fields = map[string]string{"fontFamily": "fontFamily", "fontSize": "dimension", "fontWeight": "fontWeight", "letterSpacing": "dimension", "lineHeight": "number"}
		}
		obj, ok := value.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%s must be an object or reference", typ)
		}
		out := map[string]any{}
		for _, key := range slices.Sorted(maps.Keys(obj)) {
			if _, ok := fields[key]; !ok {
				return nil, fmt.Errorf("unsupported %s property %s", typ, key)
			}
		}
		for _, key := range slices.Sorted(maps.Keys(fields)) {
			partType := fields[key]
			v, exists := obj[key]
			if !exists {
				return nil, fmt.Errorf("%s is missing required property %s", typ, key)
			}
			converted, err := normalizeStudioValue(partType, key, v)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", key, err)
			}
			out[key] = converted
		}
		return out, nil
	case "shadow":
		layers, ok := value.([]any)
		if !ok {
			layers = []any{value}
		}
		if len(layers) == 0 {
			return nil, fmt.Errorf("shadow must have a layer")
		}
		out := make([]any, 0, len(layers))
		for i, layer := range layers {
			obj, ok := layer.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("shadow layer %d must be an object", i)
			}
			known := map[string]bool{"x": true, "y": true, "offsetX": true, "offsetY": true, "blur": true, "spread": true, "color": true, "inset": true, "type": true}
			for _, key := range slices.Sorted(maps.Keys(obj)) {
				if !known[key] {
					return nil, fmt.Errorf("unsupported shadow property %s", key)
				}
			}
			converted := map[string]any{}
			for _, key := range []string{"color", "offsetX", "offsetY", "blur", "spread"} {
				v, has := obj[key]
				if !has {
					if key == "offsetX" {
						v, has = obj["x"]
					} else if key == "offsetY" {
						v, has = obj["y"]
					}
				}
				partType := "dimension"
				if key == "color" {
					partType = "color"
					if !has {
						return nil, fmt.Errorf("shadow layer %d needs color", i)
					}
				} else if !has {
					v = float64(0)
				}
				part, err := normalizeStudioValue(partType, key, v)
				if err != nil {
					return nil, fmt.Errorf("shadow %s: %w", key, err)
				}
				converted[key] = part
			}
			inset := false
			if v, has := obj["inset"]; has {
				switch v {
				case true, "true":
					inset = true
				case false, "false":
				default:
					return nil, fmt.Errorf("shadow inset must be true or false")
				}
			}
			if kind, has := obj["type"]; has {
				switch kind {
				case "innerShadow":
					if _, explicit := obj["inset"]; explicit && !inset {
						return nil, fmt.Errorf("shadow type and inset disagree")
					}
					inset = true
				case "dropShadow":
					if inset {
						return nil, fmt.Errorf("shadow type and inset disagree")
					}
				default:
					return nil, fmt.Errorf("unsupported shadow type %v", kind)
				}
			}
			if inset {
				converted["inset"] = true
			}
			out = append(out, converted)
		}
		return out, nil
	default:
		return value, nil
	}
}
