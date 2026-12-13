// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"encoding/json"
	"fmt"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"os"
	"slices"
	"strings"
	"testing"
)

func figmaMappingConfig(t *testing.T) *config.Config {
	t.Helper()
	cfg, diagnostics := config.Load([]byte(`version: 1
modes:
  appearance: {values: [light, dark], base: light, binding: runtime}
  density: {values: [standard, touch], base: standard, binding: runtime}
`))
	require.Empty(t, diagnostics)
	return cfg
}
func figmaSourceVariable(name string) figmaVariable {
	return figmaVariable{Name: name, Type: "number", Value: json.RawMessage(`1`)}
}
func TestFigmaMappingIdentityAndAliasPriority(t *testing.T) {
	cfg := figmaMappingConfig(t)
	existing := &tokens.Set{Tokens: map[string]*tokens.Token{"kept": {Name: "kept", Type: "number", Tier: "component"}, "web-name": {Name: "web-name", Tier: "semantic"}}}
	renamed := figmaSourceVariable("renamed/in/figma")
	renamed.Metadata.VariableID = "id-kept"
	renamed.Metadata.CodeSyntax = map[string]string{"WEB": "var(--web-name)"}
	byWeb := figmaSourceVariable("other/name")
	byWeb.Metadata.CodeSyntax = map[string]string{"WEB": "var(--web-name)"}
	alias := figmaSourceVariable("uses/kept")
	alias.Alias = &figmaAlias{Collection: "Core", Name: renamed.Name}
	doc := &figmaDocument{Modes: []figmaMode{{Collection: "Core", Name: "Value", Variables: []figmaVariable{alias, byWeb, renamed}}}}
	mapping, err := mapFigma(cfg, existing, doc, figmaMappingOptions{Identities: map[string]string{"id-kept": "kept"}})
	require.NoError(t, err)
	require.Len(t, mapping.Records, 3)
	assert.Equal(t, "kept", mapping.Records[0].Alias)
	assert.Equal(t, "semantic", mapping.Records[0].Tier)
	assert.Equal(t, "web-name", mapping.Records[1].Token)
	assert.Equal(t, "kept", mapping.Records[2].Token)
	assert.Equal(t, "component", mapping.Records[2].Tier)
	assert.Equal(t, "lock", mapping.Records[2].Match)
	assert.Equal(t, "WEB", mapping.Records[1].Match)
	assert.Equal(t, "renamed/in/figma", doc.Modes[0].Variables[2].Name)
}
func TestFigmaMappingUsesWebNameForNewTokens(t *testing.T) {
	variable := figmaSourceVariable("color/brand")
	variable.Metadata.CodeSyntax = map[string]string{"WEB": "var(--brand)"}
	alias := figmaSourceVariable("color/action")
	alias.Alias = &figmaAlias{Collection: "Palette", Name: variable.Name}
	document := &figmaDocument{Modes: []figmaMode{{Collection: "Palette", Name: "Value", Variables: []figmaVariable{variable, alias}}}}
	mapping, err := mapFigma(figmaMappingConfig(t), nil, document, figmaMappingOptions{})
	require.NoError(t, err)
	assert.Equal(t, "brand", mapping.Records[0].Token)
	assert.Equal(t, "WEB", mapping.Records[0].Match)
	assert.Equal(t, "brand", mapping.Records[1].Alias)
}

