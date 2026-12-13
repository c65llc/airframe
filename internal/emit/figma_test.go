// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"encoding/json"
	"io/fs"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/project"
)

// figmaGoldenDir holds the figma goldens, one folder per case.
var figmaGoldenDir = filepath.Join("testdata", "figma")

// TestFigmaGolden: app-design and the mapping fixture equal the committed
// goldens; -update rewrites them.
func TestFigmaGolden(t *testing.T) {
	cases := []struct {
		name     string
		fsys     func(t *testing.T) project.MemFS
		warnings []string
	}{
		{"app-design", func(t *testing.T) project.MemFS {
			return withPlatform(t, memFS(t, appDesignDir), "figma: {emit: [figma], out: fg/}")
		}, nil},
		{"fixture", func(*testing.T) project.MemFS {
			return figmaFixture("figma: {emit: [figma], out: fg/}")
		}, []string{"elevation"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, ds := buildTS(t, c.fsys(t), "figma")
			var warned []string
			for _, d := range ds {
				require.Equal(t, "emit-type-unsupported", d.Rule, d.Message)
				warned = append(warned, d.Path)
			}
			slices.Sort(warned)
			if c.warnings != nil {
				assert.Equal(t, c.warnings, warned)
			}
			dir := filepath.Join(figmaGoldenDir, c.name)
			if *update {
				require.NoError(t, os.RemoveAll(dir))
				for p, b := range out {
					full := filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(p, "fg/")))
					require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
					require.NoError(t, os.WriteFile(full, b, 0o644))
				}
			}
			golden := map[string][]byte{}
			require.NoError(t, filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return err
				}
				rel, err := filepath.Rel(dir, p)
				if err != nil {
					return err
				}
				golden["fg/"+filepath.ToSlash(rel)], err = os.ReadFile(p)
				return err
			}))
			require.Equal(t, slices.Sorted(maps.Keys(golden)), slices.Sorted(maps.Keys(out)), "run go test ./internal/emit -update")
			for p, b := range out {
				assert.Equal(t, string(golden[p]), string(b), p)
			}
		})
	}
}

