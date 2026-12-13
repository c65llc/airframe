// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"errors"
	"fmt"
	"math"
	"os"
	"testing"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func figmaProjectionProject(t *testing.T) *project.Project {
	t.Helper()
	p, ds, err := project.Load(project.MemFS{
		"airframe.yaml": `version: 1
content: ds
modes:
  appearance: {values: [light, dark], base: light, binding: runtime}
platforms:
  web: {emit: [css]}
`,
		"ds/tokens/primitive.tokens.json": `{
 "base":{"$type":"number","$value":1.5,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}},
 "alias":{"$type":"number","$value":"{base}","$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}},
 "wide":{"$type":"color","$value":{"colorSpace":"oklch","components":[0.65,0.3,30]},"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}},
 "derived":{"$type":"color","$value":{"colorSpace":"oklch","from":"{wide}","components":["l","c","h"],"alpha":0.5},"$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}},
 "family":{"$type":"fontFamily","$value":["system-ui","Inter","sans-serif"],"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}},
 "gap":{"$type":"dimension","$value":{"value":1.5,"unit":"rem"},"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}},
 "delay":{"$type":"duration","$value":{"value":250,"unit":"ms"},"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}},
 "variant":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive","modes":{"appearance:dark":2}}}}
}`,
	})
	require.NoError(t, err)
	require.Empty(t, ds)
	return p
}
func TestFigmaProjectionPreservesAuthoredValuesThroughActualExporter(t *testing.T) {
	p := figmaProjectionProject(t)
	baseline, err := projectFigmaValues(p, config.Platform{Name: "figma", Options: map[string]any{"fonts": map[string]any{"family": "Roboto"}}})
	require.NoError(t, err)
	require.Len(t, baseline.records, 9)
	records, err := reconcileFigmaProjection(baseline, baseline.records)
	require.NoError(t, err)
	for _, record := range records {
		assert.True(t, record.IsValueUnchanged, record.Token)
		switch record.Token {
		case "family":
			assert.Equal(t, []string{"Roboto"}, record.Value.Lit)
		case "gap":
			assert.Equal(t, tokens.Dim{V: 1.5, Unit: "rem"}, record.Value.Lit)
		case "derived":
			assert.Empty(t, record.Value.Alias)
			assert.NotNil(t, record.Value.Lit)
		case "wide":
			assert.Greater(t, math.Abs(0.3-record.Value.Lit.(color.OKLCH).C), 0.01)
		}
	}
	assert.NotNil(t, p.Tokens.Tokens["derived"].Default.Derive)
	assert.Equal(t, 0.3, p.Tokens.Tokens["wide"].Default.Lit.(color.OKLCH).C)
	assert.Equal(t, []string{"system-ui", "Inter", "sans-serif"}, p.Tokens.Tokens["family"].Default.Lit)
}
func TestFigmaProjectionRespectsFilteredAliasAndChangedEdges(t *testing.T) {
	p := figmaProjectionProject(t)
	for _, filtered := range []bool{false, true} {
		platform := config.Platform{Name: "figma"}
		if filtered {
			platform.Tokens.Exclude = []string{"base"}
		}
		baseline, err := projectFigmaValues(p, platform)
		require.NoError(t, err)
		for _, record := range baseline.records {
			if record.Token != "alias" {
				continue
			}
			same, err := reconcileFigmaProjection(baseline, []figmaNormalizedRecord{record})
			require.NoError(t, err)
			assert.True(t, same[0].IsValueUnchanged)
			assert.Equal(t, "base", p.Tokens.Tokens["alias"].Default.Alias)
			changed := record
			value := *record.Value
			changed.Value = &value
			if filtered {
				changed.Alias = "base"
				changed.Value.Alias = "base"
				changed.Value.Lit = nil
			} else {
				changed.Alias = ""
				changed.Value.Alias = ""
				changed.Value.Lit = float64(1.5)
			}
			result, err := reconcileFigmaProjection(baseline, []figmaNormalizedRecord{changed})
			require.NoError(t, err)
			assert.False(t, result[0].IsValueUnchanged)
		}
	}
}
func TestFigmaProjectionComparesEveryCompatibleContext(t *testing.T) {
	makeRecord := func(context config.ModeKey, value float64) figmaNormalizedRecord {
		return figmaNormalizedRecord{figmaMappedVariable: figmaMappedVariable{Token: "x", Context: context}, Type: "number", Value: &tokens.Value{Lit: value}}
	}
	baseline := &figmaProjection{remBase: 16, records: []figmaNormalizedRecord{makeRecord("appearance:light", 1), makeRecord("appearance:dark", 2)}}
	for _, test := range []struct {
		context   config.ModeKey
		value     float64
		unchanged bool
	}{{"", 1, false}, {"appearance:light", 1, true}, {"appearance:dark", 1, false}, {"appearance:light+density:touch", 1, true}, {"appearance:sepia", 1, false}} {
		records, err := reconcileFigmaProjection(baseline, []figmaNormalizedRecord{makeRecord(test.context, test.value)})
		require.NoError(t, err)
		assert.Equal(t, test.unchanged, records[0].IsValueUnchanged, test.context)
	}
	fresh := makeRecord("", 1)
	fresh.Token = "new"
	records, err := reconcileFigmaProjection(baseline, []figmaNormalizedRecord{fresh})
	require.NoError(t, err)
	assert.False(t, records[0].IsValueUnchanged)
}
func TestFigmaProjectionLiteralPrecision(t *testing.T) {
	for _, test := range []struct {
		name, typ        string
		expected, actual any
		unchanged        bool
	}{
		{"dimension units", "dimension", tokens.Dim{V: 1, Unit: "rem"}, tokens.Dim{V: 16, Unit: "px"}, true},
		{"unverified negative duration quantization", "duration", tokens.Duration{V: -123.456789, Unit: "ms"}, tokens.Duration{V: -123, Unit: "ms"}, false},
		{"native duration milliseconds", "duration", tokens.Duration{V: 123.456789, Unit: "ms"}, tokens.Duration{V: 123, Unit: "ms"}, true},
		{"native duration seconds", "duration", tokens.Duration{V: 0.123456789, Unit: "s"}, tokens.Duration{V: 123, Unit: "ms"}, true},
		{"native duration rounds up", "duration", tokens.Duration{V: 123.75, Unit: "ms"}, tokens.Duration{V: 124, Unit: "ms"}, true},
		{"native duration half", "duration", tokens.Duration{V: 0.5, Unit: "ms"}, tokens.Duration{V: 1, Unit: "ms"}, true},
		{"native duration seconds rounds up", "duration", tokens.Duration{V: 1.9999, Unit: "s"}, tokens.Duration{V: 2000, Unit: "ms"}, true},
		{"native duration designer edit", "duration", tokens.Duration{V: 123.456789, Unit: "ms"}, tokens.Duration{V: 124, Unit: "ms"}, false},
		{"duration units", "duration", tokens.Duration{V: 500, Unit: "ms"}, tokens.Duration{V: 0.5, Unit: "s"}, true},
		{"duration does not assume number storage", "duration", tokens.Duration{V: 1.23456789, Unit: "s"}, tokens.Duration{V: float64(float32(1.23456789)), Unit: "s"}, false},
		{"native fractional number", "number", float64(1.23456789), float64(1.2345678806304932), true},
		{"float32", "number", float64(10000000.1234), float64(float32(10000000.1234)), true},
		{"large meaningful edit", "number", float64(10000000.1234), float64(10000001), false},
		{"float32 overflow must not match", "number", float64(1e40), float64(1e39), false},
		{"green edit", "color", color.FromSRGB(0.3, 0.4, 0.5, 1), color.FromSRGB(0.3, 0.41, 0.5, 1), false},
		{"blue edit", "color", color.FromSRGB(0.3, 0.4, 0.5, 1), color.FromSRGB(0.3, 0.4, 0.51, 1), false},
		{"tiny meaningful edit", "number", float64(0), float64(1e-10), false},
		{"arithmetic noise", "number", float64(0.1), math.Nextafter(0.1, 1), true},
		{"family edit", "fontFamily", []string{"Inter"}, []string{"Roboto"}, false},
		{"color hex tolerance", "color", color.FromSRGB(0.3, 0.4, 0.5, 1), color.FromSRGB(0.301, 0.4, 0.5, 1), true},
		{"color edit", "color", color.FromSRGB(0.3, 0.4, 0.5, 1), color.FromSRGB(0.31, 0.4, 0.5, 1), false},
		{"alpha tolerance", "color", color.FromSRGB(0.3, 0.4, 0.5, 1), color.FromSRGB(0.3, 0.4, 0.5, 0.9995), true},
		{"alpha edit", "color", color.FromSRGB(0.3, 0.4, 0.5, 1), color.FromSRGB(0.3, 0.4, 0.5, 0.99), false},
	} {
		t.Run(test.name, func(t *testing.T) {
			expected := figmaNormalizedRecord{figmaMappedVariable: figmaMappedVariable{Token: "x"}, Type: test.typ, Value: &tokens.Value{Lit: test.expected}}
			actual := expected
			actual.Value = &tokens.Value{Lit: test.actual}
			records, err := reconcileFigmaProjection(&figmaProjection{remBase: 16, records: []figmaNormalizedRecord{expected}}, []figmaNormalizedRecord{actual})
			require.NoError(t, err)
			assert.Equal(t, test.unchanged, records[0].IsValueUnchanged)
		})
	}
}
func TestFigmaProjectionRejectsInvalidConfigurationAndOutputs(t *testing.T) {
	p := figmaProjectionProject(t)
	for _, options := range []map[string]any{{"remBase": map[string]any{"value": 20}}, {"remBase": "bad"}, {"remBase": "NaN"}, {"remBase": "Inf"}, {"remBase": float64(0)}, {"modeLimit": "0"}} {
		result, err := projectFigmaValues(p, config.Platform{Name: "figma", Options: options})
		require.Error(t, err)
		assert.Nil(t, result)
	}
	result, err := projectFigmaValues(nil, config.Platform{})
	require.Error(t, err)
	assert.Nil(t, result)
	for _, raw := range []string{`{`, `{"base":{"$type":"number","$value":1.5},"$extensions":{"com.figma.modeName":"unknown"}}`, `{"base":{"$type":"color","$value":{"colorSpace":"srgb","components":[1,0,0]}},"$extensions":{"com.figma.modeName":"Value"}}`} {
		result, err := readFigmaProjection(p, 16, map[string][]byte{"fg/Primitives/Value.tokens.json": []byte(raw)})
		require.Error(t, err)
		assert.Nil(t, result)
	}
	_, err = readFigmaProjection(p, 16, map[string][]byte{"fg/Primitives/Value.tokens.json": []byte(`{`)})
	assert.NotNil(t, errors.Unwrap(err))
	_, err = reconcileFigmaProjection(nil, nil)
	require.Error(t, err)
}
func TestFigmaProjectionEmptyAndAppDesign(t *testing.T) {
	empty, err := projectFigmaValues(figmaProjectionProject(t), config.Platform{Name: "figma", Tokens: config.TokenFilter{Exclude: []string{"*"}}})
	require.NoError(t, err)
	assert.Empty(t, empty.records)
	p, ds, err := project.Load(os.DirFS("../../app-design"))
	require.NoError(t, err)
	require.Empty(t, ds)
	baseline, err := projectFigmaValues(p, config.Platform{Name: "figma"})
	require.NoError(t, err)
	require.Len(t, baseline.records, 224)
	records, err := reconcileFigmaProjection(baseline, baseline.records)
	require.NoError(t, err)
	for _, record := range records {
		assert.True(t, record.IsValueUnchanged, record.Token)
	}
}

