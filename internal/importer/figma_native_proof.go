// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"encoding/json"
	"math"
	"strconv"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/tokens"
)

// sameFigmaNativeValue reads raw native values in fixed comparison units.
// Comparing the planner's canonical values would allow a lossy unit conversion
// to validate itself. Quantization is allowed only for preserved definitions,
// in the observed direction exported value -> native value.
func sameFigmaNativeValue(incoming, exported figmaMappedVariable, typ string, remBase float64, isUnchanged bool) (bool, error) {
	unit := ""
	switch typ {
	case "dimension":
		unit = "px"
	case "duration":
		unit = "ms"
	}
	source, err := normalizeFigmaScalar(incoming, typ, unit, remBase)
	if err != nil {
		return false, err
	}
	projected, err := normalizeFigmaScalar(exported, typ, unit, remBase)
	if err != nil {
		return false, err
	}
	if source.Alias != "" || projected.Alias != "" {
		return source.Alias == projected.Alias, nil
	}
	switch expected := projected.Lit.(type) {
	case float64:
		return sameFigmaNumber(expected, source.Lit.(float64), isUnchanged), nil
	case tokens.Dim:
		return sameFigmaNumber(expected.V, source.Lit.(tokens.Dim).V, isUnchanged), nil
	case tokens.Duration:
		actual := source.Lit.(tokens.Duration).V
		return sameFigmaNumber(expected.V, actual, false) || isUnchanged && expected.V >= 0 && sameFigmaNumber(math.Round(expected.V), actual, false), nil
	case color.OKLCH:
		actual := source.Lit.(color.OKLCH)
		red, green, blue := rawFigmaSRGB(exported.Source.Value, expected)
		sourceRed, sourceGreen, sourceBlue := rawFigmaSRGB(incoming.Source.Value, actual)
		return math.Abs(red-sourceRed) <= 0.5/255+figmaNumericNoise && math.Abs(green-sourceGreen) <= 0.5/255+figmaNumericNoise && math.Abs(blue-sourceBlue) <= 0.5/255+figmaNumericNoise && math.Abs(rawFigmaAlpha(exported.Source.Value, expected.Alpha)-rawFigmaAlpha(incoming.Source.Value, actual.Alpha)) <= 0.001+figmaNumericNoise, nil
	default:
		return tokens.SameValue(projected, source), nil
	}
}

// Native sRGB values must not take an avoidable RGB→OKLCH→RGB round trip
// before an inclusive tolerance check. Other supported spaces use gamut mapping.
func rawFigmaSRGB(data json.RawMessage, parsed color.OKLCH) (float64, float64, float64) {
	var object map[string]any
	if err := json.Unmarshal(data, &object); err == nil && object["colorSpace"] == "srgb" {
		if components, ok := object["components"].([]any); ok && len(components) == 3 {
			red, rOK := components[0].(float64)
			green, gOK := components[1].(float64)
			blue, bOK := components[2].(float64)
			if rOK && gOK && bOK {
				return red, green, blue
			}
		}
		if hex, ok := object["hex"].(string); ok && len(hex) > 0 && hex[0] == '#' {
			// Short hex must retain exact channels at inclusive boundaries too.
			if len(hex) == 4 || len(hex) == 5 {
				hex = "#" + hex[1:2] + hex[1:2] + hex[2:3] + hex[2:3] + hex[3:4] + hex[3:4]
			}
			if len(hex) == 7 || len(hex) == 9 {
				if channels, err := strconv.ParseUint(hex[1:7], 16, 24); err == nil {
					return float64(channels>>16) / 255, float64(channels>>8&255) / 255, float64(channels&255) / 255
				}
			}
		}
	}
	return parsed.ToSRGB(color.CSSColor4)
}

// Raw alpha must survive canonical color rounding. These records have already
// passed ParseColor; explicit alpha wins, and hex alpha applies only to sRGB
// without components, matching the validated source's semantics.
func rawFigmaAlpha(data json.RawMessage, parsed float64) float64 {
	var object map[string]any
	if err := json.Unmarshal(data, &object); err != nil {
		return parsed
	}
	if value, present := object["alpha"]; present {
		if alpha, ok := value.(float64); ok {
			return alpha
		}
		return parsed
	}
	if object["colorSpace"] == "srgb" {
		if _, hasComponents := object["components"]; !hasComponents {
			if hex, ok := object["hex"].(string); ok {
				digits := ""
				if len(hex) == 9 {
					digits = hex[7:9]
				}
				if len(hex) == 5 {
					digits = hex[4:5] + hex[4:5]
				}
				if digits != "" {
					if alpha, err := strconv.ParseUint(digits, 16, 8); err == nil {
						return float64(alpha) / 255
					}
				}
			}
		}
	}
	return parsed
}
