// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package figmarest

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"

	"github.com/c65llc/airframe/internal/ojson"
)

// Mode is the stable native identity and presentation name of a collection mode.
type Mode struct {
	ID   string `json:"modeId"`
	Name string `json:"name"`
}

// Collection describes the local Variables response's collection inventory.
// Remote collections, extensions and deleted references are retained for refusal
// and identity matching; the ordinary snapshot does not flatten them.
type Collection struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Key           string   `json:"key"`
	Modes         []Mode   `json:"modes"`
	DefaultModeID string   `json:"defaultModeId"`
	VariableIDs   []string `json:"variableIds"`
	Remote        bool     `json:"remote"`
	Extension     bool     `json:"isExtension"`
	Deleted       bool     `json:"deletedButReferenced"`
	Hidden        bool     `json:"hiddenFromPublishing"`
}

// Variable holds the exact REST type, native identities, metadata and mode values.
type Variable struct {
	ID           string                     `json:"id"`
	Name         string                     `json:"name"`
	Key          string                     `json:"key"`
	CollectionID string                     `json:"variableCollectionId"`
	Type         string                     `json:"resolvedType"`
	Values       map[string]json.RawMessage `json:"valuesByMode"`
	Remote       bool                       `json:"remote"`
	Deleted      bool                       `json:"deletedButReferenced"`
	Description  string                     `json:"description"`
	Hidden       bool                       `json:"hiddenFromPublishing"`
	Scopes       []string                   `json:"scopes"`
	CodeSyntax   map[string]string          `json:"codeSyntax"`
}

// Inventory is the decoded meta object returned by GET local variables.
type Inventory struct {
	Variables   map[string]Variable   `json:"variables"`
	Collections map[string]Collection `json:"variableCollections"`
}

// DecodeLocalVariables validates a local Variables REST metadata object before
// returning it. A malformed or inconsistent inventory produces no partial value.
func DecodeLocalVariables(data json.RawMessage) (*Inventory, error) {
	if len(data) > maxResponseBytes {
		return nil, fmt.Errorf("metadata from Figma Variables exceeds the response limit; select a smaller file")
	}
	node, err := ojson.Parse(data)
	if err != nil || node.Kind != ojson.Object || !canonicalRESTKeys(node) {
		return nil, fmt.Errorf("invalid Variables metadata; retrieve the file again")
	}
	var inventory Inventory
	if err := json.Unmarshal(data, &inventory); err != nil {
		return nil, fmt.Errorf("invalid Variables metadata; retrieve the file again")
	}
	if inventory.Collections == nil || inventory.Variables == nil {
		return nil, fmt.Errorf("missing variables or collections; retrieve complete Variables metadata")
	}
	if err := inventory.validate(); err != nil {
		return nil, err
	}
	return &inventory, nil
}

// encoding/json folds field names using Unicode case equivalence. Check the
// provider's typed record keys before decoding so a differently spelled field
// cannot silently replace an earlier identity, value map or ownership flag.
// Unknown future fields remain allowed, and native map keys stay case-sensitive.
func canonicalRESTKeys(meta *ojson.Node) bool {
	if !exactFields(meta, "variables variableCollections") {
		return false
	}
	if variables := meta.Fields["variables"]; variables != nil {
		for _, variable := range variables.Fields {
			if !exactFields(variable, "id name key variableCollectionId resolvedType valuesByMode remote deletedButReferenced description hiddenFromPublishing scopes codeSyntax") {
				return false
			}
		}
	}
	if collections := meta.Fields["variableCollections"]; collections != nil {
		for _, collection := range collections.Fields {
			if !exactFields(collection, "id name key modes defaultModeId variableIds remote isExtension deletedButReferenced hiddenFromPublishing") {
				return false
			}
			if modes := collection.Fields["modes"]; modes != nil {
				for _, mode := range modes.Items {
					if !exactFields(mode, "modeId name") {
						return false
					}
				}
			}
		}
	}
	return true
}

func exactFields(node *ojson.Node, typedFields string) bool {
	known := strings.Fields(typedFields)
	for _, key := range node.Keys {
		if slices.ContainsFunc(known, func(canonical string) bool {
			return key != canonical && strings.EqualFold(key, canonical)
		}) {
			return false
		}
	}
	return true
}

