// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSketchSwatchesAreDeterministicAcrossAppDesignModes(t *testing.T) {
	p := loadFS(t, os.DirFS(appDesignDir))
	platform := config.Platform{Name: "design", Options: map[string]any{"sketch": map[string]any{"projectID": "uijig.app-design"}}, Out: map[string]string{"sketch": "output"}}
	files, err := Sketch(p, platform)
	require.NoError(t, err)
	again, err := Sketch(p, platform)
	require.NoError(t, err)
	assert.Equal(t, files, again)
	var modeIDs []string
	var first map[string]string
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if !strings.HasSuffix(name, ".sketch") {
			continue
		}
		archive := sketchTestArchive(t, files[name])
		doc := archive["document.json"].(map[string]any)
		modeIDs = append(modeIDs, doc["do_objectID"].(string))
		swatches := sketchTestSwatches(t, doc)
		assert.NotEmpty(t, swatches)
		for _, token := range p.Tokens.Tokens {
			if token.Type == "color" && token.Tier != "primitive" && !token.Retired {
				require.Contains(t, swatches, strings.Join(token.Path, "/"))
			}
		}
		if first == nil {
			first = swatches
		} else {
			assert.Equal(t, first, swatches)
		}
	}
	require.Len(t, modeIDs, 2)
	assert.NotEqual(t, modeIDs[0], modeIDs[1])
	require.Contains(t, files, "output/manifest.json")
	for name, data := range files {
		golden := filepath.Join("testdata", "sketch-app-design", filepath.Base(name))
		if *update {
			require.NoError(t, os.MkdirAll(filepath.Dir(golden), 0755))
			require.NoError(t, os.WriteFile(golden, data, 0644))
		}
		expected, err := os.ReadFile(golden)
		require.NoError(t, err, "run go test ./internal/emit -run TestSketchSwatchesAreDeterministic -update")
		assert.Equal(t, expected, data, name)
	}
}

func TestSketchSwatchesResolveModesAndRespectPrimitiveSelection(t *testing.T) {
	p := loadFS(t, project.MemFS{
		"airframe.yaml":        "version: 1\ncontent: ds\nmodes:\n  appearance: {values: [light,dark], base: light, web: {attr: data-theme}}\n  density: {values: [standard,touch], base: standard, web: {attr: data-density}}\n",
		"ds/color.tokens.json": `{"ink":{"$type":"color","$value":{"colorSpace":"srgb","components":[0,0,0]},"$extensions":{"com.c65llc.airframe":{"tier":"primitive","modes":{"appearance:dark":{"colorSpace":"srgb","components":[1,1,1]}}}}},"surface":{"$type":"color","$value":"{ink}","$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}},"gap":{"$type":"number","$value":4,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`,
	})
	options := map[string]any{"projectID": "sample", "axes": []any{"appearance", "density"}, "primitives": true}
	files, err := Sketch(p, config.Platform{Options: map[string]any{"sketch": options}, Out: map[string]string{"sketch": "output"}})
	require.NoError(t, err)
	require.Len(t, files, 5)
	light := sketchTestArchive(t, files["output/library-appearance=light+density=standard.sketch"])
	dark := sketchTestArchive(t, files["output/library-appearance=dark+density=standard.sketch"])
	lightSwatches := light["document.json"].(map[string]any)["sharedSwatches"].(map[string]any)["objects"].([]any)
	darkSwatches := dark["document.json"].(map[string]any)["sharedSwatches"].(map[string]any)["objects"].([]any)
	require.Len(t, lightSwatches, 2)
	require.Len(t, darkSwatches, 2)
	for index, item := range lightSwatches {
		before := item.(map[string]any)
		after := darkSwatches[index].(map[string]any)
		assert.Equal(t, before["do_objectID"], after["do_objectID"])
		assert.InDelta(t, 0, before["value"].(map[string]any)["red"], 0.000001)
		assert.InDelta(t, 1, after["value"].(map[string]any)["red"], 0.000001)
	}
	assert.Contains(t, string(files["output/manifest.json"]), "gap")
	delete(options, "primitives")
	files, err = Sketch(p, config.Platform{Options: map[string]any{"sketch": options}, Out: map[string]string{"sketch": "output"}})
	require.NoError(t, err)
	doc := sketchTestArchive(t, files["output/library-appearance=light+density=standard.sketch"])["document.json"].(map[string]any)
	assert.NotContains(t, sketchTestSwatches(t, doc), "ink")
	assert.Contains(t, sketchTestSwatches(t, doc), "surface")
}

func sketchTestArchive(t *testing.T, data []byte) map[string]any {
	t.Helper()
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	require.NoError(t, err)
	entries := map[string]any{}
	for _, f := range archive.File {
		assert.Equal(t, zip.Deflate, f.Method)
		assert.Equal(t, time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC), f.Modified.UTC())
		assert.Equal(t, os.FileMode(0644), f.Mode().Perm())
		require.NotContains(t, entries, f.Name)
		reader, err := f.Open()
		require.NoError(t, err)
		encoded, err := io.ReadAll(reader)
		require.NoError(t, reader.Close())
		require.NoError(t, err)
		var object any
		require.NoError(t, json.Unmarshal(encoded, &object))
		entries[f.Name] = object
	}
	require.Len(t, entries, 4)
	doc := entries["document.json"].(map[string]any)
	ref := doc["pages"].([]any)[0].(map[string]any)["_ref"].(string)
	require.Contains(t, entries, ref+".json")
	return entries
}

