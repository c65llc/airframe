// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"maps"
	"testing"

	"github.com/c65llc/airframe/internal/format"
	"github.com/c65llc/airframe/internal/importer"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFigmaIdentityPreviewIsolatesSelectedFileLocalIDs(t *testing.T) {
	for _, fileKey := range []string{"one", "two"} {
		t.Run(fileKey, func(t *testing.T) {
			files := formattedFigmaImportFiles(t)
			files["ds/tokens/other.tokens.json"] = `{"other":{"$type":"number","$value":3,"$description":"Keep other","$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`
			formatted, err := format.File("ds/tokens/other.tokens.json", []byte(files["ds/tokens/other.tokens.json"]))
			require.NoError(t, err)
			files["ds/tokens/other.tokens.json"] = string(formatted)
			originalFiles := maps.Clone(files)
			lock := []byte(`{"version":1,"files":{"one":{"variables":{"original":{"id":"VariableID:1:3"}}},"two":{"variables":{"other":{"id":"VariableID:1:3"}},"styles":{"keep":true}}}}`)
			native := project.MemFS{"Tokens/Value.json": `{"renamed":{"$type":"number","$value":9,"$extensions":{"com.figma.variableId":"VariableID:1:3"}},"$extensions":{"com.figma.modeName":"Value"}}`}
			options := FigmaImportOptions{FileKey: fileKey, IdentityLock: lock}
			result, err := PlanFigmaImport(files, native, options, ".")
			require.NoError(t, err)
			assert.Equal(t, fileKey, result.FileKey)
			assert.Nil(t, options.Values.Identities)
			assert.Equal(t, string(lock), string(result.Edit.Current[FigmaIdentityFile]))
			assert.NotContains(t, result.Edit.Sources, FigmaIdentityFile)
			assert.Equal(t, originalFiles, files)
			selected := "original"
			unchanged := "other"
			old := float64(3)
			if fileKey == "two" {
				selected = "other"
				unchanged = "original"
				old = 1
			}
			assert.Equal(t, selected, result.Mappings[0].Token)
			for name, data := range result.Edit.Sources {
				files[name] = string(data)
			}
			after, ds, err := project.Load(files)
			require.NoError(t, err)
			require.Empty(t, ds)
			assert.Equal(t, float64(9), after.Tokens.Tokens[selected].Default.Lit)
			assert.Equal(t, old, after.Tokens.Tokens[unchanged].Default.Lit)
			result.Edit.Current[FigmaIdentityFile][0] = 'x'
			assert.Equal(t, byte('{'), lock[0])
		})
	}
}

func TestFigmaIdentityPreviewLearnsObservedIDsWithoutWriting(t *testing.T) {
	files := formattedFigmaImportFiles(t)
	native := project.MemFS{"Tokens/Value.json": `{"original":{"$type":"number","$value":2,"$extensions":{"com.figma.variableId":"VariableID:1:3"}},"$extensions":{"com.figma.modeName":"Value"}}`}
	result, err := PlanFigmaImport(files, native, FigmaImportOptions{FileKey: "selectedFile"}, ".")
	require.NoError(t, err)
	assert.NotContains(t, result.Edit.Current, FigmaIdentityFile)
	require.Contains(t, result.Edit.Sources, FigmaIdentityFile)
	index, err := importer.ReadFigmaIdentities(result.Edit.Sources[FigmaIdentityFile], "selectedFile")
	require.NoError(t, err)
	assert.Equal(t, "original", index["VariableID:1:3"])
	assert.NotContains(t, files, FigmaIdentityFile)
}

func TestFigmaIdentityPreviewRejectsAmbiguousOrCorruptIdentityInputs(t *testing.T) {
	for _, options := range []FigmaImportOptions{
		{IdentityLock: []byte(`{"version":1,"files":{}}`)},
		{FileKey: "invalid/file"},
		{FileKey: "selectedFile", IdentityLock: []byte("{")},
		{FileKey: "selectedFile", Values: importer.FigmaValueOptions{Identities: map[string]string{"id": "original"}}},
	} {
		files := formattedFigmaImportFiles(t)
		native := project.MemFS{"Tokens/Value.json": `{"original":{"$type":"number","$value":2},"$extensions":{"com.figma.modeName":"Value"}}`}
		result, err := PlanFigmaImport(files, native, options, ".")
		require.Error(t, err)
		assert.Nil(t, result)
	}
}

