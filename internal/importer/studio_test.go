// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"encoding/json"
	"fmt"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"strings"
	"testing"
)

const studioExample = `{
 "core": {"space":{"unit":{"type":"spacing","value":"4px"}},"gray":{"100":{"type":"color","value":"#fff"},"900":{"type":"color","value":"#000"}}},
 "light": {"surface":{"type":"color","value":"{gray.100}"},"gap":{"type":"spacing","value":"{space.unit}","description":"The shared gap"}},
 "dark": {"surface":{"type":"color","value":"{gray.900}"}},
 "$metadata":{"tokenSetOrder":["core","light","dark"]},
 "$themes":[
 {"name":"light","group":"appearance","selectedTokenSets":{"core":"source","light":"enabled"}},
 {"name":"dark","group":"appearance","selectedTokenSets":{"core":"source","light":"enabled","dark":"enabled"}}
 ]}`

func TestStudioImportsLegacyReferencesAndThemes(t *testing.T) {
	got, err := ImportTokensStudio(project.MemFS{"tokens.json": studioExample}, "tokens.json", nil, StudioOptions{})
	require.NoError(t, err)
	assert.Equal(t, 5, got.Tokens)
	assert.Equal(t, 2, got.Contexts)
	assert.Equal(t, 10, got.Comparisons)
	fsys := project.MemFS{}
	for name, data := range got.Files {
		fsys[name] = string(data)
	}
	p, ds, err := project.Load(fsys)
	require.NoError(t, err)
	require.Empty(t, ds)
	require.NotNil(t, p)
	assert.Equal(t, "gray-100", p.Tokens.Tokens["surface"].Default.Alias)
	assert.Equal(t, "The shared gap", p.Tokens.Tokens["gap"].Description)
	value, err := p.Tokens.Resolve("surface", config.Context{"appearance": "dark"})
	require.NoError(t, err)
	base, err := p.Tokens.Resolve("gray-900", nil)
	require.NoError(t, err)
	assert.Equal(t, base.Lit, value.Lit)
	assert.NotEmpty(t, got.Inferences)
}

func TestStudioHonorsMetadataOrderAndRejectsUnsupportedValues(t *testing.T) {
	data := `{"first":{"gap":{"$type":"dimension","$value":"2px"}},"last":{"gap":{"$type":"dimension","$value":"8px"}},"$metadata":{"tokenSetOrder":["last","first"]}}`
	got, err := ImportTokensStudio(project.MemFS{"tokens.json": data}, "tokens.json", nil, StudioOptions{})
	require.NoError(t, err)
	var doc map[string]any
	require.NoError(t, json.Unmarshal(got.Files["design-system/tokens/imported.tokens.json"], &doc))
	assert.Equal(t, map[string]any{"unit": "px", "value": float64(2)}, doc["gap"].(map[string]any)["$value"])
	for _, bad := range []string{
		`{"global":{"image":{"type":"asset","value":"url(x)"}}}`,
		`{"global":{"gap":{"type":"spacing","value":"4px 8px"}}}`,
		`{"global":{"gap":{"type":"spacing","value":"{missing}"}}}`,
		`{"global":{"Gap":{"type":"number","value":1}}}`,
	} {
		got, err := ImportTokensStudio(project.MemFS{"tokens.json": bad}, "tokens.json", nil, StudioOptions{})
		require.Error(t, err, bad)
		assert.Empty(t, got.Files)
	}
}

func TestStudioReadsMultifileAndPenpotNumericStrings(t *testing.T) {
	got, err := ImportTokensStudio(project.MemFS{
		"input/global.json":    `{"gap":{"$type":"dimension","$value":"4"},"opacity":{"$type":"opacity","$value":"50%"}}`,
		"input/$metadata.json": `{"tokenSetOrder":["global"]}`,
	}, "input", nil, StudioOptions{})
	require.NoError(t, err)
	assert.Equal(t, 2, got.Tokens)
	cfg, ds := config.Load(got.Files[config.File])
	require.Empty(t, ds)
	set, ds := tokens.Parse(cfg, map[string][]byte{"design-system/tokens/imported.tokens.json": got.Files["design-system/tokens/imported.tokens.json"]})
	require.Empty(t, ds)
	assert.Equal(t, float64(0.5), set.Tokens["opacity"].Default.Lit)
}