// figmaFixture is a small project with every type Figma takes, a token on
// each axis and one on both, aliases within and across collections, a
// filtered-out token, a retired one and a shadow Figma has no variable for.
// A css and a swift platform give the variables code syntax.
func figmaFixture(platform string) project.MemFS {
	return project.MemFS{
		"airframe.yaml": `version: 1
content: ds
modes:
  appearance: {values: [light, dark], base: light, binding: runtime}
  density: {values: [standard, touch], base: standard, binding: runtime}
platforms:
  ` + platform + `
  web: {emit: [css]}
  apple: {emit: [swift]}
`,
		"ds/tokens/primitive.tokens.json": `{
  "blue": { "$type": "color",
    "500": { "$value": { "colorSpace": "srgb", "components": [0, 0.4, 0.8] }, "$extensions": { "com.c65llc.airframe": { "tier": "primitive", "modes": { "appearance:dark": { "colorSpace": "srgb", "components": [0.2, 0.6, 1] } } } } },
    "old": { "$value": { "colorSpace": "srgb", "components": [0, 0, 1] }, "$extensions": { "com.c65llc.airframe": { "tier": "primitive", "retired": true } } }
  },
  "gray": { "$type": "color",
    "50": { "$value": { "colorSpace": "srgb", "components": [0.98, 0.98, 0.98] }, "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } },
    "900": { "$value": { "colorSpace": "srgb", "components": [0.1, 0.1, 0.1], "alpha": 0.9 }, "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } }
  },
  "space": { "$type": "dimension",
    "base": { "$value": { "value": 0.5, "unit": "rem" }, "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } }
  },
  "duration": { "$type": "duration",
    "fast": { "$value": { "value": 150, "unit": "ms" }, "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } }
  },
  "family": { "$type": "fontFamily",
    "ui": { "$value": ["-apple-system", "Inter", "sans-serif"], "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } }
  },
  "weight": { "$type": "fontWeight",
    "bold": { "$value": 700, "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } }
  },
  "ratio": { "$type": "number", "$value": 1.5, "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } }
}`,
		"ds/tokens/semantic.tokens.json": `{
  "accent": { "$type": "color", "$value": "{blue.500}", "$description": "The brand colour.", "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } },
  "accent-soft": { "$type": "color", "$value": { "colorSpace": "oklch", "from": "{blue.500}", "components": ["l", "c", "h"], "alpha": 0.5 }, "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } },
  "focus-ring": { "$type": "color", "$value": "{accent}", "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } },
  "surface": { "$type": "color", "$value": "{gray.50}", "$extensions": { "com.c65llc.airframe": { "tier": "semantic", "modes": { "appearance:dark": "{gray.900}" } } } },
  "gap": { "$type": "dimension", "$value": "{space.base}", "$extensions": { "com.c65llc.airframe": { "tier": "semantic", "density": { "touch": { "value": 12, "unit": "px" } }, "modes": { "appearance:dark+density:touch": { "value": 14, "unit": "px" } } } } },
  "pad": { "$type": "dimension", "$value": "{space.base}", "$extensions": { "com.c65llc.airframe": { "tier": "semantic", "density": { "touch": { "value": 1, "unit": "rem" } } } } },
  "motion": { "$type": "duration", "$value": "{duration.fast}", "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } },
  "font-body": { "$type": "fontFamily", "$value": "{family.ui}", "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } },
  "legacy": { "$type": "color", "$value": "{blue.old}", "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } },
  "elevation": { "$type": "shadow", "$value": { "color": { "colorSpace": "srgb", "components": [0, 0, 0], "alpha": 0.2 }, "offsetX": { "value": 0, "unit": "px" }, "offsetY": { "value": 1, "unit": "px" }, "blur": { "value": 2, "unit": "px" }, "spread": { "value": 0, "unit": "px" } }, "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } }
}`,
	}
}

// figmaJSON decodes file p of out.
func figmaJSON(t *testing.T, out map[string][]byte, p string) map[string]any {
	t.Helper()
	require.Contains(t, out, p, slices.Sorted(maps.Keys(out)))
	var doc map[string]any
	require.NoError(t, json.Unmarshal(out[p], &doc))
	return doc
}

// figmaVar is the variable at slash-free dotted path p of doc.
func figmaVar(t *testing.T, doc map[string]any, p string) map[string]any {
	t.Helper()
	return leaf(t, doc, p)
}

// figmaExt is the $extensions of variable p of doc.
func figmaExt(t *testing.T, doc map[string]any, p string) map[string]any {
	t.Helper()
	return figmaVar(t, doc, p)["$extensions"].(map[string]any)
}

// TestFigmaFoldersAreASCII: the export's paths are plain ASCII, since a
// Go module zip refuses a path with a symbol such as ×; v0.23.0 could not
// be fetched through the module proxy because its fixture had one.
func TestFigmaFoldersAreASCII(t *testing.T) {
	out, _ := buildTS(t, figmaFixture("figma: {emit: [figma]}"), "figma")
	for p := range out {
		for _, r := range p {
			assert.Less(t, r, rune(0x80), "%s is not ASCII", p)
		}
	}
	assert.Contains(t, string(out["ds/generated/figma/IMPORT.md"]), "**Appearance × Density** (1 variable): `Appearance x Density/",
		"the collection keeps its name; only its folder is ASCII")
}

