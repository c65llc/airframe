// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

// FigmaStyleSnapshot is the observed native style portion of a plugin pull.
// Raw records retain identity and style properties in the reviewed input hash.
type FigmaStyleSnapshot struct {
	Effects, Text []json.RawMessage
}

// FigmaStyleProof records the represented native styles proved equivalent.
// Unobserved canonical styles retain their existing declarations.
type FigmaStyleProof struct {
	Effects, Text, Unobserved int
}

type figmaStyleTarget struct {
	name, kind string
	context    config.Context
}

// CheckFigmaStyles compares every observed local native style with the
// corresponding neutral contract projection, without rewriting aliases,
// source units or other authored declarations for an equivalent style.
func CheckFigmaStyles(p *project.Project, snapshot *FigmaStyleSnapshot) (*FigmaStyleProof, error) {
	if snapshot == nil || len(snapshot.Effects)+len(snapshot.Text) == 0 {
		return nil, nil
	}
	targets, err := figmaStyleTargets(p)
	if err != nil {
		return nil, err
	}
	proof := &FigmaStyleProof{}
	seen := map[string]bool{}
	ids := map[string]bool{}
	for _, group := range []struct {
		kind     string
		observed []json.RawMessage
	}{{"EFFECT", snapshot.Effects}, {"TEXT", snapshot.Text}} {
		for _, raw := range group.observed {
			var header struct {
				ID, Name, Type string
				BoundVariables map[string]json.RawMessage
			}
			if err := json.Unmarshal(raw, &header); err != nil {
				return nil, styleProblem("", "cannot decode observed style", err)
			}
			target, ok := targets[header.Name]
			if !ok || target.kind != group.kind || header.Type != group.kind || header.ID == "" || ids[header.ID] || seen[header.Name] {
				return nil, styleProblem(header.Name, "unknown, duplicate or mismatched canonical style identity", nil)
			}
			if len(header.BoundVariables) != 0 {
				return nil, styleProblem(header.Name, "native style has variable bindings without a canonical style mapping", nil)
			}
			seen[header.Name] = true
			ids[header.ID] = true
			value, err := p.Tokens.ResolveDeclared(target.name, target.context)
			if err != nil {
				return nil, styleProblem(header.Name, "cannot resolve canonical style", err)
			}
			switch group.kind {
			case "EFFECT":
				if err := compareFigmaEffects(raw, value); err != nil {
					return nil, styleProblem(header.Name, err.Error(), nil)
				}
				proof.Effects++
			case "TEXT":
				if err := compareFigmaText(raw, value); err != nil {
					return nil, styleProblem(header.Name, err.Error(), nil)
				}
				proof.Text++
			}
		}
	}
	proof.Unobserved = len(targets) - len(seen)
	return proof, nil
}

func styleProblem(name, problem string, cause error) error {
	return &FigmaError{Token: name, Problem: problem, Cause: cause, NextStep: "review the native style and canonical token, then preview a matching export"}
}