func TestStudioRoundTripsExporterFormatsAndThemeAxes(t *testing.T) {
	source := project.MemFS{
		"airframe.yaml": "version: 1\ncontent: ds\nmodes:\n  appearance: {values: [light, dark], base: light}\n  density: {values: [standard, compact], base: standard}\n",
		"ds/a.tokens.json": `{
 "unit":{"$type":"dimension","$value":{"value":4,"unit":"px"},"$extensions":{"com.c65llc.airframe":{"tier":"primitive","modes":{"density:compact":{"value":2,"unit":"px"}}}}},
 "gap":{"$type":"dimension","$value":"{unit}","$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}},
 "weight":{"$type":"fontWeight","$value":400,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}
 }`,
	}
	p, ds, err := project.Load(source)
	require.NoError(t, err)
	require.Empty(t, ds)
	for _, single := range []bool{false, true} {
		platform := config.Platform{Name: "studio", Emit: []string{"tokens-studio"}, Out: map[string]string{"tokens-studio": "export"}, Options: map[string]any{}}
		input := "export"
		if single {
			platform.Options["singleFile"] = true
			platform.Out["tokens-studio"] = "export.json"
			input = "export.json"
		}
		files, err := emit.TokensStudio(p, platform)
		require.NoError(t, err)
		exported := project.MemFS{}
		for name, data := range files {
			exported[name] = string(data)
		}
		got, err := ImportTokensStudio(exported, input, []byte(source["airframe.yaml"]), StudioOptions{})
		require.NoError(t, err)
		assert.Equal(t, 4, got.Contexts)
		assert.Equal(t, 12, got.Comparisons)
		imported := project.MemFS{"airframe.yaml": source["airframe.yaml"]}
		for name, data := range got.Files {
			imported[name] = string(data)
		}
		after, ds, err := project.Load(imported)
		require.NoError(t, err)
		require.Empty(t, ds)
		for _, ctx := range p.Config.Contexts([]string{"appearance", "density"}) {
			for _, name := range p.Tokens.Order {
				before, err := p.Tokens.Resolve(name, ctx)
				require.NoError(t, err)
				value, err := after.Tokens.Resolve(name, ctx)
				require.NoError(t, err)
				assert.Equal(t, before.Lit, value.Lit)
			}
		}
	}
}

func TestStudioRejectsInvalidThemesAndReferencesBeforePlanningWrites(t *testing.T) {
	for _, data := range []string{
		`{"g":{"x":{"type":"number","value":1}},"$metadata":{"tokenSetOrder":["missing"]}}`,
		`{"g":{"x":{"type":"number","value":1}},"$themes":[{"name":"light","group":"appearance","selectedTokenSets":{"missing":"enabled"}}]}`,
		`{"g":{"x":{"type":"number","value":1}},"$themes":[{"name":"light","group":"appearance","selectedTokenSets":{"g":"invalid"}}]}`,
		`{"g":{"a":{"type":"number","value":"{b}"},"b":{"type":"number","value":"{a}"}}}`,
		`{"g":{"a":{"type":"number","value":1},"b":{"type":"color","value":"{a}"}}}`,
		`{"g":{"x":{"type":"number","value":1}},"other":{"y":{"type":"number","value":2}},"$themes":[{"name":"light","selectedTokenSets":{"g":"enabled"}},{"name":"dark","selectedTokenSets":{"other":"enabled"}}]}`,
	} {
		got, err := ImportTokensStudio(project.MemFS{"tokens.json": data}, "tokens.json", nil, StudioOptions{})
		require.Error(t, err)
		assert.Empty(t, got.Files)
	}
	_, err := ImportTokensStudio(project.MemFS{"tokens.json": studioExample}, "tokens.json", nil, StudioOptions{Base: map[string]string{"appearance": "unknown"}})
	require.ErrorContains(t, err, "base is not a theme option")
	_, err = ImportTokensStudio(project.MemFS{"tokens.json": studioExample}, "tokens.json", []byte("version: 1\ncontent: ds\n"), StudioOptions{})
	require.ErrorContains(t, err, "matching mode axis")
	got, err := ImportTokensStudio(project.MemFS{"tokens.json": studioExample}, "tokens.json", nil, StudioOptions{Base: map[string]string{"appearance": "dark"}, Tiers: map[string]string{"gap": "primitive"}})
	require.NoError(t, err)
	cfg, ds := config.Load(got.Files["airframe.yaml"])
	require.Empty(t, ds)
	assert.Equal(t, "dark", cfg.Axes[0].Base)
	assert.NotContains(t, got.Inferences, "gap: inferred semantic")
}

