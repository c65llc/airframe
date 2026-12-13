// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"maps"
	"strings"
	"testing"

	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlanFigmaImportProtectsUnchangedSourcePaths(t *testing.T) {
	for _, output := range []string{"DS/TOKENS/MAIN.TOKENS.JSON", "AIRFRAME.YAML"} {
		t.Run(output, func(t *testing.T) {
			files := formattedFigmaImportFiles(t)
			files["airframe.yaml"] = strings.ReplaceAll(files["airframe.yaml"], "generated.css", output)
			before := maps.Clone(files)
			native := project.MemFS{"Tokens/Value.json": `{"fresh":{"$type":"number","$value":2},"$extensions":{"com.figma.modeName":"Value"}}`}
			plan, err := PlanFigmaImport(files, native, FigmaImportOptions{}, ".")
			require.Error(t, err, "generated output must not replace an unchanged canonical file on a case-insensitive host")
			assert.Nil(t, plan)
			assert.Equal(t, before, files)
		})
	}
}

func TestPlanFigmaImportRetainsLegitimateExistingGeneratedOutput(t *testing.T) {
	files := formattedFigmaImportFiles(t)
	before, diagnostics, err := project.Load(files)
	require.NoError(t, err)
	require.Empty(t, diagnostics)
	outputs, diagnostics := emit.Build(before, nil)
	require.False(t, hasErrors(diagnostics))
	for name, data := range outputs {
		files[name] = string(data)
	}
	native := project.MemFS{"Tokens/Value.json": `{"fresh":{"$type":"number","$value":2},"$extensions":{"com.figma.modeName":"Value"}}`}
	plan, err := PlanFigmaImport(files, native, FigmaImportOptions{}, ".")
	require.NoError(t, err)
	assert.NotEmpty(t, plan.Edit.Outputs["generated.css"])
	assert.Contains(t, string(plan.Edit.Outputs["generated.css"]), "--fresh: 2")
}

func TestPlanFigmaImportProtectsNewCanonicalSourcePaths(t *testing.T) {
	for _, output := range []string{"DS/TOKENS/FIGMA.TOKENS.JSON", "ds/tokens/figma.tokens.json"} {
		t.Run(output, func(t *testing.T) {
			files := formattedFigmaImportFiles(t)
			files["airframe.yaml"] = strings.ReplaceAll(files["airframe.yaml"], "generated.css", output)
			before := maps.Clone(files)
			native := project.MemFS{"Tokens/Value.json": `{"fresh":{"$type":"number","$value":2},"$extensions":{"com.figma.modeName":"Value"}}`}
			input := maps.Clone(native)
			plan, err := PlanFigmaImport(files, native, FigmaImportOptions{}, ".")
			require.Error(t, err, "generated output must not overwrite a new canonical source on any host")
			assert.Nil(t, plan)
			assert.Contains(t, err.Error(), "canonical source ds/tokens/figma.tokens.json")
			assert.Contains(t, err.Error(), "choose a separate platform output path")
			assert.Equal(t, before, files)
			assert.Equal(t, input, native)
		})
	}
}
