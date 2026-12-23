// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/c65llc/airframe/internal/format"
	"io/fs"
	"maps"
	"path"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/tokens"
)

// StudioOptions controls explicit theme bases and tier assignments. Base maps
// axis names to options. Tiers maps token-path globs to primitive or semantic;
// disagreeing matches are refused. Component ownership is never inferred.
type StudioOptions struct {
	Base  map[string]string
	Tiers map[string]string
}

// StudioResult is a fully validated import plan. Files is empty on error.
// Comparisons counts resolved token/context pairs proved equal. Inferences
// lists every inferred tier so the user can review the migration. RetiredWidgets
// names obsolete generated declarations staged with empty contents before removal.
type StudioResult struct {
	Files                         map[string][]byte
	RetiredWidgets                []string
	Tokens, Contexts, Comparisons int
	Inferences                    []string

	proven *provenTokens
}

// provenTokens is what a resolver import resolves on its own, in every context
// its source has.
type provenTokens struct {
	set        *tokens.Set
	source     string
	names      []string
	selections []map[string]string
}

// CheckStaged proves the import again once its files join the project's:
// staged is the project's complete token set. A declaration elsewhere can
// give an imported token another value in some context, which parses, and
// which only this comparison sees.
func (r StudioResult) CheckStaged(staged *tokens.Set) error {
	if r.proven == nil {
		return nil
	}
	for _, name := range r.proven.names {
		token := strings.ReplaceAll(name, ".", "-")
		for _, selection := range r.proven.selections {
			expected, importErr := r.proven.set.Resolve(token, selection)
			actual, stagedErr := staged.Resolve(token, selection)
			if importErr != nil || stagedErr != nil {
				return &StudioError{File: r.proven.source, Token: name, Problem: fmt.Sprintf("resolution failed: import %v, project %v", importErr, stagedErr)}
			}
			if !reflect.DeepEqual(emit.DTCGValue(expected.Lit), emit.DTCGValue(actual.Lit)) {
				return &StudioError{File: r.proven.source, Token: name, Problem: "another token file in this project changes its value in context " + resolverSelectionKey(selection) + "; remove that declaration, then import again"}
			}
		}
	}
	return nil
}

type studioGroup struct {
	name    string
	options []studioTheme
	base    string
}

