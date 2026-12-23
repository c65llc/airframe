// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/format"
	"github.com/c65llc/airframe/internal/tokens"
)

// ImportResolver plans an offline DTCG Resolver 2025.10 import. It verifies
// every represented context against independently merged sets before returning
// canonical Airframe source files. A nil configuration creates a standalone
// neutral JSON project. Unsupported or invalid input returns an empty plan.
func ImportResolver(fsys fs.FS, input string, cfgData []byte) (StudioResult, error) {
	doc, err := readResolver(fsys, input)
	if err != nil {
		return StudioResult{}, err
	}
	generated := len(cfgData) == 0
	if generated {
		cfgData = resolverConfig(doc.groups)
	}
	cfg, problems := config.Load(cfgData)
	if len(problems) > 0 {
		return StudioResult{}, &StudioError{File: config.File, Problem: problems[0].Message}
	}
	if cfg.Extends != nil {
		return StudioResult{}, &StudioError{File: config.File, Problem: "import into a standalone project first"}
	}
	active := 0
	for _, axis := range cfg.Axes {
		if axis.Deferred() {
			continue
		}
		active++
		index := slices.IndexFunc(doc.groups, func(group resolverGroup) bool { return group.name == axis.Name })
		if index < 0 || !equalStudioNames(axis.Values, doc.groups[index].values) || axis.Base != doc.groups[index].base {
			return StudioResult{}, &StudioError{File: config.File, Token: axis.Name, Problem: "mode axis values or base differ from the resolver"}
		}
	}
	if active != len(doc.groups) {
		return StudioResult{}, &StudioError{File: config.File, Problem: "configuration is missing resolver mode axes"}
	}
	baseIndex := slices.IndexFunc(doc.contexts, func(context resolverContext) bool {
		for _, group := range doc.groups {
			if context.selection[group.name] != group.base {
				return false
			}
		}
		return true
	})
	base := doc.contexts[baseIndex].tokens
	names := slices.Sorted(maps.Keys(base))
	if len(names) == 0 {
		return StudioResult{}, &StudioError{File: input, Problem: "resolver base context contains no tokens"}
	}
	for _, context := range doc.contexts {
		if !equalStudioNames(names, slices.Collect(maps.Keys(context.tokens))) {
			return StudioResult{}, &StudioError{File: input, Token: resolverSelectionKey(context.selection), Problem: "token inventory differs between contexts"}
		}
	}
	metadata := map[string]map[string]any{}
	inferences := []string{}
	for _, name := range names {
		item := base[name]
		ext, err := resolverTokenMetadata(item)
		if err != nil {
			return StudioResult{}, &StudioError{File: input, Token: name, Problem: err.Error()}
		}
		tier := "primitive"
		for _, context := range doc.contexts {
			value := context.tokens[name]
			other, err := resolverTokenMetadata(value)
			if err != nil {
				return StudioResult{}, &StudioError{File: input, Token: name, Problem: err.Error()}
			}
			if item["$type"] != value["$type"] || !reflect.DeepEqual(item["$description"], value["$description"]) || !reflect.DeepEqual(item["$deprecated"], value["$deprecated"]) || !reflect.DeepEqual(ext, other) {
				return StudioResult{}, &StudioError{File: input, Token: name, Problem: "token type, description or ownership differs between contexts"}
			}
			if err := validateResolverReferences(value["$value"], context.tokens); err != nil {
				return StudioResult{}, &StudioError{File: input, Token: name, Problem: err.Error() + " in context " + resolverSelectionKey(context.selection)}
			}
			if studioHasReference(value["$value"]) {
				tier = "semantic"
			}
		}
		if _, ok := ext["tier"]; !ok {
			ext["tier"] = tier
			inferences = append(inferences, fmt.Sprintf("%s: inferred %s", name, tier))
		}
		metadata[name] = ext
	}
	out := map[string]any{}
	for _, name := range names {
		item := resolverSourceToken(base[name], metadata[name])
		ext := maps.Clone(metadata[name])
		if modes := resolverModes(cfg, doc.contexts, name, base[name]["$value"]); len(modes) > 0 {
			ext["modes"] = modes
		}
		item["$extensions"] = map[string]any{tokens.Namespace: ext}
		if err := placeStudioToken(out, name, item); err != nil {
			return StudioResult{}, err
		}
	}
	location := path.Join(cfg.Content, "tokens/imported-resolver.tokens.json")
	data, err := encodeResolverTokens(out)
	if err != nil {
		return StudioResult{}, err
	}
	files := map[string][]byte{location: data}
	for _, id := range slices.Sorted(maps.Keys(doc.widgets)) {
		data, err := resolverWidgetDeclaration(id)
		if err != nil {
			return StudioResult{}, err
		}
		files[path.Join(cfg.Content, "tokens/resolver-widgets", id+".tokens.json")] = data
	}
	proposed, problems := tokens.Parse(cfg, files)
	if len(problems) == 0 {
		problems = proposed.Check()
	}
	if len(problems) > 0 {
		return StudioResult{}, &StudioError{File: input, Token: problems[0].Path, Problem: problems[0].Message}
	}
	comparisons := 0
	for _, context := range doc.contexts {
		raw := map[string]any{}
		for _, name := range names {
			if err := placeStudioToken(raw, name, resolverSourceToken(context.tokens[name], metadata[name])); err != nil {
				return StudioResult{}, err
			}
		}
		data, err := json.Marshal(raw)
		if err != nil {
			return StudioResult{}, err
		}
		sourceFiles := maps.Clone(files)
		sourceFiles[location] = data
		source, problems := tokens.Parse(cfg, sourceFiles)
		if len(problems) == 0 {
			problems = source.Check()
		}
		if len(problems) > 0 {
			return StudioResult{}, &StudioError{File: input, Token: problems[0].Path, Problem: problems[0].Message}
		}
		for _, name := range names {
			token := strings.ReplaceAll(name, ".", "-")
			expected, sourceErr := source.Resolve(token, nil)
			actual, outputErr := proposed.Resolve(token, context.selection)
			if sourceErr != nil || outputErr != nil {
				return StudioResult{}, &StudioError{File: input, Token: name, Problem: fmt.Sprintf("resolution failed: source %v, output %v", sourceErr, outputErr)}
			}
			if !reflect.DeepEqual(emit.DTCGValue(expected.Lit), emit.DTCGValue(actual.Lit)) {
				return StudioResult{}, &StudioError{File: input, Token: name, Problem: "import differs in context " + resolverSelectionKey(context.selection)}
			}
			comparisons++
		}
	}
	if generated {
		canonical, err := format.YAML(cfgData)
		if err != nil {
			return StudioResult{}, err
		}
		files[config.File] = canonical
	}
	retired, err := retireResolverWidgets(fsys, cfg.Content, files)
	if err != nil {
		return StudioResult{}, err
	}
	proven := &provenTokens{set: proposed, source: input, names: names}
	for _, context := range doc.contexts {
		proven.selections = append(proven.selections, context.selection)
	}
	return StudioResult{proven: proven, Files: files, RetiredWidgets: retired, Tokens: len(names), Contexts: len(doc.contexts), Comparisons: comparisons, Inferences: inferences}, nil
}