func TestStudioImportsSupportedTypesAndCompositeValues(t *testing.T) {
	data := `{"global":{
 "unit":{"type":"dimension","value":"0.5rem"},
 "family":{"type":"fontFamilies","value":"Inter, system-ui"},
 "families":{"type":"fontFamily","value":["Inter","serif"]},
 "weight":{"type":"fontWeights","value":"400"},
 "bold":{"type":"fontWeight","value":"bold"},
 "opacity":{"type":"alpha","value":"25%"},
 "leading":{"type":"lineHeights","value":"150%"},
 "color":{"type":"color","value":"rgba(0,0,0,0.2)"},
 "object-color":{"type":"color","value":{"colorSpace":"srgb","components":[0,0,0]}},
 "time":{"type":"duration","value":"100ms"},
 "milliseconds":{"type":"duration","value":50},
 "curve":{"type":"cubicBezier","value":[0.2,0,0.8,1]},
 "stroke":{"type":"strokeStyle","value":"dashed"},
 "text":{"type":"typography","value":{"fontFamily":"{family}","fontSize":"{unit}","fontWeight":"{weight}","letterSpacing":0,"lineHeight":"150%"}},
 "border":{"type":"border","value":{"color":"{object-color}","width":"{unit}","style":"solid"}},
 "shadow":{"type":"boxShadow","value":[{"x":"0","y":"2px","blur":"4px","color":"#000","inset":"true"},{"offsetX":0,"offsetY":4,"blur":8,"spread":0,"color":"#000","type":"dropShadow"}]},
 "inner":{"type":"shadow","value":{"color":"#000","type":"innerShadow"}}
 }}`
	got, err := ImportTokensStudio(project.MemFS{"tokens.json": data}, "tokens.json", nil, StudioOptions{})
	require.NoError(t, err)
	assert.Equal(t, 17, got.Tokens)
	files := project.MemFS{}
	for name, data := range got.Files {
		files[name] = string(data)
	}
	p, ds, err := project.Load(files)
	require.NoError(t, err)
	require.Empty(t, ds)
	assert.Equal(t, float64(1.5), p.Tokens.Tokens["leading"].Default.Lit)
	assert.Equal(t, []string{"Inter", "system-ui"}, p.Tokens.Tokens["family"].Default.Lit)
	shadows := p.Tokens.Tokens["shadow"].Default.Lit.([]tokens.Shadow)
	require.Len(t, shadows, 2)
	assert.True(t, shadows[0].Inset)
	assert.False(t, shadows[1].Inset)
	text, err := p.Tokens.Resolve("text", nil)
	require.NoError(t, err)
	assert.Equal(t, float64(1.5), text.Lit.(tokens.Composite).Part("lineHeight").Lit)
}

func TestStudioReportsUnsupportedShapesAndTransforms(t *testing.T) {
	cases := []struct {
		typ   string
		value any
	}{
		{"color", "url(secret)"}, {"dimension", "4em"}, {"number", true}, {"number", "NaN"},
		{"fontFamily", 42}, {"fontWeight", false}, {"typography", "plain"},
		{"typography", map[string]any{"paragraphSpacing": 4}},
		{"typography", map[string]any{"fontFamily": "Inter"}},
		{"border", map[string]any{"color": "url(x)", "width": 1, "style": "solid"}},
		{"boxShadow", []any{}}, {"boxShadow", []any{false}},
		{"boxShadow", map[string]any{"unknown": 1}},
		{"boxShadow", map[string]any{"x": 0}},
		{"boxShadow", map[string]any{"color": "#000", "blur": "4em"}},
		{"boxShadow", map[string]any{"color": "#000", "inset": "maybe"}},
		{"boxShadow", map[string]any{"color": "#000", "inset": true, "type": "dropShadow"}},
		{"boxShadow", map[string]any{"color": "#000", "type": "other"}},
	}
	for _, tc := range cases {
		data, err := json.Marshal(map[string]any{"global": map[string]any{"token": map[string]any{"type": tc.typ, "value": tc.value}}})
		require.NoError(t, err)
		got, err := ImportTokensStudio(project.MemFS{"tokens.json": string(data)}, "tokens.json", nil, StudioOptions{})
		require.Error(t, err, "%s %v", tc.typ, tc.value)
		assert.Empty(t, got.Files)
	}
	data := `{"global":{"color":{"type":"color","value":"#000","$extensions":{"studio.tokens":{"modify":{"type":"lighten","value":0.2}}}}}}`
	_, err := ImportTokensStudio(project.MemFS{"tokens.json": data}, "tokens.json", nil, StudioOptions{})
	require.ErrorContains(t, err, "color modifiers")
}