func figmaStyleTargets(p *project.Project) (map[string]figmaStyleTarget, error) {
	// The neutral JSON emitter is the source of truth for alias-reachable
	// mode selectors, including compatible unions and deferred axes.
	outputs, err := emit.JSON(p, config.Platform{Name: "figma-style-proof"})
	if err != nil {
		return nil, styleProblem("", "cannot enumerate neutral style modes", err)
	}
	var contract struct {
		Tokens map[string]struct {
			Type  string
			Modes map[string]json.RawMessage
		}
	}
	for _, data := range outputs {
		if err := json.Unmarshal(data, &contract); err != nil {
			return nil, styleProblem("", "cannot read neutral style modes", err)
		}
	}
	result := map[string]figmaStyleTarget{}
	for _, name := range slices.Sorted(maps.Keys(contract.Tokens)) {
		token := contract.Tokens[name]
		kind := ""
		switch token.Type {
		case "shadow":
			kind = "EFFECT"
		case "typography":
			kind = "TEXT"
		default:
			continue
		}
		axisSet := map[string]bool{}
		for key := range token.Modes {
			parsed, err := p.Config.ParseModeKey(key)
			if err != nil {
				return nil, styleProblem(name, "invalid neutral style selector", err)
			}
			for axis := range parsed.Context() {
				axisSet[axis] = true
			}
		}
		axes := slices.Sorted(maps.Keys(axisSet))
		count := 1
		for _, axis := range p.Config.Axes {
			if !axisSet[axis.Name] {
				continue
			}
			if len(axis.Values) == 0 || count > 4096/len(axis.Values) {
				return nil, styleProblem(name, "style exceeds 4,096 mode combinations", nil)
			}
			count *= len(axis.Values)
		}
		if count > 100000-len(result) {
			return nil, styleProblem(name, "style inventory exceeds 100,000 records", nil)
		}
		for _, full := range p.Config.Contexts(axes) {
			context := config.Context{}
			mode := make([]string, 0, len(axes))
			for _, axis := range axes {
				context[axis] = full[axis]
				mode = append(mode, full[axis])
			}
			styleName := name
			if len(mode) > 0 {
				styleName += "/" + strings.Join(mode, " + ")
			}
			if _, exists := result[styleName]; exists {
				return nil, styleProblem(styleName, "mode names collide in native style projection", nil)
			}
			result[styleName] = figmaStyleTarget{name, kind, context}
		}
	}
	return result, nil
}

type nativeEffect struct {
	Type, BlendMode      string
	Visible              *bool
	ShowShadowBehindNode *bool
	Color                struct{ R, G, B, A *float64 }
	Offset               struct{ X, Y *float64 }
	Radius, Spread       *float64
	BoundVariables       map[string]json.RawMessage
}

type nativeStyleNumber struct {
	Unit  string
	Value *float64
}

func compareFigmaEffects(raw json.RawMessage, value *tokens.Value) error {
	var observed struct{ Effects []nativeEffect }
	if err := json.Unmarshal(raw, &observed); err != nil {
		return fmt.Errorf("invalid effect properties: %w", err)
	}
	layers, ok := value.Lit.([]tokens.Shadow)
	if !ok || len(observed.Effects) != len(layers) {
		return fmt.Errorf("effect layer count differs from the canonical shadow")
	}
	for i, want := range layers {
		got := observed.Effects[i]
		effectType := "DROP_SHADOW"
		if want.Inset {
			effectType = "INNER_SHADOW"
		}
		if got.Type != effectType || got.Visible == nil || !*got.Visible || got.BlendMode != "NORMAL" ||
			len(got.BoundVariables) != 0 || (!want.Inset && (got.ShowShadowBehindNode == nil || !*got.ShowShadowBehindNode)) {
			return fmt.Errorf("effect layer %d has different type, visibility, blending or binding", i+1)
		}
		r, g, b := want.Color.ToSRGB(color.CSSColor4)
		for _, number := range []styleNumber{
			{"red", got.Color.R, styleChannel(r)}, {"green", got.Color.G, styleChannel(g)}, {"blue", got.Color.B, styleChannel(b)},
			{"alpha", got.Color.A, want.Color.Alpha},
			{"offset X", got.Offset.X, stylePixels(want.OffsetX)}, {"offset Y", got.Offset.Y, stylePixels(want.OffsetY)},
			{"radius", got.Radius, stylePixels(want.Blur)}, {"spread", got.Spread, stylePixels(want.Spread)},
		} {
			if err := number.compare(); err != nil {
				return fmt.Errorf("effect layer %d: %w", i+1, err)
			}
		}
	}
	return nil
}

type styleNumber struct {
	name string
	got  *float64
	want float64
}

// Figma stores effect color and geometry as float32. Accept only its
// representation error, keeping the plugin's explicit four-decimal quantization.
func (n styleNumber) compare() error {
	if n.got == nil || math.Abs(*n.got-n.want) > max(1e-7, math.Abs(n.want)*1e-7) {
		return fmt.Errorf("%s differs from the canonical style", n.name)
	}
	return nil
}

