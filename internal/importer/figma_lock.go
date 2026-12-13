// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/c65llc/airframe/internal/ojson"
	"github.com/c65llc/airframe/internal/tokens"
)

// ReadFigmaIdentities reads version 1 figma.lock.json bytes for fileKey without
// filesystem/network calls or mutation. Nil data means an absent lock; an empty
// existing file is invalid. Unknown fields are ignored, never rewritten.
// The result contains local IDs only from fileKey plus known published aliases
// from all files, encoded as VariableID:<key>/-1:-1. Other files' local IDs never
// enter this index. Conflicts and malformed/bounded inputs return no partial map
// and a FigmaError retaining parser causes. Mapping must still validate targets.
// For example, pass the result as FigmaValueOptions.Identities for that file.
func ReadFigmaIdentities(data []byte, fileKey string) (map[string]string, error) {
	fail := func(token, problem string, cause error) error {
		return &FigmaError{File: "figma.lock.json", Token: token, Problem: problem, Cause: cause, NextStep: "correct the named identity input or selected Figma file key, then retry"}
	}
	if !isFigmaKey(fileKey) {
		return nil, fail("", "a selected Figma file key is required (letters, digits, underscore or dash, at most 255 bytes)", nil)
	}
	index := map[string]string{}
	if data == nil {
		return index, nil
	}
	if len(data) > 16<<20 {
		return nil, fail("", "identity lock exceeds 16 MiB; split the project mapping", nil)
	}
	root, err := ojson.Parse(data)
	if err != nil {
		return nil, fail("", "invalid identity JSON", err)
	}
	if root.Kind != ojson.Object {
		return nil, fail("", "identity lock must be an object", nil)
	}
	if field := findMisCasedFigmaIdentityField(root, "version", "files"); field != "" {
		return nil, fail("", "identity field names are case-sensitive; use "+field+" exactly", nil)
	}
	version, files := root.Fields["version"], root.Fields["files"]
	if version == nil || version.Kind != ojson.Number || version.Num != 1 || files == nil || files.Kind != ojson.Object {
		return nil, fail("", "identity lock requires version 1 and a files object", nil)
	}
	if len(files.Keys) > 1024 {
		return nil, fail("", "identity lock exceeds 1024 files", nil)
	}
	claim := func(target map[string]string, id, name string) error {
		if old, exists := target[id]; exists && old != name {
			return fail(name, fmt.Sprintf("identity %q is also claimed by token %s", id, old), nil)
		}
		target[id] = name
		return nil
	}
	count := 0
	for _, file := range files.Keys {
		entry := files.Fields[file]
		if !isFigmaKey(file) || entry.Kind != ojson.Object {
			return nil, fail("", "each files entry needs a valid file key and object", nil)
		}
		if field := findMisCasedFigmaIdentityField(entry, "variables"); field != "" {
			return nil, fail("", "identity field names are case-sensitive; use variables exactly", nil)
		}
		variables := entry.Fields["variables"]
		if variables == nil {
			continue
		}
		if variables.Kind != ojson.Object {
			return nil, fail("", "variables must be an object, not null", nil)
		}
		count += len(variables.Keys)
		if count > 100000 {
			return nil, fail("", "identity lock exceeds 100000 variables", nil)
		}
		local := map[string]string{}
		for _, name := range variables.Keys {
			variable := variables.Fields[name]
			if !tokens.ValidName(name) || variable.Kind != ojson.Object {
				return nil, fail(name, "variable needs a canonical token name and identity object", nil)
			}
			if field := findMisCasedFigmaIdentityField(variable, "id", "key"); field != "" {
				return nil, fail(name, "identity field names are case-sensitive; use "+field+" exactly", nil)
			}
			id, key := variable.Fields["id"], variable.Fields["key"]
			if id != nil && id.Kind != ojson.String || key != nil && key.Kind != ojson.String {
				return nil, fail(name, "variable id and key must be strings, not null", nil)
			}
			variableID, publishedKey := "", ""
			if id != nil {
				variableID = id.Str
			}
			if key != nil {
				publishedKey = key.Str
			}
			if variableID == "" && publishedKey == "" {
				return nil, fail(name, "variable needs an observed ID or publish key", nil)
			}
			if variableID != "" {
				if len(variableID) > 1024 {
					return nil, fail(name, "variable ID exceeds 1024 bytes", nil)
				}
				for _, r := range variableID {
					if unicode.IsSpace(r) || unicode.IsControl(r) {
						return nil, fail(name, "variable ID contains whitespace or control characters", nil)
					}
				}
				if err := claim(local, variableID, name); err != nil {
					return nil, err
				}
			}
			if publishedKey != "" {
				if !isFigmaKey(publishedKey) {
					return nil, fail(name, "variable publish key must contain letters, digits, underscore or dash (at most 255 bytes)", nil)
				}
				if err := claim(index, "VariableID:"+publishedKey+"/-1:-1", name); err != nil {
					return nil, err
				}
			}
		}
		if file == fileKey {
			for id, name := range local {
				if err := claim(index, id, name); err != nil {
					return nil, err
				}
			}
		}
	}
	return index, nil
}

func isFigmaKey(key string) bool {
	if len(key) == 0 || len(key) > 255 {
		return false
	}
	for _, c := range []byte(key) {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}
	return true
}

func findMisCasedFigmaIdentityField(node *ojson.Node, known ...string) string {
	for _, actual := range node.Keys {
		for _, name := range known {
			if actual != name && strings.EqualFold(actual, name) {
				return name
			}
		}
	}
	return ""
}
