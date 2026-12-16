// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"testing"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/importer"
	"github.com/c65llc/airframe/internal/mcp"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func draftProject(t *testing.T, body string) (project.MemFS, *project.Project) {
	t.Helper()
	files := project.MemFS{"airframe.yaml": `version: 1
content: ds
modes:
  appearance: {values: [light, dark], base: light, binding: runtime, web: {attr: data-appearance}}
  density: {values: [standard, touch], base: standard, binding: runtime, web: {attr: data-density}}
platforms:
  web: {emit: [css]}
`, "ds/tokens/main.tokens.json": body}
	p, ds, err := project.Load(files)
	require.NoError(t, err)
	require.Empty(t, ds)
	return files, p
}
func applyValueDraft(t *testing.T, files project.MemFS, draft *importer.FigmaValueDraft) *project.Project {
	t.Helper()
	edits := make([]mcp.TokenSetArgs, 0, len(draft.Edits))
	for _, edit := range draft.Edits {
		edits = append(edits, mcp.TokenSetArgs{Name: edit.Name, Set: edit.Set, Create: edit.Create, File: edit.File})
	}
	plan, err := mcp.PlanTokenBatch(files, edits)
	require.NoError(t, err)
	require.Empty(t, plan.Refused, "%s", plan.Lint)
	over := maps.Clone(files)
	for file, data := range plan.Sources {
		over[file] = string(data)
	}
	p, ds, err := project.Load(over)
	require.NoError(t, err)
	require.Empty(t, ds)
	return p
}
func TestFigmaValueDraftImportsIndependentNativeFixtureThroughBatchEditor(t *testing.T) {
	files, p := draftProject(t, `{}`)
	before := maps.Clone(files)
	draft, err := importer.PlanFigmaValues(os.DirFS("testdata/figma-designer"), p, config.Platform{Name: "figma"}, importer.FigmaValueOptions{Types: map[string]importer.FigmaTypeChoice{"spacing": {Type: "dimension", Unit: "rem"}}}, ".")
	require.NoError(t, err)
	require.Len(t, draft.Edits, 2)
	assert.Len(t, draft.Mappings, 4)
	assert.Equal(t, "spacing", draft.Edits[0].Name)
	assert.Equal(t, "ds/tokens/figma.tokens.json", draft.Edits[0].File)
	assert.Equal(t, "space-action", draft.Edits[1].Name)
	assert.True(t, draft.Edits[0].Create)
	loaded := applyValueDraft(t, files, draft)
	for _, test := range []struct {
		appearance string
		value      float64
	}{{"light", 0.5}, {"dark", 0.75}} {
		value, err := loaded.Tokens.Resolve("space-action", config.Context{"appearance": test.appearance})
		require.NoError(t, err)
		assert.Equal(t, tokens.Dim{V: test.value, Unit: "rem"}, value.Lit)
	}
	assert.Equal(t, "spacing", loaded.Tokens.Tokens["space-action"].Default.Alias)
	assert.Equal(t, "primitive", loaded.Tokens.Tokens["spacing"].Tier)
	assert.Equal(t, "semantic", loaded.Tokens.Tokens["space-action"].Tier)
	assert.Equal(t, before, files, "draft and batch preview write nothing")
	assert.Equal(t, "VariableID:1:3", draft.Mappings[0].VariableID)
}
func TestFigmaValueDraftPreservesAppDesignWithoutValueEdits(t *testing.T) {
	p, ds, err := project.Load(os.DirFS("../../app-design"))
	require.NoError(t, err)
	require.Empty(t, ds)
	draft, err := importer.PlanFigmaValues(os.DirFS("../emit/testdata/figma/app-design"), p, config.Platform{Name: "figma"}, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	assert.Empty(t, draft.Edits)
	assert.Len(t, draft.Mappings, 272)
	for _, row := range draft.Mappings {
		assert.False(t, row.IsTypeInferred)
		assert.False(t, row.IsUnitInferred)
	}
}
func TestFigmaValueDraftPreservesUnselectedContextsThroughSourceEdits(t *testing.T) {
	files, p := draftProject(t, `{"group":{"x":{"$type":"number","$value":1,"$description":"Keep this","$extensions":{"com.c65llc.airframe":{"tier":"primitive","modes":{"appearance:dark":2}},"custom":{"keep":true}}}}}`)
	input := project.MemFS{"Appearance × Density/value.json": `{"renamed":{"$type":"number","$value":9,"$extensions":{"com.figma.codeSyntax":{"WEB":"var(--group-x)"}}},"$extensions":{"com.figma.modeName":"light + standard"}}`}
	draft, err := importer.PlanFigmaValues(input, p, config.Platform{Name: "figma"}, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	require.Len(t, draft.Edits, 1)
	assert.False(t, draft.Edits[0].Create)
	assert.Empty(t, draft.Edits[0].File)
	loaded := applyValueDraft(t, files, draft)
	for _, test := range []struct {
		appearance, density string
		value               float64
	}{{"light", "standard", 9}, {"light", "touch", 1}, {"dark", "standard", 2}, {"dark", "touch", 2}} {
		value, err := loaded.Tokens.Resolve("group-x", config.Context{"appearance": test.appearance, "density": test.density})
		require.NoError(t, err)
		assert.Equal(t, test.value, value.Lit)
	}
	assert.Equal(t, "Keep this", loaded.Tokens.Tokens["group-x"].Description)
	var root map[string]any
	require.NoError(t, json.Unmarshal(loaded.Sources["ds/tokens/main.tokens.json"], &root))
	assert.Contains(t, root["group"].(map[string]any)["x"].(map[string]any)["$extensions"], "custom")
}

func TestFigmaValueDraftRepresentsNativeVariableAndGroupOfSameName(t *testing.T) {
	files, p := draftProject(t, `{}`)
	input := project.MemFS{"Tokens/Value.json": `{"a":{"$type":"number","$value":1,"b":{"$type":"number","$value":2}},"$extensions":{"com.figma.modeName":"Value"}}`}
	draft, err := importer.PlanFigmaValues(input, p, config.Platform{Name: "figma"}, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	loaded := applyValueDraft(t, files, draft)
	assert.Equal(t, float64(1), loaded.Tokens.Tokens["a"].Default.Lit)
	assert.Equal(t, float64(2), loaded.Tokens.Tokens["a-b"].Default.Lit)
}

func TestFigmaValueDraftKeepsDerivationArithmeticInUntouchedGuards(t *testing.T) {
	files, p := draftProject(t, `{"wide":{"$type":"color","$value":{"colorSpace":"oklch","components":[0.65,0.3,30]},"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}},"derived":{"$type":"color","$value":{"colorSpace":"oklch","from":"{wide}","components":["l","c","h"],"alpha":0.5},"$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}}}`)
	input := project.MemFS{"Appearance × Density/one.json": `{"derived":{"$type":"color","$value":{"colorSpace":"srgb","components":[0.1,0.2,0.3]}},"$extensions":{"com.figma.modeName":"light + standard"}}`}
	draft, err := importer.PlanFigmaValues(input, p, config.Platform{Name: "figma"}, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	loaded := applyValueDraft(t, files, draft)
	for _, ctx := range []config.Context{{"appearance": "light", "density": "touch"}, {"appearance": "dark", "density": "standard"}, {"appearance": "dark", "density": "touch"}} {
		before, _ := p.Tokens.ValueFor("derived", ctx)
		after, _ := loaded.Tokens.ValueFor("derived", ctx)
		require.NotNil(t, after.Derive)
		assert.True(t, tokens.SameValue(before, after))
	}
	value, _ := loaded.Tokens.ValueFor("derived", config.Context{"appearance": "light", "density": "standard"})
	assert.Nil(t, value.Derive)
	assert.NotNil(t, p.Tokens.Tokens["derived"].Default.Derive)
}
func TestFigmaValueDraftAllowsForwardAliasesAndReportsChoices(t *testing.T) {
	files, p := draftProject(t, `{}`)
	input := project.MemFS{"Native/neutral.json": `{"action":{"$type":"number","$value":"{base}"},"base":{"$type":"number","$value":3},"$extensions":{"com.figma.modeName":"Unmapped"}}`}
	options := importer.FigmaValueOptions{Names: map[importer.FigmaReference]string{{Collection: "Native", Name: "base"}: "chosen"}, Modes: map[importer.FigmaReference]config.ModeKey{{Collection: "Native", Name: "Unmapped"}: ""}, Tiers: map[importer.FigmaReference]string{{Collection: "Native", Name: "base"}: "primitive"}}
	draft, err := importer.PlanFigmaValues(input, p, config.Platform{Name: "figma"}, options, ".")
	require.NoError(t, err)
	assert.Equal(t, "action", draft.Edits[0].Name)
	loaded := applyValueDraft(t, files, draft)
	assert.Equal(t, "chosen", loaded.Tokens.Tokens["action"].Default.Alias)
	assert.True(t, draft.Mappings[0].IsTierInferred)
	assert.True(t, draft.Mappings[0].IsTypeInferred)
	assert.Equal(t, "explicit", draft.Mappings[1].Match)
	assert.False(t, draft.Mappings[1].IsTierInferred)
	assert.Equal(t, "chosen", options.Names[importer.FigmaReference{Collection: "Native", Name: "base"}])
}
func TestFigmaValueDraftRefusesFailedStagesWithoutPartialDraft(t *testing.T) {
	_, p := draftProject(t, `{}`)
	good := project.MemFS{"Tokens/Value.json": `{"x":{"$type":"number","$value":2},"$extensions":{"com.figma.modeName":"Value"}}`}
	for _, test := range []struct {
		name     string
		input    project.MemFS
		platform config.Platform
		options  importer.FigmaValueOptions
		paths    []string
	}{
		{"bad projection", good, config.Platform{Name: "figma", Options: map[string]any{"remBase": "NaN"}}, importer.FigmaValueOptions{}, []string{"."}},
		{"malformed native", project.MemFS{"Tokens/Value.json": "{"}, config.Platform{}, importer.FigmaValueOptions{}, []string{"."}},
		{"unmapped mode", project.MemFS{"Tokens/Other.json": `{"x":{"$type":"number","$value":2},"$extensions":{"com.figma.modeName":"Other"}}`}, config.Platform{}, importer.FigmaValueOptions{}, []string{"."}},
		{"unsupported type choice", good, config.Platform{}, importer.FigmaValueOptions{Types: map[string]importer.FigmaTypeChoice{"x": {Type: "shadow"}}}, []string{"."}},
		{"later missing base", project.MemFS{"Tokens/Value.json": good["Tokens/Value.json"], "Appearance/dark.json": `{"y":{"$type":"number","$value":3},"$extensions":{"com.figma.modeName":"dark"}}`}, config.Platform{}, importer.FigmaValueOptions{}, []string{"Tokens", "Appearance"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			draft, err := importer.PlanFigmaValues(test.input, p, test.platform, test.options, test.paths...)
			require.Error(t, err)
			assert.Nil(t, draft)
			var located *importer.FigmaError
			assert.ErrorAs(t, err, &located)
		})
	}
	draft, err := importer.PlanFigmaValues(nil, p, config.Platform{}, importer.FigmaValueOptions{}, ".")
	require.Error(t, err)
	assert.Nil(t, draft)
	draft, err = importer.PlanFigmaValues(good, nil, config.Platform{}, importer.FigmaValueOptions{}, ".")
	require.Error(t, err)
	assert.Nil(t, draft)
}
func TestFigmaValueDraftBoundsEditedTokens(t *testing.T) {
	_, p := draftProject(t, `{}`)
	variables := map[string]any{"$extensions": map[string]any{"com.figma.modeName": "Value"}}
	for i := 0; i < 4097; i++ {
		variables[fmt.Sprintf("token-%04d", i)] = map[string]any{"$type": "number", "$value": i}
	}
	data, err := json.Marshal(variables)
	require.NoError(t, err)
	draft, err := importer.PlanFigmaValues(project.MemFS{"Tokens/Value.json": string(data)}, p, config.Platform{}, importer.FigmaValueOptions{}, ".")
	require.Error(t, err)
	assert.Nil(t, draft)
	assert.ErrorContains(t, err, "4096")
}

func TestFigmaValueDraftRetainsDifferentExistingUnitsInBroadImports(t *testing.T) {
	files, p := draftProject(t, `{"gap":{"$type":"dimension","$value":{"value":1,"unit":"rem"},"$extensions":{"com.c65llc.airframe":{"tier":"primitive","modes":{"density:touch":{"value":32,"unit":"px"}}}}}}`)
	input := project.MemFS{"Tokens/Value.json": `{"gap":{"$type":"number","$value":64},"$extensions":{"com.figma.modeName":"Value"}}`}
	draft, err := importer.PlanFigmaValues(input, p, config.Platform{Name: "figma", Options: map[string]any{"remBase": float64(20)}}, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	loaded := applyValueDraft(t, files, draft)
	standard, err := loaded.Tokens.Resolve("gap", config.Context{"density": "standard"})
	require.NoError(t, err)
	assert.Equal(t, tokens.Dim{V: 3.2, Unit: "rem"}, standard.Lit)
	touch, err := loaded.Tokens.Resolve("gap", config.Context{"density": "touch"})
	require.NoError(t, err)
	assert.Equal(t, tokens.Dim{V: 64, Unit: "px"}, touch.Lit)
}
func TestFigmaValueDraftPreservesUnchangedCellInsideBroadSource(t *testing.T) {
	files, p := draftProject(t, `{"base":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}},"x":{"$type":"number","$value":"{base}","$extensions":{"com.c65llc.airframe":{"tier":"semantic","modes":{"density:touch":2}}}}}`)
	input := project.MemFS{"Tokens/Value.json": `{"x":{"$type":"number","$value":1},"$extensions":{"com.figma.modeName":"Value"}}`}
	platform := config.Platform{Name: "figma"}
	platform.Tokens.Exclude = []string{"base"}
	draft, err := importer.PlanFigmaValues(input, p, platform, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	loaded := applyValueDraft(t, files, draft)
	standard, _ := loaded.Tokens.ValueFor("x", config.Context{"density": "standard"})
	assert.Equal(t, "base", standard.Alias)
	touch, _ := loaded.Tokens.ValueFor("x", config.Context{"density": "touch"})
	assert.Empty(t, touch.Alias)
	assert.Equal(t, float64(1), touch.Lit)
}

func TestFigmaValueDraftRejectsConflictingUnitsAcrossBroadSource(t *testing.T) {
	_, p := draftProject(t, `{"gap":{"$type":"dimension","$value":{"value":1,"unit":"rem"},"$extensions":{"com.c65llc.airframe":{"tier":"primitive","modes":{"density:touch":{"value":32,"unit":"px"}}}}}}`)
	input := project.MemFS{"Tokens/Value.json": `{"gap":{"$type":"number","$value":64},"$extensions":{"com.figma.modeName":"Value"}}`}
	draft, err := importer.PlanFigmaValues(input, p, config.Platform{}, importer.FigmaValueOptions{Types: map[string]importer.FigmaTypeChoice{"gap": {Unit: "rem"}}}, ".")
	require.Error(t, err)
	assert.Nil(t, draft)
	assert.ErrorContains(t, err, "density:touch")
	assert.ErrorContains(t, err, "unit px")
}
func TestFigmaValueDraftUsesSelectedFileIdentityBeforeWEBName(t *testing.T) {
	files, p := draftProject(t, `{"x":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`)
	input := project.MemFS{"Tokens/Value.json": `{"renamed":{"$type":"number","$value":3,"$extensions":{"com.figma.variableId":"VariableID:1:3","com.figma.codeSyntax":{"WEB":"var(--wrong-new)"}}},"$extensions":{"com.figma.modeName":"Value"}}`}
	draft, err := importer.PlanFigmaValues(input, p, config.Platform{}, importer.FigmaValueOptions{Identities: map[string]string{"VariableID:1:3": "x"}}, ".")
	require.NoError(t, err)
	require.Len(t, draft.Edits, 1)
	assert.Equal(t, "x", draft.Edits[0].Name)
	assert.Equal(t, "lock", draft.Mappings[0].Match)
	loaded := applyValueDraft(t, files, draft)
	assert.Equal(t, float64(3), loaded.Tokens.Tokens["x"].Default.Lit)
	assert.NotContains(t, loaded.Tokens.Tokens, "wrong-new")
}

func TestFigmaValueDraftPreservationUsesRawNativeColorTolerance(t *testing.T) {
	for _, test := range []struct {
		name           string
		red, alpha     float64
		changed        bool
		canonicalAlpha float64
	}{
		{"inclusive alpha", 0.4, 0.501, false, 0.5},
		{"inside alpha", 0.4, 0.5009996, false, 0.5},
		{"outside alpha above", 0.4, 0.5010004, true, 0.501},
		{"outside alpha below", 0.4, 0.4989996, true, 0.499},
		{"inclusive upper channel", 0.4 + 0.5/255, 0.5, false, 0.5},
		{"inclusive lower channel", 0.4 - 0.5/255, 0.5, false, 0.5},
		{"outside upper channel", 0.4 + 0.5/255 + 1e-7, 0.5, true, 0.5},
		{"outside lower channel", 0.4 - 0.5/255 - 1e-7, 0.5, true, 0.5},
	} {
		t.Run(test.name, func(t *testing.T) {
			body := `{"x":{"$type":"color","$value":{"colorSpace":"srgb","components":[0.4,0.5,0.6],"alpha":0.5},"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`
			files, p := draftProject(t, body)
			input := project.MemFS{"Primitives/Value.json": fmt.Sprintf(`{"x":{"$type":"color","$value":{"colorSpace":"srgb","components":[%.17g,0.5,0.6],"alpha":%.17g}},"$extensions":{"com.figma.modeName":"Value"}}`, test.red, test.alpha)}
			draft, err := importer.PlanFigmaValues(input, p, config.Platform{Name: "figma"}, importer.FigmaValueOptions{}, ".")
			require.NoError(t, err)
			if test.changed {
				require.Len(t, draft.Edits, 1)
				assert.Equal(t, "x", draft.Edits[0].Name)
				loaded := applyValueDraft(t, files, draft)
				value, err := loaded.Tokens.Resolve("x", nil)
				require.NoError(t, err)
				assert.Equal(t, test.canonicalAlpha, value.Lit.(color.OKLCH).Alpha)
			} else {
				assert.Empty(t, draft.Edits)
			}
			assert.Equal(t, body, files["ds/tokens/main.tokens.json"], "planning never mutates source files")
		})
	}
}

func TestFigmaValueDraftResolvesPrefixedWebNames(t *testing.T) {
	files := project.MemFS{"airframe.yaml": `version: 1
content: ds
modes:
  appearance: {values: [light, dark], base: light, binding: runtime, web: {attr: data-appearance}}
platforms:
  web: {emit: [css], options: {prefix: site}}
`, "ds/tokens/main.tokens.json": `{"accent":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`}
	p, ds, err := project.Load(files)
	require.NoError(t, err)
	require.Empty(t, ds)
	input := project.MemFS{"Appearance/light.json": `{"renamed":{"$type":"number","$value":7,"$extensions":{"com.figma.codeSyntax":{"WEB":"var(--site-accent)"}}},"$extensions":{"com.figma.modeName":"light"}}`}
	draft, err := importer.PlanFigmaValues(input, p, config.Platform{Name: "figma"}, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	require.Len(t, draft.Edits, 1)
	assert.Equal(t, "accent", draft.Edits[0].Name, "var(--site-accent) is accent under the site prefix")
	assert.False(t, draft.Edits[0].Create)
}
