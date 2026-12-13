// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func nativePathBody(t *testing.T, parts []string, mode string) string {
	t.Helper()
	var node any = map[string]any{"$type": "number", "$value": 1}
	for i := len(parts) - 1; i >= 0; i-- {
		node = map[string]any{parts[i]: node}
	}
	root := node.(map[string]any)
	root["$extensions"] = map[string]any{"com.figma.modeName": mode}
	data, err := json.Marshal(root)
	require.NoError(t, err)
	return string(data)
}

func TestFigmaReaderBoundsPathsBeforeRetainingExpandedPrefixes(t *testing.T) {
	for _, parts := range [][]string{{strings.Repeat("a", 4097)}, {strings.Repeat("a", 2048), strings.Repeat("b", 2048)}, {strings.Repeat("é", 2049)}} {
		files := project.MemFS{"Tokens/Value.json": nativePathBody(t, parts, "Value")}
		document, err := readFigma(files, ".")
		require.Error(t, err)
		assert.Nil(t, document)
		assert.Less(t, len(err.Error()), 1024)
	}
	// A small document currently amplifies this prefix into every retained leaf.
	leaves := map[string]any{}
	for i := 0; i < 32; i++ {
		leaves[strings.Repeat("x", i+1)] = map[string]any{"$value": 1}
	}
	root := map[string]any{strings.Repeat("a", 65536): map[string]any{"$type": "number", "children": leaves}, "$extensions": map[string]any{"com.figma.modeName": "Value"}}
	data, err := json.Marshal(root)
	require.NoError(t, err)
	document, err := readFigma(project.MemFS{"Tokens/Value.json": string(data)}, ".")
	require.Error(t, err)
	assert.Nil(t, document)
	assert.Less(t, len(err.Error()), 1024)
}

func TestFigmaReaderPreservesExactPathByteBoundariesAndUnicode(t *testing.T) {
	for _, parts := range [][]string{{strings.Repeat("a", 4096)}, {strings.Repeat("a", 2047), strings.Repeat("b", 2048)}, {strings.Repeat("é", 2048)}} {
		document, err := readFigma(project.MemFS{"Tokens/Value.json": nativePathBody(t, parts, "Value")}, ".")
		require.NoError(t, err)
		assert.Equal(t, strings.Join(parts, "/"), document.Modes[0].Variables[0].Name)
	}
}

func TestFigmaReaderBoundsInputFilesAndModeLabels(t *testing.T) {
	body := nativePathBody(t, []string{"x"}, "Value")
	for _, file := range []string{strings.Repeat("a", 4097) + "/Value.json", "Tokens/" + strings.Repeat("x", 4097) + ".json"} {
		for _, input := range []string{".", file} {
			document, err := readFigma(project.MemFS{file: body}, input)
			require.Error(t, err)
			assert.Nil(t, document)
			assert.Less(t, len(err.Error()), 1024)
		}
	}
	document, err := readFigma(project.MemFS{"Tokens/Value.json": nativePathBody(t, []string{"x"}, strings.Repeat("m", 4097))}, ".")
	require.Error(t, err)
	assert.Nil(t, document)
	document, err = readFigma(project.MemFS{"Tokens/Value.json": nativePathBody(t, []string{"x"}, strings.Repeat("m", 4096))}, ".")
	require.NoError(t, err)
	assert.Len(t, document.Modes[0].Name, 4096)
}

func TestFigmaReaderBoundsRawAndMetadataAliasPaths(t *testing.T) {
	for _, kind := range []string{"reference", "name", "collection"} {
		t.Run(kind, func(t *testing.T) {
			variable := map[string]any{"$type": "number", "$value": "{base}"}
			if kind == "reference" {
				variable["$value"] = "{" + strings.Repeat("a", 4097) + "}"
			} else {
				alias := map[string]any{"targetVariableName": "base", "targetVariableSetName": "Tokens"}
				if kind == "name" {
					alias["targetVariableName"] = strings.Repeat("a", 4097)
				} else {
					alias["targetVariableSetName"] = strings.Repeat("a", 4097)
				}
				variable["$extensions"] = map[string]any{"com.figma.aliasData": alias}
			}
			data, err := json.Marshal(map[string]any{"alias": variable, "$extensions": map[string]any{"com.figma.modeName": "Value"}})
			require.NoError(t, err)
			document, err := readFigma(project.MemFS{"Tokens/Value.json": string(data)}, ".")
			require.Error(t, err)
			assert.Nil(t, document)
			assert.Less(t, len(err.Error()), 1024)
		})
	}
}

