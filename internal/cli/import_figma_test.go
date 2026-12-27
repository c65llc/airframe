// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/c65llc/airframe/internal/format"
	"github.com/c65llc/airframe/internal/importer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func figmaCLIProject(t *testing.T) (string, string) {
	t.Helper()
	dir, native := t.TempDir(), t.TempDir()
	files := map[string]string{
		"airframe.yaml":              "version: 1\ncontent: ds\nplatforms:\n  web: {emit: [css], out: {css: generated.css}}\n",
		"ds/tokens/main.tokens.json": `{"original":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`,
	}
	for name, text := range files {
		data, err := format.File(name, []byte(text))
		require.NoError(t, err)
		target := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(target), 0755))
		require.NoError(t, os.WriteFile(target, data, 0644))
	}
	require.NoError(t, os.MkdirAll(filepath.Join(native, "Tokens"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(native, "Tokens", "Value.json"), []byte(`{"original":{"$type":"number","$value":2},"$extensions":{"com.figma.modeName":"Value"}}`), 0644))
	return dir, native
}

func TestFigmaCLIReviewsThenAppliesAndRefusesStalePreview(t *testing.T) {
	dir, native := figmaCLIProject(t)
	before, err := os.ReadFile(filepath.Join(dir, "ds/tokens/main.tokens.json"))
	require.NoError(t, err)
	code, out, stderr := run("--root", dir, "import", "figma", native, "--dry-run", "--json")
	require.Equal(t, ExitOK, code, stderr)
	var report struct {
		PlanVersion string
		Sources     map[string]string
	}
	require.NoError(t, json.Unmarshal([]byte(out), &report))
	require.NotEmpty(t, report.PlanVersion)
	require.Contains(t, report.Sources, "ds/tokens/main.tokens.json")
	assert.Contains(t, report.Sources["ds/tokens/main.tokens.json"], `"original"`)
	current, err := os.ReadFile(filepath.Join(dir, "ds/tokens/main.tokens.json"))
	require.NoError(t, err)
	assert.Equal(t, before, current)
	code, _, stderr = run("--root", dir, "import", "figma", native, "--force")
	require.Equal(t, ExitUsage, code, stderr)
	code, _, stderr = run("--root", dir, "import", "figma", native, "--plan-version", report.PlanVersion)
	require.Equal(t, ExitUsage, code, stderr)
	code, _, stderr = run("--root", dir, "import", "figma", native, "--force", "--plan-version", report.PlanVersion)
	require.Equal(t, ExitOK, code, stderr)
	current, err = os.ReadFile(filepath.Join(dir, "ds/tokens/main.tokens.json"))
	require.NoError(t, err)
	assert.NotEqual(t, before, current)
	code, _, stderr = run("--root", dir, "import", "figma", native, "--force", "--plan-version", report.PlanVersion)
	require.NotEqual(t, ExitOK, code, stderr)
}

func TestFigmaCLIMappingPreservesCollectionAndGroupedNames(t *testing.T) {
	file := filepath.Join(t.TempDir(), "mapping.json")
	require.NoError(t, os.WriteFile(file, []byte(`{"names":[{"collection":"Theme","name":"color/bg","value":"surface"}],"modes":[{"collection":"Theme","name":"Night","value":"appearance:dark"}],"tiers":[{"collection":"Theme","name":"color/bg","value":"semantic"}],"types":{"surface":{"Type":"color"}}}`), 0644))
	choices, err := readFigmaCLIMapping(file)
	require.NoError(t, err)
	ref := importer.FigmaReference{Collection: "Theme", Name: "color/bg"}
	assert.Equal(t, "surface", choices.Names[ref])
	assert.Equal(t, "semantic", choices.Tiers[ref])
	assert.EqualValues(t, "appearance:dark", choices.Modes[importer.FigmaReference{Collection: "Theme", Name: "Night"}])
	assert.Equal(t, "color", choices.Types["surface"].Type)
	for _, data := range []string{
		`{`, `{ "unknown":true }`, `{} {}`, `null`,
		`{"tiers":[],"tiers":[]}`,
		`{"types":{"surface":{"Type":"color"},"surface":{"Type":"number"}}}`,
		`{"names":[{"collection":"A","name":"b","value":"x"},{"collection":"A","name":"b","value":"y"}]}`,
		`{"modes":[{"collection":"A","name":"b","value":"x"},{"collection":"A","name":"b","value":"y"}]}`,
		`{"tiers":[{"collection":"A","name":"b","value":"x"},{"collection":"A","name":"b","value":"y"}]}`,
	} {
		require.NoError(t, os.WriteFile(file, []byte(data), 0644))
		_, err := readFigmaCLIMapping(file)
		require.Error(t, err, data)
	}
}

