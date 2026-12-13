// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"encoding/json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestStudioNormalizesDesignerValueSpellings(t *testing.T) {
	for _, tc := range []struct {
		source, typ string
		value, want any
	}{
		{"spacing", "dimension", "4", map[string]any{"value": float64(4), "unit": "px"}},
		{"fontSizes", "dimension", "1.5rem", map[string]any{"value": 1.5, "unit": "rem"}},
		{"opacity", "number", "50%", 0.5},
		{"lineHeights", "number", "150%", 1.5},
		{"fontFamilies", "fontFamily", "Inter, system-ui", []string{"Inter", "system-ui"}},
		{"fontFamilies", "fontFamily", "源ノ角ゴシック, 微软雅黑, system-ui", []string{"源ノ角ゴシック", "微软雅黑", "system-ui"}},
		{"fontFamily", "fontFamily", `"Font, With Comma", system-ui`, []string{"Font, With Comma", "system-ui"}},
		{"fontWeights", "fontWeight", "600", float64(600)},
		{"dimension", "dimension", "{space.base}", "{space.base}"},
	} {
		t.Run(tc.source, func(t *testing.T) {
			got, err := normalizeStudioToken(studioToken{Type: tc.source, Value: tc.value, Description: "source description"})
			require.NoError(t, err)
			assert.Equal(t, tc.typ, got["$type"])
			expected, err := json.Marshal(tc.want)
			require.NoError(t, err)
			actual, err := json.Marshal(got["$value"])
			require.NoError(t, err)
			assert.JSONEq(t, string(expected), string(actual))
			assert.Equal(t, "source description", got["$description"])
		})
	}
}

func TestStudioNormalizationRefusesSemanticLoss(t *testing.T) {
	for _, tc := range []studioToken{
		{Type: "asset", Value: "url(image.png)"},
		{Type: "spacing", Value: "4px 8px"},
		{Type: "typography", Value: map[string]any{"paragraphSpacing": 4}},
		{Type: "color", Value: "#000", Extensions: map[string]any{"studio.tokens": map[string]any{"modify": map[string]any{"type": "lighten"}}}},
	} {
		_, err := normalizeStudioToken(tc)
		require.Error(t, err)
	}
}

func TestStudioRejectsContradictoryShadowInsetSettings(t *testing.T) {
	for _, inset := range []any{false, "false"} {
		_, err := normalizeStudioValue("shadow", "boxShadow", map[string]any{"color": "#000", "type": "innerShadow", "inset": inset})
		require.ErrorContains(t, err, "disagree")
	}
	for _, inset := range []any{true, "true"} {
		_, err := normalizeStudioValue("shadow", "boxShadow", map[string]any{"color": "#000", "type": "innerShadow", "inset": inset})
		require.NoError(t, err)
	}
}