func sketchTestSwatches(t *testing.T, doc map[string]any) map[string]string {
	t.Helper()
	objects := doc["sharedSwatches"].(map[string]any)["objects"].([]any)
	byName := map[string]string{}
	for _, item := range objects {
		object := item.(map[string]any)
		name := object["name"].(string)
		require.NotContains(t, byName, name)
		byName[name] = object["do_objectID"].(string)
	}
	return byName
}

func TestSketchSharedStylesPreserveResolvedPartsAndSwatchBindings(t *testing.T) {
	p := loadFS(t, os.DirFS("testdata/sketch-styles"))
	files, err := Sketch(p, config.Platform{Options: map[string]any{"sketch": map[string]any{"projectID": "sample"}}})
	require.NoError(t, err)
	archive := sketchTestArchive(t, files["ds/generated/sketch/library-base.sketch"])
	doc := archive["document.json"].(map[string]any)
	swatchID := sketchTestSwatches(t, doc)["ink"]
	text := doc["layerTextStyles"].(map[string]any)["objects"].([]any)
	require.Len(t, text, 1)
	style := text[0].(map[string]any)["value"].(map[string]any)["textStyle"].(map[string]any)["encodedAttributes"].(map[string]any)
	font := style["MSAttributedStringFontAttribute"].(map[string]any)["attributes"].(map[string]any)
	assert.Equal(t, "Helvetica", font["name"])
	assert.Equal(t, float64(16), font["size"])
	assert.Equal(t, map[string]any{"2003265652": float64(600)}, font["variation"])
	assert.Equal(t, float64(24), style["paragraphStyle"].(map[string]any)["minimumLineHeight"])
	assert.Equal(t, float64(1), style["kerning"])
	layer := doc["layerStyles"].(map[string]any)["objects"].([]any)
	require.Len(t, layer, 2)
	lift := layer[0].(map[string]any)["value"].(map[string]any)
	outline := layer[1].(map[string]any)["value"].(map[string]any)
	shadows := lift["shadows"].([]any)
	inner := lift["innerShadows"].([]any)
	require.Len(t, shadows, 1)
	require.Len(t, inner, 1)
	assert.Equal(t, "innerShadow", inner[0].(map[string]any)["_class"])
	assert.Equal(t, swatchID, shadows[0].(map[string]any)["color"].(map[string]any)["swatchID"])
	border := outline["borders"].([]any)[0].(map[string]any)
	assert.Equal(t, float64(2), border["thickness"])
	assert.Equal(t, swatchID, border["color"].(map[string]any)["swatchID"])
	assert.Equal(t, []any{float64(6), float64(4)}, outline["borderOptions"].(map[string]any)["dashPattern"])
}

func TestSketchStableUUIDMatchesPortableReference(t *testing.T) {
	id := sketchIdentity{namespace: sketchUUIDv5(sketchRootNamespace, "uijig-sketch-format-probe")}
	assert.Equal(t, "86985EF4-7FB6-5785-9D04-4A4EDD7F9EE4", id.object("swatch", "accent"))
	assert.NotEqual(t, id.object("swatch", "accent"), id.object("layer-style", "accent"))
}

func TestSketchReportsUnsupportedBorderRepresentationsAndGamutMapping(t *testing.T) {
	p := loadFS(t, project.MemFS{
		"airframe.yaml": "version: 1\ncontent: ds\n",
		"ds/styles.tokens.json": `{"ink":{"$type":"color","$value":{"colorSpace":"oklch","components":[0.6,0.4,180]},"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}},
		"solid":{"$type":"border","$value":{"color":"{ink}","width":{"value":1,"unit":"px"},"style":"solid"},"$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}},
		"dotted":{"$type":"border","$value":{"color":"{ink}","width":{"value":1,"unit":"px"},"style":"dotted"},"$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}},
		"double":{"$type":"border","$value":{"color":"{ink}","width":{"value":1,"unit":"px"},"style":"double"},"$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}},
		"zero":{"$type":"border","$value":{"color":"{ink}","width":{"value":0,"unit":"px"},"style":"solid"},"$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}},
		"text":{"$type":"typography","$value":{"fontFamily":["Helvetica","Arial"],"fontSize":{"value":12,"unit":"px"},"fontWeight":400,"letterSpacing":{"value":0,"unit":"px"},"lineHeight":1.5},"$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}}}`,
	})
	files, err := Sketch(p, config.Platform{Options: map[string]any{"sketch": map[string]any{"projectID": "sample"}}})
	require.NoError(t, err)
	manifest := string(files["ds/generated/sketch/manifest.json"])
	for _, note := range []string{"Dotted border", "no portable double border", "Non-positive width", "first font family", "mappedColors"} {
		assert.Contains(t, manifest, note)
	}
	archive := sketchTestArchive(t, files["ds/generated/sketch/library-base.sketch"])
	layers := archive["document.json"].(map[string]any)["layerStyles"].(map[string]any)["objects"].([]any)
	require.Len(t, layers, 4)
	for _, item := range layers {
		resource := item.(map[string]any)
		borders := resource["value"].(map[string]any)["borders"].([]any)
		if resource["name"] == "double" || resource["name"] == "zero" {
			assert.Empty(t, borders)
		} else {
			require.Len(t, borders, 1)
			assert.NotContains(t, borders[0].(map[string]any)["color"], "swatchID")
		}
	}
}

func TestSketchRejectsAnAmbiguousModeIdentity(t *testing.T) {
	p := loadFS(t, os.DirFS("testdata/sketch-styles"))
	p.Config.Axes = []config.Axis{{Name: "appearance", Values: []string{"light", "dark+extra:wide"}, Base: "light"}}
	files, err := Sketch(p, config.Platform{Options: map[string]any{"sketch": map[string]any{"projectID": "sample"}}})
	require.ErrorContains(t, err, "Sketch mode")
	assert.Nil(t, files)
}