func styleChannel(value float64) float64 { return math.Round(value*10000) / 10000 }

func stylePixels(value tokens.Dim) float64 {
	if value.Unit == "rem" {
		return value.V * 16
	}
	return value.V
}

var genericFigmaFontFamilies = []string{
	"-apple-system", "BlinkMacSystemFont", "system-ui", "ui-sans-serif", "ui-serif",
	"ui-monospace", "ui-rounded", "sans-serif", "serif", "monospace", "cursive",
	"fantasy", "emoji", "math", "fangsong",
}

var figmaWeightStyles = map[float64][]string{
	100: {"thin", "hairline"}, 200: {"extralight", "ultralight"}, 300: {"light"},
	400: {"regular", "normal", "book", "roman"}, 500: {"medium"}, 600: {"semibold", "demibold"},
	700: {"bold"}, 800: {"extrabold", "ultrabold"}, 900: {"black", "heavy"},
}

func compareFigmaText(raw json.RawMessage, value *tokens.Value) error {
	var observed struct {
		FontName struct {
			Family, Style     string
			VariationSettings map[string]float64
		}
		FontSize                                       *float64
		LetterSpacing, LineHeight                      nativeStyleNumber
		TextDecoration, TextCase, LeadingTrim          string
		TextWrapStyle                                  string
		ParagraphIndent, ParagraphSpacing, ListSpacing float64
		HangingPunctuation, HangingList                bool
	}
	if err := json.Unmarshal(raw, &observed); err != nil {
		return fmt.Errorf("invalid text style properties: %w", err)
	}
	want, ok := value.Lit.(tokens.Composite)
	if !ok || want.Type != "typography" {
		return fmt.Errorf("canonical style is not typography")
	}
	families := want.Part("fontFamily").Lit.([]string)
	weight := want.Part("fontWeight").Lit.(float64)
	style := strings.ToLower(strings.NewReplacer(" ", "", "-", "").Replace(observed.FontName.Style))
	if slices.Contains(genericFigmaFontFamilies, observed.FontName.Family) || !slices.Contains(families, observed.FontName.Family) || !slices.Contains(figmaWeightStyles[weight], style) {
		return fmt.Errorf("font family or weight differs from the canonical style")
	}
	for axis, value := range observed.FontName.VariationSettings {
		expected := 0.0
		switch axis {
		case "wght":
			expected = weight
		case "wdth":
			expected = 100
		case "slnt", "ital":
		default:
			return fmt.Errorf("unsupported native font variation %s", axis)
		}
		if value != expected {
			return fmt.Errorf("native font variation %s differs from the canonical style", axis)
		}
	}
	if !slices.Contains([]string{"", "NONE"}, observed.TextDecoration) ||
		!slices.Contains([]string{"", "ORIGINAL"}, observed.TextCase) ||
		!slices.Contains([]string{"", "NONE"}, observed.LeadingTrim) ||
		!slices.Contains([]string{"", "AUTO"}, observed.TextWrapStyle) ||
		observed.ParagraphIndent != 0 || observed.ParagraphSpacing != 0 || observed.ListSpacing != 0 ||
		observed.HangingPunctuation || observed.HangingList {
		return fmt.Errorf("unsupported native text formatting differs from the canonical typography projection")
	}
	if observed.LetterSpacing.Unit != "PIXELS" || observed.LineHeight.Unit != "PERCENT" {
		return fmt.Errorf("letter spacing or line height uses a different native unit")
	}
	for _, number := range []styleNumber{
		{"font size", observed.FontSize, stylePixels(want.Part("fontSize").Lit.(tokens.Dim))},
		{"letter spacing", observed.LetterSpacing.Value, stylePixels(want.Part("letterSpacing").Lit.(tokens.Dim))},
		{"line height", observed.LineHeight.Value, want.Part("lineHeight").Lit.(float64) * 100},
	} {
		if err := number.compare(); err != nil {
			return err
		}
	}
	return nil
}