func TestFigmaCLIMappingRequiresAnExplicitStringValue(t *testing.T) {
	dir, native := figmaCLIProject(t)
	mapping := filepath.Join(t.TempDir(), "mapping.json")
	canonical := filepath.Join(dir, "ds/tokens/main.tokens.json")
	before, err := os.ReadFile(canonical)
	require.NoError(t, err)
	for _, data := range []string{
		`{"modes":[{"collection":"Tokens","name":"Value"}]}`,
		`{"modes":[{"collection":"Tokens","name":"Value","value":null}]}`,
	} {
		require.NoError(t, os.WriteFile(mapping, []byte(data), 0644))
		_, err := readFigmaCLIMapping(mapping)
		require.ErrorContains(t, err, "value must be an explicit JSON string")
		assert.ErrorContains(t, err, "Tokens")
		assert.ErrorContains(t, err, "Value")
		code, _, stderr := run("--root", dir, "import", "figma", native, "--mapping", mapping, "--dry-run")
		assert.NotEqual(t, ExitOK, code)
		assert.Contains(t, stderr, "value must be an explicit JSON string")
		current, err := os.ReadFile(canonical)
		require.NoError(t, err)
		assert.Equal(t, before, current)
	}
	require.NoError(t, os.WriteFile(mapping, []byte(`{"modes":[{"collection":"Tokens","name":"Value","value":""}]}`), 0644))
	choices, err := readFigmaCLIMapping(mapping)
	require.NoError(t, err)
	mode, exists := choices.Modes[importer.FigmaReference{Collection: "Tokens", Name: "Value"}]
	assert.True(t, exists)
	assert.Empty(t, mode, "an explicitly supplied empty string may map to base")
	code, _, stderr := run("--root", dir, "import", "figma", native, "--mapping", mapping, "--dry-run")
	assert.Equal(t, ExitOK, code, stderr)
}

func TestFigmaCLIInvalidInputDoesNotWrite(t *testing.T) {
	dir, native := figmaCLIProject(t)
	for _, args := range [][]string{
		{"figma", "--dry-run"}, {"figma", native, "extra", "--dry-run"},
		{"figma", filepath.Join(native, "missing"), "--dry-run"},
		{"figma", native, "--dry-run", "--platform", "unknown"},
		{"figma", native, "--dry-run", "--mapping", filepath.Join(native, "missing")},
	} {
		code, _, _ := run(append([]string{"--root", dir, "import"}, args...)...)
		assert.NotEqual(t, ExitOK, code)
	}
}

func TestFigmaCLIImportsIndependentDesignerModesAliasesAndIdentities(t *testing.T) {
	dir, _ := figmaCLIProject(t)
	configFile := filepath.Join(dir, "airframe.yaml")
	cfg, err := os.ReadFile(configFile)
	require.NoError(t, err)
	cfg = append(cfg, []byte("modes:\n  appearance: {values: [light, dark], base: light, binding: runtime, web: {attr: data-appearance}}\n")...)
	cfg, err = format.File("airframe.yaml", cfg)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(configFile, cfg, 0644))
	mapping := filepath.Join(t.TempDir(), "mapping.json")
	require.NoError(t, os.WriteFile(mapping, []byte(`{"types":{"spacing":{"Type":"dimension","Unit":"rem"}}}`), 0644))
	native, err := filepath.Abs("../importer/testdata/figma-designer")
	require.NoError(t, err)
	args := []string{"--root", dir, "import", "figma", native, "--mapping", mapping, "--file-key", "F9SLZSladPIWXBVo5TcJeQ", "--json"}
	code, out, stderr := run(append(args, "--dry-run")...)
	require.Equal(t, ExitOK, code, stderr)
	var preview struct {
		PlanVersion string
		Mappings    []importer.FigmaValueMapping
	}
	require.NoError(t, json.Unmarshal([]byte(out), &preview))
	require.Len(t, preview.Mappings, 4)
	code, _, stderr = run(append(args, "--force", "--plan-version", preview.PlanVersion)...)
	require.Equal(t, ExitOK, code, stderr)
	code, out, stderr = run("--root", dir, "lint", "--format", "json")
	require.Equal(t, ExitOK, code, out+stderr)
	code, out, stderr = run("--root", dir, "show", "spacing", "--json")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, out, "0.5rem")
	assert.Contains(t, out, "0.75rem")
	code, out, stderr = run("--root", dir, "show", "space-action", "--json")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, out, "var(--spacing)")
	data, err := os.ReadFile(filepath.Join(dir, "figma.lock.json"))
	require.NoError(t, err)
	identities, err := importer.ReadFigmaIdentities(data, "F9SLZSladPIWXBVo5TcJeQ")
	require.NoError(t, err)
	assert.Equal(t, "spacing", identities["VariableID:1:3"])
	assert.Equal(t, "space-action", identities["VariableID:1:4"])
}

