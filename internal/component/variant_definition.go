// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package component

// VariantDefinition preserves authored optional fields, unlike the effective
// Variant whose missing description and tokens have empty defaults.
type VariantDefinition struct {
	ID          string    `json:"id"`
	Description *string   `json:"description,omitempty"`
	Tokens      *[]string `json:"tokens,omitempty"`
}

// VariantSources reports the effective and shared variants declarations.
// Empty paths mean no declaration; an explicit empty list still has a source.
func (c *Component) VariantSources() (source, base string) {
	source, base = c.variantsFile, c.baseVariantsFile
	if c.Base {
		base = source
	}
	return source, base
}

// VariantDefinitions returns independently owned records in authored order.
// Nil means no variants key; an empty non-nil list is an explicit declaration.
func (c *Component) VariantDefinitions() []VariantDefinition {
	if c.variantDefinitions == nil {
		return nil
	}
	out := make([]VariantDefinition, len(c.variantDefinitions))
	for i, definition := range c.variantDefinitions {
		out[i] = definition
		if definition.Description != nil {
			description := *definition.Description
			out[i].Description = &description
		}
		if definition.Tokens != nil {
			tokens := append([]string{}, (*definition.Tokens)...)
			out[i].Tokens = &tokens
		}
	}
	return out
}
