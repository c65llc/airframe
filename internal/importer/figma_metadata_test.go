// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"testing"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/importer"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFigmaMetadataImportsIndependentDesignerFacts(t *testing.T) {
	files, before := draftProject(t, `{}`)
	platform := config.Platform{Name: "figma", Options: map[string]any{"publishPrimitives": true}}
	values, err := importer.PlanFigmaValues(os.DirFS("testdata/figma-designer"), before, platform, importer.FigmaValueOptions{Types: map[string]importer.FigmaTypeChoice{"spacing": {Type: "dimension", Unit: "rem"}}}, ".")
	require.NoError(t, err)
	proposed := applyValueDraft(t, files, values)
	metadata, err := importer.PlanFigmaMetadata(before, proposed, platform, values)
	require.NoError(t, err)
	require.Empty(t, metadata.Findings)
	after := applyValueDraft(t, files, &importer.FigmaValueDraft{Edits: metadata.Edits})
	assert.Equal(t, "Designer-authored spacing baseline.", after.Tokens.Tokens["spacing"].Description)
	assert.Equal(t, []string{"ALL_SCOPES"}, after.Tokens.Tokens["spacing"].FigmaScopes)
	assert.Equal(t, []string{"ALL_SCOPES"}, after.Tokens.Tokens["space-action"].FigmaScopes)
	proof, err := importer.CheckFigmaValues(before, after, platform, values)
	require.NoError(t, err)
	require.NotNil(t, proof)
}
func TestFigmaMetadataLeavesAppDesignContractUnchanged(t *testing.T) {
	before, ds, err := project.Load(os.DirFS("../../app-design"))
	require.NoError(t, err)
	require.Empty(t, ds)
	platform := config.Platform{Name: "figma"}
	values, err := importer.PlanFigmaValues(os.DirFS("../emit/testdata/figma/app-design"), before, platform, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	metadata, err := importer.PlanFigmaMetadata(before, before, platform, values)
	require.NoError(t, err)
	assert.Empty(t, metadata.Edits)
	assert.Empty(t, metadata.Findings)
}
func TestFigmaMetadataChangesIndependentlyAndKeepsSourceExtensions(t *testing.T) {
	files, before := draftProject(t, `{"group":{"accent":{"$type":"color","$value":{"colorSpace":"srgb","components":[0.1,0.2,0.3]},"$description":"Original","$extensions":{"com.c65llc.airframe":{"tier":"primitive"},"custom":{"keep":true}}}}}`)
	original := maps.Clone(files)
	platform := config.Platform{Name: "figma", Options: map[string]any{"publishPrimitives": true}}
	input := project.MemFS{"Tokens/Value.json": `{"native":{"$type":"color","$value":{"colorSpace":"srgb","components":[0.1,0.2,0.3]},"$description":"Changed\n\ntier: primitive","$extensions":{"com.figma.codeSyntax":{"WEB":"var(--group-accent)"},"com.figma.scopes":["STROKE"]}},"$extensions":{"com.figma.modeName":"Value"}}`}
	values, err := importer.PlanFigmaValues(input, before, platform, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	require.Empty(t, values.Edits)
	metadata, err := importer.PlanFigmaMetadata(before, before, platform, values)
	require.NoError(t, err)
	require.Len(t, metadata.Edits, 1)
	after := applyValueDraft(t, files, &importer.FigmaValueDraft{Edits: metadata.Edits})
	assert.Equal(t, "Changed", after.Tokens.Tokens["group-accent"].Description)
	assert.Equal(t, []string{"STROKE_COLOR"}, after.Tokens.Tokens["group-accent"].FigmaScopes)
	assert.Contains(t, string(after.Sources["ds/tokens/main.tokens.json"]), `"custom"`)
	assert.Equal(t, original, files)
	assert.Empty(t, values.Edits)
	proof, err := importer.CheckFigmaValues(before, after, platform, values)
	require.NoError(t, err)
	require.NotNil(t, proof)
}
func TestFigmaMetadataClearsDescriptionAndPreservesNewLiteralFacts(t *testing.T) {
	for _, existing := range []bool{false, true} {
		body := `{}`
		if existing {
			body = `{"x":{"$type":"number","$value":1,"$description":"Old","$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`
		}
		files, before := draftProject(t, body)
		description := "tier: primitive"
		if existing {
			description = ""
		}
		raw, err := json.Marshal(map[string]any{"x": map[string]any{"$type": "number", "$value": 1, "$description": description}, "$extensions": map[string]any{"com.figma.modeName": "Value"}})
		require.NoError(t, err)
		platform := config.Platform{Name: "figma", Options: map[string]any{"publishPrimitives": true}}
		values, err := importer.PlanFigmaValues(project.MemFS{"Tokens/Value.json": string(raw)}, before, platform, importer.FigmaValueOptions{}, ".")
		require.NoError(t, err)
		proposed := before
		if len(values.Edits) > 0 {
			proposed = applyValueDraft(t, files, values)
		}
		metadata, err := importer.PlanFigmaMetadata(before, proposed, platform, values)
		require.NoError(t, err)
		after := applyValueDraft(t, files, &importer.FigmaValueDraft{Edits: metadata.Edits})
		assert.Equal(t, description, after.Tokens.Tokens["x"].Description)
	}
}

func TestFigmaMetadataRejectsConflictingGlobalFactsAcrossModes(t *testing.T) {
	for _, field := range []string{"description", "scopes", "syntax", "hidden"} {
		t.Run(field, func(t *testing.T) {
			files, before := draftProject(t, `{"kept":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`)
			input := project.MemFS{}
			for index, mode := range []string{"light", "dark"} {
				ext := map[string]any{"com.figma.variableId": "id"}
				desc := "same"
				switch field {
				case "description":
					desc = mode
				case "scopes":
					ext["com.figma.scopes"] = []string{[]string{"GAP", "WIDTH_HEIGHT"}[index]}
				case "syntax":
					ext["com.figma.codeSyntax"] = map[string]string{"WEB": "var(--" + mode + ")"}
				case "hidden":
					ext["com.figma.hiddenFromPublishing"] = index == 0
				}
				raw, err := json.Marshal(map[string]any{"native": map[string]any{"$type": "number", "$value": index + 1, "$description": desc, "$extensions": ext}, "$extensions": map[string]any{"com.figma.modeName": mode}})
				require.NoError(t, err)
				input["Appearance/"+mode+".json"] = string(raw)
			}
			platform := config.Platform{Name: "figma", Options: map[string]any{"publishPrimitives": true}}
			values, err := importer.PlanFigmaValues(input, before, platform, importer.FigmaValueOptions{Identities: map[string]string{"id": "kept"}}, ".")
			require.NoError(t, err)
			proposed := applyValueDraft(t, files, values)
			metadata, err := importer.PlanFigmaMetadata(before, proposed, platform, values)
			require.Error(t, err)
			assert.Nil(t, metadata)
			assert.Contains(t, err.Error(), "across modes")
		})
	}
}
func TestFigmaMetadataReportsPolicyLossAndRetainsUnreportedScopes(t *testing.T) {
	files, before := draftProject(t, `{"kept":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive","figma":{"scopes":["GAP"]}}}}}`)
	input := project.MemFS{"Tokens/Value.json": `{"native":{"$type":"number","$value":1,"$extensions":{"com.figma.variableId":"id","com.figma.codeSyntax":{"WEB":"custom()"}}},"$extensions":{"com.figma.modeName":"Value"}}`}
	platform := config.Platform{Name: "figma"}
	values, err := importer.PlanFigmaValues(input, before, platform, importer.FigmaValueOptions{Identities: map[string]string{"id": "kept"}}, ".")
	require.NoError(t, err)
	require.Empty(t, values.Edits)
	metadata, err := importer.PlanFigmaMetadata(before, before, platform, values)
	require.NoError(t, err)
	assert.Empty(t, metadata.Edits)
	fields := []string{}
	for _, finding := range metadata.Findings {
		fields = append(fields, finding.Field)
		assert.Equal(t, "native", finding.Variable)
		assert.Equal(t, "Tokens/Value.json", finding.File)
	}
	assert.ElementsMatch(t, []string{"scopes", "codeSyntax", "hiddenFromPublishing"}, fields)
	assert.Equal(t, []string{"GAP"}, before.Tokens.Tokens["kept"].FigmaScopes)
	assert.NotEmpty(t, files)
}
func TestFigmaMetadataHonorsExplicitTierAgainstNewPublishingPolicy(t *testing.T) {
	files, before := draftProject(t, `{"kept":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}}}`)
	input := project.MemFS{"Tokens/Value.json": `{"kept":{"$type":"number","$value":1,"$extensions":{"com.figma.hiddenFromPublishing":true}},"$extensions":{"com.figma.modeName":"Value"}}`}
	platform := config.Platform{Name: "figma"}
	values, err := importer.PlanFigmaValues(input, before, platform, importer.FigmaValueOptions{Tiers: map[importer.FigmaReference]string{{Collection: "Tokens", Name: "kept"}: "primitive"}}, ".")
	require.NoError(t, err)
	require.Empty(t, values.Edits)
	metadata, err := importer.PlanFigmaMetadata(before, before, platform, values)
	require.NoError(t, err)
	require.Empty(t, metadata.Findings)
	after := applyValueDraft(t, files, &importer.FigmaValueDraft{Edits: metadata.Edits})
	assert.Equal(t, "primitive", after.Tokens.Tokens["kept"].Tier)
	assert.Equal(t, "semantic", before.Tokens.Tokens["kept"].Tier)
}
func TestFigmaMetadataCapsFindings(t *testing.T) {
	tokensBody, variables := map[string]any{}, map[string]any{"$extensions": map[string]any{"com.figma.modeName": "Value"}}
	for index := 0; index < 200; index++ {
		name := fmt.Sprintf("x-%03d", index)
		tokensBody[name] = map[string]any{"$type": "number", "$value": 1, "$extensions": map[string]any{"com.c65llc.airframe": map[string]any{"tier": "primitive"}}}
		variables[name] = map[string]any{"$type": "number", "$value": 1, "$extensions": map[string]any{"com.figma.codeSyntax": map[string]string{"WEB": "custom()"}}}
	}
	body, err := json.Marshal(tokensBody)
	require.NoError(t, err)
	_, before := draftProject(t, string(body))
	raw, err := json.Marshal(variables)
	require.NoError(t, err)
	platform := config.Platform{Name: "figma"}
	values, err := importer.PlanFigmaValues(project.MemFS{"Tokens/Value.json": string(raw)}, before, platform, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	metadata, err := importer.PlanFigmaMetadata(before, before, platform, values)
	require.NoError(t, err)
	assert.Len(t, metadata.Findings, 100)
	assert.Equal(t, 300, metadata.AdditionalFindings)
}

func TestFigmaMetadataNormalizesNumericAndStringFontStyleScopes(t *testing.T) {
	files, before := draftProject(t, `{"family":{"$type":"fontFamily","$value":["Inter"],"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}},"weight":{"$type":"fontWeight","$value":400,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`)
	input := project.MemFS{"Tokens/Value.json": `{"family":{"$type":"string","$value":"Inter","$extensions":{"com.figma.scopes":["FONT_STYLE"]}},"weight":{"$type":"number","$value":400,"$extensions":{"com.figma.scopes":["FONT_STYLE"]}},"$extensions":{"com.figma.modeName":"Value"}}`}
	platform := config.Platform{Name: "figma", Options: map[string]any{"publishPrimitives": true}}
	values, err := importer.PlanFigmaValues(input, before, platform, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	require.Empty(t, values.Edits)
	metadata, err := importer.PlanFigmaMetadata(before, before, platform, values)
	require.NoError(t, err)
	after := applyValueDraft(t, files, &importer.FigmaValueDraft{Edits: metadata.Edits})
	assert.Equal(t, []string{"FONT_STYLE"}, after.Tokens.Tokens["family"].FigmaScopes)
	assert.Equal(t, []string{"FONT_WEIGHT"}, after.Tokens.Tokens["weight"].FigmaScopes)
}
func TestFigmaMetadataHandlesInvalidStageBoundaries(t *testing.T) {
	files, before := draftProject(t, `{}`)
	input := project.MemFS{"Tokens/Value.json": `{"x":{"$type":"number","$value":1},"$extensions":{"com.figma.modeName":"Value"}}`}
	platform := config.Platform{Name: "figma"}
	values, err := importer.PlanFigmaValues(input, before, platform, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	for _, test := range []struct {
		name     string
		before   *project.Project
		values   *importer.FigmaValueDraft
		platform config.Platform
		change   func(*project.Project)
	}{
		{"nil original", nil, values, platform, nil},
		{"empty values", before, &importer.FigmaValueDraft{}, platform, nil},
		{"missing proposal token", before, values, platform, func(p *project.Project) { delete(p.Tokens.Tokens, "x") }},
		{"different type", before, values, platform, func(p *project.Project) { p.Tokens.Tokens["x"].Type = "fontWeight" }},
		{"config changed", before, values, platform, func(p *project.Project) { p.Config.Content = "other" }},
		{"bad projection", before, values, config.Platform{Name: "figma", Options: map[string]any{"remBase": "NaN"}}, nil},
		{"filtered", before, values, config.Platform{Name: "figma", Tokens: config.TokenFilter{Exclude: []string{"x"}}}, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			proposed := applyValueDraft(t, files, values)
			if test.change != nil {
				test.change(proposed)
			}
			metadata, err := importer.PlanFigmaMetadata(test.before, proposed, test.platform, test.values)
			require.Error(t, err)
			assert.Nil(t, metadata)
		})
	}
}

func TestFigmaMetadataBoundsEditedTokenCount(t *testing.T) {
	tokensBody, variables := map[string]any{}, map[string]any{"$extensions": map[string]any{"com.figma.modeName": "Value"}}
	for index := 0; index < 4097; index++ {
		name := fmt.Sprintf("x-%04d", index)
		tokensBody[name] = map[string]any{"$type": "number", "$value": 1, "$extensions": map[string]any{"com.c65llc.airframe": map[string]any{"tier": "primitive"}}}
		variables[name] = map[string]any{"$type": "number", "$value": 1, "$description": "New description"}
	}
	body, err := json.Marshal(tokensBody)
	require.NoError(t, err)
	_, before := draftProject(t, string(body))
	raw, err := json.Marshal(variables)
	require.NoError(t, err)
	platform := config.Platform{Name: "figma", Options: map[string]any{"publishPrimitives": true}}
	values, err := importer.PlanFigmaValues(project.MemFS{"Tokens/Value.json": string(raw)}, before, platform, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	require.Empty(t, values.Edits)
	metadata, err := importer.PlanFigmaMetadata(before, before, platform, values)
	require.Error(t, err)
	assert.Nil(t, metadata)
	assert.Contains(t, err.Error(), "4096")
}

func TestFigmaMetadataPreservesSelectedAliasScopesWhenTargetChanges(t *testing.T) {
	files, before := draftProject(t, `{"a":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive","figma":{"scopes":["GAP"]}}}},"b":{"$type":"number","$value":"{a}","$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}},"c":{"$type":"number","$value":"{b}","$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}}}`)
	input := project.MemFS{"Tokens/Value.json": `{"a":{"$type":"number","$value":1,"$extensions":{"com.figma.scopes":["WIDTH_HEIGHT"]}},"b":{"$type":"number","$value":"{a}","$extensions":{"com.figma.scopes":["GAP"]}},"c":{"$type":"number","$value":"{b}","$extensions":{"com.figma.scopes":["WIDTH_HEIGHT"]}},"$extensions":{"com.figma.modeName":"Value"}}`}
	platform := config.Platform{Name: "figma"}
	values, err := importer.PlanFigmaValues(input, before, platform, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	metadata, err := importer.PlanFigmaMetadata(before, before, platform, values)
	require.NoError(t, err)
	after := applyValueDraft(t, files, &importer.FigmaValueDraft{Edits: metadata.Edits})
	assert.Equal(t, []string{"WIDTH_HEIGHT"}, after.Tokens.Tokens["a"].FigmaScopes)
	assert.Equal(t, []string{"GAP"}, after.Tokens.Tokens["b"].FigmaScopes)
	assert.Equal(t, []string{"WIDTH_HEIGHT"}, after.Tokens.Tokens["c"].FigmaScopes)
}
