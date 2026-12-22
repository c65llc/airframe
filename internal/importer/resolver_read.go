// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"net/url"
	"path"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/ojson"
	"github.com/c65llc/airframe/internal/tokens"
)

const resolverCombinedInput = "airframe-combined"
const resolverMaxContexts = 4096
const resolverMaxEntries = 1_000_000

type resolverTokens map[string]map[string]any

type resolverGroup struct {
	name, base string
	values     []string
}

type resolverContext struct {
	selection config.Context
	tokens    resolverTokens
}

type resolverDocument struct {
	groups   []resolverGroup
	contexts []resolverContext
	widgets  map[string]bool
}

type resolverStep struct {
	name     string
	tokens   resolverTokens
	contexts map[string]resolverTokens
}

type resolverReader struct {
	fsys            fs.FS
	input           string
	sets, modifiers map[string]any
	cache           map[string]resolverTokens
	active          map[string]bool
	widgets         map[string]bool
	entries         int
}

func readResolver(fsys fs.FS, input string) (*resolverDocument, error) {
	r := &resolverReader{fsys: fsys, input: input, cache: map[string]resolverTokens{}, active: map[string]bool{}, widgets: map[string]bool{}}
	doc, err := r.read(input)
	if err != nil {
		return nil, err
	}
	if doc["version"] != "2025.10" {
		return nil, r.invalid(input, "expected resolver version 2025.10")
	}
	if value, found := doc["sets"]; found {
		var ok bool
		r.sets, ok = value.(map[string]any)
		if !ok {
			return nil, r.invalid("sets", "expected an object")
		}
	}
	if value, found := doc["modifiers"]; found {
		var ok bool
		r.modifiers, ok = value.(map[string]any)
		if !ok {
			return nil, r.invalid("modifiers", "expected an object")
		}
	}
	order, ok := doc["resolutionOrder"].([]any)
	if !ok || len(order) == 0 {
		return nil, r.invalid("resolutionOrder", "expected a nonempty array")
	}
	result := &resolverDocument{widgets: r.widgets}
	var steps []resolverStep
	names := map[string]bool{}
	axes := map[string]bool{}
	for i, entry := range order {
		object, ok := entry.(map[string]any)
		if !ok {
			return nil, r.invalid("resolutionOrder", "expected a set, modifier or reference object")
		}
		name, kind, definition, err := r.definition(object)
		if err != nil {
			return nil, err
		}
		if names[name] {
			return nil, r.invalid(name, "duplicate resolutionOrder name")
		}
		names[name] = true
		var step resolverStep
		var group *resolverGroup
		switch kind {
		case "set":
			step = resolverStep{name: name}
			step.tokens, err = r.sources(definition["sources"], 0)
			if err == nil {
				group, err = r.setMetadata(name, definition)
			}
		case "modifier":
			step, group, err = r.modifier(name, definition)
		default:
			err = r.invalid(name, "expected set or modifier")
		}
		if err != nil {
			return nil, err
		}
		if group != nil {
			if axes[group.name] {
				return nil, r.invalid(group.name, "mode axis occurs more than once")
			}
			axes[group.name] = true
			result.groups = append(result.groups, *group)
		}
		if name == resolverCombinedInput && (kind != "modifier" || i != len(order)-1) {
			return nil, r.invalid(name, "combined modifier must be the final resolutionOrder item")
		}
		steps = append(steps, step)
	}
	slices.SortFunc(result.groups, func(a, b resolverGroup) int { return strings.Compare(a.name, b.name) })
	selections := []config.Context{{}}
	for _, group := range result.groups {
		if len(selections) > resolverMaxContexts/len(group.values) {
			return nil, r.invalid(group.name, "more than 4096 complete mode combinations")
		}
		var expanded []config.Context
		for _, selection := range selections {
			for _, value := range group.values {
				next := maps.Clone(selection)
				next[group.name] = value
				expanded = append(expanded, next)
			}
		}
		selections = expanded
	}
	for _, selection := range selections {
		merged := resolverTokens{}
		for _, step := range steps {
			if step.contexts == nil {
				maps.Copy(merged, step.tokens)
				continue
			}
			key := selection[step.name]
			if step.name == resolverCombinedInput {
				key = resolverSelectionKey(selection)
				if len(step.contexts) != len(selections) {
					return nil, r.invalid(step.name, "combined choices must contain exactly the complete axis selections")
				}
			}
			source, found := step.contexts[key]
			if !found {
				return nil, r.invalid(step.name, "missing context "+key)
			}
			maps.Copy(merged, source)
		}
		r.entries += len(merged)
		if r.entries > resolverMaxEntries {
			return nil, r.invalid(input, "token and context inventory exceeds import limit")
		}
		result.contexts = append(result.contexts, resolverContext{selection: selection, tokens: merged})
	}
	return result, nil
}

