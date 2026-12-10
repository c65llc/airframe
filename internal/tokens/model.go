// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Package tokens parses DTCG token files with Airframe's extension fields
// into a Set, and resolves token values in a mode context.
package tokens

import (
	"maps"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/config"
)

// Namespace is the $extensions key that carries Airframe's token facts.
const Namespace = "com.c65llc.airframe"

// Value is one token value as written: either an alias to another token
// (Alias holds the target's joined name) or a literal. Lit is a
// color.OKLCH, Dim, float64 (number, fontWeight), []string (fontFamily),
// Duration, [4]float64 (cubicBezier) or []Shadow. Line is where the value
// starts in its file.
//
// A derived colour (a relative colour, "from") has Alias set to its source
// and Derive to the channel arithmetic applied to the source's resolved
// colour: it is an alias edge for every check of the alias graph, but its
// value is a new colour, which Resolve computes.
//
// Hexes are the hex fallbacks a colour literal (or a shadow's layer
// colours) wrote beside its components, for color-hex-mismatch; the
// colour is the components', never the hex's.
type Value struct {
	Alias  string
	Derive *Derive
	Lit    any
	Hexes  []HexNote
	Line   int
}

// Dim is a dimension literal; Unit is "px" or "rem".
type Dim struct {
	V    float64
	Unit string
}

// Duration is a duration literal; Unit is "ms" or "s".
type Duration struct {
	V    float64
	Unit string
}

// Shadow is one layer of a shadow literal.
type Shadow struct {
	Color                          color.OKLCH
	OffsetX, OffsetY, Blur, Spread Dim
	Inset                          bool
}

// Token is one design token. Name is the DTCG path joined with "-". Default
// is the plain $value (nil when the token is only ever given in mode files,
// or when its $value was invalid); Modes holds the overrides by canonical
// mode key. Exempt maps a rule ID to its reason as written; an empty
// reason exempts nothing and lint reports it. File and Line
// locate the token's first declaration: for a base token, in the base.
//
// Layer is "base" for a token first declared in an extended base project's
// files, else "". Overridable is the token's own consent to an app
// override; Overridden is set once a declared app override replaced at
// least one of its values.
type Token struct {
	Name                               string
	Path                               []string
	Type, Tier, Component, Description string
	// DensityReason is why a component dimension is the same at every
	// density (extension key densityReason, or its older name chrome).
	DensityReason string
	// Widget is the Starboard widget this token was declared for, or "":
	// a widget's tokens are the ones its styled regions paint with.
	Widget                       string
	Shared, Retired, Overridable bool
	Layer                        string
	Overridden                   bool
	Default                      *Value
	Modes                        map[config.ModeKey]*Value
	Exempt                       map[string]string
	Emit                         []string
	// Names maps an emit format to this token's spelling in it, which wins
	// over the config's naming template.
	Names map[string]string
	// XAML is the resource type the XAML emitter writes this dimension
	// token as: XAMLThickness, XAMLCornerRadius, or "" for x:Double.
	// WinUI's Padding, Margin, BorderThickness and CornerRadius take no
	// double, and one resource per key leaves no room for both, so the
	// token chooses.
	XAML string
	File string
	Line int
}

// The values of a token's xaml field.
const (
	XAMLThickness    = "thickness"
	XAMLCornerRadius = "cornerRadius"
)

// LayerBase is Token.Layer for a token declared in an extended base.
const LayerBase = "base"

// Set is every token parsed from a project's token files. Order lists the
// token names by file (base files first, each layer sorted by path), then
// declaration order.
type Set struct {
	Tokens map[string]*Token
	Order  []string
	// Widgets are the Starboard widgets a token file's root marks as its
	// own (airframe widget declare), sorted; a widget with no style picks
	// is declared by its marker alone.
	Widgets []string

	axes     []config.Axis     // the config's axes, for enumerating contexts
	origin   map[*Value]string // the file each value was declared in
	restated map[string]bool   // base tokens an app declaration named
	dups     map[string]bool   // names declared by more than one token (token-duplicate)
	memo     *memo             // derived colours by the values that produce them (Resolve)
}

// Restated is the set of base tokens an app file declared again, whether
// the declaration was accepted as an override or rejected. A declared
// override missing from it is one the app never uses.
func (s *Set) Restated() map[string]bool { return maps.Clone(s.restated) }

// FileOf is the file v was declared in: a mode value may come from a
// different file than its token's base declaration.
func (s *Set) FileOf(v *Value) string { return s.origin[v] }

// Values lists t's values with their keys: the default first (key ""),
// then the modes in key order. Callers walk it to find aliases.
func (t *Token) Values() ([]config.ModeKey, []*Value) { return t.values() }

// values lists t's values with their keys: the default first (key ""),
// then the modes in key order.
func (t *Token) values() ([]config.ModeKey, []*Value) {
	var keys []config.ModeKey
	var vals []*Value
	if t.Default != nil {
		keys, vals = append(keys, ""), append(vals, t.Default)
	}
	for _, k := range sortedKeys(t.Modes) {
		keys, vals = append(keys, k), append(vals, t.Modes[k])
	}
	return keys, vals
}