func TestFigmaMappingModesAndTiers(t *testing.T) {
	cfg := figmaMappingConfig(t)
	literal := figmaSourceVariable("space/large")
	alias := figmaSourceVariable("space/large")
	alias.Alias = &figmaAlias{Collection: "Primitives", Name: "space/base"}
	doc := &figmaDocument{Modes: []figmaMode{
		{Collection: "Appearance × Density", Name: "light + standard", Variables: []figmaVariable{literal}},
		{Collection: "Appearance × Density", Name: "dark + touch", Variables: []figmaVariable{alias}},
		{Collection: "Primitives", Name: "Value", Variables: []figmaVariable{figmaSourceVariable("space/base")}},
	}}
	mapping, err := mapFigma(cfg, nil, doc, figmaMappingOptions{})
	require.NoError(t, err)
	assert.Equal(t, config.ModeKey(""), mapping.Records[0].Mode)
	assert.Equal(t, config.ModeKey("appearance:dark+density:touch"), mapping.Records[1].Mode)
	assert.Equal(t, config.ModeKey("appearance:light+density:standard"), mapping.Records[0].Context)
	assert.Equal(t, "semantic", mapping.Records[0].Tier)
	assert.Equal(t, "semantic", mapping.Records[1].Tier)
	assert.Equal(t, "primitive", mapping.Records[2].Tier)
	assert.True(t, mapping.Records[0].TierInferred)
	assert.Equal(t, "space-base", mapping.Records[1].Alias)
}
func TestFigmaMappingExplicitOverrides(t *testing.T) {
	cfg := figmaMappingConfig(t)
	reference := figmaReference{"Palette", "Dark Brand"}
	variable := figmaSourceVariable("Not a Token")
	doc := &figmaDocument{Modes: []figmaMode{{Collection: reference.Collection, Name: reference.Name, Variables: []figmaVariable{variable}}}}
	options := figmaMappingOptions{Modes: map[figmaReference]config.ModeKey{reference: "appearance:dark"}, Names: map[figmaReference]string{{"Palette", variable.Name}: "brand"}, Tiers: map[figmaReference]string{{"Palette", variable.Name}: "semantic"}}
	mapping, err := mapFigma(cfg, nil, doc, options)
	require.NoError(t, err)
	assert.Equal(t, "brand", mapping.Records[0].Token)
	assert.Equal(t, "semantic", mapping.Records[0].Tier)
	assert.False(t, mapping.Records[0].TierInferred)
	assert.Equal(t, "explicit", mapping.Records[0].Match)
	assert.Equal(t, config.ModeKey("appearance:dark"), options.Modes[reference])
}
func TestFigmaMappingRejectsAmbiguity(t *testing.T) {
	for _, testcase := range []struct {
		name     string
		doc      *figmaDocument
		options  figmaMappingOptions
		existing *tokens.Set
	}{
		{name: "unknown mode", doc: &figmaDocument{Modes: []figmaMode{{Collection: "Palette", Name: "Night", Variables: []figmaVariable{figmaSourceVariable("x")}}}}},
		{name: "bad name", doc: &figmaDocument{Modes: []figmaMode{{Collection: "Core", Name: "Value", Variables: []figmaVariable{figmaSourceVariable("Not valid")}}}}},
		{name: "name collision", doc: &figmaDocument{Modes: []figmaMode{{Collection: "Core", Name: "Value", Variables: []figmaVariable{figmaSourceVariable("a/b"), figmaSourceVariable("a-b")}}}}},
		{name: "alias target", doc: &figmaDocument{Modes: []figmaMode{{Collection: "Core", Name: "Value", Variables: []figmaVariable{{Name: "x", Type: "number", Alias: &figmaAlias{Collection: "Other", Name: "missing"}}}}}}},
		{name: "stale lock", doc: &figmaDocument{Modes: []figmaMode{{Collection: "Core", Name: "Value", Variables: []figmaVariable{{Name: "x", Type: "number", Metadata: figmaMetadata{VariableID: "id"}}}}}}, options: figmaMappingOptions{Identities: map[string]string{"id": "removed"}}},
		{name: "invalid tier", doc: &figmaDocument{Modes: []figmaMode{{Collection: "Core", Name: "Value", Variables: []figmaVariable{figmaSourceVariable("x")}}}}, options: figmaMappingOptions{Tiers: map[figmaReference]string{{"Core", "x"}: "typo"}}},
		{name: "invalid explicit mode", doc: &figmaDocument{Modes: []figmaMode{{Collection: "Core", Name: "Value", Variables: []figmaVariable{figmaSourceVariable("x")}}}}, options: figmaMappingOptions{Modes: map[figmaReference]config.ModeKey{{"Core", "Value"}: "appearance:typo"}}},
		{name: "duplicate variable ID", doc: &figmaDocument{Modes: []figmaMode{{Collection: "Core", Name: "Value", Variables: []figmaVariable{{Name: "x", Type: "number", Metadata: figmaMetadata{VariableID: "id"}}, {Name: "y", Type: "number", Metadata: figmaMetadata{VariableID: "id"}}}}}}},
		{name: "inconsistent variable ID", doc: &figmaDocument{Modes: []figmaMode{{Collection: "Appearance", Name: "light", Variables: []figmaVariable{{Name: "x", Type: "number", Metadata: figmaMetadata{VariableID: "one"}}}}, {Collection: "Appearance", Name: "dark", Variables: []figmaVariable{{Name: "x", Type: "number", Metadata: figmaMetadata{VariableID: "two"}}}}}}},
	} {
		t.Run(testcase.name, func(t *testing.T) {
			result, err := mapFigma(figmaMappingConfig(t), testcase.existing, testcase.doc, testcase.options)
			require.Error(t, err)
			assert.Nil(t, result)
			var sourceError *FigmaError
			assert.ErrorAs(t, err, &sourceError)
		})
	}
}

