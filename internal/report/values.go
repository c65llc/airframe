// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package report

import (
	"cmp"
	"fmt"
	"go.yaml.in/yaml/v3"
	"maps"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/lint"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/specimen"
	"github.com/c65llc/airframe/internal/tokendiff"
	"github.com/c65llc/airframe/internal/tokens"
)

// ValuesReport is every token's value in each of a list of contexts, with what a
// tier browser needs around it: the axes, the specimen sheet sets, and per
// token its path, the axes it varies on, its emitted names and, for a
// file, whether that file may read it. It is the batch form of show and
// can_read, for a whole project at once; the PWA's token table reads it.
// Each token also carries its base file and line (where an editor's
// go-to-definition lands) and Set, its own fields as
// token_set takes them, so an edit form starts from what is there.
type ValuesReport struct {
	Axes        []ValuesAxis    `json:"axes"`
	Sheets      []string        `json:"sheets"`
	Tokens      []ValuesToken   `json:"tokens"`
	UsageCounts *map[string]int `json:"usageCounts,omitempty"`
	UsageError  string          `json:"usageError,omitempty"`
}

// ValuesAxis is one configured axis: its values in order, its base (the
// value $value is, when declared), its binding, its group, and whether a
// platform fans its outputs out over it.
type ValuesAxis struct {
	// File-backed base axes cannot inherit without a local declaration.
	RequiresLocalDefinition bool `json:"requiresLocalDefinition,omitempty"`
	// InheritedFrom names the base that defines this axis, even when overridden.
	InheritedFrom string         `json:"inheritedFrom,omitempty"`
	IsOverride    bool           `json:"isOverride,omitempty"`
	Definition    map[string]any `json:"definition,omitempty"`

	ExplicitBase bool     `json:"explicitBase,omitempty"`
	Name         string   `json:"name"`
	Values       []string `json:"values"`
	Base         string   `json:"base,omitempty"`
	Binding      string   `json:"binding"`
	Group        string   `json:"group,omitempty"`
	FanOut       bool     `json:"fanOut,omitempty"`
}

// ValuesToken is one token: Values holds its value in each requested
// context, in order, as diff reports a value. Varies lists the axes a
// mode key it can reach names, in config order. Layer is the name of the
// base the token is declared in, read-only to the app (as show's layer),
// or "" for the app's own. Readable is set when a file was given. Springs
// says, for each requested context, whether its curve stands for a spring
// there, which SwiftUI and Compose play by its own physics, whatever the
// transition's duration; it is left out when it never does.
type ValuesToken struct {
	Name        string            `json:"name"`
	Path        []string          `json:"path"`
	Tier        string            `json:"tier"`
	Component   string            `json:"component"`
	Type        string            `json:"type"`
	Description string            `json:"description"`
	Retired     bool              `json:"retired"`
	Layer       string            `json:"layer,omitempty"`
	File        string            `json:"file"`
	Line        int               `json:"line"`
	Set         map[string]any    `json:"set"`
	Varies      []string          `json:"varies"`
	Values      []tokendiff.Value `json:"values"`
	Origins     []ValueOrigin     `json:"origins,omitempty"`
	Names       []EmitName        `json:"names"`
	Readable    *CanRead          `json:"readable,omitempty"`
	Springs     []bool            `json:"springs,omitempty"`
}

// ValueOrigin identifies the authored value selected for a context, before
// following an alias. An empty mode selects the shared default value.
type ValueOrigin struct {
	Mode config.ModeKey `json:"mode"`
	File string         `json:"file"`
	Line int            `json:"line"`
}

// EmitName is one name an emitter writes for a token: Key is "" for its
// base name, or which variant it is (density=compact, layer1, slot …), as
// emit.Variant spells it.
type EmitName struct {
	Platform string `json:"platform"`
	Format   string `json:"format"`
	Key      string `json:"key"`
	Name     string `json:"name"`
}

// CanRead is whether a file may read a token, and why, as can_read says.
type CanRead struct {
	Allowed bool   `json:"allowed"`
	Why     string `json:"why"`
}

// nameFormats are the formats whose emitters list their names
// (emit.ReferenceVariants).
var nameFormats = []string{"css", "swift", "kotlin", "xaml"}