func TestStudioRejectsInvalidDocumentsAndTierMaps(t *testing.T) {
	for _, data := range []string{
		`[]`, `null`, `{broken`, `{}`, `{"global":[]}`,
		`{"global":{"x":{"value":1,"$value":2,"type":"number"}}}`,
		`{"global":{"group":{"value":1,"type":"number"},"group.x":{"value":2,"type":"number"}}}`,
		`{"global":{"x":42}}`,
		`{"global":{"x":{"value":1,"type":"number"}},"$themes":"bad"}`,
		`{"global":{"x":{"value":1,"type":"number"}},"$metadata":{"tokenSetOrder":"bad"}}`,
		`{"global":{"x":{"value":1,"type":"number"}},"$metadata":{"tokenSetOrder":["global","global"]}}`,
		`{"global":{"x":{"value":1,"type":"number"}},"$themes":[{"name":"light","selectedTokenSets":{}}]}`,
		`{"global":{"x":{"value":1,"type":"number"}},"$themes":[{"name":"light","selectedTokenSets":{"global":"enabled"}},{"name":"light","selectedTokenSets":{"global":"enabled"}}]}`,
	} {
		got, err := ImportTokensStudio(project.MemFS{"tokens.json": data}, "tokens.json", nil, StudioOptions{})
		require.Error(t, err, data)
		assert.Empty(t, got.Files)
	}
	for _, tiers := range []map[string]string{{"[": "primitive"}, {"gap": "component"}, {"*": "primitive", "gap": "semantic"}} {
		_, err := ImportTokensStudio(project.MemFS{"tokens.json": studioExample}, "tokens.json", nil, StudioOptions{Tiers: tiers})
		require.Error(t, err)
	}
	for _, input := range []string{"../tokens.json", "missing.json"} {
		_, err := ImportTokensStudio(project.MemFS{}, input, nil, StudioOptions{})
		require.Error(t, err)
	}
	_, err := ImportTokensStudio(project.MemFS{"tokens.json": studioExample}, "tokens.json", []byte("version: invalid\n"), StudioOptions{})
	require.Error(t, err)
}

func TestStudioBoundsContextsAndValidatesExistingConfiguration(t *testing.T) {
	themes := []map[string]any{}
	for i := range 13 {
		for _, name := range []string{"base", "alternate"} {
			themes = append(themes, map[string]any{"name": name, "group": fmt.Sprintf("axis%d", i), "selectedTokenSets": map[string]string{"global": "enabled"}})
		}
	}
	data, err := json.Marshal(map[string]any{"global": map[string]any{"x": map[string]any{"type": "number", "value": 1}}, "$themes": themes})
	require.NoError(t, err)
	_, err = ImportTokensStudio(project.MemFS{"tokens.json": string(data)}, "tokens.json", nil, StudioOptions{})
	require.ErrorContains(t, err, "4096")
	for _, cfg := range []string{
		"version: 1\ncontent: ds\nmodes:\n  appearance: {values: [light, sepia], base: light}\n",
		"version: 1\ncontent: ds\nextends: {name: shared, repo: 'https://example.com/base.git', commit: 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa'}\n",
	} {
		_, err = ImportTokensStudio(project.MemFS{"tokens.json": studioExample}, "tokens.json", []byte(cfg), StudioOptions{})
		require.Error(t, err)
	}
	cfg := "version: 1\ncontent: ds\nmodes:\n  appearance: {values: [light, dark], base: light}\n"
	_, err = ImportTokensStudio(project.MemFS{"tokens.json": studioExample}, "tokens.json", []byte(cfg), StudioOptions{Base: map[string]string{"appearance": "dark"}})
	require.ErrorContains(t, err, "disagrees")
	typeChange := `{"light":{"x":{"type":"number","value":1}},"dark":{"x":{"type":"color","value":"#000"}},"$themes":[{"name":"light","selectedTokenSets":{"light":"enabled"}},{"name":"dark","selectedTokenSets":{"dark":"enabled"}}]}`
	_, err = ImportTokensStudio(project.MemFS{"tokens.json": typeChange}, "tokens.json", nil, StudioOptions{})
	require.ErrorContains(t, err, "type differs")
}

