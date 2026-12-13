// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/ojson"
	"github.com/c65llc/airframe/internal/tokens"
)

// StudioError identifies an unsupported or malformed source value. Imports
// return it before writing; fix the named source token and retry.
type StudioError struct {
	File, Token, Problem string
	Cause                error
}

func (e *StudioError) Error() string {
	problem := e.Problem
	if e.Cause != nil {
		problem += ": " + e.Cause.Error()
	}
	return fmt.Sprintf("%s: %s: %s; fix the export and retry", e.File, e.Token, problem)
}

// Unwrap preserves the parser's original cause for callers and diagnostics.
func (e *StudioError) Unwrap() error { return e.Cause }

type studioToken struct {
	Type, Description, Set, Name string
	Value                        any
	Extensions                   map[string]any
}
type studioTheme struct {
	Name     string            `json:"name"`
	Group    string            `json:"group"`
	Selected map[string]string `json:"selectedTokenSets"`
}
type studioDocument struct {
	sets   map[string]map[string]studioToken
	order  []string
	themes []studioTheme
	file   string
}

func readStudio(fsys fs.FS, input string) (*studioDocument, error) {
	if !fs.ValidPath(input) {
		return nil, &StudioError{File: input, Problem: "input must be a project-relative path"}
	}
	info, err := fs.Stat(fsys, input)
	if err != nil {
		return nil, fmt.Errorf("read Tokens Studio input %s: %w", input, err)
	}
	d := &studioDocument{sets: map[string]map[string]studioToken{}, file: input}
	var requested []string
	read := func(name string) (map[string]any, []string, error) {
		data, err := readStudioBytes(fsys, name)
		if err != nil {
			return nil, nil, fmt.Errorf("read %s: %w", name, err)
		}
		if len(data) > 16<<20 {
			return nil, nil, &StudioError{File: name, Problem: "file exceeds 16 MiB; split the export into sets"}
		}
		node, err := ojson.Parse(data)
		if err != nil {
			return nil, nil, &StudioError{File: name, Problem: "invalid JSON export", Cause: err}
		}
		var doc map[string]any
		if err := json.Unmarshal(data, &doc); err != nil {
			return nil, nil, &StudioError{File: name, Problem: "invalid JSON export", Cause: err}
		}
		if doc == nil || node.Kind != ojson.Object {
			return nil, nil, &StudioError{File: name, Problem: "expected a JSON object"}
		}
		return doc, node.Keys, nil
	}
	metadata := func(value any) error {
		data, _ := json.Marshal(value)
		var meta struct {
			Order []string `json:"tokenSetOrder"`
		}
		if err := json.Unmarshal(data, &meta); err != nil {
			return &StudioError{File: input, Token: "$metadata", Problem: err.Error()}
		}
		requested = meta.Order
		return nil
	}
	themes := func(value any) error {
		data, _ := json.Marshal(value)
		if err := json.Unmarshal(data, &d.themes); err != nil {
			return &StudioError{File: input, Token: "$themes", Problem: err.Error()}
		}
		return nil
	}
	add := func(name string, value any) error {
		obj, ok := value.(map[string]any)
		if !ok {
			return &StudioError{File: input, Token: name, Problem: "token set must be an object"}
		}
		set := map[string]studioToken{}
		if err := flattenStudio(obj, nil, "", name, set, input); err != nil {
			return err
		}
		d.sets[name] = set
		d.order = append(d.order, name)
		return nil
	}
	if info.IsDir() {
		var names []string
		err = fs.WalkDir(fsys, input, func(name string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if entry.IsDir() {
				return nil
			}
			if entry.Type()&fs.ModeSymlink != 0 {
				return &StudioError{File: name, Problem: "symlink inputs are not imported; export regular JSON files"}
			}
			if strings.HasSuffix(name, ".json") {
				names = append(names, name)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		slices.Sort(names)
		for _, name := range names {
			err := func() error {
				if path.Base(name) == "$themes.json" {
					data, err := readStudioBytes(fsys, name)
					if err != nil {
						return err
					}
					if err := json.Unmarshal(data, &d.themes); err != nil {
						return &StudioError{File: name, Problem: err.Error()}
					}
					return nil
				}
				value, _, err := read(name)
				if err != nil {
					return err
				}
				if path.Base(name) == "$metadata.json" {
					return metadata(value)
				}
				rel := strings.TrimPrefix(name, strings.TrimSuffix(input, "/")+"/")
				if input == "." {
					rel = name
				}
				return add(strings.TrimSuffix(rel, ".json"), value)
			}()
			if err != nil {
				return nil, err
			}
		}
	} else {
		value, keys, err := read(input)
		if err != nil {
			return nil, err
		}
		for _, key := range keys {
			switch key {
			case "$metadata":
				err = metadata(value[key])
			case "$themes":
				err = themes(value[key])
			default:
				if strings.HasPrefix(key, "$") {
					continue
				}
				err = add(key, value[key])
			}
			if err != nil {
				return nil, err
			}
		}
	}
	seen := map[string]bool{}
	var order []string
	for _, name := range requested {
		if _, exists := d.sets[name]; !exists || seen[name] {
			return nil, &StudioError{File: input, Token: name, Problem: "metadata set order names a missing or repeated set"}
		}
		seen[name] = true
		order = append(order, name)
	}
	for _, name := range d.order {
		if !seen[name] {
			order = append(order, name)
		}
	}
	d.order = order
	if len(d.sets) == 0 {
		return nil, &StudioError{File: input, Problem: "export contains no token sets"}
	}
	return d, nil
}

func flattenStudio(obj map[string]any, parts []string, inherited, set string, out map[string]studioToken, file string) error {
	typ := inherited
	if own, ok := obj["$type"].(string); ok {
		typ = own
	} else if own, ok := obj["type"].(string); ok {
		typ = own
	}
	value, has := obj["$value"]
	legacy, hasLegacy := obj["value"]
	if hasLegacy && studioDTCGChild(legacy) {
		hasLegacy = false
	}
	if has && hasLegacy {
		return &StudioError{File: file, Token: strings.Join(parts, "."), Problem: "both value and $value are present"}
	}
	if !has && hasLegacy {
		value, has = legacy, true
	}
	if has {
		name := strings.Join(parts, ".")
		joined := strings.Join(parts, "-")
		if name == "" || !tokens.ValidName(joined) {
			return &StudioError{File: file, Token: name, Problem: "token path must use lowercase letters, digits and hyphens"}
		}
		if _, exists := out[name]; exists {
			return &StudioError{File: file, Token: name, Problem: "duplicate token path"}
		}
		description, _ := obj["$description"].(string)
		if description == "" {
			description, _ = obj["description"].(string)
		}
		ext, _ := obj["$extensions"].(map[string]any)
		if ext == nil {
			ext, _ = obj["extensions"].(map[string]any)
		}
		out[name] = studioToken{Type: typ, Value: value, Description: description, Name: name, Set: set, Extensions: ext}
		return nil
	}
	for _, key := range slices.Sorted(maps.Keys(obj)) {
		if strings.HasPrefix(key, "$") {
			continue
		}
		if key == "type" || key == "description" {
			if _, metadata := obj[key].(string); metadata {
				continue
			}
		}
		child, ok := obj[key].(map[string]any)
		if !ok {
			return &StudioError{File: file, Token: strings.Join(append(slices.Clone(parts), key), "."), Problem: "expected a token or token group"}
		}
		if err := flattenStudio(child, append(slices.Clone(parts), key), typ, set, out, file); err != nil {
			return err
		}
	}
	return nil
}

// readStudioBytes bounds untrusted export files before decoding them.
func readStudioBytes(fsys fs.FS, name string) ([]byte, error) {
	file, err := fsys.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, (16<<20)+1))
	if err != nil {
		return nil, err
	}
	if len(data) > 16<<20 {
		return nil, &StudioError{File: name, Problem: "file exceeds 16 MiB; split the export into sets"}
	}
	return data, nil
}

// studioDTCGChild distinguishes a group/token named value from a legacy
// literal object, whose color/dimension/composite properties carry no DTCG keys.
func studioDTCGChild(value any) bool {
	object, ok := value.(map[string]any)
	if !ok {
		return false
	}
	if len(object) == 0 {
		return true
	}
	for key := range object {
		if strings.HasPrefix(key, "$") {
			return true
		}
	}
	for key, child := range object {
		if !strings.HasPrefix(key, "$") && studioDTCGChild(child) {
			return true
		}
	}
	return false
}