// ImportTokensStudio reads a single-file or multi-file export from fsys,
// normalizes supported legacy/DTCG types, and preserves effective references
// across independent theme axes. cfgData is an existing airframe.yaml, or nil
// to plan a new neutral-JSON project. All contexts (at most 4096) are compared
// against independently merged source sets before any Files are returned.
// It performs no writes. Unsupported values, invalid references, incompatible
// configuration or source I/O failures return a named error and an empty plan.
func ImportTokensStudio(fsys fs.FS, input string, cfgData []byte, options StudioOptions) (StudioResult, error) {
	d, err := readStudio(fsys, input)
	if err != nil {
		return StudioResult{}, err
	}
	groups, err := d.groups(options.Base)
	if err != nil {
		return StudioResult{}, err
	}
	generated := len(cfgData) == 0
	if generated {
		var b strings.Builder
		b.WriteString("version: 1\ncontent: design-system\n")
		if len(groups) > 0 {
			b.WriteString("modes:\n")
		}
		for _, g := range groups {
			names := make([]string, 0, len(g.options))
			for _, option := range g.options {
				names = append(names, strconv.Quote(option.Name))
			}
			fmt.Fprintf(&b, "  %q: {values: [%s], base: %q}\n", g.name, strings.Join(names, ", "), g.base)
		}
		b.WriteString("platforms:\n  contract: {emit: [json]}\n")
		cfgData = []byte(b.String())
	}
	cfg, ds := config.Load(cfgData)
	if len(ds) > 0 {
		return StudioResult{}, &StudioError{File: config.File, Problem: ds[0].Message}
	}
	if cfg.Extends != nil {
		return StudioResult{}, &StudioError{File: config.File, Problem: "import into a standalone project first, then adopt its tokens into the extended project"}
	}
	for i, g := range groups {
		index := slices.IndexFunc(cfg.Axes, func(a config.Axis) bool { return a.Name == g.name })
		if index < 0 {
			return StudioResult{}, &StudioError{File: config.File, Token: g.name, Problem: "theme group has no matching mode axis"}
		}
		axis := cfg.Axes[index]
		values := make([]string, 0, len(g.options))
		for _, option := range g.options {
			values = append(values, option.Name)
		}
		if !equalStudioNames(axis.Values, values) {
			return StudioResult{}, &StudioError{File: config.File, Token: g.name, Problem: "mode values differ from the imported theme options"}
		}
		if choice, explicit := options.Base[g.name]; explicit && axis.Base != choice {
			return StudioResult{}, &StudioError{File: config.File, Token: g.name, Problem: "--base disagrees with the configured base"}
		}
		groups[i].base = axis.Base
	}
	normalized := map[string]map[string]map[string]any{}
	var failures []error
	for _, set := range d.order {
		normalized[set] = map[string]map[string]any{}
		for _, name := range slices.Sorted(maps.Keys(d.sets[set])) {
			token, err := normalizeStudioToken(d.sets[set][name])
			if err != nil {
				failures = append(failures, &StudioError{File: input, Token: set + ":" + name, Problem: err.Error()})
				continue
			}
			normalized[set][name] = token
		}
	}
	if len(failures) > 0 {
		return StudioResult{}, errors.Join(failures...)
	}
	contexts, err := studioContexts(groups)
	if err != nil {
		return StudioResult{}, err
	}
	merged := make([]map[string]map[string]any, len(contexts))
	for i, ctx := range contexts {
		active := map[string]bool{}
		if len(groups) == 0 {
			for _, set := range d.order {
				active[set] = true
			}
		}
		for _, g := range groups {
			for _, option := range g.options {
				if option.Name == ctx[g.name] {
					for set, state := range option.Selected {
						if state == "enabled" || state == "source" {
							active[set] = true
						}
					}
				}
			}
		}
		values := map[string]map[string]any{}
		for _, set := range d.order {
			if active[set] {
				for name, token := range normalized[set] {
					values[name] = token
				}
			}
		}
		merged[i] = values
	}
	baseIndex := slices.IndexFunc(contexts, func(ctx config.Context) bool {
		for _, g := range groups {
			if ctx[g.name] != g.base {
				return false
			}
		}
		return true
	})
	base := merged[baseIndex]
	if len(base) == 0 {
		return StudioResult{}, &StudioError{File: input, Problem: "base themes select no tokens; enable a base set or choose --base"}
	}
	names := slices.Sorted(maps.Keys(base))
	for _, values := range merged {
		if !equalStudioNames(names, slices.Collect(maps.Keys(values))) {
			return StudioResult{}, &StudioError{File: input, Problem: "token presence differs between themes; every token needs a base value and a value in every imported context"}
		}
	}
	output := map[string]any{}
	inferences := []string{}
	for _, name := range names {
		item := maps.Clone(base[name])
		typ := item["$type"]
		tier := "primitive"
		for _, values := range merged {
			if values[name]["$type"] != typ {
				return StudioResult{}, &StudioError{File: input, Token: name, Problem: "token type differs between themes"}
			}
			if values[name]["$description"] != item["$description"] {
				return StudioResult{}, &StudioError{File: input, Token: name, Problem: "description differs between themes; use one shared description before importing"}
			}
			if studioHasReference(values[name]["$value"]) {
				tier = "semantic"
			}
		}
		inferred := true
		for _, glob := range slices.Sorted(maps.Keys(options.Tiers)) {
			match, err := path.Match(glob, name)
			if err != nil {
				return StudioResult{}, fmt.Errorf("tier map %q: %w", glob, err)
			}
			if !match {
				continue
			}
			specified := options.Tiers[glob]
			if specified != "primitive" && specified != "semantic" {
				return StudioResult{}, &StudioError{File: input, Token: name, Problem: "tier map must name primitive or semantic"}
			}
			if !inferred && tier != specified {
				return StudioResult{}, &StudioError{File: input, Token: name, Problem: "tier-map patterns disagree"}
			}
			tier = specified
			inferred = false
		}
		if inferred {
			inferences = append(inferences, fmt.Sprintf("%s: inferred %s", name, tier))
		}
		modes := map[string]any{}
		for i, ctx := range contexts {
			if i != baseIndex {
				modes[studioModeKey(ctx, groups)] = merged[i][name]["$value"]
			}
		}
		ext := map[string]any{"tier": tier}
		if len(modes) > 0 {
			ext["modes"] = modes
		}
		item["$extensions"] = map[string]any{tokens.Namespace: ext}
		if err := placeStudioToken(output, name, item); err != nil {
			return StudioResult{}, &StudioError{File: input, Token: name, Problem: err.Error()}
		}
	}
	file := path.Join(cfg.Content, "tokens/imported.tokens.json")
	data, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return StudioResult{}, fmt.Errorf("encode imported tokens: %w", err)
	}
	data, err = format.Tokens(data)
	if err != nil {
		return StudioResult{}, err
	}
	set, problems := tokens.Parse(cfg, map[string][]byte{file: data})
	if len(problems) == 0 {
		problems = set.Check()
	}
	if len(problems) > 0 {
		return StudioResult{}, &StudioError{File: input, Token: problems[0].Path, Problem: problems[0].Message}
	}
	comparisons := 0
	for i, values := range merged {
		raw := map[string]any{}
		for _, name := range names {
			if err := placeStudioToken(raw, name, values[name]); err != nil {
				return StudioResult{}, err
			}
		}
		sourceData, err := json.Marshal(raw)
		if err != nil {
			return StudioResult{}, err
		}
		source, problems := tokens.Parse(cfg, map[string][]byte{"source.tokens.json": sourceData})
		if len(problems) == 0 {
			problems = source.Check()
		}
		if len(problems) > 0 {
			return StudioResult{}, &StudioError{File: input, Token: problems[0].Path, Problem: problems[0].Message}
		}
		for _, name := range names {
			joined := strings.ReplaceAll(name, ".", "-")
			expected, sourceErr := source.Resolve(joined, nil)
			actual, outputErr := set.Resolve(joined, contexts[i])
			if sourceErr != nil || outputErr != nil {
				return StudioResult{}, &StudioError{File: input, Token: name, Problem: fmt.Sprintf("resolution failed: source %v, output %v", sourceErr, outputErr)}
			}
			if !reflect.DeepEqual(emit.DTCGValue(expected.Lit), emit.DTCGValue(actual.Lit)) {
				return StudioResult{}, &StudioError{File: input, Token: name, Problem: "import is not equivalent in context " + studioModeKey(contexts[i], groups)}
			}
			comparisons++
		}
	}
	files := map[string][]byte{file: data}
	if generated {
		canonical, err := format.YAML(cfgData)
		if err != nil {
			return StudioResult{}, err
		}
		files[config.File] = canonical
	}
	return StudioResult{Files: files, Tokens: len(names), Contexts: len(contexts), Comparisons: comparisons, Inferences: inferences}, nil
}

