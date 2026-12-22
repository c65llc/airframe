// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package figmarest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/c65llc/airframe/internal/ojson"
)

// MaxPluginDocumentBytes is the offline plugin's documented transfer limit.
const MaxPluginDocumentBytes = 64 << 20

// PluginDocument retains a versioned local Plugin API snapshot. Inventory
// shares the native mode-file projection with REST snapshots. Effect and text
// styles retain their original observed properties and native IDs.
type PluginDocument struct {
	FileKey, FileName        string
	Inventory                *Inventory
	EffectStyles, TextStyles []json.RawMessage
}

type pluginMode struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type pluginCollection struct {
	ID            string       `json:"id"`
	Name          string       `json:"name"`
	DefaultModeID string       `json:"defaultModeId"`
	Extension     bool         `json:"isExtension"`
	Modes         []pluginMode `json:"modes"`
}

type pluginVariable struct {
	ID           string                     `json:"id"`
	CollectionID string                     `json:"collectionId"`
	Name         string                     `json:"name"`
	Type         string                     `json:"type"`
	Description  string                     `json:"description"`
	Scopes       []string                   `json:"scopes"`
	CodeSyntax   map[string]string          `json:"codeSyntax"`
	Hidden       bool                       `json:"hiddenFromPublishing"`
	Values       map[string]json.RawMessage `json:"valuesByMode"`
}

type pluginWire struct {
	Format       string             `json:"format"`
	Version      int                `json:"version"`
	FileKey      *string            `json:"fileKey"`
	FileName     string             `json:"fileName"`
	Collections  []pluginCollection `json:"collections"`
	Variables    []pluginVariable   `json:"variables"`
	EffectStyles []json.RawMessage  `json:"effectStyles"`
	TextStyles   []json.RawMessage  `json:"textStyles"`
}

// DecodePluginDocument validates a uijig.figma v1 export without touching the
// filesystem or Figma API. It refuses duplicate or inconsistent identities
// before projecting the shared inventory into native mode documents.
func DecodePluginDocument(data []byte) (*PluginDocument, error) {
	fail := func(problem string) (*PluginDocument, error) {
		return nil, fmt.Errorf("Figma plugin snapshot: %s; pull the local file again", problem)
	}
	if len(data) > MaxPluginDocumentBytes {
		return fail("file exceeds 64 MiB")
	}
	node, err := ojson.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("invalid Figma plugin snapshot JSON: %w", err)
	}
	if node.Kind != ojson.Object || !pluginExactFields(node) {
		return fail("invalid field names")
	}
	var wire pluginWire
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&wire); err != nil {
		return nil, fmt.Errorf("invalid Figma plugin snapshot: %w", err)
	}
	if wire.Format != "uijig.figma" || wire.Version != 1 {
		return fail("expected uijig.figma version 1")
	}
	if strings.TrimSpace(wire.FileName) == "" || node.Fields["fileKey"] == nil || (wire.FileKey != nil && !safeFigmaSegment(*wire.FileKey)) {
		return fail("invalid file identity")
	}
	if wire.Collections == nil || wire.Variables == nil || wire.EffectStyles == nil || wire.TextStyles == nil {
		return fail("missing collection, variable or style inventory")
	}
	if len(wire.Collections) > 1024 || len(wire.Variables)+len(wire.EffectStyles)+len(wire.TextStyles) > 100000 {
		return fail("inventory exceeds the plugin limits")
	}
	result := &PluginDocument{FileName: wire.FileName, Inventory: &Inventory{Collections: map[string]Collection{}, Variables: map[string]Variable{}}, EffectStyles: wire.EffectStyles, TextStyles: wire.TextStyles}
	if wire.FileKey != nil {
		result.FileKey = *wire.FileKey
	}
	for _, collection := range wire.Collections {
		if collection.ID == "" {
			return fail("collection has no ID")
		}
		if _, exists := result.Inventory.Collections[collection.ID]; exists {
			return fail("repeated collection ID")
		}
		native := Collection{ID: collection.ID, Name: collection.Name, DefaultModeID: collection.DefaultModeID, Extension: collection.Extension}
		for _, mode := range collection.Modes {
			native.Modes = append(native.Modes, Mode{ID: mode.ID, Name: mode.Name})
		}
		result.Inventory.Collections[native.ID] = native
	}
	for _, variable := range wire.Variables {
		if variable.ID == "" {
			return fail("variable has no ID")
		}
		if _, exists := result.Inventory.Variables[variable.ID]; exists {
			return fail("repeated variable ID")
		}
		collection, exists := result.Inventory.Collections[variable.CollectionID]
		if !exists {
			return fail("variable references an absent collection")
		}
		collection.VariableIDs = append(collection.VariableIDs, variable.ID)
		result.Inventory.Collections[collection.ID] = collection
		result.Inventory.Variables[variable.ID] = Variable{ID: variable.ID, Name: variable.Name, CollectionID: variable.CollectionID, Type: variable.Type, Description: variable.Description, Scopes: variable.Scopes, CodeSyntax: variable.CodeSyntax, Hidden: variable.Hidden, Values: variable.Values}
	}
	if err := result.Inventory.validate(); err != nil {
		return nil, err
	}
	ids := map[string]bool{}
	for _, group := range []struct {
		kind   string
		styles []json.RawMessage
	}{{"EFFECT", result.EffectStyles}, {"TEXT", result.TextStyles}} {
		for _, raw := range group.styles {
			var style struct {
				ID   string `json:"id"`
				Name string `json:"name"`
				Type string `json:"type"`
			}
			if err := json.Unmarshal(raw, &style); err != nil || style.Type != group.kind || style.ID == "" || strings.TrimSpace(style.Name) == "" || ids[style.ID] {
				return fail("invalid or repeated style identity")
			}
			ids[style.ID] = true
		}
	}
	return result, nil
}

func pluginExactFields(node *ojson.Node) bool {
	if !exactFields(node, "format version fileKey fileName collections variables effectStyles textStyles") {
		return false
	}
	for _, field := range []struct{ name, keys string }{
		{"collections", "id name defaultModeId isExtension modes"}, {"variables", "id collectionId name type description scopes codeSyntax hiddenFromPublishing valuesByMode"},
		{"effectStyles", "id name type description effects boundVariables"}, {"textStyles", "id name type description fontName fontSize lineHeight letterSpacing textDecoration textCase leadingTrim paragraphIndent paragraphSpacing listSpacing textWrapStyle hangingPunctuation hangingList boundVariables"},
	} {
		if array := node.Fields[field.name]; array != nil {
			for _, item := range array.Items {
				if !exactFields(item, field.keys) {
					return false
				}
				if field.name == "collections" {
					if modes := item.Fields["modes"]; modes != nil {
						for _, mode := range modes.Items {
							if !exactFields(mode, "id name") {
								return false
							}
						}
					}
				}
			}
		}
	}
	return true
}
