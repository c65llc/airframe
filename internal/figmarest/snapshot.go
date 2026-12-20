// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package figmarest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"path"
	"slices"
	"strings"
)

// NativeSnapshot projects selected local collections into Figma's native mode
// file format consumed by Airframe's importer. With no selection it uses all
// local collections, and fails if an included extension needs unsupported
// semantics. The returned paths are relative, and the input is never mutated.
func (i *Inventory) NativeSnapshot(collectionNames []string) (map[string][]byte, error) {
	selected := map[string]Collection{}
	names := map[string]bool{}
	for _, id := range slices.Sorted(maps.Keys(i.Collections)) {
		collection := i.Collections[id]
		if collection.Remote || collection.Deleted || (len(collectionNames) > 0 && !slices.Contains(collectionNames, collection.Name)) {
			continue
		}
		if collection.Extension {
			return nil, fmt.Errorf("collection %q is an extension; select ordinary local collections or use the Figma plugin", collection.Name)
		}
		name := strings.ToLower(collection.Name)
		if names[name] {
			return nil, fmt.Errorf("collection name %q collides with another local collection; rename one before exporting", collection.Name)
		}
		names[name] = true
		selected[id] = collection
	}
	for _, name := range collectionNames {
		if !slices.ContainsFunc(slices.Collect(maps.Values(selected)), func(c Collection) bool { return c.Name == name }) {
			return nil, fmt.Errorf("selected collection %q is absent or remote; select a local collection", name)
		}
	}
	if len(selected) == 0 {
		return nil, fmt.Errorf("no local collections are selected; select a file containing local variables")
	}
	files := map[string][]byte{}
	totalRecords, totalBytes := 0, 0
	for _, id := range slices.Sorted(maps.Keys(selected)) {
		collection := selected[id]
		for _, mode := range collection.Modes {
			root := map[string]any{"$extensions": map[string]string{"com.figma.modeName": mode.Name}}
			for _, variableID := range collection.VariableIDs {
				variable := i.Variables[variableID]
				if variable.Deleted {
					continue
				}
				totalRecords++
				if totalRecords > 100000 {
					return nil, fmt.Errorf("snapshot exceeds 100,000 variable/mode records; select fewer collections")
				}
				record, err := i.nativeRecord(variable, mode.ID, selected)
				if err != nil {
					return nil, err
				}
				insertNativeRecord(root, strings.Split(variable.Name, "/"), record)
			}
			name := path.Join(collection.Name, mode.Name+".tokens.json")
			if len(files) >= 1024 || !fs.ValidPath(name) {
				return nil, fmt.Errorf("snapshot exceeds the mode file limit or has an invalid file name; select fewer collections")
			}
			data, err := json.MarshalIndent(root, "", "  ")
			if err != nil {
				return nil, fmt.Errorf("cannot serialize native Variables snapshot; check the variable values")
			}
			data = append(data, '\n')
			totalBytes += len(data)
			if len(data) > 16<<20 || totalBytes > 64<<20 {
				return nil, fmt.Errorf("snapshot exceeds the native import size limit; select fewer collections")
			}
			files[name] = data
		}
	}
	return files, nil
}

func (i *Inventory) nativeRecord(variable Variable, modeID string, selected map[string]Collection) (map[string]any, error) {
	value, err := i.resolveLiteral(variable, modeID, selected, map[variableCell]bool{})
	if err != nil {
		return nil, err
	}
	extensions := map[string]any{"com.figma.variableId": variable.ID}
	if variable.Scopes != nil {
		extensions["com.figma.scopes"] = variable.Scopes
	}
	if len(variable.CodeSyntax) > 0 {
		extensions["com.figma.codeSyntax"] = variable.CodeSyntax
	}
	if variable.Hidden {
		extensions["com.figma.hiddenFromPublishing"] = true
	}
	if alias := aliasID(variable.Values[modeID]); alias != "" {
		target := i.Variables[alias]
		collection := selected[target.CollectionID]
		if target.CollectionID == variable.CollectionID {
			value = "{" + strings.ReplaceAll(target.Name, "/", ".") + "}"
		} else {
			extensions["com.figma.aliasData"] = map[string]string{
				"targetVariableName":    target.Name,
				"targetVariableSetName": collection.Name,
				"targetVariableId":      target.ID,
				"targetVariableSetId":   collection.ID,
			}
		}
	}
	record := map[string]any{"$type": nativeType(variable.Type), "$value": value, "$extensions": extensions}
	if variable.Description != "" {
		record["$description"] = variable.Description
	}
	return record, nil
}

