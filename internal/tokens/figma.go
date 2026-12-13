// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package tokens

import (
	"slices"

	"github.com/c65llc/airframe/internal/ojson"
)

// The source uses canonical Figma API scope names, independent of the
// native file spellings. FLOAT, COLOR and STRING have different pickers.
var figmaFloatScopes = []string{"ALL_SCOPES", "TEXT_CONTENT", "CORNER_RADIUS", "WIDTH_HEIGHT", "GAP", "OPACITY", "COLOR_OPACITY", "STROKE_FLOAT", "EFFECT_FLOAT", "FONT_WEIGHT", "FONT_SIZE", "LINE_HEIGHT", "LETTER_SPACING", "PARAGRAPH_SPACING", "PARAGRAPH_INDENT", "FONT_VARIATIONS"}
var figmaColorScopes = []string{"ALL_SCOPES", "ALL_FILLS", "FRAME_FILL", "SHAPE_FILL", "TEXT_FILL", "STROKE_COLOR", "EFFECT_COLOR"}
var figmaStringScopes = []string{"ALL_SCOPES", "TEXT_CONTENT", "FONT_FAMILY", "FONT_STYLE"}

func (p *parser) readFigmaScopes(file, at, typ string, node *ojson.Node) []string {
	for _, key := range node.Keys {
		if key != "scopes" {
			p.invalid(file, at+"."+key, node.Fields[key].Line, "unknown Figma key %q; use scopes", key)
		}
	}
	scopes, ok := node.Fields["scopes"]
	if !ok {
		return nil
	}
	if scopes.Kind != ojson.Array {
		p.invalid(file, at+".scopes", scopes.Line, "figma.scopes must be an array of scope names; use [] or remove scopes to infer them")
		return nil
	}
	allowed := []string{}
	switch typ {
	case "color":
		allowed = figmaColorScopes
	case "dimension", "number", "duration", "fontWeight":
		allowed = figmaFloatScopes
	case "fontFamily":
		allowed = figmaStringScopes
	}
	result := []string{}
	for _, scope := range scopes.Items {
		if scope.Kind != ojson.String || !slices.Contains(allowed, scope.Str) {
			p.invalid(file, at+".scopes", scope.Line, "scope %q is not supported for %s; use a Figma API scope for this variable type", scope.Str, typ)
			continue
		}
		if slices.Contains(result, scope.Str) {
			p.invalid(file, at+".scopes", scope.Line, "duplicate scope %q; list each scope once", scope.Str)
			continue
		}
		result = append(result, scope.Str)
	}
	if slices.Contains(result, "ALL_SCOPES") && len(result) > 1 {
		p.invalid(file, at+".scopes", scopes.Line, "ALL_SCOPES must appear alone; remove the other scopes")
	}
	if slices.Contains(result, "ALL_FILLS") {
		for _, fill := range []string{"FRAME_FILL", "SHAPE_FILL", "TEXT_FILL"} {
			if slices.Contains(result, fill) {
				p.invalid(file, at+".scopes", scopes.Line, "ALL_FILLS already includes %s; remove the redundant fill scope", fill)
			}
		}
	}
	return result
}
