// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/c65llc/airframe/internal/importer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFigmaStylesCheckCanonicalModesAndRejectUnprovedNativeProperties(t *testing.T) {
	light := `[{"color":{"colorSpace":"oklch","components":[0,0,0],"alpha":0.12},"offsetX":{"value":0,"unit":"px"},"offsetY":{"value":0.5,"unit":"px"},"blur":{"value":1,"unit":"px"},"spread":{"value":0,"unit":"px"}}]`
	dark := strings.Replace(light, `"alpha":0.12`, `"alpha":0.4`, 1)
	_, p := draftProject(t, `{"shadow":{"$type":"shadow","$value":`+light+`,"$extensions":{"com.c65llc.airframe":{"tier":"primitive","modes":{"appearance:dark":`+dark+`}}}},"heading":{"$type":"typography","$value":{"fontFamily":["Georgia","serif"],"fontSize":{"value":32,"unit":"px"},"fontWeight":700,"letterSpacing":{"value":-0.5,"unit":"px"},"lineHeight":1.2},"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`)
	proof, err := importer.CheckFigmaStyles(p, nil)
	require.NoError(t, err)
	require.Nil(t, proof)
	effect := `{"id":"s1","name":"shadow/light","type":"EFFECT","boundVariables":{},"effects":[{"type":"DROP_SHADOW","visible":true,"radius":1,"boundVariables":{},"color":{"r":0,"g":0,"b":0,"a":0.119999997},"offset":{"x":0,"y":0.5},"spread":0,"blendMode":"NORMAL","showShadowBehindNode":true}]}`
	second := strings.NewReplacer("s1", "s2", "shadow/light", "shadow/dark", "0.119999997", "0.400000006").Replace(effect)
	text := `{"id":"s3","name":"heading","type":"TEXT","boundVariables":{},"fontName":{"family":"Georgia","style":"Bold"},"fontSize":32,"letterSpacing":{"unit":"PIXELS","value":-0.5},"lineHeight":{"unit":"PERCENT","value":120}}`
	snapshot := &importer.FigmaStyleSnapshot{Effects: []json.RawMessage{json.RawMessage(effect), json.RawMessage(second)}, Text: []json.RawMessage{json.RawMessage(text)}}
	proof, err = importer.CheckFigmaStyles(p, snapshot)
	require.NoError(t, err)
	assert.Equal(t, &importer.FigmaStyleProof{Effects: 2, Text: 1}, proof)
	proof, err = importer.CheckFigmaStyles(p, &importer.FigmaStyleSnapshot{Effects: snapshot.Effects[:1]})
	require.NoError(t, err)
	assert.Equal(t, &importer.FigmaStyleProof{Effects: 1, Unobserved: 2}, proof)
	for _, tc := range []struct{ name, from, to, expected string }{
		{"unknown mode", "shadow/light", "shadow/standard", "identity"},
		{"wrong kind", `"type":"EFFECT"`, `"type":"TEXT"`, "identity"},
		{"bound style", `"boundVariables":{}`, `"boundVariables":{"color":{"id":"v1"}}`, "bindings"},
		{"hidden", `"visible":true`, `"visible":false`, "visibility"},
		{"wrong alpha", "0.119999997", "0.2", "alpha"},
		{"missing radius", `"radius":1,`, "", "radius"},
		{"bad layers", `"effects":[`, `"effects":[{},`, "layer count"},
		{"unsupported blend", "NORMAL", "MULTIPLY", "blending"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := importer.CheckFigmaStyles(p, &importer.FigmaStyleSnapshot{Effects: []json.RawMessage{json.RawMessage(strings.Replace(effect, tc.from, tc.to, 1))}})
			require.ErrorContains(t, err, tc.expected)
			assert.Nil(t, got)
		})
	}
	for _, tc := range []struct{ from, to, expected string }{
		{"Georgia", "serif", "font family"},
		{"Bold", "Regular", "weight"},
		{`"style":"Bold"`, `"style":"Bold","variationSettings":{"wght":600,"slnt":0}`, "variation"},
		{`"style":"Bold"`, `"style":"Bold","variationSettings":{"wght":700,"slnt":-12}`, "variation"},
		{`"style":"Bold"`, `"style":"Bold","variationSettings":{"wdth":125}`, "variation"},
		{`"fontSize":32`, `"fontSize":32,"textDecoration":"UNDERLINE"`, "unsupported"},
		{`"fontSize":32`, `"fontSize":32,"paragraphSpacing":5`, "unsupported"},
		{"PIXELS", "PERCENT", "unit"},
		{`"value":120`, `"value":130`, "line height"},
	} {
		_, err := importer.CheckFigmaStyles(p, &importer.FigmaStyleSnapshot{Text: []json.RawMessage{json.RawMessage(strings.Replace(text, tc.from, tc.to, 1))}})
		require.ErrorContains(t, err, tc.expected)
	}
	_, err = importer.CheckFigmaStyles(p, &importer.FigmaStyleSnapshot{Effects: []json.RawMessage{json.RawMessage(effect), json.RawMessage(effect)}})
	require.ErrorContains(t, err, "duplicate")
}
