// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"encoding/json"
	"fmt"
	"unicode"

	"github.com/c65llc/airframe/internal/ojson"
	"github.com/c65llc/airframe/internal/tokens"
)

type figmaIdentityLock struct {
	Version int                           `json:"version"`
	Files   map[string]*figmaIdentityFile `json:"files"`
}
type figmaIdentityFile struct {
	Variables map[string]*figmaIdentityVariable `json:"variables"`
}
type figmaIdentityVariable struct {
	ID  string `json:"id"`
	Key string `json:"key"`
}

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
	var lock figmaIdentityLock
	if err := json.Unmarshal(data, &lock); err != nil {
		return nil, fail("", "invalid identity fields", err)
	}
	if lock.Version != 1 || lock.Files == nil {
		return nil, fail("", "identity lock requires version 1 and a files object", nil)
	}
	if len(lock.Files) > 1024 {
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
	for file, entry := range lock.Files {
		if !isFigmaKey(file) || entry == nil {
			return nil, fail("", "each files entry needs a valid file key and object", nil)
		}
		variables := root.Fields["files"].Fields[file].Fields["variables"]
		if variables != nil && variables.Kind != ojson.Object {
			return nil, fail("", "variables must be an object, not null", nil)
		}
		local := map[string]string{}
		for name, variable := range entry.Variables {
			count++
			if count > 100000 {
				return nil, fail("", "identity lock exceeds 100000 variables", nil)
			}
			if !tokens.ValidName(name) || variable == nil || variable.ID == "" && variable.Key == "" {
				return nil, fail(name, "variable needs a canonical token name and ID or publish key", nil)
			}
			for _, field := range []string{"id", "key"} {
				if value := variables.Fields[name].Fields[field]; value != nil && value.Kind != ojson.String {
					return nil, fail(name, "variable "+field+" must be a string, not null", nil)
				}
			}
			if variable.ID != "" {
				if len(variable.ID) > 1024 {
					return nil, fail(name, "variable ID exceeds 1024 bytes", nil)
				}
				for _, r := range variable.ID {
					if unicode.IsSpace(r) || unicode.IsControl(r) {
						return nil, fail(name, "variable ID contains whitespace or control characters", nil)
					}
				}
				if err := claim(local, variable.ID, name); err != nil {
					return nil, err
				}
			}
			if variable.Key != "" {
				if !isFigmaKey(variable.Key) {
					return nil, fail(name, "variable publish key must contain letters, digits, underscore or dash (at most 255 bytes)", nil)
				}
				if err := claim(index, "VariableID:"+variable.Key+"/-1:-1", name); err != nil {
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