func (r *resolverReader) invalid(name, problem string) error {
	return fmt.Errorf("%s: %s: %s; fix the resolver export and retry", r.input, name, problem)
}

func (r *resolverReader) read(name string) (map[string]any, error) {
	if !fs.ValidPath(name) || name == "." {
		return nil, r.invalid(name, "expected a project-relative JSON file")
	}
	dir := "."
	segments := strings.Split(name, "/")
	for i, segment := range segments {
		entries, err := fs.ReadDir(r.fsys, dir)
		if err != nil {
			return nil, fmt.Errorf("read resolver directory %s: %w", dir, err)
		}
		index := slices.IndexFunc(entries, func(entry fs.DirEntry) bool { return entry.Name() == segment })
		if index < 0 {
			return nil, r.invalid(name, "referenced file does not exist")
		}
		entry := entries[index]
		if entry.Type()&fs.ModeSymlink != 0 {
			return nil, r.invalid(name, "symlink inputs are unsupported")
		}
		if i < len(segments)-1 && !entry.IsDir() || i == len(segments)-1 && !entry.Type().IsRegular() {
			return nil, r.invalid(name, "expected a regular JSON file")
		}
		dir = path.Join(dir, segment)
	}
	data, err := readStudioBytes(r.fsys, name)
	if err != nil {
		return nil, fmt.Errorf("read resolver file %s: %w", name, err)
	}
	node, err := ojson.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("parse resolver file %s: %w", name, err)
	}
	if node.Kind != ojson.Object {
		return nil, r.invalid(name, "expected a JSON object")
	}
	var object map[string]any
	if err := json.Unmarshal(data, &object); err != nil {
		return nil, fmt.Errorf("parse resolver file %s: %w", name, err)
	}
	return object, nil
}

func (r *resolverReader) definition(object map[string]any) (string, string, map[string]any, error) {
	if reference, exists := object["$ref"]; exists {
		if len(object) != 1 {
			return "", "", nil, r.invalid("resolutionOrder", "reference object must contain only $ref")
		}
		ref, ok := reference.(string)
		if !ok {
			return "", "", nil, r.invalid("resolutionOrder", "reference must be a string")
		}
		kind, name, err := resolverPointer(ref)
		if err != nil {
			return "", "", nil, err
		}
		definitions := r.sets
		if kind == "modifiers" {
			definitions = r.modifiers
		}
		definition, ok := definitions[name].(map[string]any)
		if !ok {
			return "", "", nil, r.invalid(name, "missing "+kind+" definition")
		}
		return name, strings.TrimSuffix(kind, "s"), definition, nil
	}
	name, _ := object["name"].(string)
	kind, _ := object["type"].(string)
	if name == "" {
		return "", "", nil, r.invalid("resolutionOrder", "inline item requires a name")
	}
	return name, kind, object, nil
}

