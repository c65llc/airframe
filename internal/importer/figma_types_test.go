// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func figmaTypedRecord(name, sourceType, raw, alias string, context config.ModeKey) figmaMappedVariable {
	return figmaMappedVariable{Token: name, Alias: alias, Context: context, File: "Palette/Value.json", Source: figmaVariable{Name: name, Type: sourceType, Value: json.RawMessage(raw)}}
}

func TestFigmaTypeMappingRetainsContextualUnits(t *testing.T) {
	existing := &tokens.Set{Tokens: map[string]*tokens.Token{"space-base": {Name: "space-base", Type: "dimension", Default: &tokens.Value{Lit: tokens.Dim{V: 1, Unit: "rem"}}, Modes: map[config.ModeKey]*tokens.Value{"appearance:dark": {Lit: tokens.Dim{V: 20, Unit: "px"}}}}}}
	mapping := &figmaMapping{Records: []figmaMappedVariable{
		figmaTypedRecord("space-base", "number", "16", "", "appearance:light"),
		figmaTypedRecord("space-base", "number", "32", "", "appearance:dark"),
		figmaTypedRecord("space-action", "number", "0", "space-base", "appearance:dark"),
	}}
	records, err := normalizeFigmaMapping(existing, mapping, figmaNormalizationOptions{RemBase: 16})
	require.NoError(t, err)
	require.Len(t, records, 3)
	assert.Equal(t, tokens.Dim{V: 1, Unit: "rem"}, records[0].Value.Lit)
	assert.Equal(t, tokens.Dim{V: 32, Unit: "px"}, records[1].Value.Lit)
	assert.Equal(t, "dimension", records[2].Type)
	assert.Equal(t, "space-base", records[2].Value.Alias)
	assert.False(t, records[0].IsTypeInferred)
	assert.True(t, records[2].IsTypeInferred)
	assert.False(t, records[2].IsUnitInferred)
	assert.Equal(t, tokens.Dim{V: 20, Unit: "px"}, existing.Tokens["space-base"].Modes["appearance:dark"].Lit)
	assert.Equal(t, "32", string(mapping.Records[1].Source.Value))
}

func TestFigmaTypeMappingUsesAliasConstraintsBeforeFloatDefault(t *testing.T) {
	existing := &tokens.Set{Tokens: map[string]*tokens.Token{"base": {Type: "dimension", Default: &tokens.Value{Lit: tokens.Dim{V: 1, Unit: "rem"}}}}}
	mapping := &figmaMapping{Records: []figmaMappedVariable{figmaTypedRecord("gap", "number", "24", "", ""), figmaTypedRecord("gap", "number", "0", "base", "appearance:dark")}}
	records, err := normalizeFigmaMapping(existing, mapping, figmaNormalizationOptions{RemBase: 16})
	require.NoError(t, err)
	assert.Equal(t, "dimension", records[0].Type)
	assert.Equal(t, tokens.Dim{V: 24, Unit: "px"}, records[0].Value.Lit)
	assert.True(t, records[0].IsTypeInferred)
	assert.True(t, records[0].IsUnitInferred)
}

func TestFigmaTypeMappingAllowsOppositeAliasEdgesAcrossModes(t *testing.T) {
	mapping := &figmaMapping{Records: []figmaMappedVariable{
		figmaTypedRecord("a", "number", "0", "b", ""), figmaTypedRecord("a", "number", "1", "", "appearance:dark"),
		figmaTypedRecord("b", "number", "2", "", ""), figmaTypedRecord("b", "number", "0", "a", "appearance:dark"),
	}}
	records, err := normalizeFigmaMapping(nil, mapping, figmaNormalizationOptions{})
	require.NoError(t, err)
	require.Len(t, records, 4)
	assert.Equal(t, "b", records[0].Value.Alias)
	assert.Equal(t, "a", records[3].Value.Alias)
	for _, record := range records {
		assert.Equal(t, "number", record.Type)
		assert.True(t, record.IsTypeInferred)
	}
}