func TestFigmaCLIExplicitTierMap(t *testing.T) {
	dir, native := figmaCLIProject(t)
	file := filepath.Join(native, "Tokens", "Value.json")
	require.NoError(t, os.WriteFile(file, []byte(`{"original":{"$type":"number","$value":2},"new-value":{"$type":"number","$value":3},"$extensions":{"com.figma.modeName":"Value"}}`), 0644))
	mapFile := filepath.Join(t.TempDir(), "tiers.json")
	require.NoError(t, os.WriteFile(mapFile, []byte(`{"tiers":[{"collection":"Tokens","name":"new-value","value":"primitive"}]}`), 0644))
	code, stdout, stderr := run("--root", dir, "import", "figma", native, "--tier-map", mapFile, "--dry-run", "--json")
	require.Equal(t, ExitOK, code, stdout+stderr)
	var report struct{ Mappings []importer.FigmaValueMapping }
	require.NoError(t, json.Unmarshal([]byte(stdout), &report))
	require.Len(t, report.Mappings, 2)
	for _, mapping := range report.Mappings {
		if mapping.Token == "new-value" {
			assert.Equal(t, "primitive", mapping.Tier)
			assert.False(t, mapping.IsTierInferred, "the explicit tier map is used")
		}
	}
	code, _, stderr = run("--root", dir, "import", "figma", native, "--tier-map", mapFile, "--mapping", mapFile, "--dry-run")
	require.Equal(t, ExitUsage, code, stderr)
	assert.Contains(t, stderr, "duplicate tier choice")
}

func TestFigmaCLIAppDesignRoundTripPreservesJSONContract(t *testing.T) {
	dir, native := t.TempDir(), t.TempDir()
	require.NoError(t, os.CopyFS(dir, os.DirFS("../../app-design")))
	code, stdout, stderr := run("--root", dir, "build", "--platform", "web")
	require.Equal(t, ExitOK, code, stdout+stderr)
	contract := filepath.Join(dir, "dist", "chrome.tokens.json")
	before, err := os.ReadFile(contract)
	require.NoError(t, err)
	code, stdout, stderr = run("--root", dir, "export", "figma", "--out", native)
	require.Equal(t, ExitOK, code, stdout+stderr)
	code, stdout, stderr = run("--root", dir, "import", "figma", native, "--dry-run", "--json")
	require.Equal(t, ExitOK, code, stdout+stderr)
	var preview struct {
		PlanVersion string
		Mappings    []importer.FigmaValueMapping
		Sources     map[string]string
	}
	require.NoError(t, json.Unmarshal([]byte(stdout), &preview))
	assert.NotEmpty(t, preview.Mappings)
	assert.Empty(t, preview.Sources, "unchanged Figma values preserve authored source files")
	code, stdout, stderr = run("--root", dir, "import", "figma", native, "--plan-version", preview.PlanVersion)
	require.Equal(t, ExitOK, code, stdout+stderr)
	code, stdout, stderr = run("--root", dir, "build", "--platform", "web")
	require.Equal(t, ExitOK, code, stdout+stderr)
	after, err := os.ReadFile(contract)
	require.NoError(t, err)
	assert.Equal(t, before, after, "the complete emitted JSON contract is preserved")
}

func TestFigmaCLIImportsVersionedPluginPullWithFileScopedIdentity(t *testing.T) {
	dir, _ := figmaCLIProject(t)
	file := filepath.Join(t.TempDir(), "uijig-figma.json")
	source := `{"format":"uijig.figma","version":1,"fileKey":"selectedFile","fileName":"Test","collections":[{"id":"c1","name":"Tokens","defaultModeId":"m1","isExtension":false,"modes":[{"id":"m1","name":"Value"}]}],"variables":[{"id":"v1","collectionId":"c1","name":"original","type":"FLOAT","description":"tier: primitive","scopes":[],"codeSyntax":{},"hiddenFromPublishing":true,"valuesByMode":{"m1":2}}],"effectStyles":[],"textStyles":[]}`
	require.NoError(t, os.WriteFile(file, []byte(source), 0644))
	code, out, stderr := run("--root", dir, "import", "figma", file, "--dry-run", "--json")
	require.Equal(t, ExitOK, code, stderr)
	var report struct {
		PlanVersion string
		Sources     map[string]string
	}
	require.NoError(t, json.Unmarshal([]byte(out), &report))
	require.NotEmpty(t, report.PlanVersion)
	require.Contains(t, report.Sources, "figma.lock.json")
	require.Contains(t, report.Sources["figma.lock.json"], "selectedFile")
	code, _, stderr = run("--root", dir, "import", "figma", file, "--dry-run", "--file-key", "differentFile")
	require.NotEqual(t, ExitOK, code, stderr)
	require.Contains(t, stderr, "file key")
	code, _, stderr = run("--root", dir, "import", "figma", file, "--force", "--plan-version", report.PlanVersion)
	require.Equal(t, ExitOK, code, stderr)
	lock, err := os.ReadFile(filepath.Join(dir, "figma.lock.json"))
	require.NoError(t, err)
	identities, err := importer.ReadFigmaIdentities(lock, "selectedFile")
	require.NoError(t, err)
	require.NotEmpty(t, identities)
}