// resolverModes writes a token's value in each context as mode overrides. A key
// may not name the base value of an axis with CSS selectors, so without that
// pair it also reaches more specific contexts. Those contexts get their own key
// whenever the values they would inherit differ, even to return to the default.
func resolverModes(cfg *config.Config, contexts []resolverContext, name string, base any) map[string]any {
	type override struct {
		key   config.ModeKey
		value any
	}
	overrides := make([]override, 0, len(contexts))
	for _, context := range contexts {
		overrides = append(overrides, override{resolverModeKey(cfg, context.selection), context.tokens[name]["$value"]})
	}
	slices.SortStableFunc(overrides, func(a, b override) int { return a.key.Pairs() - b.key.Pairs() })
	modes := map[string]any{}
	var written []override
	for _, item := range overrides {
		inherited, specificity := []any{base}, 0
		for _, other := range written {
			if !other.key.Matches(item.key.Context()) {
				continue
			}
			if other.key.Pairs() > specificity {
				inherited, specificity = nil, other.key.Pairs()
			}
			inherited = append(inherited, other.value)
		}
		if slices.ContainsFunc(inherited, func(value any) bool { return !reflect.DeepEqual(value, item.value) }) {
			modes[string(item.key)] = item.value
			written = append(written, item)
		}
	}
	return modes
}