func TestFigmaTypeMappingExplicitChoicesAndFamilyHints(t *testing.T) {
	mapping := &figmaMapping{Records: []figmaMappedVariable{figmaTypedRecord("delay", "number", "0.25", "", ""), figmaTypedRecord("gap", "number", "24", "", ""), figmaTypedRecord("font", "string", `"Inter"`, "", "")}}
	mapping.Records[2].Source.Metadata.Scopes = []string{"FONT_FAMILY"}
	records, err := normalizeFigmaMapping(nil, mapping, figmaNormalizationOptions{RemBase: 16, Types: map[string]figmaTypeChoice{"delay": {Type: "duration", Unit: "ms"}, "gap": {Type: "dimension", Unit: "rem"}}})
	require.NoError(t, err)
	assert.Equal(t, tokens.Duration{V: 250, Unit: "ms"}, records[0].Value.Lit)
	assert.Equal(t, tokens.Dim{V: 1.5, Unit: "rem"}, records[1].Value.Lit)
	assert.Equal(t, []string{"Inter"}, records[2].Value.Lit)
	assert.False(t, records[0].IsTypeInferred)
	assert.True(t, records[2].IsTypeInferred)
}

func TestFigmaTypeMappingRefusesInvalidConstraintsWithoutPartialResults(t *testing.T) {
	for _, test := range []struct {
		name     string
		existing *tokens.Set
		records  []figmaMappedVariable
		choices  map[string]figmaTypeChoice
	}{
		{name: "missing mapping"},
		{name: "unhinted string", records: []figmaMappedVariable{figmaTypedRecord("x", "string", `"Hello"`, "", "")}},
		{name: "unsupported native weight", records: []figmaMappedVariable{figmaTypedRecord("x", "fontWeight", "600", "", "")}},
		{name: "existing non-unit literal", existing: &tokens.Set{Tokens: map[string]*tokens.Token{"x": {Type: "dimension", Default: &tokens.Value{Lit: float64(1)}}}}, records: []figmaMappedVariable{figmaTypedRecord("x", "number", "1", "", "")}},
		{name: "existing invalid unit", existing: &tokens.Set{Tokens: map[string]*tokens.Token{"x": {Type: "dimension", Default: &tokens.Value{Lit: tokens.Dim{V: 1, Unit: "em"}}}}}, records: []figmaMappedVariable{figmaTypedRecord("x", "number", "1", "", "")}},
		{name: "unsupported boolean", records: []figmaMappedVariable{figmaTypedRecord("x", "boolean", "true", "", "")}},
		{name: "missing alias", records: []figmaMappedVariable{figmaTypedRecord("x", "number", "1", "missing", "")}},
		{name: "incompatible source choice", records: []figmaMappedVariable{figmaTypedRecord("x", "number", "1", "", "")}, choices: map[string]figmaTypeChoice{"x": {Type: "color"}}},
		{name: "unknown choice", records: []figmaMappedVariable{figmaTypedRecord("x", "number", "1", "", "")}, choices: map[string]figmaTypeChoice{"typo": {Type: "number"}}},
		{name: "unsupported choice", records: []figmaMappedVariable{figmaTypedRecord("x", "number", "1", "", "")}, choices: map[string]figmaTypeChoice{"x": {Type: "shadow"}}},
		{name: "invalid unit", records: []figmaMappedVariable{figmaTypedRecord("x", "number", "1", "", "")}, choices: map[string]figmaTypeChoice{"x": {Type: "dimension", Unit: "em"}}},
		{name: "unit on number", records: []figmaMappedVariable{figmaTypedRecord("x", "number", "1", "", "")}, choices: map[string]figmaTypeChoice{"x": {Type: "number", Unit: "px"}}},
		{name: "bad scalar after valid", records: []figmaMappedVariable{figmaTypedRecord("good", "number", "1", "", ""), figmaTypedRecord("bad", "number", `"not numeric"`, "", "")}},
		{name: "alias type conflict", records: []figmaMappedVariable{figmaTypedRecord("a", "number", "1", "b", ""), figmaTypedRecord("b", "color", `{}`, "", "")}},
		{name: "existing type change", existing: &tokens.Set{Tokens: map[string]*tokens.Token{"x": {Type: "number"}}}, records: []figmaMappedVariable{figmaTypedRecord("x", "number", "1", "", "")}, choices: map[string]figmaTypeChoice{"x": {Type: "dimension"}}},
		{name: "existing unit change", existing: &tokens.Set{Tokens: map[string]*tokens.Token{"x": {Type: "dimension", Default: &tokens.Value{Lit: tokens.Dim{V: 1, Unit: "rem"}}}}}, records: []figmaMappedVariable{figmaTypedRecord("x", "number", "1", "", "")}, choices: map[string]figmaTypeChoice{"x": {Unit: "px"}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			records, err := normalizeFigmaMapping(test.existing, &figmaMapping{Records: test.records}, figmaNormalizationOptions{Types: test.choices, RemBase: 16})
			require.Error(t, err)
			assert.Nil(t, records)
			var sourceError *FigmaError
			require.ErrorAs(t, err, &sourceError)
			assert.Contains(t, err.Error(), "retry")
		})
	}
}