func (i *Inventory) validate() error {
	if len(i.Collections) > 1024 || len(i.Variables) > 100000 {
		return fmt.Errorf("inventory from Figma Variables exceeds the supported record limit; select a smaller file")
	}
	membership := map[string]bool{}
	for _, id := range slices.Sorted(maps.Keys(i.Collections)) {
		collection := i.Collections[id]
		if collection.Remote || collection.Deleted || collection.Extension {
			continue
		}
		if collection.ID != id || !safeFigmaSegment(collection.Name) {
			return fmt.Errorf("invalid collection name or identity; rename the collection or refresh its metadata")
		}
		if len(collection.Modes) > 40 || len(collection.VariableIDs) > 5000 {
			return fmt.Errorf("collection %q exceeds the provider mode or variable limit; narrow its contents", collection.Name)
		}
		modes := map[string]bool{}
		names := map[string]bool{}
		for _, mode := range collection.Modes {
			name := strings.ToLower(mode.Name)
			if mode.ID == "" || modes[mode.ID] || !safeFigmaSegment(mode.Name) || names[name] {
				return fmt.Errorf("collection %q has an invalid or repeated mode; fix the modes and retry", collection.Name)
			}
			modes[mode.ID], names[name] = true, true
		}
		if !modes[collection.DefaultModeID] {
			return fmt.Errorf("collection %q has no matching default mode; update its modes and retry", collection.Name)
		}
		seen, variableNames := map[string]bool{}, map[string]bool{}
		for _, variableID := range collection.VariableIDs {
			variable, exists := i.Variables[variableID]
			if !exists || seen[variableID] {
				return fmt.Errorf("collection %q has a missing or repeated variable ID; refresh its metadata", collection.Name)
			}
			seen[variableID] = true
			membership[variableID] = true
			if variable.Deleted {
				continue
			}
			if variable.Remote || variable.ID != variableID || variable.CollectionID != id || !safeVariableName(variable.Name) || variableNames[variable.Name] {
				return fmt.Errorf("collection %q has an invalid or repeated variable name or identity; refresh its metadata", collection.Name)
			}
			variableNames[variable.Name] = true
			if nativeType(variable.Type) == "" {
				return fmt.Errorf("variable %q has an unsupported REST type; adjust or exclude its collection", variable.Name)
			}
			for _, mode := range collection.Modes {
				if _, exists := variable.Values[mode.ID]; !exists {
					return fmt.Errorf("variable %q has a missing mode value; populate every collection mode and retry", variable.Name)
				}
			}
			for modeID := range variable.Values {
				if !modes[modeID] {
					return fmt.Errorf("variable %q has a value for an unknown mode; refresh its metadata", variable.Name)
				}
			}
		}
	}
	for _, id := range slices.Sorted(maps.Keys(i.Variables)) {
		variable := i.Variables[id]
		if variable.Remote || variable.Deleted {
			continue
		}
		collection, exists := i.Collections[variable.CollectionID]
		if !exists || (!collection.Extension && !collection.Deleted && !membership[id]) {
			return fmt.Errorf("local variable is missing its collection membership; refresh Variables metadata")
		}
	}
	return nil
}

func safeFigmaSegment(name string) bool {
	return len(name) > 0 && len(name) <= 255 && name == strings.TrimSpace(name) && name != "." && name != ".." && !strings.ContainsAny(name, `/\\:*?"<>|`) && !strings.ContainsFunc(name, unicode.IsControl)
}

func safeVariableName(name string) bool {
	parts := strings.Split(name, "/")
	if len(name) > 4096 || len(parts) > 64 {
		return false
	}
	for _, part := range parts {
		if !safeFigmaSegment(part) || strings.HasPrefix(part, "$") || strings.ContainsAny(part, ".{}") {
			return false
		}
	}
	return true
}

func nativeType(value string) string {
	switch value {
	case "FLOAT":
		return "number"
	case "COLOR":
		return "color"
	case "STRING":
		return "string"
	case "BOOLEAN":
		return "boolean"
	default:
		return ""
	}
}
