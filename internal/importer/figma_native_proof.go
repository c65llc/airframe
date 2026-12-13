// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"math"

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
		red, green, blue := expected.ToSRGB(color.CSSColor4)
		sourceRed, sourceGreen, sourceBlue := actual.ToSRGB(color.CSSColor4)
		return math.Abs(red-sourceRed) <= 0.5/255 && math.Abs(green-sourceGreen) <= 0.5/255 && math.Abs(blue-sourceBlue) <= 0.5/255 && math.Abs(expected.Alpha-actual.Alpha) <= 0.001, nil
	default:
		return tokens.SameValue(projected, source), nil
	}
}
