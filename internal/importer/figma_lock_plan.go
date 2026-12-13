// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"

	"github.com/c65llc/airframe/internal/tokens"
)

// FigmaVariableIdentity contains an observed identity for a canonical Token.
// Empty ID or Key preserves that field; at least one must be supplied. The
// caller establishes which Figma file owns it, never inferring an ID here.
type FigmaVariableIdentity struct{ Token, ID, Key string }

// PlanFigmaIdentities returns proposed version1 lock bytes for fileKey without
// writing or changing data/updates. Nil data means no lock. No-op updates retain
// exact source bytes; changed output is deterministic indented JSON. Other files,
// collections, styles and unknown fields/numbers survive. Errors return no bytes
// and a source-located FigmaError, preserving underlying causes.
// Limits are100000 updates, reader limits,16MiB output and64 formatting levels.
// For example, pass observed native variable IDs after resolving their canonical
// names, then compose these bytes with token/proof/conflict checks before writing.
func PlanFigmaIdentities(data []byte, fileKey string, updates []FigmaVariableIdentity) ([]byte, error) {
	fail := func(token, problem string, cause error) error {
		return &FigmaError{File: "figma.lock.json", Token: token, Problem: problem, Cause: cause, NextStep: "correct the identity updates or selected Figma file key, then preview again"}
	}
	if len(updates) > 100000 {
		return nil, fail("", "identity plan exceeds100000 update records; split the import", nil)
	}
	if _, err := ReadFigmaIdentities(data, fileKey); err != nil {
		return nil, err
	}
	if len(updates) == 0 {
		return bytes.Clone(data), nil
	}
	byName := map[string]FigmaVariableIdentity{}
	for _, update := range updates {
		if !tokens.ValidName(update.Token) || update.ID == "" && update.Key == "" {
			return nil, fail(update.Token, "supply a canonical token name and an observed ID or publish key", nil)
		}
		previous, exists := byName[update.Token]
		if exists {
			if previous.ID != "" && update.ID != "" && previous.ID != update.ID || previous.Key != "" && update.Key != "" && previous.Key != update.Key {
				return nil, fail(update.Token, "repeated updates disagree about the observed identity", nil)
			}
			if update.ID == "" {
				update.ID = previous.ID
			}
			if update.Key == "" {
				update.Key = previous.Key
			}
		}
		byName[update.Token] = update
	}
	root := map[string]any{"version": json.Number("1"), "files": map[string]any{}}
	if data != nil {
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.UseNumber()
		if err := decoder.Decode(&root); err != nil {
			return nil, fail("", "cannot decode the validated lock", err)
		}
	}
	files := root["files"].(map[string]any)
	file, exists := files[fileKey].(map[string]any)
	if !exists {
		file = map[string]any{}
		files[fileKey] = file
	}
	variables, exists := file["variables"].(map[string]any)
	if !exists {
		variables = map[string]any{}
		file["variables"] = variables
	}
	changed := false
	estimated := len(data)
	for _, name := range slices.Sorted(maps.Keys(byName)) {
		update := byName[name]
		variable, exists := variables[name].(map[string]any)
		if !exists {
			variable = map[string]any{}
			estimated += len(name) + 64
		}
		for field, value := range map[string]string{"id": update.ID, "key": update.Key} {
			if value == "" || variable[field] == value {
				continue
			}
			old, _ := variable[field].(string)
			estimated += max(0, len(value)-len(old))
			if estimated > 16<<20 {
				return nil, fail(name, "identity plan exceeds16 MiB; split the import", nil)
			}
			variable[field] = value
			changed = true
		}
		variables[name] = variable
	}
	if !changed {
		return bytes.Clone(data), nil
	}
	compact, err := json.Marshal(root)
	if err != nil {
		return nil, fail("", "cannot encode the proposed lock", err)
	}
	if _, err := ReadFigmaIdentities(compact, fileKey); err != nil {
		return nil, err
	}
	// Publish keys enter every file's index. Check all local IDs against that
	// shared namespace in two linear passes, without reparsing per selection.
	published := map[string]string{}
	for _, selected := range slices.Sorted(maps.Keys(files)) {
		entry := files[selected].(map[string]any)
		variables, _ := entry["variables"].(map[string]any)
		for _, token := range slices.Sorted(maps.Keys(variables)) {
			variable := variables[token].(map[string]any)
			if key, _ := variable["key"].(string); key != "" {
				published["VariableID:"+key+"/-1:-1"] = token
			}
		}
	}
	for _, selected := range slices.Sorted(maps.Keys(files)) {
		entry := files[selected].(map[string]any)
		variables, _ := entry["variables"].(map[string]any)
		for _, token := range slices.Sorted(maps.Keys(variables)) {
			variable := variables[token].(map[string]any)
			id, _ := variable["id"].(string)
			if owner, exists := published[id]; exists && owner != token {
				return nil, fail(token, "published identity collides with a local ID in file "+selected, nil)
			}
		}
	}
	if !fitsFigmaLockIndent(compact, 16<<20) {
		return nil, fail("", "formatted identity plan exceeds16 MiB or64 nesting levels; simplify the mapping", nil)
	}
	var output bytes.Buffer
	if err := json.Indent(&output, compact, "", "  "); err != nil {
		return nil, fail("", "cannot format the proposed lock", err)
	}
	output.WriteByte('\n')
	return output.Bytes(), nil
}

// Count indentation expansion on already-valid compact JSON before allocating it.
func fitsFigmaLockIndent(data []byte, limit int) bool {
	size, depth := len(data)+1, 0
	inString, escaped := false, false
	for index, c := range data {
		if inString {
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}
		switch c {
		case '"':
			inString = true
		case '{', '[':
			depth++
			if depth > 64 {
				return false
			}
			if index+1 < len(data) && data[index+1] != '}' && data[index+1] != ']' {
				size += 1 + 2*depth
			}
		case '}', ']':
			depth--
			if index > 0 && data[index-1] != '{' && data[index-1] != '[' {
				size += 1 + 2*depth
			}
		case ',':
			size += 1 + 2*depth
		case ':':
			size++
		}
		if size > limit {
			return false
		}
	}
	return size <= limit
}