func TestFigmaCLIProvesPluginStylesAndSealsTheirNativeIdentities(t *testing.T) {
	dir, _ := figmaCLIProject(t)
	styleFile := filepath.Join(dir, "ds/tokens/styles.tokens.json")
	authored := `{"shadow":{"$type":"shadow","$value":[{"color":{"colorSpace":"oklch","components":[0,0,0],"alpha":0.12},"offsetX":{"value":0,"unit":"px"},"offsetY":{"value":0.5,"unit":"px"},"blur":{"value":1,"unit":"px"},"spread":{"value":0,"unit":"px"}}],"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}},"heading":{"$type":"typography","$value":{"fontFamily":["Georgia","serif"],"fontWeight":700,"fontSize":{"value":2,"unit":"rem"},"letterSpacing":{"value":0,"unit":"px"},"lineHeight":1.2},"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`
	data, err := format.File("styles.tokens.json", []byte(authored))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(styleFile, data, 0644))
	file := filepath.Join(t.TempDir(), "uijig-figma.json")
	source := `{"format":"uijig.figma","version":1,"fileKey":"selectedFile","fileName":"Test","collections":[{"id":"c1","name":"Tokens","defaultModeId":"m1","isExtension":false,"modes":[{"id":"m1","name":"Value"}]}],"variables":[{"id":"v1","collectionId":"c1","name":"original","type":"FLOAT","description":"tier: primitive","scopes":[],"codeSyntax":{},"hiddenFromPublishing":true,"valuesByMode":{"m1":1}}],"effectStyles":[{"id":"effect-a","name":"shadow","type":"EFFECT","description":"","boundVariables":{},"effects":[{"type":"DROP_SHADOW","visible":true,"radius":1,"boundVariables":{},"color":{"r":0,"g":0,"b":0,"a":0.119999997},"offset":{"x":0,"y":0.5},"spread":0,"blendMode":"NORMAL","showShadowBehindNode":true}]}],"textStyles":[{"id":"text-a","name":"heading","type":"TEXT","description":"","boundVariables":{},"fontName":{"family":"Georgia","style":"Bold"},"fontSize":32,"letterSpacing":{"unit":"PIXELS","value":0},"lineHeight":{"unit":"PERCENT","value":120}}]}`
	require.NoError(t, os.WriteFile(file, []byte(source), 0644))
	code, out, stderr := run("--root", dir, "import", "figma", file, "--dry-run", "--json")
	require.Equal(t, ExitOK, code, stderr)
	var report struct {
		PlanVersion string
		StyleProof  struct{ Effects, Text, Unobserved int }
		Sources     map[string]string
	}
	require.NoError(t, json.Unmarshal([]byte(out), &report))
	assert.Equal(t, 1, report.StyleProof.Effects)
	assert.Equal(t, 1, report.StyleProof.Text)
	assert.Zero(t, report.StyleProof.Unobserved)
	assert.NotContains(t, report.Sources, "ds/tokens/styles.tokens.json")
	// Merely changing a native style identity invalidates the previously
	// approved plan, even if the visual properties have not changed.
	require.NoError(t, os.WriteFile(file, []byte(strings.Replace(source, "effect-a", "effect-b", 1)), 0644))
	code, _, stderr = run("--root", dir, "import", "figma", file, "--force", "--plan-version", report.PlanVersion)
	require.NotEqual(t, ExitOK, code, stderr)
	assert.Contains(t, stderr, "plan version")
	require.NoError(t, os.WriteFile(file, []byte(strings.Replace(source, `"radius":1`, `"radius":3`, 1)), 0644))
	code, _, stderr = run("--root", dir, "import", "figma", file, "--dry-run", "--json")
	require.NotEqual(t, ExitOK, code, stderr)
	assert.Contains(t, stderr, "shadow")
	assert.Contains(t, stderr, "radius")
	stillAuthored, err := os.ReadFile(styleFile)
	require.NoError(t, err)
	require.Equal(t, data, stillAuthored)
}
