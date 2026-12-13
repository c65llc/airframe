// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"testing"

	"github.com/c65llc/airframe/internal/tokens"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFigmaScalarConversions(t *testing.T) {
	for _, test := range []struct {
		name, sourceType, raw, targetType, unit string
		base                                    float64
		expected                                any
	}{
		{"zero remains zero", "number", "0", "dimension", "rem", 16, tokens.Dim{V: 0, Unit: "rem"}},
		{"native pixels to rem", "number", "24", "dimension", "rem", 16, tokens.Dim{V: 1.5, Unit: "rem"}},
		{"native pixels", "number", "24", "dimension", "px", 0, tokens.Dim{V: 24, Unit: "px"}},
		{"DTCG rem to pixels", "dimension", `{"value":2,"unit":"rem"}`, "dimension", "px", 20, tokens.Dim{V: 40, Unit: "px"}},
		{"native seconds to milliseconds", "number", "0.25", "duration", "ms", 0, tokens.Duration{V: 250, Unit: "ms"}},
		{"DTCG milliseconds to seconds", "duration", `{"value":250,"unit":"ms"}`, "duration", "s", 0, tokens.Duration{V: 0.25, Unit: "s"}},
		{"number", "number", "0.5", "number", "", 0, float64(0.5)},
		{"font weight", "number", "650", "fontWeight", "", 0, float64(650)},
		{"native family", "string", `"Inter"`, "fontFamily", "", 0, []string{"Inter"}},
		{"DTCG family", "fontFamily", `["Inter","sans-serif"]`, "fontFamily", "", 0, []string{"Inter", "sans-serif"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			record := figmaMappedVariable{File: "Appearance/light.json", Token: "target", Source: figmaVariable{Name: "source/value", Type: test.sourceType, Value: json.RawMessage(test.raw)}}
			value, err := normalizeFigmaScalar(record, test.targetType, test.unit, test.base)
			require.NoError(t, err)
			assert.Equal(t, test.expected, value.Lit)
			assert.Empty(t, value.Alias)
			assert.Equal(t, test.raw, string(record.Source.Value))
		})
	}
}

func TestFigmaScalarMappedAlias(t *testing.T) {
	record := figmaMappedVariable{Alias: "spacing", Source: figmaVariable{Type: "number", Value: json.RawMessage(`"{space.base}"`)}}
	value, err := normalizeFigmaScalar(record, "dimension", "", 0)
	require.NoError(t, err)
	assert.Equal(t, &tokens.Value{Alias: "spacing"}, value)
}

func TestFigmaScalarRejectsInvalidValues(t *testing.T) {
	for _, test := range []struct {
		name, sourceType, raw, targetType, unit string
		base                                    float64
	}{
		{"unsupported type", "boolean", "true", "boolean", "", 0},
		{"incompatible type", "string", `"8"`, "number", "", 0},
		{"number shape", "number", `"8"`, "number", "", 0},
		{"malformed JSON", "number", `{`, "number", "", 0},
		{"weight range", "number", "1001", "fontWeight", "", 0},
		{"invalid target unit", "number", "8", "dimension", "em", 16},
		{"invalid source unit", "dimension", `{"value":8,"unit":"em"}`, "dimension", "px", 16},
		{"unknown unit property", "dimension", `{"value":8,"unit":"px","other":1}`, "dimension", "px", 16},
		{"missing unit value", "dimension", `{"unit":"px"}`, "dimension", "px", 16},
		{"missing unit", "dimension", `{"value":8}`, "dimension", "px", 16},
		{"zero rem base", "number", "8", "dimension", "rem", 0},
		{"overflow", "number", "1e308", "duration", "ms", 0},
		{"underflow", "number", "5e-324", "dimension", "rem", 16},
		{"negative underflow", "number", "-5e-324", "dimension", "rem", 16},
		{"duration underflow", "duration", `{"value":5e-324,"unit":"ms"}`, "duration", "s", 0},
		{"native string array", "string", `["Inter"]`, "fontFamily", "", 0},
		{"family shape", "fontFamily", "true", "fontFamily", "", 0},
		{"empty family list", "fontFamily", "[]", "fontFamily", "", 0},
		{"duration unit", "duration", `{"value":8,"unit":"min"}`, "duration", "ms", 0},
		{"unit object", "dimension", "8", "dimension", "px", 0},
		{"empty family", "string", `""`, "fontFamily", "", 0},
		{"mixed family", "fontFamily", `["Inter",2]`, "fontFamily", "", 0},
		{"invalid color", "color", `{"colorSpace":"srgb","components":[2,0,0]}`, "color", "", 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			record := figmaMappedVariable{File: "Appearance/light.json", Source: figmaVariable{Name: "source/value", Type: test.sourceType, Value: json.RawMessage(test.raw)}}
			value, err := normalizeFigmaScalar(record, test.targetType, test.unit, test.base)
			require.Error(t, err)
			assert.Nil(t, value)
			var sourceError *FigmaError
			require.ErrorAs(t, err, &sourceError)
			assert.Equal(t, record.File, sourceError.File)
			assert.Equal(t, record.Source.Name, sourceError.Token)
			assert.Contains(t, err.Error(), "retry")
		})
	}
}