// TestFigmaMapping: collections by axis, aliases within and across
// collections, units, families, scopes, code syntax and publishing, read
// from the fixture's files.
func TestFigmaMapping(t *testing.T) {
	out, _ := buildTS(t, figmaFixture("figma: {emit: [figma]}"), "figma")
	const dir = "ds/generated/figma/"
	assert.Equal(t, []string{
		dir + "Appearance x Density/dark + standard.tokens.json", dir + "Appearance x Density/dark + touch.tokens.json",
		dir + "Appearance x Density/light + standard.tokens.json", dir + "Appearance x Density/light + touch.tokens.json",
		dir + "Appearance/dark.tokens.json", dir + "Appearance/light.tokens.json",
		dir + "Density/standard.tokens.json", dir + "Density/touch.tokens.json",
		dir + "IMPORT.md", dir + "Primitives/Value.tokens.json", dir + "Tokens/Value.tokens.json",
	}, slices.Sorted(maps.Keys(out)), "the default out is generated/figma under content")

	prim := figmaJSON(t, out, dir+"Primitives/Value.tokens.json")
	assert.Equal(t, map[string]any{"com.figma.modeName": "Value"}, prim["$extensions"])
	assert.NotContains(t, prim, "blue", "blue.500 varies on appearance, so it is in Appearance")
	assert.Equal(t, map[string]any{"value": 8.0, "unit": "px"}, figmaVar(t, prim, "space.base")["$value"], "rem × 16")
	assert.Equal(t, map[string]any{"value": 0.15, "unit": "s"}, figmaVar(t, prim, "duration.fast")["$value"], "ms ÷ 1000")
	assert.Equal(t, "Inter", figmaVar(t, prim, "family.ui")["$value"], "the first family that is not a CSS keyword")
	assert.Equal(t, map[string]any{"$type": "number", "$value": 700.0, "$description": "tier: primitive", "$extensions": map[string]any{
		"com.figma.scopes": []any{}, "com.figma.hiddenFromPublishing": true,
		"com.figma.codeSyntax": map[string]any{"WEB": "var(--weight-bold)", "iOS": "DesignTokens.weightBold"},
	}}, figmaVar(t, prim, "weight.bold"), "a primitive has no scopes and is hidden from publishing")
	assert.Equal(t, map[string]any{"colorSpace": "srgb", "components": []any{0.1, 0.1, 0.1}, "alpha": 0.9, "hex": "#1a1a1a"},
		figmaVar(t, prim, "gray.900")["$value"], "the hex has no alpha byte")

	light := figmaJSON(t, out, dir+"Appearance/light.tokens.json")
	dark := figmaJSON(t, out, dir+"Appearance/dark.tokens.json")
	assert.NotContains(t, dark["blue"], "old", "a retired token is not written")
	assert.Equal(t, "#3399ff", figmaVar(t, dark, "blue.500")["$value"].(map[string]any)["hex"])
	assert.Equal(t, "#fafafa", figmaVar(t, light, "surface")["$value"].(map[string]any)["hex"])
	assert.Equal(t, map[string]any{"targetVariableName": "gray/900", "targetVariableSetName": "Primitives"},
		figmaExt(t, dark, "surface")["com.figma.aliasData"], "an alias across collections names its target")
	assert.Equal(t, []any{"FRAME_FILL", "SHAPE_FILL"}, figmaExt(t, dark, "surface")["com.figma.scopes"])
	soft := figmaVar(t, dark, "accent-soft")
	assert.Equal(t, "#3399ff", soft["$value"].(map[string]any)["hex"], "a derived colour is resolved, in the modes its source varies in")
	assert.Equal(t, 0.5, soft["$value"].(map[string]any)["alpha"])
	assert.NotContains(t, figmaExt(t, dark, "accent-soft"), "com.figma.aliasData", "a derived colour is not an alias to its source")

	both := figmaJSON(t, out, dir+"Appearance x Density/dark + touch.tokens.json")
	assert.Equal(t, map[string]any{"value": 14.0, "unit": "px"}, figmaVar(t, both, "gap")["$value"], "a token on two axes is in their combined collection")
	assert.Equal(t, map[string]any{"com.figma.modeName": "dark + touch"}, both["$extensions"])
	lightTouch := figmaJSON(t, out, dir+"Appearance x Density/light + touch.tokens.json")
	assert.Equal(t, map[string]any{"value": 12.0, "unit": "px"}, figmaVar(t, lightTouch, "gap")["$value"])
	touch := figmaJSON(t, out, dir+"Density/touch.tokens.json")
	assert.Equal(t, map[string]any{"value": 16.0, "unit": "px"}, figmaVar(t, touch, "pad")["$value"])

	tok := figmaJSON(t, out, dir+"Tokens/Value.tokens.json")
	assert.Equal(t, "{accent}", figmaVar(t, tok, "focus-ring")["$value"], "an alias within a collection stays a reference")
	assert.NotContains(t, figmaExt(t, tok, "focus-ring"), "com.figma.aliasData")
	accent := figmaVar(t, tok, "accent")
	assert.Equal(t, "#0066cc", accent["$value"].(map[string]any)["hex"], "the target's value in its first mode")
	assert.Equal(t, "The brand colour.\n\ntier: semantic", accent["$description"])
	assert.Equal(t, map[string]any{"targetVariableName": "blue/500", "targetVariableSetName": "Appearance"}, figmaExt(t, tok, "accent")["com.figma.aliasData"])
	assert.Equal(t, "#0000ff", figmaVar(t, tok, "legacy")["$value"].(map[string]any)["hex"], "an alias to a retired token is resolved")
	assert.NotContains(t, figmaExt(t, tok, "legacy"), "com.figma.aliasData")
	assert.NotContains(t, figmaExt(t, tok, "motion"), "com.figma.scopes", "a duration with no role is offered everywhere")
	assert.Equal(t, []any{"FONT_FAMILY"}, figmaExt(t, tok, "font-body")["com.figma.scopes"])
	assert.NotContains(t, tok, "elevation", "Figma has no shadow variable")

	note := string(out[dir+"IMPORT.md"])
	assert.Contains(t, note, "1. **Primitives** (7 variables)")
	assert.Contains(t, note, "3. **Density** (1 variable)")
	assert.Contains(t, note, "5. **Tokens** (5 variables)")
	assert.NotContains(t, note, "again", "no collections alias each other")
}