// checkContext refuses a context that names an axis the config does not
// declare, one whose values are not loaded, or a value the axis lacks.
func checkContext(cfg *config.Config, ctx config.Context) error {
	for _, name := range slices.Sorted(maps.Keys(ctx)) {
		i := slices.IndexFunc(cfg.Axes, func(a config.Axis) bool { return a.Name == name })
		if i < 0 {
			return fmt.Errorf("unknown axis %q", name)
		}
		a := cfg.Axes[i]
		if a.Deferred() {
			return fmt.Errorf("axis %s has no values loaded", name)
		}
		if !slices.Contains(a.Values, ctx[name]) {
			return fmt.Errorf("unknown value %q for axis %s", ctx[name], name)
		}
	}
	return nil
}

// Values resolves every token of p in each of contexts (an axis a context
// leaves out is at its base) and, when file is set, says whether that
// file may read each one. When origins is requested, the parallel origin list
// records which authored value supplies each selected context.
func Values(p *project.Project, contexts []config.Context, file *string, origins bool) (ValuesReport, error) {
	for _, ctx := range contexts {
		if err := checkContext(p.Config, ctx); err != nil {
			return ValuesReport{}, err
		}
	}
	var authored struct {
		Modes map[string]map[string]any `yaml:"modes"`
	}
	if err := yaml.Unmarshal(p.Sources[config.File], &authored); err != nil {
		return ValuesReport{}, err
	}
	out := ValuesReport{Axes: []ValuesAxis{}, Sheets: specimen.Sets(p), Tokens: []ValuesToken{}}
	fanOut := map[string]bool{}
	for _, pl := range p.Config.Platforms {
		if pl.FanOut != "" {
			fanOut[pl.FanOut] = true
		}
	}
	for _, a := range p.Config.Axes {
		definition := authored.Modes[a.Name]
		inheritedFrom := ""
		requiresLocal := false
		if p.Base != nil && p.Base.Config != nil {
			for _, baseAxis := range p.Base.Config.Axes {
				if baseAxis.Name == a.Name {
					inheritedFrom = p.Base.Name
					requiresLocal = baseAxis.Deferred()
					break
				}
			}
		}
		isOverride := inheritedFrom != "" && definition != nil
		if definition == nil {
			definition = effectiveAxisDefinition(a)
		}
		out.Axes = append(out.Axes, ValuesAxis{
			InheritedFrom: inheritedFrom, IsOverride: isOverride, RequiresLocalDefinition: requiresLocal,
			Definition: definition, Name: a.Name, Values: append([]string{}, a.Values...), Base: a.Base,
			Binding: a.Binding, Group: a.Group, FanOut: fanOut[a.Name], ExplicitBase: a.AllowsBaseConstraint(),
		})
	}
	if p.Tokens == nil {
		return out, nil
	}
	names := emitNames(p)
	for _, name := range p.Tokens.Order {
		t := p.Tokens.Tokens[name]
		vt := ValuesToken{
			Name: t.Name, Path: append([]string{}, t.Path...), Tier: t.Tier, Component: t.Component,
			Type: t.Type, Description: t.Description, Retired: t.Retired, Layer: p.LayerName(t),
			File: t.File, Line: t.Line, Set: tokenSetFields(p.Tokens, t),
			Varies: varies(p, t.Name), Values: make([]tokendiff.Value, len(contexts)),
			Names: names[t.Name],
		}
		if vt.Names == nil {
			vt.Names = []EmitName{}
		}
		if origins {
			vt.Origins = make([]ValueOrigin, len(contexts))
		}
		for i, ctx := range contexts {
			vt.Values[i] = tokendiff.Resolve(p.Tokens, t.Name, ctx)
			if p.Tokens.SpringFor(t.Name, ctx) != nil {
				if vt.Springs == nil {
					vt.Springs = make([]bool, len(contexts))
				}
				vt.Springs[i] = true
			}
			if origins {
				if authored, mode := p.Tokens.ValueFor(t.Name, ctx); authored != nil {
					vt.Origins[i] = ValueOrigin{Mode: mode, File: p.Tokens.FileOf(authored), Line: authored.Line}
				}
			}
		}
		if file != nil {
			ok, why := lint.CanRead(p, *file, t)
			vt.Readable = &CanRead{Allowed: ok, Why: why}
		}
		out.Tokens = append(out.Tokens, vt)
	}
	return out, nil
}

// varies lists, in config order, the axes the mode keys that can change
// the named token's value name: its own and those of every token it
// reaches through aliases.
func varies(p *project.Project, name string) []string {
	named := map[string]bool{}
	for _, k := range emit.ModeKeys(p.Tokens, p.Tokens.Tokens[name]) {
		for axis := range k.Context() {
			named[axis] = true
		}
	}
	out := []string{}
	for _, a := range p.Config.Axes {
		if named[a.Name] {
			out = append(out, a.Name)
		}
	}
	return out
}