func TestFigmaMappingBoundsChosenCanonicalNames(t *testing.T) {
	source := &figmaDocument{Modes: []figmaMode{{Collection: "Tokens", Name: "Value", Variables: []figmaVariable{figmaSourceVariable("x")}}}}
	result, err := mapFigma(figmaMappingConfig(t), nil, source, figmaMappingOptions{Names: map[figmaReference]string{{Collection: "Tokens", Name: "x"}: strings.Repeat("a", 4097)}})
	require.Error(t, err)
	assert.Nil(t, result)
	assert.Less(t, len(err.Error()), 1024)
}

func TestFigmaModeParserEnforcesTheRemainingExportPathBudget(t *testing.T) {
	body := []byte(`{"aa":{"$type":"number","$value":1},"bb":{"$type":"number","$value":2},"$extensions":{"com.figma.modeName":"Value"}}`)
	mode, err := parseFigmaMode("Tokens/Value.json", body, 100000, 4)
	require.NoError(t, err)
	require.Len(t, mode.Variables, 2)
	_, err = parseFigmaMode("Tokens/Value.json", body, 100000, 3)
	require.ErrorContains(t, err, "expanded variable paths exceed64 MiB")
	_, err = parseFigmaMode("Tokens/Value.json", body, 100000, 0)
	require.ErrorContains(t, err, "expanded variable paths exceed64 MiB")
}

func TestFigmaReaderCountsExpandedPathsAcrossModeFiles(t *testing.T) {
	group := map[string]any{"$type": "number"}
	for i := 0; i < 16384; i++ {
		group[fmt.Sprintf("%05d", i)] = map[string]any{"$value": 1}
	}
	data, err := json.Marshal(map[string]any{strings.Repeat("a", 4090): group, "$extensions": map[string]any{"com.figma.modeName": "Value"}})
	require.NoError(t, err)
	files := project.MemFS{"A/Value.json": string(data)}
	document, err := readFigma(files, ".")
	require.NoError(t, err)
	require.Len(t, document.Modes[0].Variables, 16384)
	assert.Len(t, document.Modes[0].Variables[0].Name, 4096)
	document = nil
	files["Z/Value.json"] = nativePathBody(t, []string{"x"}, "Value")
	document, err = readFigma(files, ".")
	require.ErrorContains(t, err, "expanded variable paths exceed64 MiB")
	assert.Nil(t, document)
	var located *FigmaError
	require.ErrorAs(t, err, &located)
	assert.Equal(t, "Z/Value.json", located.File)
}

func TestFigmaReaderAcceptsExactAliasAndFilePathBoundaries(t *testing.T) {
	target := strings.Repeat("a", 4096)
	for _, variable := range []map[string]any{
		{"$type": "number", "$value": "{" + target + "}"},
		{"$type": "number", "$value": "{base}", "$extensions": map[string]any{"com.figma.aliasData": map[string]any{"targetVariableName": target, "targetVariableSetName": "Tokens"}}},
		{"$type": "number", "$value": "{base}", "$extensions": map[string]any{"com.figma.aliasData": map[string]any{"targetVariableName": "base", "targetVariableSetName": target}}},
	} {
		data, err := json.Marshal(map[string]any{"alias": variable, "$extensions": map[string]any{"com.figma.modeName": "Value"}})
		require.NoError(t, err)
		_, err = readFigma(project.MemFS{"Tokens/Value.json": string(data)}, ".")
		require.NoError(t, err)
	}
	file := "T/" + strings.Repeat("f", 4089) + ".json"
	require.Len(t, file, 4096)
	_, err := readFigma(project.MemFS{file: nativePathBody(t, []string{"x"}, "Value")}, file)
	require.NoError(t, err)
	source := &figmaDocument{Modes: []figmaMode{{Collection: "Tokens", Name: "Value", Variables: []figmaVariable{figmaSourceVariable("x")}}}}
	result, err := mapFigma(figmaMappingConfig(t), nil, source, figmaMappingOptions{Names: map[figmaReference]string{{Collection: "Tokens", Name: "x"}: target}})
	require.NoError(t, err)
	assert.Equal(t, target, result.Records[0].Token)
}
