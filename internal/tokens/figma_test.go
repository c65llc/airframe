// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package tokens

import (
	"encoding/json"
	"github.com/c65llc/airframe/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
)

func figmaScopeSource(metadata string) string {
	return `{"x":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive","figma":` + metadata + `}}}}`
}

func TestFigmaScopesParsed(t *testing.T) {
	for _, scopes := range []string{`[]`, `["OPACITY"]`} {
		t.Run(scopes, func(t *testing.T) {
			source := figmaScopeSource(`{"scopes":` + scopes + `}`)
			set := mustParse(t, map[string]string{"a.tokens.json": source})
			var expected []string
			require.NoError(t, json.Unmarshal([]byte(scopes), &expected))
			assert.Equal(t, expected, set.Tokens["x"].FigmaScopes)
			var document any
			require.NoError(t, json.Unmarshal([]byte(source), &document))
			assert.Empty(t, schema.Validate("tokens", document))
		})
	}
	set := mustParse(t, map[string]string{"a.tokens.json": figmaScopeSource(`{}`)})
	assert.Nil(t, set.Tokens["x"].FigmaScopes)
}

func TestFigmaScopesRejectInvalidMetadata(t *testing.T) {
	for _, metadata := range []string{`null`, `[]`, `{"id":"secret"}`, `{"scopes":null}`, `{"scopes":"OPACITY"}`, `{"scopes":[1]}`, `{"scopes":["TYPO"]}`, `{"scopes":["OPACITY","OPACITY"]}`, `{"scopes":["ALL_SCOPES","OPACITY"]}`, `{"scopes":["ALL_FILLS","TEXT_FILL"]}`} {
		t.Run(metadata, func(t *testing.T) {
			source := figmaScopeSource(metadata)
			_, diagnostics := parse(t, map[string]string{"a.tokens.json": source})
			require.NotEmpty(t, diagnostics)
			assert.Contains(t, diagnostics[0].Path, "figma")
			var document any
			require.NoError(t, json.Unmarshal([]byte(source), &document))
			assert.NotEmpty(t, schema.Validate("tokens", document))
		})
	}
}

func TestFigmaScopesCannotChangeOnModeDeclaration(t *testing.T) {
	_, diagnostics := parse(t, map[string]string{
		"a.tokens.json": figmaScopeSource(`{"scopes":["OPACITY"]}`),
		"b.tokens.json": `{"$extensions":{"com.c65llc.airframe":{"mode":"appearance:dark"}},"x":{"$type":"number","$value":2,"$extensions":{"com.c65llc.airframe":{"figma":{"scopes":[]}}}}}`,
	})
	diagnostic := only(t, diagnostics, "schema-invalid")
	assert.Contains(t, diagnostic.Message, "only $value, modes and density")
}

func TestFigmaScopesRespectVariableType(t *testing.T) {
	for _, testcase := range []struct {
		typ, value, scopes string
		valid              bool
	}{
		{"color", `{"colorSpace":"srgb","components":[0,0,0]}`, `["ALL_FILLS","STROKE_COLOR"]`, true},
		{"color", `{"colorSpace":"srgb","components":[0,0,0]}`, `["OPACITY"]`, false},
		{"fontFamily", `"Inter"`, `["FONT_FAMILY"]`, true},
		{"fontFamily", `"Inter"`, `["FONT_SIZE"]`, false},
		{"fontWeight", `700`, `["FONT_WEIGHT"]`, true},
		{"number", `1`, `["TEXT_FILL"]`, false},
		{"cubicBezier", `[0,0,1,1]`, `["ALL_SCOPES"]`, false},
		{"cubicBezier", `[0,0,1,1]`, `[]`, true},
	} {
		source := `{"x":{"$type":"` + testcase.typ + `","$value":` + testcase.value + `,"$extensions":{"com.c65llc.airframe":{"figma":{"scopes":` + testcase.scopes + `}}}}}`
		_, diagnostics := parse(t, map[string]string{"a.tokens.json": source})
		var document any
		require.NoError(t, json.Unmarshal([]byte(source), &document))
		if testcase.valid {
			assert.Empty(t, diagnostics)
			assert.Empty(t, schema.Validate("tokens", document))
		} else {
			assert.NotEmpty(t, diagnostics)
			assert.NotEmpty(t, schema.Validate("tokens", document))
		}
	}
}

func TestFigmaScopesRejectRedundantColorScopes(t *testing.T) {
	for _, fill := range []string{"FRAME_FILL", "SHAPE_FILL", "TEXT_FILL"} {
		source := `{"x":{"$type":"color","$value":{"colorSpace":"srgb","components":[0,0,0]},"$extensions":{"com.c65llc.airframe":{"figma":{"scopes":["ALL_FILLS","` + fill + `"]}}}}}`
		_, diagnostics := parse(t, map[string]string{"a.tokens.json": source})
		require.NotEmpty(t, diagnostics)
		assert.Contains(t, diagnostics[0].Message, "already includes")
		var document any
		require.NoError(t, json.Unmarshal([]byte(source), &document))
		assert.NotEmpty(t, schema.Validate("tokens", document))
	}
}