// TestFigmaFilterAndOptions: the platform's tokens filter, remBase,
// publishPrimitives and fonts.
func TestFigmaFilterAndOptions(t *testing.T) {
	out, ds := buildTS(t, figmaFixture(`figma: {emit: [figma], tokens: {exclude: [gray-900, elevation]}, options: {remBase: 10, publishPrimitives: true, fonts: {family-ui: SF Pro Text}}}`), "figma")
	require.Empty(t, ds)
	const dir = "ds/generated/figma/"
	prim := figmaJSON(t, out, dir+"Primitives/Value.tokens.json")
	assert.NotContains(t, prim["gray"], "900", "the platform's filter leaves it out")
	assert.Equal(t, map[string]any{"value": 5.0, "unit": "px"}, figmaVar(t, prim, "space.base")["$value"])
	assert.NotContains(t, figmaExt(t, prim, "space.base"), "com.figma.hiddenFromPublishing")
	assert.Equal(t, "SF Pro Text", figmaVar(t, prim, "family.ui")["$value"])
	tok := figmaJSON(t, out, dir+"Tokens/Value.tokens.json")
	assert.Equal(t, "SF Pro Text", figmaVar(t, tok, "font-body")["$value"], "an alias to a font set in options carries it")
	assert.Contains(t, figmaExt(t, tok, "font-body"), "com.figma.aliasData")
	dark := figmaJSON(t, out, dir+"Appearance/dark.tokens.json")
	assert.Equal(t, "#1a1a1a", figmaVar(t, dark, "surface")["$value"].(map[string]any)["hex"], "an alias to a token left out is resolved")
	assert.NotContains(t, figmaExt(t, dark, "surface"), "com.figma.aliasData")

	out, _ = buildTS(t, figmaFixture(`figma: {emit: [figma], tokens: {exclude: [blue-*, elevation]}}`), "figma")
	dark = figmaJSON(t, out, dir+"Appearance/dark.tokens.json")
	assert.Equal(t, "#3399ff", figmaVar(t, dark, "accent")["$value"].(map[string]any)["hex"],
		"an alias to a token left out varies where its target does, so no mode is lost")
	assert.NotContains(t, figmaExt(t, dark, "accent"), "com.figma.aliasData")
	assert.NotContains(t, figmaJSON(t, out, dir+"Tokens/Value.tokens.json"), "accent")

	out, _ = buildTS(t, figmaFixture(`figma: {emit: [figma], options: {fonts: {font-body: Helvetica}}}`), "figma")
	tok = figmaJSON(t, out, dir+"Tokens/Value.tokens.json")
	assert.Equal(t, "Helvetica", figmaVar(t, tok, "font-body")["$value"])
	assert.NotContains(t, figmaExt(t, tok, "font-body"), "com.figma.aliasData", "a token named in fonts drops its alias")
}

