// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package lint

import (
	"math"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

// ContrastRepair is a colour that passes: the foreground with one OKLCH
// channel changed, its chroma, hue and alpha as resolved, or, where no
// lightness passes (it is too translucent), the colour of Alias.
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
	// Alias is the token to alias instead, for a foreground whose tier
	// reads other tokens: a literal there would be a finding of its own.
	Alias *ContrastAlias `json:"alias,omitempty"`
}

// ContrastAlias is a token the foreground's tier may read whose colour passes.
type ContrastAlias struct {
	Token string `json:"token"`
	// Path is the DTCG path an alias names it by, dotted.
	Path      string  `json:"path"`
	Ratio     float64 `json:"ratio"`
	RatioText string  `json:"ratioText"`
}

// nearestPassingAlias is the colour closest to foreground's among the tokens
// fg may alias that reach minimum on background in context, or nil. A
// semantic token is offered primitives alone, so no alias can come back to it.
func nearestPassingAlias(p *project.Project, c *Context, fg *tokens.Token, foreground color.OKLCH, background color.RGB, minimum float64, context config.Context) *ContrastAlias {
	want := ""
	switch fg.Tier {
	case tierSemantic:
		want = tierPrimitive
	case tierComponent:
		want = tierSemantic
	default:
		return nil
	}
	var nearest *ContrastAlias
	closest := math.Inf(1)
	eachToken(p, func(t *tokens.Token) {
		if t.Type != "color" || t.Tier != want || t.Retired {
			return
		}
		candidate, ok := asColor(c.resolve(p, t.Name, context))
		if !ok {
			return
		}
		ratio := color.ContrastOn(candidate, background)
		if distance := color.DeltaE(foreground, candidate); ratio >= minimum && distance < closest {
			closest = distance
			nearest = &ContrastAlias{Token: t.Name, Path: strings.Join(t.Path, "."), Ratio: ratio, RatioText: RatioText(ratio)}
		}
	})
	return nearest
}

// readsOf is every token the colours of names come from in context, those
// they alias or derive from included, in the order they are met.
func readsOf(p *project.Project, names []string, context config.Context) []string {
	out := []string{}
	for _, name := range names {
		for name != "" && !slices.Contains(out, name) {
			out = append(out, name)
			value, _ := p.Tokens.ValueFor(name, context)
			if value == nil {
				break
			}
			name = value.Alias
		}
	}
	return out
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

// contrastRepair is the repair of foreground, the colour of fg in context,
// or nil when neither a lightness nor a token fg may alias passes.
func contrastRepair(p *project.Project, c *Context, fg *tokens.Token, foreground color.OKLCH, background color.RGB, minimum float64, context config.Context) *ContrastRepair {
	repair := nearestPassingLightness(foreground, background, minimum)
	alias := nearestPassingAlias(p, c, fg, foreground, background, minimum, context)
	if repair == nil {
		if alias == nil {
			return nil
		}
		own, _ := asColor(c.resolve(p, alias.Token, context))
		repair = &ContrastRepair{Lightness: own.L, Chroma: own.C, Hue: own.H, Alpha: own.Alpha, Ratio: alias.Ratio, RatioText: alias.RatioText}
	}
	repair.Alias = alias
	repair.setContext(p, fg.Name, context)
	return repair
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