func resolverModeKey(cfg *config.Config, selection config.Context) config.ModeKey {
	pairs := maps.Clone(selection)
	for _, axis := range cfg.Axes {
		if axis.IsBase(pairs[axis.Name]) && !axis.AllowsBaseConstraint() {
			delete(pairs, axis.Name)
		}
	}
	return config.ModeKey(resolverSelectionKey(pairs))
}

func resolverWidgetDeclaration(id string) ([]byte, error) {
	return encodeResolverTokens(map[string]any{"$extensions": map[string]any{tokens.Namespace: map[string]string{"widget": id}}})
}

// Only an unchanged, import-owned declaration can be retired. A file with
// authored additions remains part of the project and its validation.
func retireResolverWidgets(fsys fs.FS, content string, files map[string][]byte) ([]string, error) {
	dir := path.Join(content, "tokens/resolver-widgets")
	entries, err := fs.ReadDir(fsys, dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read resolver widget declarations: %w", err)
	}
	var retired []string
	for _, entry := range entries {
		id, ok := strings.CutSuffix(entry.Name(), ".tokens.json")
		name := path.Join(dir, entry.Name())
		if !ok || !entry.Type().IsRegular() || files[name] != nil {
			continue
		}
		expected, err := resolverWidgetDeclaration(id)
		if err != nil {
			return nil, err
		}
		actual, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, err
		}
		if !bytes.Equal(expected, actual) {
			continue
		}
		// The overlay and staged write both see the declaration disappear,
		// even if removing the now-empty file subsequently fails.
		files[name] = []byte("{}\n")
		retired = append(retired, name)
	}
	return retired, nil
}

func resolverConfig(groups []resolverGroup) []byte {
	var b strings.Builder
	b.WriteString("version: 1\ncontent: design-system\n")
	if len(groups) > 0 {
		b.WriteString("modes:\n")
	}
	for _, group := range groups {
		values := make([]string, 0, len(group.values))
		for _, value := range group.values {
			values = append(values, strconv.Quote(value))
		}
		fmt.Fprintf(&b, "  %q: {values: [%s], base: %q, binding: build}\n", group.name, strings.Join(values, ", "), group.base)
	}
	b.WriteString("platforms:\n  contract: {emit: [json]}\n")
	return []byte(b.String())
}

func resolverTokenMetadata(item map[string]any) (map[string]any, error) {
	result := map[string]any{}
	if raw, found := item["$extensions"]; found {
		extensions, ok := raw.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("$extensions must be an object")
		}
		if own, found := extensions[tokens.Namespace]; found {
			ext, ok := own.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("Airframe extension must be an object")
			}
			for key, value := range ext {
				switch key {
				case "tier", "component", "widget":
					result[key] = value
				default:
					return nil, fmt.Errorf("unsupported Airframe extension %s", key)
				}
			}
		}
	}
	if deprecated, found := item["$deprecated"]; found && deprecated != false {
		return nil, fmt.Errorf("deprecated token requires an explicit migration before import")
	}
	return result, nil
}

func resolverSourceToken(item map[string]any, metadata map[string]any) map[string]any {
	result := map[string]any{"$type": item["$type"], "$value": item["$value"], "$extensions": map[string]any{tokens.Namespace: metadata}}
	if description, found := item["$description"]; found {
		result["$description"] = description
	}
	return result
}

func encodeResolverTokens(object map[string]any) ([]byte, error) {
	data, err := json.MarshalIndent(object, "", "  ")
	if err != nil {
		return nil, err
	}
	return format.Tokens(data)
}

// Validate the source's dotted identities before the Airframe parser
// normalizes dots to hyphens, which could otherwise resolve a dangling alias
// to a different existing token. Composite values use the same references.
func validateResolverReferences(value any, inventory resolverTokens) error {
	switch item := value.(type) {
	case string:
		if strings.HasPrefix(item, "{") && strings.HasSuffix(item, "}") {
			target := item[1 : len(item)-1]
			if _, exists := inventory[target]; !exists {
				return fmt.Errorf("DTCG alias target %q does not exist", target)
			}
		}
	case map[string]any:
		if _, exists := item["$ref"]; exists {
			return fmt.Errorf("property-level JSON Pointer token references are unsupported")
		}
		for _, key := range slices.Sorted(maps.Keys(item)) {
			if err := validateResolverReferences(item[key], inventory); err != nil {
				return err
			}
		}
	case []any:
		for _, child := range item {
			if err := validateResolverReferences(child, inventory); err != nil {
				return err
			}
		}
	}
	return nil
}
