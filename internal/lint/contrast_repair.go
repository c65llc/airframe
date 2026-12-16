// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package lint

import (
	"math"
	"slices"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
)

// ContrastRepair changes one OKLCH channel and leaves its chroma, hue and alpha as resolved.
type ContrastRepair struct {
	// AliasChain is resolved in the measured context, including mode-dependent intermediate aliases.
	AliasChain []string `json:"aliasChain"`
	// Target is the editable literal reached by a plain alias chain, if any.
	Target    string  `json:"target,omitempty"`
	Lightness float64 `json:"lightness"`
	Chroma    float64 `json:"chroma"`
	Hue       float64 `json:"hue"`
	Alpha     float64 `json:"alpha"`
	Ratio     float64 `json:"ratio"`
	RatioText string  `json:"ratioText"`
	ModeKey   string  `json:"modeKey"`
}

// nearestPassingLightness tests the editor's lightness increments in order of
// distance. Testing both directions handles the two sides of the contrast
// curve and keeps gamut mapping and translucent foregrounds in the calculation.
func nearestPassingLightness(foreground color.OKLCH, background color.RGB, minimum float64) *ContrastRepair {
	const increments = 1000
	current := foreground.L * increments
	lower := int(math.Floor(current))
	upper := lower + 1
	for lower >= 0 || upper <= increments {
		next := upper
		if upper > increments || (lower >= 0 && current-float64(lower) <= float64(upper)-current) {
			next = lower
			lower--
		} else {
			upper++
		}
		foreground.L = float64(next) / increments
		ratio := color.ContrastOn(foreground, background)
		if ratio >= minimum {
			return &ContrastRepair{
				Lightness: foreground.L, Chroma: foreground.C, Hue: foreground.H, Alpha: foreground.Alpha,
				Ratio: ratio, RatioText: RatioText(ratio),
			}
		}
	}
	return nil
}

// setContext records the authored mode key and follows this context's aliases.
// A calculated value or an inherited final target has no direct-edit choice.
func (repair *ContrastRepair) setContext(p *project.Project, fg string, context config.Context) {
	authored := config.Context{}
	for _, axis := range p.Config.Axes {
		if value, ok := context[axis.Name]; ok && (value != axis.Base || axis.AllowsBaseConstraint()) {
			authored[axis.Name] = value
		}
	}
	repair.ModeKey = fullKey(authored)
	isPlainAlias := true
	for name := fg; name != "" && !slices.Contains(repair.AliasChain, name); {
		repair.AliasChain = append(repair.AliasChain, name)
		value, _ := p.Tokens.ValueFor(name, context)
		if value == nil {
			return
		}
		isPlainAlias = isPlainAlias && value.Derive == nil && value.Calculate == nil
		if value.Alias == "" && name != fg && isPlainAlias && p.LayerName(p.Tokens.Tokens[name]) == "" {
			repair.Target = name
		}
		name = value.Alias
	}
}