func TestFigmaProjectionUsesSelectedRemBase(t *testing.T) {
	baseline, err := projectFigmaValues(figmaProjectionProject(t), config.Platform{Name: "figma", Options: map[string]any{"remBase": float64(20)}})
	require.NoError(t, err)
	assert.Equal(t, float64(20), baseline.remBase)
	for _, record := range baseline.records {
		if record.Token != "gap" {
			continue
		}
		assert.Equal(t, tokens.Dim{V: 1.5, Unit: "rem"}, record.Value.Lit)
		incoming := record
		incoming.Value = &tokens.Value{Lit: tokens.Dim{V: 30, Unit: "px"}}
		records, err := reconcileFigmaProjection(baseline, []figmaNormalizedRecord{incoming})
		require.NoError(t, err)
		assert.True(t, records[0].IsValueUnchanged)
	}
}

func TestFigmaProjectionDoesNotPreserveChangedCanonicalType(t *testing.T) {
	expected := figmaNormalizedRecord{figmaMappedVariable: figmaMappedVariable{Token: "x"}, Type: "number", Value: &tokens.Value{Lit: float64(1)}}
	actual := expected
	actual.Type = "dimension"
	actual.Value = &tokens.Value{Lit: tokens.Dim{V: 1, Unit: "px"}}
	records, err := reconcileFigmaProjection(&figmaProjection{remBase: 16, records: []figmaNormalizedRecord{expected}}, []figmaNormalizedRecord{actual})
	require.NoError(t, err)
	assert.False(t, records[0].IsValueUnchanged)
}

func TestFigmaProjectionRetainsIncomingMetadataForIndependentPlanning(t *testing.T) {
	baseline, err := projectFigmaValues(figmaProjectionProject(t), config.Platform{Name: "figma"})
	require.NoError(t, err)
	incoming := baseline.records[0]
	incoming.Source.Description = "Edited in Figma"
	records, err := reconcileFigmaProjection(baseline, []figmaNormalizedRecord{incoming})
	require.NoError(t, err)
	assert.True(t, records[0].IsValueUnchanged)
	assert.Equal(t, "Edited in Figma", records[0].Source.Description)
	assert.NotEqual(t, "Edited in Figma", baseline.records[0].Source.Description)
}

func TestFigmaProjectionBoundsActualExporterProbeWork(t *testing.T) {
	p := figmaProjectionProject(t)
	values := []string{"light", "dark"}
	for index := 0; index < 999; index++ {
		values = append(values, fmt.Sprintf("v-%d", index))
	}
	p.Config.Axes[0].Values = values
	projection, err := projectFigmaValues(p, config.Platform{Name: "figma"})
	require.Error(t, err)
	assert.Nil(t, projection)
	assert.Contains(t, err.Error(), "1000000 estimated comparisons")
}