type variableCell struct{ id, mode string }

func (i *Inventory) resolveLiteral(variable Variable, modeID string, selected map[string]Collection, visiting map[variableCell]bool) (any, error) {
	fail := func(reason string) (any, error) {
		return nil, fmt.Errorf("variable %q: %s; inspect its Figma value and retry", variable.Name, reason)
	}
	cell := variableCell{variable.ID, modeID}
	if visiting[cell] {
		return fail("alias cycle")
	}
	if len(visiting) >= 128 {
		return fail("alias chain exceeds 128 references")
	}
	visiting[cell] = true
	raw := variable.Values[modeID]
	alias := aliasID(raw)
	if alias == "" {
		value, ok := nativeLiteral(variable.Type, raw)
		if !ok {
			return fail("invalid " + variable.Type + " value or unsupported composed color")
		}
		return value, nil
	}
	target, exists := i.Variables[alias]
	if !exists || target.Remote || target.Deleted {
		return fail("alias target is missing, remote or deleted")
	}
	collection, exists := selected[target.CollectionID]
	if !exists {
		return fail("alias target is outside the selected collection set; include the related collection")
	}
	if variable.Type != target.Type {
		return fail("alias target has a different resolved type")
	}
	if variable.CollectionID != target.CollectionID {
		// This literal is only the native cross-collection fallback. The
		// importer resolves the preserved alias for every actual context.
		modeID = collection.DefaultModeID
	}
	return i.resolveLiteral(target, modeID, selected, visiting)
}

func aliasID(data json.RawMessage) string {
	var alias map[string]string
	if json.Unmarshal(data, &alias) == nil && len(alias) == 2 && alias["type"] == "VARIABLE_ALIAS" {
		return alias["id"]
	}
	return ""
}

func nativeLiteral(kind string, raw json.RawMessage) (any, bool) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return nil, false
	}
	switch kind {
	case "STRING":
		var value string
		if json.Unmarshal(raw, &value) != nil || strings.HasPrefix(value, "{") && strings.HasSuffix(value, "}") {
			// Native DTCG syntax cannot distinguish this string from a reference.
			return nil, false
		}
		return value, true
	case "BOOLEAN":
		var value bool
		if json.Unmarshal(raw, &value) != nil {
			return nil, false
		}
		return value, true
	case "FLOAT":
		var value float64
		if json.Unmarshal(raw, &value) != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			return nil, false
		}
		return value, true
	case "COLOR":
		var channels map[string]*float64
		if json.Unmarshal(raw, &channels) != nil || channels["r"] == nil || channels["g"] == nil || channels["b"] == nil || len(channels) > 4 || (len(channels) == 4 && channels["a"] == nil) {
			return nil, false
		}
		alpha := 1.0
		if channels["a"] != nil {
			alpha = *channels["a"]
		}
		components := []float64{*channels["r"], *channels["g"], *channels["b"]}
		for _, channel := range append(slices.Clone(components), alpha) {
			if channel < 0 || channel > 1 {
				return nil, false
			}
		}
		return map[string]any{"colorSpace": "srgb", "components": components, "alpha": alpha}, true
	default:
		return nil, false
	}
}

func insertNativeRecord(root map[string]any, parts []string, record map[string]any) {
	for _, part := range parts[:len(parts)-1] {
		existing, ok := root[part].(map[string]any)
		if !ok {
			existing = map[string]any{}
			root[part] = existing
		} else if _, isVariable := existing["$value"]; isVariable {
			// A previously encountered variable is also the parent of this
			// group. Preserve its value as the DTCG root token.
			existing = map[string]any{"$root": existing}
			root[part] = existing
		}
		root = existing
	}
	leaf := parts[len(parts)-1]
	if group, ok := root[leaf].(map[string]any); ok {
		group["$root"] = record
	} else {
		root[leaf] = record
	}
}
