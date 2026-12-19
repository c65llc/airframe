// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"encoding/json"
	"testing"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/format"
	"github.com/c65llc/airframe/internal/importer"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func versionPreview(t *testing.T, files project.MemFS, native project.MemFS, options FigmaImportOptions) *FigmaImportPlan {
	t.Helper()
	result, err := PlanFigmaImport(files, native, options, ".")
	require.NoError(t, err)
	return result
}
func versionPreviewNative() project.MemFS {
	return project.MemFS{"Tokens/Value.json": `{"original":{"$type":"number","$value":2},"$extensions":{"com.figma.modeName":"Value"}}`}
}

func TestFigmaPreviewVersionIsRepeatableAndRequiresReviewedVersion(t *testing.T) {
	files := formattedFigmaImportFiles(t)
	native := versionPreviewNative()
	first := versionPreview(t, files, native, FigmaImportOptions{})
	second := versionPreview(t, files, native, FigmaImportOptions{})
	assert.Regexp(t, `^sha256:[0-9a-f]{64}$`, first.PlanVersion)
	assert.Equal(t, first.PlanVersion, second.PlanVersion)
	require.NoError(t, CheckFigmaImportVersion(second, first.PlanVersion))
	require.Error(t, CheckFigmaImportVersion(second, ""))
	require.Error(t, CheckFigmaImportVersion(nil, first.PlanVersion))
	require.Error(t, CheckFigmaImportVersion(&FigmaImportPlan{PlanVersion: first.PlanVersion}, first.PlanVersion))
}

func TestFigmaPreviewVersionBindsSourcesNativeBytesAndChoices(t *testing.T) {
	for _, change := range []string{"source", "native", "options", "file key", "lock"} {
		t.Run(change, func(t *testing.T) {
			files := formattedFigmaImportFiles(t)
			native := versionPreviewNative()
			options := FigmaImportOptions{}
			if change == "lock" {
				options.FileKey = "selected"
				options.IdentityLock = []byte(`{"version":1,"files":{},"stamp":1}`)
			}
			original := versionPreview(t, files, native, options)
			switch change {
			case "source":
				files["ds/tokens/main.tokens.json"] = `{"original":{"$type":"number","$value":1,"$description":"A local edit","$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`
				data, err := format.File("ds/tokens/main.tokens.json", []byte(files["ds/tokens/main.tokens.json"]))
				require.NoError(t, err)
				files["ds/tokens/main.tokens.json"] = string(data)
			case "native":
				native["Tokens/Value.json"] += "\n"
			case "options":
				options.Values.Types = map[string]importer.FigmaTypeChoice{"original": {Type: "number"}}
			case "file key":
				options.FileKey = "selected"
			case "lock":
				options.IdentityLock = []byte(`{"version":1,"files":{},"stamp":2}`)
			}
			fresh := versionPreview(t, files, native, options)
			assert.NotEqual(t, original.PlanVersion, fresh.PlanVersion)
			require.Error(t, CheckFigmaImportVersion(fresh, original.PlanVersion))
		})
	}
}

func TestFigmaPreviewVersionIgnoresChoiceMapInsertionOrder(t *testing.T) {
	first := FigmaImportOptions{Values: importer.FigmaValueOptions{Names: map[importer.FigmaReference]string{}, Modes: map[importer.FigmaReference]config.ModeKey{}, Tiers: map[importer.FigmaReference]string{}, Types: map[string]importer.FigmaTypeChoice{}, Identities: map[string]string{}}}
	second := FigmaImportOptions{Values: importer.FigmaValueOptions{Names: map[importer.FigmaReference]string{}, Modes: map[importer.FigmaReference]config.ModeKey{}, Tiers: map[importer.FigmaReference]string{}, Types: map[string]importer.FigmaTypeChoice{}, Identities: map[string]string{}}}
	fill := func(options FigmaImportOptions, names []string) {
		for _, name := range names {
			collection := "One"
			if name == "c" {
				collection = "Two"
			}
			ref := importer.FigmaReference{Collection: collection, Name: name}
			options.Values.Names[ref] = name
			options.Values.Modes[importer.FigmaReference{Collection: collection, Name: "Value"}] = ""
			options.Values.Tiers[ref] = "primitive"
			options.Values.Types[name] = importer.FigmaTypeChoice{Type: "number"}
			options.Values.Identities[name] = "original"
		}
	}
	fill(first, []string{"a", "b", "c"})
	fill(second, []string{"c", "b", "a"})
	native := project.MemFS{
		"One/Value.json": `{"a":{"$type":"number","$value":10},"b":{"$type":"number","$value":20},"$extensions":{"com.figma.modeName":"Value"}}`,
		"Two/Value.json": `{"c":{"$type":"number","$value":30},"$extensions":{"com.figma.modeName":"Value"}}`,
	}
	assert.Equal(t, versionPreview(t, formattedFigmaImportFiles(t), native, first).PlanVersion, versionPreview(t, formattedFigmaImportFiles(t), native, second).PlanVersion)
}

func TestFigmaPreviewVersionRejectsPublicProposalMutation(t *testing.T) {
	for _, field := range []string{"version", "current", "sources", "outputs", "lint", "mappings", "findings", "proof", "file key", "missing edit"} {
		t.Run(field, func(t *testing.T) {
			plan := versionPreview(t, formattedFigmaImportFiles(t), versionPreviewNative(), FigmaImportOptions{})
			version := plan.PlanVersion
			switch field {
			case "version":
				plan.PlanVersion = "forged"
			case "current":
				plan.Edit.Current["airframe.yaml"] = []byte("changed")
			case "sources":
				plan.Edit.Sources["ds/tokens/main.tokens.json"] = []byte("changed")
			case "outputs":
				plan.Edit.Outputs["generated.css"] = []byte("changed")
			case "lint":
				plan.Edit.Lint = json.RawMessage(`{}`)
			case "mappings":
				plan.Mappings[0].Variable = "changed"
			case "findings":
				plan.AdditionalFindings++
			case "proof":
				plan.Proof.Contexts++
			case "file key":
				plan.FileKey = "other"
			case "missing edit":
				plan.Edit = nil
			}
			require.Error(t, CheckFigmaImportVersion(plan, version))
		})
	}
}