func TestFigmaMappingAppDesign(t *testing.T) {
	source, err := readFigma(os.DirFS("../emit/testdata/figma/app-design"), ".")
	require.NoError(t, err)
	loaded, diagnostics, err := project.Load(os.DirFS("../../app-design"))
	require.NoError(t, err)
	require.Empty(t, diagnostics)
	mapping, err := mapFigma(loaded.Config, loaded.Tokens, source, figmaMappingOptions{})
	require.NoError(t, err)
	require.Len(t, mapping.Records, 224)
	for _, record := range mapping.Records {
		require.Contains(t, loaded.Tokens.Tokens, record.Token)
		assert.False(t, record.TierInferred)
		if record.Source.Alias != nil {
			assert.NotEmpty(t, record.Alias)
		}
	}
}

// Airframe's export writes a combined collection's folder with an ASCII x
// (Go module zips refuse ×). The folder stays the collection's identity, so
// a native collection named with " x " keeps its name; its modes still map
// to the axes, and an alias that names the collection with × finds it.
func TestFigmaReadsASCIICombinedFolders(t *testing.T) {
	source, err := readFigma(os.DirFS("../emit/testdata/figma/fixture"), ".")
	require.NoError(t, err)
	var combined []string
	for _, mode := range source.Modes {
		if strings.Contains(mode.Collection, "Density") && strings.Contains(mode.Collection, "Appearance") {
			combined = append(combined, mode.Collection+"/"+mode.Name)
		}
	}
	slices.Sort(combined)
	assert.Equal(t, []string{"Appearance x Density/dark + standard", "Appearance x Density/dark + touch",
		"Appearance x Density/light + standard", "Appearance x Density/light + touch"}, combined, "the folder name is kept")

	cfg := figmaMappingConfig(t)
	target := figmaSourceVariable("gap")
	user := figmaSourceVariable("uses-gap")
	user.Alias = &figmaAlias{Collection: "Appearance × Density", Name: "gap"}
	doc := &figmaDocument{Modes: []figmaMode{
		{Collection: "Appearance x Density", Name: "dark + touch", Variables: []figmaVariable{target}},
		{Collection: "Tokens", Name: "Value", Variables: []figmaVariable{user}},
	}}
	result, err := mapFigma(cfg, nil, doc, figmaMappingOptions{})
	require.NoError(t, err)
	require.Len(t, result.Records, 2)
	assert.Equal(t, "Appearance x Density", result.Records[0].Collection)
	assert.NotEmpty(t, result.Records[0].Context, "the ASCII folder's mode maps to the axes")
	assert.Equal(t, result.Records[0].Token, result.Records[1].Alias, "an alias naming the collection with × finds the ASCII folder")
}

