// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/importer"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFigmaValueProofAcceptsIndependentNativeBatch(t *testing.T) {
	files, before := draftProject(t, `{}`)
	draft, err := importer.PlanFigmaValues(os.DirFS("testdata/figma-designer"), before, config.Platform{Name: "figma"}, importer.FigmaValueOptions{Types: map[string]importer.FigmaTypeChoice{"spacing": {Type: "dimension", Unit: "rem"}}}, ".")
	require.NoError(t, err)
	after := applyValueDraft(t, files, draft)
	proof, err := importer.CheckFigmaValues(before, after, config.Platform{Name: "figma"}, draft)
	require.NoError(t, err)
	require.NotNil(t, proof)
	assert.Equal(t, 2, proof.Tokens)
	assert.GreaterOrEqual(t, proof.Contexts, 4)
}
func TestFigmaValueProofProtectsOwnDefinitionsAcrossContexts(t *testing.T) {
	for _, test := range []struct {
		name   string
		tamper func(*project.Project)
	}{
		{"valid downstream effects", func(*project.Project) {}},
		{"selected value", func(p *project.Project) { p.Tokens.Tokens["x"].Default = &tokens.Value{Lit: float64(7)} }},
		{"unselected alias", func(p *project.Project) { p.Tokens.Tokens["y"].Default = &tokens.Value{Lit: float64(1)} }},
		{"source file", func(p *project.Project) { p.Tokens.Tokens["x"].File = "elsewhere.json" }},
		{"source path", func(p *project.Project) { p.Tokens.Tokens["x"].Path = []string{"renamed"} }},
		{"type", func(p *project.Project) { p.Tokens.Tokens["x"].Type = "dimension" }},
		{"deleted", func(p *project.Project) { delete(p.Tokens.Tokens, "y") }},
		{"unexpected new", func(p *project.Project) {
			p.Tokens.Tokens["surprise"] = &tokens.Token{Name: "surprise", Type: "number", Default: &tokens.Value{Lit: float64(1)}}
		}},
		{"configuration", func(p *project.Project) { p.Config.Content = "other" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			files, before := draftProject(t, `{"x":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}},"y":{"$type":"number","$value":"{x}","$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}}}`)
			input := project.MemFS{"Appearance/one.json": `{"x":{"$type":"number","$value":2},"$extensions":{"com.figma.modeName":"light"}}`}
			draft, err := importer.PlanFigmaValues(input, before, config.Platform{Name: "figma"}, importer.FigmaValueOptions{}, ".")
			require.NoError(t, err)
			after := applyValueDraft(t, files, draft)
			test.tamper(after)
			proof, err := importer.CheckFigmaValues(before, after, config.Platform{Name: "figma"}, draft)
			if test.name == "valid downstream effects" {
				require.NoError(t, err)
				require.NotNil(t, proof)
				return
			}
			require.Error(t, err)
			assert.Nil(t, proof)
		})
	}
}
func TestFigmaValueProofRefusesLossyCanonicalDuration(t *testing.T) {
	files, before := draftProject(t, `{"delay":{"$type":"duration","$value":{"value":0,"unit":"s"},"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`)
	input := project.MemFS{"Tokens/Value.json": `{"delay":{"$type":"duration","$value":{"value":1e-320,"unit":"ms"}},"$extensions":{"com.figma.modeName":"Value"}}`}
	draft, err := importer.PlanFigmaValues(input, before, config.Platform{Name: "figma"}, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	after := applyValueDraft(t, files, draft)
	proof, err := importer.CheckFigmaValues(before, after, config.Platform{Name: "figma"}, draft)
	require.Error(t, err)
	assert.Nil(t, proof)
	assert.Contains(t, err.Error(), "native")
}
func TestFigmaValueProofAcceptsActualExporterNoOp(t *testing.T) {
	before, ds, err := project.Load(os.DirFS("../../app-design"))
	require.NoError(t, err)
	require.Empty(t, ds)
	draft, err := importer.PlanFigmaValues(os.DirFS("../emit/testdata/figma/app-design"), before, config.Platform{Name: "figma"}, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	proof, err := importer.CheckFigmaValues(before, before, config.Platform{Name: "figma"}, draft)
	require.NoError(t, err)
	require.NotNil(t, proof)
}

func TestFigmaValueProofBoundsBeforeExportingContexts(t *testing.T) {
	for _, test := range []struct {
		axes, modes int
		problem     string
	}{{13, 0, "4096"}, {12, 2048, "1000000"}} {
		t.Run(test.problem, func(t *testing.T) {
			files, before := draftProject(t, `{"x":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`)
			input := project.MemFS{"Tokens/Value.json": `{"x":{"$type":"number","$value":2},"$extensions":{"com.figma.modeName":"Value"}}`}
			draft, err := importer.PlanFigmaValues(input, before, config.Platform{Name: "figma"}, importer.FigmaValueOptions{}, ".")
			require.NoError(t, err)
			after := applyValueDraft(t, files, draft)
			for index := 0; index < test.axes; index++ {
				axis := config.Axis{Name: fmt.Sprintf("axis-%02d", index), Values: []string{"a", "b"}, Base: "a", Binding: "runtime"}
				before.Config.Axes = append(before.Config.Axes, axis)
				after.Config.Axes = append(after.Config.Axes, axis)
				for _, p := range []*project.Project{before, after} {
					if p.Tokens.Tokens["x"].Modes == nil {
						p.Tokens.Tokens["x"].Modes = map[config.ModeKey]*tokens.Value{}
					}
					p.Tokens.Tokens["x"].Modes[config.ModeKey(axis.Name+":b")] = &tokens.Value{Lit: float64(1)}
				}
			}
			for mode := 0; mode < test.modes; mode++ {
				var pairs []string
				for index := 0; index < test.axes; index++ {
					value := "a"
					if mode&(1<<index) != 0 {
						value = "b"
					}
					pairs = append(pairs, fmt.Sprintf("axis-%02d:%s", index, value))
				}
				for _, p := range []*project.Project{before, after} {
					p.Tokens.Tokens["x"].Modes[config.ModeKey(strings.Join(pairs, "+"))] = &tokens.Value{Lit: float64(1)}
				}
			}
			proof, err := importer.CheckFigmaValues(before, after, config.Platform{Name: "figma"}, draft)
			require.Error(t, err)
			assert.Nil(t, proof)
			assert.Contains(t, err.Error(), test.problem)
		})
	}
}

func TestFigmaValueProofNewTokenOutsideSelectedModeInheritsBase(t *testing.T) {
	files, before := draftProject(t, `{}`)
	input := project.MemFS{"Appearance/light.json": `{"x":{"$type":"number","$value":2},"$extensions":{"com.figma.modeName":"light"}}`}
	draft, err := importer.PlanFigmaValues(input, before, config.Platform{Name: "figma"}, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	after := applyValueDraft(t, files, draft)
	proof, err := importer.CheckFigmaValues(before, after, config.Platform{Name: "figma"}, draft)
	require.NoError(t, err)
	require.NotNil(t, proof)
	after.Tokens.Tokens["x"].Modes = map[config.ModeKey]*tokens.Value{"appearance:dark": {Lit: float64(3)}}
	proof, err = importer.CheckFigmaValues(before, after, config.Platform{Name: "figma"}, draft)
	require.Error(t, err)
	assert.Nil(t, proof)
	assert.Contains(t, err.Error(), "planned")
}
func TestFigmaValueProofRejectsChangedAliasDespiteEqualResolvedValue(t *testing.T) {
	files, before := draftProject(t, `{}`)
	input := project.MemFS{"Tokens/Value.json": `{"a":{"$type":"number","$value":1},"b":{"$type":"number","$value":1},"action":{"$type":"number","$value":"{a}"},"$extensions":{"com.figma.modeName":"Value"}}`}
	draft, err := importer.PlanFigmaValues(input, before, config.Platform{Name: "figma"}, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	after := applyValueDraft(t, files, draft)
	after.Tokens.Tokens["action"].Default = &tokens.Value{Alias: "b"}
	proof, err := importer.CheckFigmaValues(before, after, config.Platform{Name: "figma"}, draft)
	require.Error(t, err)
	assert.Nil(t, proof)
	assert.Contains(t, err.Error(), "authored")
}
func TestFigmaValueProofRefusesInvalidBoundaries(t *testing.T) {
	files, before := draftProject(t, `{}`)
	input := project.MemFS{"Tokens/Value.json": `{"x":{"$type":"number","$value":2},"$extensions":{"com.figma.modeName":"Value"}}`}
	draft, err := importer.PlanFigmaValues(input, before, config.Platform{Name: "figma"}, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	for _, test := range []struct {
		name     string
		before   *project.Project
		draft    *importer.FigmaValueDraft
		platform config.Platform
		tamper   func(*project.Project)
	}{
		{"nil original", nil, draft, config.Platform{}, nil},
		{"empty draft", before, &importer.FigmaValueDraft{}, config.Platform{}, nil},
		{"missing new token", before, draft, config.Platform{}, func(p *project.Project) { delete(p.Tokens.Tokens, "x") }},
		{"new source path", before, draft, config.Platform{}, func(p *project.Project) { p.Tokens.Tokens["x"].Path = []string{"nested", "x"} }},
		{"filtered out", before, draft, config.Platform{Name: "figma", Tokens: config.TokenFilter{Exclude: []string{"x"}}}, nil},
		{"invalid projection", before, draft, config.Platform{Name: "figma", Options: map[string]any{"remBase": "NaN"}}, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			after := applyValueDraft(t, files, draft)
			if test.tamper != nil {
				test.tamper(after)
			}
			proof, err := importer.CheckFigmaValues(test.before, after, test.platform, test.draft)
			require.Error(t, err)
			assert.Nil(t, proof)
		})
	}
}

func TestFigmaValueProofRefusesDraftWithRemovedAxis(t *testing.T) {
	files, before := draftProject(t, `{}`)
	input := project.MemFS{"Appearance/light.json": `{"x":{"$type":"number","$value":2},"$extensions":{"com.figma.modeName":"light"}}`}
	draft, err := importer.PlanFigmaValues(input, before, config.Platform{Name: "figma"}, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	after := applyValueDraft(t, files, draft)
	before.Config.Axes = nil
	after.Config.Axes = nil
	proof, err := importer.CheckFigmaValues(before, after, config.Platform{Name: "figma"}, draft)
	require.Error(t, err)
	assert.Nil(t, proof)
	var located *importer.FigmaError
	require.ErrorAs(t, err, &located)
	assert.NotNil(t, located.Unwrap())
	assert.Contains(t, err.Error(), "context")
}

func TestFigmaValueProofBoundsUnusedExporterAxes(t *testing.T) {
	files, before := draftProject(t, `{"x":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`)
	input := project.MemFS{"Tokens/Value.json": `{"x":{"$type":"number","$value":2},"$extensions":{"com.figma.modeName":"Value"}}`}
	draft, err := importer.PlanFigmaValues(input, before, config.Platform{Name: "figma"}, importer.FigmaValueOptions{}, ".")
	require.NoError(t, err)
	after := applyValueDraft(t, files, draft)
	for index := 0; index < 2; index++ {
		values := []string{}
		for value := 0; value < 33; value++ {
			values = append(values, fmt.Sprintf("v-%02d", value))
		}
		axis := config.Axis{Name: fmt.Sprintf("unused-%d", index), Values: values, Base: values[0], Binding: "runtime"}
		before.Config.Axes = append(before.Config.Axes, axis)
		after.Config.Axes = append(after.Config.Axes, axis)
	}
	proof, err := importer.CheckFigmaValues(before, after, config.Platform{Name: "figma"}, draft)
	require.Error(t, err)
	assert.Nil(t, proof)
	assert.Contains(t, err.Error(), "projection")
}
func TestFigmaValueProofPreservesSharedFallbackBehindCompleteOverrides(t *testing.T) {
	for _, selected := range []bool{false, true} {
		t.Run(fmt.Sprintf("selected=%t", selected), func(t *testing.T) {
			files := project.MemFS{"airframe.yaml": `version: 1
content: ds
modes:
  appearance: {values: [light, dark], base: light, binding: runtime}
platforms:
  contract: {emit: [json]}
`, "ds/tokens/main.tokens.json": `{"x":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}},"guarded":{"$type":"number","$value":10,"$extensions":{"com.c65llc.airframe":{"tier":"primitive","modes":{"appearance:light":20,"appearance:dark":30}}}}}`}
			before, ds, err := project.Load(files)
			require.NoError(t, err)
			require.Empty(t, ds)
			extra := ""
			if selected {
				extra = `,"guarded":{"$type":"number","$value":4}`
			}
			input := project.MemFS{"Tokens/Value.json": `{"x":{"$type":"number","$value":2}` + extra + `,"$extensions":{"com.figma.modeName":"Value"}}`}
			draft, err := importer.PlanFigmaValues(input, before, config.Platform{Name: "figma"}, importer.FigmaValueOptions{}, ".")
			require.NoError(t, err)
			after := applyValueDraft(t, files, draft)
			proof, err := importer.CheckFigmaValues(before, after, config.Platform{Name: "figma"}, draft)
			require.NoError(t, err)
			require.NotNil(t, proof)
			after.Tokens.Tokens["guarded"].Default = &tokens.Value{Lit: float64(99)}
			proof, err = importer.CheckFigmaValues(before, after, config.Platform{Name: "figma"}, draft)
			require.Error(t, err)
			assert.Nil(t, proof)
			assert.Contains(t, err.Error(), "fallback")
		})
	}
}

func TestFigmaValueProofProtectsMaskedPartialModeDeclarations(t *testing.T) {
	for _, selected := range []bool{false, true} {
		for _, mutation := range []string{"replace", "remove", "add"} {
			t.Run(fmt.Sprintf("selected=%t/%s", selected, mutation), func(t *testing.T) {
				files := project.MemFS{"airframe.yaml": `version: 1
content: ds
modes:
  appearance: {values: [light, dark], base: light, binding: runtime}
  density: {values: [standard, touch], base: standard, binding: runtime}
platforms:
  contract: {emit: [json]}
`, "ds/tokens/main.tokens.json": `{"x":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}},"guarded":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive","modes":{"appearance:dark":10,"appearance:light+density:standard":50,"appearance:light+density:touch":40,"appearance:dark+density:standard":20,"appearance:dark+density:touch":30}}}}}`}
				before, ds, err := project.Load(files)
				require.NoError(t, err)
				require.Empty(t, ds)
				extra := ""
				if selected {
					extra = `,"guarded":{"$type":"number","$value":4}`
				}
				input := project.MemFS{"Tokens/Value.json": `{"x":{"$type":"number","$value":2}` + extra + `,"$extensions":{"com.figma.modeName":"Value"}}`}
				draft, err := importer.PlanFigmaValues(input, before, config.Platform{Name: "figma"}, importer.FigmaValueOptions{}, ".")
				require.NoError(t, err)
				after := applyValueDraft(t, files, draft)
				proof, err := importer.CheckFigmaValues(before, after, config.Platform{Name: "figma"}, draft)
				require.NoError(t, err)
				require.NotNil(t, proof)
				switch mutation {
				case "replace":
					after.Tokens.Tokens["guarded"].Modes["appearance:dark"] = &tokens.Value{Lit: float64(99)}
				case "remove":
					delete(after.Tokens.Tokens["guarded"].Modes, "appearance:dark")
				case "add":
					after.Tokens.Tokens["guarded"].Modes["density:touch"] = &tokens.Value{Lit: float64(99)}
				}
				proof, err = importer.CheckFigmaValues(before, after, config.Platform{Name: "figma"}, draft)
				require.Error(t, err)
				assert.Nil(t, proof)
				assert.Contains(t, err.Error(), "mode")
			})
		}
	}
}