// TestFigmaErrors: a collection over modeLimit and fonts naming a token
// that is no font fail the format with schema-invalid at the option.
func TestFigmaErrors(t *testing.T) {
	for _, tc := range []struct{ label, options, path, msg string }{
		{"mode limit", "{modeLimit: 3}", "platforms.figma.options.modeLimit", "gap"},
		{"fonts not a font", "{fonts: {accent: Inter}}", "platforms.figma.options.fonts.accent", "not a fontFamily token"},
		{"fonts unknown", "{fonts: {nope: Inter}}", "platforms.figma.options.fonts.nope", "not a fontFamily token"},
	} {
		out, ds := buildTS(t, figmaFixture("figma: {emit: [figma], options: "+tc.options+"}"), "figma")
		assert.Empty(t, out, tc.label)
		i := slices.IndexFunc(ds, func(d diag.Diagnostic) bool { return d.Rule == "schema-invalid" })
		require.GreaterOrEqual(t, i, 0, tc.label)
		d := ds[i]
		assert.Equal(t, tc.path, d.Path, tc.label)
		assert.Contains(t, d.Message, tc.msg, tc.label)
	}
}

// TestFigmaStable: two builds are byte for byte the same.
func TestFigmaStable(t *testing.T) {
	a, _ := buildTS(t, figmaFixture("figma: {emit: [figma]}"), "figma")
	b, _ := buildTS(t, figmaFixture("figma: {emit: [figma]}"), "figma")
	assert.Equal(t, a, b)
}

// TestFigmaColorWrite: a colour is written as sRGB channels, and one
// outside sRGB is mapped and marked clipped.
func TestFigmaColorWrite(t *testing.T) {
	pl := config.Platform{Name: "figma", Emit: []string{"figma"}}
	w, ok := colorWrite(pl, "figma", color.FromSRGB(0, 0.4, 0.8, 0.5))
	require.True(t, ok)
	assert.Equal(t, "srgb 0 0.4 0.8 alpha 0.5", w.Written)
	assert.False(t, w.Clipped)
	w, _ = colorWrite(pl, "figma", color.OKLCH{L: 0.7, C: 0.35, H: 145, Alpha: 1})
	assert.True(t, w.Clipped)
	assert.NotNil(t, w.DeltaE)
}