func TestFigmaTypeMappingPreservesResolutionCause(t *testing.T) {
	existing := &tokens.Set{Tokens: map[string]*tokens.Token{"x": {Type: "dimension", Default: &tokens.Value{Alias: "missing"}}}}
	records, err := normalizeFigmaMapping(existing, &figmaMapping{Records: []figmaMappedVariable{figmaTypedRecord("x", "number", "1", "", "")}}, figmaNormalizationOptions{RemBase: 16})
	require.Error(t, err)
	assert.Nil(t, records)
	assert.NotNil(t, errors.Unwrap(err))
	assert.Contains(t, err.Error(), "missing")
}

func TestFigmaTypeMappingSupportedTypesAndExistingDuration(t *testing.T) {
	existing := &tokens.Set{Tokens: map[string]*tokens.Token{"known-delay": {Type: "duration", Default: &tokens.Value{Lit: tokens.Duration{V: 1, Unit: "s"}}}, "known-family": {Type: "fontFamily"}}}
	mapping := &figmaMapping{Records: []figmaMappedVariable{
		figmaTypedRecord("color", "color", `{"colorSpace":"srgb","components":[1,0,0]}`, "", ""),
		figmaTypedRecord("duration", "duration", `{"value":1,"unit":"s"}`, "", ""),
		figmaTypedRecord("dimension", "dimension", `{"value":2,"unit":"rem"}`, "", ""),
		figmaTypedRecord("family", "fontFamily", `["Inter"]`, "", ""),
		figmaTypedRecord("weight", "number", "650", "", ""),
		figmaTypedRecord("known-delay", "number", "0.5", "", ""),
		figmaTypedRecord("explicit-family", "string", `"Inter"`, "", ""),
		figmaTypedRecord("alias-family", "string", `"Inter"`, "known-family", ""),
	}}
	records, err := normalizeFigmaMapping(existing, mapping, figmaNormalizationOptions{RemBase: 16, Types: map[string]figmaTypeChoice{"weight": {Type: "fontWeight"}, "explicit-family": {Type: "fontFamily"}}})
	require.NoError(t, err)
	require.Len(t, records, 8)
	assert.Equal(t, "color", records[0].Type)
	assert.Equal(t, tokens.Duration{V: 1000, Unit: "ms"}, records[1].Value.Lit)
	assert.Equal(t, tokens.Dim{V: 32, Unit: "px"}, records[2].Value.Lit)
	assert.False(t, records[3].IsTypeInferred)
	assert.Equal(t, float64(650), records[4].Value.Lit)
	assert.Equal(t, tokens.Duration{V: 0.5, Unit: "s"}, records[5].Value.Lit)
	assert.False(t, records[6].IsTypeInferred)
	assert.Equal(t, "known-family", records[7].Value.Alias)
}

func TestFigmaTypeMappingAppDesign(t *testing.T) {
	loaded, diagnostics, err := project.Load(os.DirFS("../../app-design"))
	require.NoError(t, err)
	require.Empty(t, diagnostics)
	document, err := readFigma(os.DirFS("../emit/testdata/figma/app-design"), ".")
	require.NoError(t, err)
	mapping, err := mapFigma(loaded.Config, loaded.Tokens, document, figmaMappingOptions{})
	require.NoError(t, err)
	records, err := normalizeFigmaMapping(loaded.Tokens, mapping, figmaNormalizationOptions{RemBase: 16})
	require.NoError(t, err)
	require.Len(t, records, 224)
	for _, record := range records {
		assert.Equal(t, loaded.Tokens.Tokens[record.Token].Type, record.Type)
		assert.False(t, record.IsTypeInferred)
		assert.False(t, record.IsUnitInferred)
	}
}

func TestFigmaTypeMappingNativeDesignerDimensionChoice(t *testing.T) {
	document, err := readFigma(os.DirFS("testdata/figma-designer"), "Appearance")
	require.NoError(t, err)
	mapping, err := mapFigma(figmaMappingConfig(t), nil, document, figmaMappingOptions{})
	require.NoError(t, err)
	records, err := normalizeFigmaMapping(nil, mapping, figmaNormalizationOptions{RemBase: 16, Types: map[string]figmaTypeChoice{"spacing": {Type: "dimension", Unit: "rem"}}})
	require.NoError(t, err)
	require.Len(t, records, 4)
	for _, record := range records {
		assert.Equal(t, "dimension", record.Type)
		if record.Token == "space-action" {
			assert.Equal(t, "spacing", record.Value.Alias)
		}
	}
}