func TestFigmaMappingInputAndModeErrors(t *testing.T) {
	cfg := figmaMappingConfig(t)
	result, err := mapFigma(nil, nil, &figmaDocument{}, figmaMappingOptions{})
	require.Error(t, err)
	assert.Nil(t, result)
	result, err = mapFigma(cfg, nil, nil, figmaMappingOptions{})
	require.Error(t, err)
	assert.Nil(t, result)
	result, err = mapFigma(cfg, nil, &figmaDocument{}, figmaMappingOptions{})
	require.Error(t, err)
	assert.Nil(t, result)
	for _, mode := range []figmaMode{
		{Collection: "Appearance", Name: "typo", Variables: []figmaVariable{figmaSourceVariable("x")}},
		{Collection: "Appearance × Missing", Name: "light + touch", Variables: []figmaVariable{figmaSourceVariable("x")}},
	} {
		result, err = mapFigma(cfg, nil, &figmaDocument{Modes: []figmaMode{mode}}, figmaMappingOptions{})
		require.Error(t, err)
		assert.Nil(t, result)
	}
	cfg.Axes = append(cfg.Axes, config.Axis{Name: "APPEARANCE", Values: []string{"light", "dark"}})
	result, err = mapFigma(cfg, nil, &figmaDocument{Modes: []figmaMode{{Collection: "Appearance", Name: "light", Variables: []figmaVariable{figmaSourceVariable("x")}}}}, figmaMappingOptions{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ambiguous")
	assert.Nil(t, result)
}

func TestFigmaMappingRejectsConflictingCellsAndMetadata(t *testing.T) {
	for _, testcase := range []struct {
		name     string
		variable figmaVariable
		options  figmaMappingOptions
	}{
		{name: "duplicate mode", variable: figmaSourceVariable("x")},
		{name: "changed name metadata", variable: figmaVariable{Name: "x", Type: "number", Metadata: figmaMetadata{CodeSyntax: map[string]string{"WEB": "var(--other)"}}}},
	} {
		t.Run(testcase.name, func(t *testing.T) {
			source := &figmaDocument{Modes: []figmaMode{{Collection: "Core", Name: "Value", Variables: []figmaVariable{figmaSourceVariable("x")}}, {Collection: "Core", Name: "Other", Variables: []figmaVariable{testcase.variable}}}}
			options := figmaMappingOptions{Modes: map[figmaReference]config.ModeKey{{"Core", "Value"}: "", {"Core", "Other"}: ""}}
			existing := &tokens.Set{Tokens: map[string]*tokens.Token{"other": {Name: "other", Tier: "semantic"}}}
			result, err := mapFigma(figmaMappingConfig(t), existing, source, options)
			require.Error(t, err)
			assert.Nil(t, result)
		})
	}
}

func TestFigmaMappingAliasToExistingTokenAndDefaultAxes(t *testing.T) {
	cfg := figmaMappingConfig(t)
	cfg.Axes[0].Base = ""
	variable := figmaSourceVariable("copy")
	variable.Alias = &figmaAlias{Collection: "Library", Name: "base/value"}
	existing := &tokens.Set{Tokens: map[string]*tokens.Token{"base-value": {Name: "base-value", Tier: "primitive"}}}
	source := &figmaDocument{Modes: []figmaMode{{Collection: "Appearance", Name: "light", Variables: []figmaVariable{variable}}}}
	result, err := mapFigma(cfg, existing, source, figmaMappingOptions{})
	require.NoError(t, err)
	assert.Equal(t, config.ModeKey(""), result.Records[0].Mode)
	assert.Equal(t, "base-value", result.Records[0].Alias)
}

func TestFigmaMappingAliasToRenamedExistingToken(t *testing.T) {
	variable := figmaSourceVariable("copy")
	variable.Alias = &figmaAlias{Collection: "Library", Name: "old/name"}
	existing := &tokens.Set{Tokens: map[string]*tokens.Token{"renamed": {Name: "renamed", Tier: "primitive"}}}
	source := &figmaDocument{Modes: []figmaMode{{Collection: "Tokens", Name: "Value", Variables: []figmaVariable{variable}}}}
	options := figmaMappingOptions{Names: map[figmaReference]string{{"Library", "old/name"}: "renamed"}}
	result, err := mapFigma(figmaMappingConfig(t), existing, source, options)
	require.NoError(t, err)
	assert.Equal(t, "renamed", result.Records[0].Alias)
}

func TestFigmaMappingSingleValueModeIsNeutralWhenCollectionNamesAnAxis(t *testing.T) {
	cfg := figmaMappingConfig(t)
	mode := figmaMode{Collection: "Appearance", Name: "Value", Variables: []figmaVariable{figmaSourceVariable("x")}}
	result, err := mapFigma(cfg, nil, &figmaDocument{Modes: []figmaMode{mode}}, figmaMappingOptions{})
	require.NoError(t, err)
	assert.Equal(t, config.ModeKey(""), result.Records[0].Mode)
	assert.Equal(t, config.ModeKey(""), result.Records[0].Context)
	explicit := figmaMappingOptions{Modes: map[figmaReference]config.ModeKey{{"Appearance", "Value"}: "appearance:dark"}}
	result, err = mapFigma(cfg, nil, &figmaDocument{Modes: []figmaMode{mode}}, explicit)
	require.NoError(t, err)
	assert.Equal(t, config.ModeKey("appearance:dark"), result.Records[0].Mode)
}

func TestFigmaMappingNativeDesignerExport(t *testing.T) {
	document, err := readFigma(os.DirFS("testdata/figma-designer"), "Appearance")
	require.NoError(t, err)
	mapping, err := mapFigma(figmaMappingConfig(t), nil, document, figmaMappingOptions{})
	require.NoError(t, err)
	require.Len(t, mapping.Records, 4)
	values := map[config.ModeKey]string{"": "8", "appearance:dark": "12"}
	for _, record := range mapping.Records {
		require.Equal(t, "Appearance", record.Collection)
		require.NotEmpty(t, record.Source.Metadata.VariableID)
		if record.Token == "spacing" {
			assert.JSONEq(t, values[record.Mode], string(record.Source.Value))
			assert.Equal(t, "WEB", record.Match)
			assert.Equal(t, "Designer-authored spacing baseline.", record.Source.Description)
			assert.Equal(t, "primitive", record.Tier)
		} else {
			assert.Equal(t, "space-action", record.Token)
			assert.Equal(t, "spacing", record.Alias)
			assert.Equal(t, "semantic", record.Tier)
		}
	}
}

func TestFigmaMappingNoncanonicalWebSyntaxUsesNameMapping(t *testing.T) {
	for _, web := range []string{"var(--brand, red)", "var(--Brand)", "var(--)", "var(--brand))"} {
		t.Run(web, func(t *testing.T) {
			source := figmaSourceVariable("color/base")
			source.Metadata.CodeSyntax = map[string]string{"WEB": web}
			document := &figmaDocument{Modes: []figmaMode{{Collection: "Core", Name: "Value", Variables: []figmaVariable{source}}}}
			mapping, err := mapFigma(figmaMappingConfig(t), nil, document, figmaMappingOptions{Names: map[figmaReference]string{{"Core", source.Name}: "brand"}})
			require.NoError(t, err)
			assert.Equal(t, "brand", mapping.Records[0].Token)
			assert.Equal(t, "explicit", mapping.Records[0].Match)
		})
	}
}

func TestFigmaMappingOmittedAliasTargetUsesLockedIdentity(t *testing.T) {
	for _, unrelated := range []bool{false, true} {
		for _, stale := range []bool{false, true} {
			t.Run(fmt.Sprintf("unrelated=%t/stale=%t", unrelated, stale), func(t *testing.T) {
				existing := &tokens.Set{Tokens: map[string]*tokens.Token{}}
				if !stale {
					existing.Tokens["renamed"] = &tokens.Token{Name: "renamed", Tier: "primitive"}
				}
				if unrelated {
					existing.Tokens["old-name"] = &tokens.Token{Name: "old-name", Tier: "primitive"}
				}
				alias := figmaSourceVariable("action")
				alias.Alias = &figmaAlias{Collection: "Omitted", Name: "old/name"}
				alias.Metadata.AliasData = &figmaAliasData{VariableID: "target-id"}
				document := &figmaDocument{Modes: []figmaMode{{Collection: "Core", Name: "Value", Variables: []figmaVariable{alias}}}}
				options := figmaMappingOptions{Identities: map[string]string{"target-id": "renamed"}, Names: map[figmaReference]string{{"Omitted", "old/name"}: "old-name"}}
				mapping, err := mapFigma(figmaMappingConfig(t), existing, document, options)
				if stale {
					require.Error(t, err)
					assert.Contains(t, err.Error(), "locked token renamed no longer exists")
					assert.Nil(t, mapping)
					return
				}
				require.NoError(t, err)
				require.Len(t, mapping.Records, 1)
				assert.Equal(t, "renamed", mapping.Records[0].Alias)
			})
		}
	}
}