// TestFigmaNativeScopeNames guards the spellings Figma's native import
// accepts; Plugin API scope names silently widen or drop these scopes.
func TestFigmaNativeScopeNames(t *testing.T) {
	files := figmaFixture("figma: {emit: [figma], out: fg/}")
	var semantic map[string]any
	require.NoError(t, json.Unmarshal([]byte(files["ds/tokens/semantic.tokens.json"]), &semantic))
	for name, definition := range map[string]struct{ typ, alias string }{
		"border-control": {"color", "gray.900"},
		"weight-body":    {"fontWeight", "weight.bold"},
	} {
		semantic[name] = map[string]any{
			"$type": definition.typ, "$value": "{" + definition.alias + "}",
			"$extensions": map[string]any{"com.c65llc.airframe": map[string]any{"tier": "semantic"}},
		}
	}
	data, err := json.Marshal(semantic)
	require.NoError(t, err)
	files["ds/tokens/semantic.tokens.json"] = string(data)
	out, _ := buildTS(t, files, "figma")
	doc := figmaJSON(t, out, "fg/Tokens/Value.tokens.json")
	assert.Equal(t, []any{"STROKE"}, figmaExt(t, doc, "border-control")["com.figma.scopes"])
	assert.Equal(t, []any{"FONT_STYLE"}, figmaExt(t, doc, "weight-body")["com.figma.scopes"])
	assert.Equal(t, []any{"ALL_FILLS", "STROKE"}, figmaExt(t, doc, "accent")["com.figma.scopes"])
}

func TestFigmaExplicitScopeOverrides(t *testing.T) {
	files := figmaFixture("figma: {emit: [figma], out: fg/}")
	var semantic map[string]any
	require.NoError(t, json.Unmarshal([]byte(files["ds/tokens/semantic.tokens.json"]), &semantic))
	for name, definition := range map[string]struct {
		typ, alias string
		scopes     []string
	}{
		"border-explicit": {"color", "gray.900", []string{"TEXT_FILL"}},
		"stroke-explicit": {"color", "gray.900", []string{"STROKE_COLOR"}},
		"weight-explicit": {"fontWeight", "weight.bold", []string{"FONT_WEIGHT"}},
		"empty-explicit":  {"color", "gray.900", []string{}},
	} {
		semantic[name] = map[string]any{"$type": definition.typ, "$value": "{" + definition.alias + "}", "$extensions": map[string]any{"com.c65llc.airframe": map[string]any{"tier": "semantic", "figma": map[string]any{"scopes": definition.scopes}}}}
	}
	semantic["inherits-explicit"] = map[string]any{"$type": "color", "$value": "{border-explicit}", "$extensions": map[string]any{"com.c65llc.airframe": map[string]any{"tier": "semantic"}}}
	data, err := json.Marshal(semantic)
	require.NoError(t, err)
	files["ds/tokens/semantic.tokens.json"] = string(data)
	files["ds/tokens/explicit.tokens.json"] = `{"special":{"$type":"number","$value":0.5,"$extensions":{"com.c65llc.airframe":{"tier":"primitive","figma":{"scopes":["OPACITY"]}}}}}`
	out, _ := buildTS(t, files, "figma")
	document := figmaJSON(t, out, "fg/Tokens/Value.tokens.json")
	assert.Equal(t, []any{"TEXT_FILL"}, figmaExt(t, document, "border-explicit")["com.figma.scopes"])
	assert.Equal(t, []any{"STROKE"}, figmaExt(t, document, "stroke-explicit")["com.figma.scopes"])
	assert.Equal(t, []any{"FONT_STYLE"}, figmaExt(t, document, "weight-explicit")["com.figma.scopes"])
	assert.Equal(t, []any{}, figmaExt(t, document, "empty-explicit")["com.figma.scopes"])
	assert.Equal(t, []any{"TEXT_FILL"}, figmaExt(t, document, "inherits-explicit")["com.figma.scopes"])
	primitive := figmaJSON(t, out, "fg/Primitives/Value.tokens.json")
	assert.Equal(t, []any{"OPACITY"}, figmaExt(t, primitive, "special")["com.figma.scopes"])
	assert.Equal(t, true, figmaExt(t, primitive, "special")["com.figma.hiddenFromPublishing"])
}