func TestStudioReadsInheritedTypesAndRejectsBrokenFolderFiles(t *testing.T) {
	data := `{"$schema":"https://example.com/schema","global":{"$type":"number","description":"group","group":{"x":{"$value":1}}}}`
	got, err := ImportTokensStudio(project.MemFS{"tokens.json": data}, "tokens.json", nil, StudioOptions{})
	require.NoError(t, err)
	assert.Equal(t, 1, got.Tokens)
	for _, files := range []project.MemFS{
		{"input/$themes.json": "not-json", "input/global.json": `{"x":{"type":"number","value":1}}`},
		{"input/global.json": "[]"},
		{"input/global.json": "null"},
		{"input/global.json": "{bad"},
		{"input/$metadata.json": `{"tokenSetOrder":42}`},
		{"input/global.json": strings.Repeat(" ", 16<<20) + "{}"},
	} {
		_, err := ImportTokensStudio(files, "input", nil, StudioOptions{})
		require.Error(t, err)
	}
	got, err = ImportTokensStudio(project.MemFS{"input/README.txt": "ignored", "input/global.json": `{"x":{"type":"number","value":1}}`}, "input", nil, StudioOptions{})
	require.NoError(t, err)
	assert.Equal(t, 1, got.Tokens)
}

// Penpot 2.20.0 exported both literal family lists and whole-family aliases
// as arrays during the app-design token round trip. The singleton reference
// must have the same semantics as the original scalar Tokens Studio alias.
func TestStudioImportsPenpotWholeFontFamilyReferences(t *testing.T) {
	data := `{"primitive":{"font":{"system-ui":{"$type":"fontFamilies","$value":["-apple-system","BlinkMacSystemFont","Segoe UI Variable Text","Segoe UI","system-ui","Ubuntu","Cantarell","Helvetica Neue","Arial","sans-serif"]}}},"semantic":{"font-ui":{"$type":"fontFamilies","$value":["{font.system-ui}"]},"text":{"$type":"typography","$value":{"fontFamily":["{font.system-ui}"],"fontSize":"14px","fontWeight":400,"letterSpacing":"0px","lineHeight":1.5}}}}`
	result, err := ImportTokensStudio(project.MemFS{"tokens.json": data}, "tokens.json", nil, StudioOptions{})
	require.NoError(t, err)
	fsys := project.MemFS{}
	for name, data := range result.Files {
		fsys[name] = string(data)
	}
	p, diagnostics, err := project.Load(fsys)
	require.NoError(t, err)
	require.Empty(t, diagnostics)
	primitive, err := p.Tokens.Resolve("font-system-ui", nil)
	require.NoError(t, err)
	alias, err := p.Tokens.Resolve("font-ui", nil)
	require.NoError(t, err)
	assert.Equal(t, primitive.Lit, alias.Lit)
	assert.Equal(t, "font-system-ui", p.Tokens.Tokens["font-ui"].Default.Alias)
	typography, err := p.Tokens.Resolve("text", nil)
	require.NoError(t, err)
	assert.Equal(t, primitive.Lit, typography.Lit.(tokens.Composite).Part("fontFamily").Lit)
}

func TestStudioRejectsUnresolvedOrMixedFontFamilyReferences(t *testing.T) {
	for _, value := range []string{`["{missing}"]`, `["{base}","serif"]`, `["Inter","{base}"]`} {
		data := `{"global":{"base":{"$type":"fontFamily","$value":["Inter","serif"]},"family":{"$type":"fontFamily","$value":` + value + `}}}`
		result, err := ImportTokensStudio(project.MemFS{"tokens.json": data}, "tokens.json", nil, StudioOptions{})
		require.Error(t, err, value)
		assert.Contains(t, err.Error(), "family")
		assert.Empty(t, result.Files)
	}
}