func TestFigmaIdentityPreviewValidatesDefaultFigmaOutputsWithNoObservedIDs(t *testing.T) {
	files := formattedFigmaImportFiles(t)
	files["airframe.yaml"] += "  design: {emit: [figma]}\n"
	formatted, err := format.File("airframe.yaml", []byte(files["airframe.yaml"]))
	require.NoError(t, err)
	files["airframe.yaml"] = string(formatted)
	native := project.MemFS{"Tokens/Value.json": `{"original":{"$type":"number","$value":2},"$extensions":{"com.figma.modeName":"Value"}}`}
	result, err := PlanFigmaImport(files, native, FigmaImportOptions{FileKey: "selectedFile"}, ".")
	require.NoError(t, err)
	assert.NotContains(t, result.Edit.Sources, FigmaIdentityFile)
	assert.NotContains(t, result.Edit.Current, FigmaIdentityFile)
	assert.NotEmpty(t, result.Edit.Outputs)
}

func TestFigmaIdentityPreviewReturnsNoPartialProposalWhenObservationFails(t *testing.T) {
	files := formattedFigmaImportFiles(t)
	before := maps.Clone(files)
	native := project.MemFS{"Tokens/Value.json": `{"original":{"$type":"number","$value":2,"$extensions":{"com.figma.variableId":"VariableID:unverifiedKey/-1:-1"}},"$extensions":{"com.figma.modeName":"Value"}}`}
	result, err := PlanFigmaImport(files, native, FigmaImportOptions{FileKey: "selectedFile"}, ".")
	require.ErrorContains(t, err, "published alias placeholder")
	assert.Nil(t, result)
	assert.Equal(t, before, files)
}

func TestFigmaIdentityPreviewPreservesUnboundReadOnlyIdentityMapping(t *testing.T) {
	files := formattedFigmaImportFiles(t)
	native := project.MemFS{"Tokens/Value.json": `{"renamed":{"$type":"number","$value":2,"$extensions":{"com.figma.variableId":"VariableID:1:3"}},"$extensions":{"com.figma.modeName":"Value"}}`}
	options := FigmaImportOptions{Values: importer.FigmaValueOptions{Identities: map[string]string{"VariableID:1:3": "original"}}}
	result, err := PlanFigmaImport(files, native, options, ".")
	require.NoError(t, err)
	assert.Empty(t, result.FileKey)
	assert.Equal(t, "original", result.Mappings[0].Token)
	assert.Equal(t, map[string]string{"VariableID:1:3": "original"}, options.Values.Identities)
	assert.NotContains(t, result.Edit.Sources, FigmaIdentityFile)
}

func TestFigmaIdentityPreviewRefusesGeneratedOutputsAtIdentityPath(t *testing.T) {
	for _, output := range []string{"figma.lock.json", "FIGMA.LOCK.JSON", "figma.lock.json/export.css"} {
		t.Run(output, func(t *testing.T) {
			files := formattedFigmaImportFiles(t)
			files["airframe.yaml"] = "version: 1\ncontent: ds\nplatforms:\n  web: {emit: [css], out: " + output + "}\n"
			formatted, err := format.File("airframe.yaml", []byte(files["airframe.yaml"]))
			require.NoError(t, err)
			files["airframe.yaml"] = string(formatted)
			before := maps.Clone(files)
			native := project.MemFS{"Tokens/Value.json": `{"original":{"$type":"number","$value":2,"$extensions":{"com.figma.variableId":"VariableID:1:3"}},"$extensions":{"com.figma.modeName":"Value"}}`}
			result, err := PlanFigmaImport(files, native, FigmaImportOptions{FileKey: "selectedFile"}, ".")
			require.Error(t, err)
			assert.Nil(t, result)
			assert.Equal(t, before, files)
		})
	}
}