func resolverPointer(ref string) (string, string, error) {
	fragment, err := url.PathUnescape(strings.TrimPrefix(ref, "#"))
	parts := strings.Split(fragment, "/")
	if err != nil || !strings.HasPrefix(ref, "#/") || len(parts) != 3 || (parts[1] != "sets" && parts[1] != "modifiers") || parts[2] == "" {
		return "", "", fmt.Errorf("invalid resolver definition pointer %q; use #/sets/<name> or #/modifiers/<name>", ref)
	}
	name := parts[2]
	for i := 0; i < len(name); i++ {
		if name[i] == '~' {
			if i+1 == len(name) || (name[i+1] != '0' && name[i+1] != '1') {
				return "", "", fmt.Errorf("invalid JSON pointer escape in %q", ref)
			}
			i++
		}
	}
	return parts[1], strings.NewReplacer("~1", "/", "~0", "~").Replace(name), nil
}

func (r *resolverReader) sources(value any, depth int) (resolverTokens, error) {
	sources, ok := value.([]any)
	if !ok {
		return nil, r.invalid("sources", "expected an array")
	}
	if depth > 64 {
		return nil, r.invalid("sources", "set reference nesting exceeds 64 levels")
	}
	merged := resolverTokens{}
	for _, source := range sources {
		object, ok := source.(map[string]any)
		if !ok {
			return nil, r.invalid("sources", "expected token document or reference")
		}
		var entries resolverTokens
		if value, found := object["$ref"]; found {
			reference, ok := value.(string)
			if !ok || len(object) != 1 {
				return nil, r.invalid("sources", "expected a single string $ref")
			}
			var err error
			entries, err = r.sourceReference(reference, depth)
			if err != nil {
				return nil, err
			}
		} else {
			entries = resolverTokens{}
			if err := r.flatten(object, nil, "", entries); err != nil {
				return nil, err
			}
		}
		r.entries += len(entries)
		if r.entries > resolverMaxEntries {
			return nil, r.invalid("sources", "source token inventory exceeds import limit")
		}
		maps.Copy(merged, entries)
	}
	return merged, nil
}

func (r *resolverReader) sourceReference(ref string, depth int) (resolverTokens, error) {
	if existing, ok := r.cache[ref]; ok {
		return existing, nil
	}
	if r.active[ref] {
		return nil, r.invalid(ref, "cyclic set reference")
	}
	r.active[ref] = true
	defer delete(r.active, ref)
	var result resolverTokens
	if strings.HasPrefix(ref, "#") {
		kind, name, err := resolverPointer(ref)
		if err != nil {
			return nil, err
		}
		definition, ok := r.sets[name].(map[string]any)
		if kind != "sets" || !ok {
			return nil, r.invalid(ref, "sources may reference only token sets")
		}
		result, err = r.sources(definition["sources"], depth+1)
		if err != nil {
			return nil, err
		}
	} else {
		u, err := url.Parse(ref)
		if err != nil || u.Scheme != "" || u.Host != "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || !fs.ValidPath(u.Path) || strings.Contains(u.Path, "\\") || u.Path == "." {
			return nil, r.invalid(ref, "expected a local relative JSON file within the resolver directory")
		}
		name := path.Join(path.Dir(r.input), u.Path)
		object, err := r.read(name)
		if err != nil {
			return nil, err
		}
		result = resolverTokens{}
		if err := r.flatten(object, nil, "", result); err != nil {
			return nil, err
		}
	}
	r.cache[ref] = result
	return result, nil
}

func (r *resolverReader) modifier(name string, definition map[string]any) (resolverStep, *resolverGroup, error) {
	contexts, ok := definition["contexts"].(map[string]any)
	if !ok || len(contexts) < 2 {
		return resolverStep{}, nil, r.invalid(name, "modifier needs at least two contexts")
	}
	values := slices.Sorted(maps.Keys(contexts))
	base, hasBase := definition["default"]
	baseName := values[0]
	if hasBase {
		var valid bool
		baseName, valid = base.(string)
		if !valid || !slices.Contains(values, baseName) {
			return resolverStep{}, nil, r.invalid(name, "default must name a modifier context")
		}
	}
	step := resolverStep{name: name, contexts: map[string]resolverTokens{}}
	for _, value := range values {
		entries, err := r.sources(contexts[value], 0)
		if err != nil {
			return resolverStep{}, nil, err
		}
		step.contexts[value] = entries
	}
	if name == resolverCombinedInput {
		return step, nil, nil
	}
	return step, &resolverGroup{name: name, base: baseName, values: values}, nil
}

