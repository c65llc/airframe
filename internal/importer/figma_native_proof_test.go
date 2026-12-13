// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"encoding/json"
	"fmt"
	"github.com/c65llc/airframe/internal/config"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func proofNativeRecord(typ, raw string) figmaMappedVariable {
	return figmaMappedVariable{File: "Tokens/Value.json", Token: "x", Source: figmaVariable{Name: "x", Type: typ, Value: json.RawMessage(raw)}}
}
func TestFigmaNativeProofComparesRawValuesBeforeCanonicalConversion(t *testing.T) {
	for _, test := range []struct {
		name, typ, sourceType, incoming, exported string
		unchanged, equal                          bool
	}{
		{"dimension", "dimension", "dimension", `{"value":20,"unit":"px"}`, `{"value":1.25,"unit":"rem"}`, false, true},
		{"duration units", "duration", "duration", `{"value":123,"unit":"ms"}`, `{"value":0.123,"unit":"s"}`, false, true},
		{"subnormal loss", "duration", "duration", `{"value":1e-320,"unit":"ms"}`, `{"value":1e-323,"unit":"s"}`, false, false},
		{"underflow zero", "duration", "duration", `{"value":1e-320,"unit":"ms"}`, `{"value":0,"unit":"s"}`, false, false},
		{"changed timing must be exact", "duration", "duration", `{"value":123,"unit":"ms"}`, `{"value":0.123456789,"unit":"s"}`, false, false},
		{"unchanged timing rounds", "duration", "duration", `{"value":123,"unit":"ms"}`, `{"value":0.123456789,"unit":"s"}`, true, true},
		{"rounding direction", "duration", "duration", `{"value":123.456789,"unit":"ms"}`, `{"value":0.123,"unit":"s"}`, true, false},
		{"negative timing unverified", "duration", "duration", `{"value":-123,"unit":"ms"}`, `{"value":-0.123456789,"unit":"s"}`, true, false},
		{"changed number exact", "number", "number", `10000000`, `10000000.1234`, false, false},
		{"unchanged float32", "number", "number", `10000000`, `10000000.1234`, true, true},
		{"changed dimension exact", "dimension", "number", `10000000`, `10000000.1234`, false, false},
		{"unchanged dimension float32", "dimension", "number", `10000000`, `10000000.1234`, true, true},
		{"no absolute floor", "number", "number", `1e-200`, `2e-200`, false, false},
		{"font", "fontFamily", "string", `"Inter"`, `"Inter"`, false, true},
		{"font changed", "fontFamily", "string", `"Inter"`, `"Roboto"`, true, false},
		{"weight", "fontWeight", "number", `400`, `400`, false, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			actual, err := sameFigmaNativeValue(proofNativeRecord(test.sourceType, test.incoming), proofNativeRecord(test.sourceType, test.exported), test.typ, 16, test.unchanged)
			require.NoError(t, err)
			assert.Equal(t, test.equal, actual)
		})
	}
}
func TestFigmaNativeProofUsesAliasIdentityInsteadOfFallbackLiteral(t *testing.T) {
	incoming, actual := proofNativeRecord("number", `1`), proofNativeRecord("number", `999`)
	incoming.Alias, actual.Alias = "target", "target"
	equal, err := sameFigmaNativeValue(incoming, actual, "number", 16, false)
	require.NoError(t, err)
	assert.True(t, equal)
	actual.Alias = "other"
	equal, err = sameFigmaNativeValue(incoming, actual, "number", 16, true)
	require.NoError(t, err)
	assert.False(t, equal)
	actual.Alias = ""
	equal, err = sameFigmaNativeValue(incoming, actual, "number", 16, true)
	require.NoError(t, err)
	assert.False(t, equal)
}
func TestFigmaNativeProofRejectsMalformedValuesWithSource(t *testing.T) {
	incoming := proofNativeRecord("number", `broken`)
	equal, err := sameFigmaNativeValue(incoming, proofNativeRecord("number", `1`), "number", 16, false)
	require.Error(t, err)
	assert.False(t, equal)
	var located *FigmaError
	require.ErrorAs(t, err, &located)
	assert.Equal(t, "Tokens/Value.json", located.File)
	assert.NotNil(t, located.Unwrap())
	equal, err = sameFigmaNativeValue(proofNativeRecord("number", `1`), incoming, "number", 16, false)
	require.Error(t, err)
	assert.False(t, equal)
	for _, raw := range []string{`0`, `1e300`} {
		equal, err = sameFigmaNativeValue(proofNativeRecord("dimension", `{"value":1,"unit":"rem"}`), proofNativeRecord("number", raw), "dimension", math.Inf(1), false)
		require.Error(t, err)
		assert.False(t, equal)
	}
}