func TestFigmaExplicitScopesMatchNativeExport(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "figma-native-scopes.json"))
	require.NoError(t, err)
	var native map[string]struct {
		Type   string   `json:"type"`
		Scopes []string `json:"scopes"`
		Hidden bool     `json:"hiddenFromPublishing"`
	}
	require.NoError(t, json.Unmarshal(data, &native))
	require.Len(t, native, 27)
	definitions := map[string]any{}
	for name, record := range native {
		typ := map[string]string{"number": "number", "color": "color", "string": "fontFamily"}[record.Type]
		require.NotEmpty(t, typ, name)
		scopeName := name
		for _, prefix := range []string{"scope-probe-float-", "scope-probe-color-", "scope-probe-string-"} {
			scopeName = strings.TrimPrefix(scopeName, prefix)
		}
		scopeName = strings.ToUpper(strings.ReplaceAll(scopeName, "-", "_"))
		var value any = 0.5
		if typ == "color" {
			value = map[string]any{"colorSpace": "srgb", "components": []float64{0.2, 0.4, 0.8}}
		}
		if typ == "fontFamily" {
			value = "Inter"
		}
		definitions[name] = map[string]any{"$type": typ, "$value": value, "$extensions": map[string]any{"com.c65llc.airframe": map[string]any{"tier": "primitive", "figma": map[string]any{"scopes": []string{scopeName}}}}}
	}
	source, err := json.Marshal(definitions)
	require.NoError(t, err)
	files := project.MemFS{"airframe.yaml": "version: 1\ncontent: ds\nplatforms:\n  figma: {emit: [figma], out: fg/}\n", "ds/tokens/scopes.tokens.json": string(source)}
	output, diagnostics := buildTS(t, files, "figma")
	require.Empty(t, diagnostics)
	document := figmaJSON(t, output, "fg/Primitives/Value.tokens.json")
	for name, record := range native {
		metadata := figmaExt(t, document, name)
		encoded, err := json.Marshal(metadata["com.figma.scopes"])
		require.NoError(t, err)
		var scopes []string
		require.NoError(t, json.Unmarshal(encoded, &scopes))
		assert.Equal(t, record.Scopes, scopes, name)
		assert.Equal(t, record.Hidden, metadata["com.figma.hiddenFromPublishing"], name)
	}
}

func TestFigmaRejectsInvalidRemBase(t *testing.T) {
	p := loadFS(t, figmaFixture("figma: {emit: [figma]}"))
	for _, test := range []struct {
		name  string
		value any
	}{
		{"object", map[string]any{"value": 20}}, {"list", []any{20}}, {"null", nil},
		{"boolean", true}, {"nan", math.NaN()}, {"positive infinity", math.Inf(1)},
		{"negative infinity", math.Inf(-1)}, {"nan string", "NaN"}, {"infinity string", "+Inf"},
		{"zero", float64(0)}, {"negative", float64(-1)}, {"invalid string", "twenty"},
	} {
		t.Run(test.name, func(t *testing.T) {
			out, err := Figma(p, config.Platform{Name: "figma", Options: map[string]any{"remBase": test.value}})
			require.Error(t, err)
			assert.Empty(t, out)
			var optionError *configError
			require.ErrorAs(t, err, &optionError)
			assert.Equal(t, "platforms.figma.options.remBase", optionError.path)
			assert.Contains(t, err.Error(), "finite positive")
			assert.Contains(t, err.Error(), "set options.remBase")
		})
	}
}
func TestFigmaAcceptsFinitePositiveRemBase(t *testing.T) {
	p := loadFS(t, figmaFixture("figma: {emit: [figma]}"))
	for _, value := range []any{float64(10), 16.5, "20"} {
		out, err := Figma(p, config.Platform{Name: "figma", Options: map[string]any{"remBase": value}})
		require.NoError(t, err)
		assert.NotEmpty(t, out)
	}
}