// emitNames is each token's emitted names, by token: every name each
// platform's css, swift, kotlin and xaml emitter writes for it, read from
// the emitter itself. A format whose emitter fails lists none; build and
// lint report why.
func emitNames(p *project.Project) map[string][]EmitName {
	out := map[string][]EmitName{}
	for _, pl := range p.Config.Platforms {
		for _, format := range pl.Emit {
			if !slices.Contains(nameFormats, format) {
				continue
			}
			vs, err := emit.ReferenceVariants(p, pl, format)
			if err != nil {
				continue
			}
			for v, n := range emit.VariantNames(vs) {
				if v.Token == "" {
					continue
				}
				out[v.Token] = append(out[v.Token], EmitName{Platform: pl.Name, Format: format, Key: v.Key, Name: n})
			}
		}
	}
	platform := map[string]int{}
	for i, pl := range p.Config.Platforms {
		platform[pl.Name] = i
	}
	for _, ns := range out {
		slices.SortFunc(ns, func(a, b EmitName) int {
			return cmp.Or(
				cmp.Compare(platform[a.Platform], platform[b.Platform]),
				cmp.Compare(slices.Index(nameFormats, a.Format), slices.Index(nameFormats, b.Format)),
				cmp.Compare(a.Key, b.Key),
				cmp.Compare(a.Name, b.Name),
			)
		})
	}
	return out
}

// tokenSetFields is t's own fields as token_set's set takes them: $value
// and each mode value as DTCG JSON (an alias as "{dotted.path}"),
// $description, component, emit, retired, xaml and names.<format>. Setting them
// all back changes no source. $type and tier are left out: either may be
// inherited from a group or the file, and setting one would write it onto
// the token.
func tokenSetFields(s *tokens.Set, t *tokens.Token) map[string]any {
	out := map[string]any{}
	if t.Default != nil {
		out["$value"] = dtcg(s, t.Default)
	}
	for k, v := range t.Modes {
		out["modes."+string(k)] = dtcg(s, v)
	}
	if t.Description != "" {
		out["$description"] = t.Description
	}
	if t.Component != "" {
		out["component"] = t.Component
	}
	if t.Widget != "" {
		out["widget"] = t.Widget
	}
	if len(t.Emit) > 0 {
		out["emit"] = append([]string{}, t.Emit...)
	}
	if t.Retired {
		out["retired"] = true
	}
	if t.XAML != "" {
		out["xaml"] = t.XAML
	}
	if t.FigmaScopes != nil {
		out["figma.scopes"] = append([]string{}, t.FigmaScopes...)
	}
	for format, name := range t.Names {
		out["names."+format] = name
	}
	return out
}

// dtcg is v as a token file writes it: an alias as "{dotted.path}" of the
// token it names (its name when it names none), a derived colour as its
// relative colour object, a literal in DTCG form.
func dtcg(s *tokens.Set, v *tokens.Value) any {
	if v.Derive != nil {
		return emit.DerivedDTCG(v.Derive, v.Alias)
	}
	ref := func(name string) string {
		if target := s.Tokens[name]; target != nil && len(target.Path) > 0 {
			return "{" + strings.Join(target.Path, ".") + "}"
		}
		return "{" + name + "}"
	}
	if v.Calculate != nil {
		return map[string]any{"from": ref(v.Alias), "expression": v.Calculate.Expression()}
	}
	if len(v.ShadowRefs) > 0 {
		return emit.ShadowValueDTCG(v, ref)
	}
	if v.Alias == "" {
		return emit.DTCGValueRefs(v.Lit, ref)
	}
	return ref(v.Alias)
}

// An inherited axis has no local YAML node. Give authoring the complete
// effective definition so a selector-only change can create a valid override.
func effectiveAxisDefinition(axis config.Axis) map[string]any {
	definition := map[string]any{"values": slices.Clone(axis.Values), "binding": axis.Binding}
	if axis.Source != "" {
		definition["values"] = "from " + axis.Source
	}
	if axis.Base != "" {
		definition["base"] = axis.Base
	}
	if axis.Group != "" {
		definition["group"] = axis.Group
	}
	web := map[string]any{}
	if axis.Web.Attr != "" {
		web["attr"] = axis.Web.Attr
	}
	for value, selectors := range axis.Web.Selectors {
		if len(selectors) == 1 {
			web[value] = selectors[0]
		} else {
			web[value] = slices.Clone(selectors)
		}
	}
	if len(axis.Web.Also) > 0 {
		web["also"] = maps.Clone(axis.Web.Also)
	}
	if len(web) > 0 {
		definition["web"] = web
	}
	return definition
}