func (d *studioDocument) groups(base map[string]string) ([]studioGroup, error) {
	var groups []studioGroup
	for _, theme := range d.themes {
		group := theme.Group
		if group == "" {
			group = "theme"
		}
		if !tokens.ValidName(group) || !tokens.ValidName(theme.Name) {
			return nil, &StudioError{File: d.file, Token: group + ":" + theme.Name, Problem: "theme group and option names must use lowercase letters, digits and hyphens"}
		}
		for set, state := range theme.Selected {
			if _, ok := d.sets[set]; !ok {
				return nil, &StudioError{File: d.file, Token: set, Problem: "theme names a missing set"}
			}
			if state != "enabled" && state != "source" && state != "disabled" {
				return nil, &StudioError{File: d.file, Token: set, Problem: "unknown set state " + state}
			}
		}
		index := slices.IndexFunc(groups, func(g studioGroup) bool { return g.name == group })
		if index < 0 {
			groups = append(groups, studioGroup{name: group, base: theme.Name})
			index = len(groups) - 1
		}
		if slices.ContainsFunc(groups[index].options, func(o studioTheme) bool { return o.Name == theme.Name }) {
			return nil, &StudioError{File: d.file, Token: group + ":" + theme.Name, Problem: "duplicate theme option"}
		}
		groups[index].options = append(groups[index].options, theme)
	}
	for axis, value := range base {
		index := slices.IndexFunc(groups, func(g studioGroup) bool { return g.name == axis })
		if index < 0 || !slices.ContainsFunc(groups[index].options, func(o studioTheme) bool { return o.Name == value }) {
			return nil, &StudioError{File: d.file, Token: axis + ":" + value, Problem: "base is not a theme option"}
		}
		groups[index].base = value
	}
	return groups, nil
}

func studioContexts(groups []studioGroup) ([]config.Context, error) {
	contexts := []config.Context{{}}
	for _, group := range groups {
		if len(contexts) > 4096/len(group.options) {
			return nil, &StudioError{Token: group.name, Problem: "more than 4096 theme combinations; split the export into smaller projects"}
		}
		var next []config.Context
		for _, ctx := range contexts {
			for _, option := range group.options {
				copy := maps.Clone(ctx)
				copy[group.name] = option.Name
				next = append(next, copy)
			}
		}
		contexts = next
	}
	return contexts, nil
}
func studioModeKey(ctx config.Context, groups []studioGroup) string {
	var parts []string
	for _, group := range groups {
		if ctx[group.name] != group.base {
			parts = append(parts, group.name+":"+ctx[group.name])
		}
	}
	slices.Sort(parts)
	return strings.Join(parts, "+")
}
func equalStudioNames(a, b []string) bool {
	a = slices.Clone(a)
	b = slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}
func studioHasReference(value any) bool {
	switch v := value.(type) {
	case string:
		return strings.HasPrefix(v, "{") && strings.HasSuffix(v, "}")
	case map[string]any:
		for _, item := range v {
			if studioHasReference(item) {
				return true
			}
		}
	case []any:
		for _, item := range v {
			if studioHasReference(item) {
				return true
			}
		}
	}
	return false
}
func placeStudioToken(root map[string]any, name string, value map[string]any) error {
	parts := strings.Split(name, ".")
	obj := root
	for _, part := range parts[:len(parts)-1] {
		if existing, ok := obj[part]; ok {
			group, ok := existing.(map[string]any)
			if !ok || group["$value"] != nil {
				return fmt.Errorf("token and group paths collide at %s", name)
			}
			obj = group
		} else {
			group := map[string]any{}
			obj[part] = group
			obj = group
		}
	}
	leaf := parts[len(parts)-1]
	if _, exists := obj[leaf]; exists {
		return fmt.Errorf("token and group paths collide at %s", name)
	}
	obj[leaf] = value
	return nil
}