func (r *resolverReader) setMetadata(name string, definition map[string]any) (*resolverGroup, error) {
	extensions, _ := definition["$extensions"].(map[string]any)
	metadata, _ := extensions["com.c65llc.airframe"].(map[string]any)
	if widgets, found := metadata["widgets"]; found {
		inventory, ok := widgets.([]any)
		if !ok {
			return nil, r.invalid(name, "expected an array for widget inventory")
		}
		for _, raw := range inventory {
			id, ok := raw.(string)
			if !ok || !tokens.WidgetRE.MatchString(id) {
				return nil, r.invalid(name, "invalid widget ID")
			}
			if r.widgets[id] {
				return nil, r.invalid(id, "duplicate widget definition")
			}
			r.widgets[id] = true
		}
	}
	if raw, found := metadata["fixedAxis"]; found {
		fixed, ok := raw.(map[string]any)
		if !ok {
			return nil, r.invalid(name, "expected fixedAxis object")
		}
		axis, _ := fixed["axis"].(string)
		value, _ := fixed["value"].(string)
		if axis == "" || value == "" || axis == resolverCombinedInput {
			return nil, r.invalid(name, "invalid fixed axis metadata")
		}
		return &resolverGroup{name: axis, base: value, values: []string{value}}, nil
	}
	return nil, nil
}

func resolverSelectionKey(selection config.Context) string {
	pairs := make([]string, 0, len(selection))
	for _, axis := range slices.Sorted(maps.Keys(selection)) {
		pairs = append(pairs, axis+":"+selection[axis])
	}
	return strings.Join(pairs, "+")
}

func (r *resolverReader) flatten(object map[string]any, parts []string, inherited string, out resolverTokens) error {
	name := strings.Join(parts, ".")
	typ := inherited
	if raw, exists := object["$type"]; exists {
		var ok bool
		typ, ok = raw.(string)
		if !ok || typ == "" {
			return r.invalid(name, "$type must be a nonempty string")
		}
	}
	if _, exists := object["$value"]; exists {
		if name == "" || !tokens.ValidName(strings.Join(parts, "-")) {
			return r.invalid(name, "token path must use lowercase letters, digits and hyphens")
		}
		if _, exists := out[name]; exists {
			return r.invalid(name, "duplicate token path")
		}
		item := maps.Clone(object)
		if typ != "" {
			item["$type"] = typ
		}
		for property := range item {
			switch property {
			case "$type", "$value", "$description", "$extensions", "$deprecated":
			default:
				return r.invalid(name, "unsupported token property "+property)
			}
		}
		out[name] = item
		return nil
	}
	for _, key := range slices.Sorted(maps.Keys(object)) {
		switch key {
		case "$type", "$description", "$extensions", "$schema":
			continue
		case "$deprecated":
			if object[key] != false {
				return r.invalid(name, "deprecated group requires an explicit migration before import")
			}
			continue
		case "$root":
			root, ok := object[key].(map[string]any)
			if !ok {
				return r.invalid(name, "$root must contain a token")
			}
			if _, ok := root["$value"]; !ok {
				return r.invalid(name, "$root must contain $value")
			}
			if err := r.flatten(root, parts, typ, out); err != nil {
				return err
			}
			continue
		}
		if strings.HasPrefix(key, "$") || strings.ContainsAny(key, ".{}") {
			return r.invalid(name, "unsupported group property "+key)
		}
		child, ok := object[key].(map[string]any)
		if !ok {
			return r.invalid(name, "expected a token group object")
		}
		if err := r.flatten(child, append(slices.Clone(parts), key), typ, out); err != nil {
			return err
		}
	}
	return nil
}