func TestFigmaScalarKeepsSameUnitWithoutArithmetic(t *testing.T) {
	record := figmaMappedVariable{Source: figmaVariable{Type: "dimension", Value: json.RawMessage(`{"value":1e308,"unit":"rem"}`)}}
	value, err := normalizeFigmaScalar(record, "dimension", "rem", 0)
	require.NoError(t, err)
	assert.Equal(t, tokens.Dim{V: 1e308, Unit: "rem"}, value.Lit)
}

func TestFigmaScalarColor(t *testing.T) {
	record := figmaMappedVariable{Source: figmaVariable{Type: "color", Value: json.RawMessage(`{"colorSpace":"srgb","components":[1,0,0],"alpha":0.5}`)}}
	value, err := normalizeFigmaScalar(record, "color", "", 0)
	require.NoError(t, err)
	expected, err := tokens.ParseColor(record.Source.Value)
	require.NoError(t, err)
	assert.Equal(t, expected, value.Lit)
}

func TestFigmaScalarRejectsInvalidRemBase(t *testing.T) {
	for _, base := range []float64{-1, math.Inf(1), math.NaN()} {
		value, err := normalizeFigmaScalar(figmaMappedVariable{Source: figmaVariable{Type: "number", Value: json.RawMessage(`8`)}}, "dimension", "rem", base)
		require.Error(t, err)
		assert.Nil(t, value)
	}
}

func TestFigmaScalarRetainsParserCause(t *testing.T) {
	for _, source := range []figmaVariable{
		{Type: "number", Value: json.RawMessage(`{`)},
		{Type: "color", Value: json.RawMessage(`{"colorSpace":"srgb","components":[2,0,0]}`)},
	} {
		value, err := normalizeFigmaScalar(figmaMappedVariable{Source: source}, source.Type, "", 0)
		require.Error(t, err)
		assert.Nil(t, value)
		assert.NotNil(t, errors.Unwrap(err))
	}
}

func TestFigmaScalarNativeDesignerDimensions(t *testing.T) {
	document, err := readFigma(os.DirFS("testdata/figma-designer"), "Appearance")
	require.NoError(t, err)
	mapping, err := mapFigma(figmaMappingConfig(t), nil, document, figmaMappingOptions{})
	require.NoError(t, err)
	require.Len(t, mapping.Records, 4)
	for _, record := range mapping.Records {
		value, err := normalizeFigmaScalar(record, "dimension", "rem", 16)
		require.NoError(t, err)
		if record.Alias != "" {
			assert.Equal(t, "spacing", value.Alias)
			assert.Nil(t, value.Lit)
		} else {
			expected := 0.5
			if record.Mode != "" {
				expected = 0.75
			}
			assert.Equal(t, tokens.Dim{V: expected, Unit: "rem"}, value.Lit)
		}
	}
}
