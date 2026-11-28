// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package report

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/lint"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/specimen"
	"github.com/c65llc/airframe/internal/tokendiff"
)

// ValuesReport is every token's value in each of a list of contexts, with what a
// tier browser needs around it: the axes, the platforms (in config order),
// the specimen sheet sets, and per
// token its path, the axes it varies on, its emitted names and, for a
// file, whether that file may read it. It is the batch form of show and
// can_read, for a whole project at once; the PWA's token table reads it.
type ValuesReport struct {
	Axes      []ValuesAxis  `json:"axes"`
	Platforms []string      `json:"platforms"`
	Sheets    []string      `json:"sheets"`
	Tokens    []ValuesToken `json:"tokens"`
}

// ValuesAxis is one configured axis: its values in order, its base (the
// value $value is, when declared), its binding, its group, and whether a
// platform fans its outputs out over it.
type ValuesAxis struct {
	Name    string   `json:"name"`
	Values  []string `json:"values"`
	Base    string   `json:"base,omitempty"`
	Binding string   `json:"binding"`
	Group   string   `json:"group,omitempty"`
	FanOut  bool     `json:"fanOut,omitempty"`
}

// ValuesToken is one token: Values holds its value in each requested
// context, in order, as diff reports a value. Varies lists the axes a
// mode key it can reach names, in config order. Readable is set when a
// file was given.
type ValuesToken struct {
	Name        string            `json:"name"`
	Path        []string          `json:"path"`
	Tier        string            `json:"tier"`
	Component   string            `json:"component"`
	Type        string            `json:"type"`
	Description string            `json:"description"`
	Retired     bool              `json:"retired"`
	Varies      []string          `json:"varies"`
	Values      []tokendiff.Value `json:"values"`
	Names       []EmitName        `json:"names"`
	Readable    *CanRead          `json:"readable,omitempty"`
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
// file may read each one.
func Values(p *project.Project, contexts []config.Context, file *string) (ValuesReport, error) {
	for _, ctx := range contexts {
		if err := checkContext(p.Config, ctx); err != nil {
			return ValuesReport{}, err
		}
	}
	out := ValuesReport{Axes: []ValuesAxis{}, Platforms: []string{}, Sheets: specimen.Sets(p), Tokens: []ValuesToken{}}
	fanOut := map[string]bool{}
	for _, pl := range p.Config.Platforms {
		out.Platforms = append(out.Platforms, pl.Name)
		if pl.FanOut != "" {
			fanOut[pl.FanOut] = true
		}
	}
	for _, a := range p.Config.Axes {
		out.Axes = append(out.Axes, ValuesAxis{
			Name: a.Name, Values: append([]string{}, a.Values...), Base: a.Base,
			Binding: a.Binding, Group: a.Group, FanOut: fanOut[a.Name],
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
			Type: t.Type, Description: t.Description, Retired: t.Retired,
			Varies: varies(p, t.Name), Values: make([]tokendiff.Value, len(contexts)),
			Names: names[t.Name],
		}
		if vt.Names == nil {
			vt.Names = []EmitName{}
		}
		for i, ctx := range contexts {
			vt.Values[i] = tokendiff.Resolve(p.Tokens, t.Name, ctx)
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