func TestFigmaNativeProofColorTolerance(t *testing.T) {
	for _, test := range []struct {
		name           string
		channel, alpha float64
		equal          bool
	}{
		{"same", 0.4, 0.5, true},
		{"within channel", 0.4 + 0.49/255, 0.5, true},
		{"exact channel boundary", 0.4 + 0.5/255, 0.5, true},
		{"outside channel", 0.4 + 0.51/255, 0.5, false},
		{"within alpha", 0.4, 0.5009, true},
		{"exact alpha boundary", 0.4, 0.501, true},
		{"outside alpha", 0.4, 0.5011, false},
		{"outside alpha rounded inward", 0.4, 0.5010004, false},
		{"outside alpha below rounded inward", 0.4, 0.4989996, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			incoming := proofNativeRecord("color", fmt.Sprintf(`{"colorSpace":"srgb","components":[%g,0.5,0.6],"alpha":%g}`, test.channel, test.alpha))
			exported := proofNativeRecord("color", `{"colorSpace":"srgb","components":[0.4,0.5,0.6],"alpha":0.5}`)
			equal, err := sameFigmaNativeValue(incoming, exported, "color", 16, false)
			require.NoError(t, err)
			assert.Equal(t, test.equal, equal)
		})
	}
}
func TestFigmaNativeProofActualExporterRecords(t *testing.T) {
	p := figmaProjectionProject(t)
	baseline, err := projectFigmaValues(p, config.Platform{Name: "figma"})
	require.NoError(t, err)
	require.NotEmpty(t, baseline.records)
	for _, record := range baseline.records {
		equal, err := sameFigmaNativeValue(record.figmaMappedVariable, record.figmaMappedVariable, record.Type, baseline.remBase, false)
		require.NoError(t, err, record.Token)
		assert.True(t, equal, record.Token)
	}
}
func TestFigmaNativeProofRejectsIncompatibleAliasTypes(t *testing.T) {
	source := proofNativeRecord("string", `"Inter"`)
	source.Alias = "target"
	exported := proofNativeRecord("number", `1`)
	exported.Alias = "target"
	equal, err := sameFigmaNativeValue(source, exported, "number", 16, false)
	require.Error(t, err)
	assert.False(t, equal)
}

func TestFigmaNativeProofColorHexAndOtherSpaces(t *testing.T) {
	for _, test := range []struct{ incoming, exported string }{
		{`{"colorSpace":"srgb","hex":"#668099"}`, `{"colorSpace":"srgb","components":[0.4,0.5,0.6]}`},
		{`{"colorSpace":"oklch","components":[0.7,0.05,30]}`, `{"colorSpace":"oklch","components":[0.7,0.05,30]}`},
	} {
		equal, err := sameFigmaNativeValue(proofNativeRecord("color", test.incoming), proofNativeRecord("color", test.exported), "color", 16, false)
		require.NoError(t, err)
		assert.True(t, equal)
	}
}

func TestFigmaNativeProofRejectsMisCasedColorFields(t *testing.T) {
	source := proofNativeRecord("color", `{"colorSpace":"srgb","components":[0.4,0.5,0.6],"Components":[0,0,0]}`)
	equal, err := sameFigmaNativeValue(source, proofNativeRecord("color", `{"colorSpace":"srgb","components":[0.4,0.5,0.6]}`), "color", 16, false)
	require.Error(t, err)
	assert.False(t, equal)
}

func TestFigmaNativeProofKeepsRawAlphaDefaultsAndHexPrecedence(t *testing.T) {
	for _, test := range []struct {
		name, incoming, exported string
		equal                    bool
	}{
		{"both raw alphas", `{"colorSpace":"srgb","components":[0.4,0.5,0.6],"alpha":0.5010004}`, `{"colorSpace":"srgb","components":[0.4,0.5,0.6],"alpha":0.5000003}`, false},
		{"hex raw alpha outside", `{"colorSpace":"srgb","hex":"#66809980"}`, `{"colorSpace":"srgb","hex":"#668099","alpha":0.5009607}`, false},
		{"short hex raw alpha outside", `{"colorSpace":"srgb","hex":"#6688"}`, `{"colorSpace":"srgb","hex":"#668","alpha":0.5323333}`, false},
		{"explicit alpha overrides hex", `{"colorSpace":"srgb","hex":"#66809900","alpha":0.7}`, `{"colorSpace":"srgb","hex":"#668099","alpha":0.7}`, true},
		{"components default ignores hex alpha", `{"colorSpace":"srgb","components":[0.4,0.5,0.6],"hex":"#66809900"}`, `{"colorSpace":"srgb","components":[0.4,0.5,0.6],"alpha":1}`, true},
		{"default is opaque", `{"colorSpace":"srgb","hex":"#668099"}`, `{"colorSpace":"srgb","hex":"#668099","alpha":1}`, true},
		{"oklch alpha remains raw", `{"colorSpace":"oklch","components":[0.7,0.05,30],"alpha":0.5010004}`, `{"colorSpace":"oklch","components":[0.7,0.05,30],"alpha":0.5}`, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			equal, err := sameFigmaNativeValue(proofNativeRecord("color", test.incoming), proofNativeRecord("color", test.exported), "color", 16, false)
			require.NoError(t, err)
			assert.Equal(t, test.equal, equal)
		})
	}
}

func TestFigmaNativeProofShortHexUsesRawChannelBoundaries(t *testing.T) {
	for _, direction := range []float64{-1, 1} {
		incoming := proofNativeRecord("color", fmt.Sprintf(`{"colorSpace":"srgb","components":[%.17g,%.17g,%.17g]}`, 5.0/15+direction*0.5/255, 8.0/15, 10.0/15))
		exported := proofNativeRecord("color", `{"colorSpace":"srgb","hex":"#58a"}`)
		equal, err := sameFigmaNativeValue(incoming, exported, "color", 16, false)
		require.NoError(t, err)
		assert.True(t, equal, "direction %g", direction)
	}
}
