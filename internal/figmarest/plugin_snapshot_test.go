// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package figmarest

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

const pluginFixture = `{
 "format":"uijig.figma","version":1,"fileKey":"scratchFile","fileName":"Test",
 "collections":[
  {"id":"c1","name":"Primitives","defaultModeId":"m1","isExtension":false,"modes":[{"id":"m1","name":"Value"}]},
  {"id":"c2","name":"Appearance","defaultModeId":"m2","isExtension":false,"modes":[{"id":"m2","name":"light"},{"id":"m3","name":"dark"}]}
 ],
 "variables":[
  {"id":"v1","collectionId":"c1","name":"ink","type":"COLOR","description":"tier: primitive","scopes":[],"codeSyntax":{},"hiddenFromPublishing":true,"valuesByMode":{"m1":{"r":0,"g":0,"b":0,"a":1}}},
  {"id":"v2","collectionId":"c2","name":"color/text","type":"COLOR","description":"tier: semantic","scopes":["TEXT_FILL"],"codeSyntax":{"WEB":"var(--color-text)"},"hiddenFromPublishing":false,"valuesByMode":{"m2":{"type":"VARIABLE_ALIAS","id":"v1"},"m3":{"r":1,"g":1,"b":1,"a":1}}}
 ],
 "effectStyles":[{"id":"e1","type":"EFFECT","name":"shadow","description":"","effects":[]}],
 "textStyles":[]
}`

func TestPluginSnapshotUsesNativeVariableProjectionAndPreservesStyles(t *testing.T) {
	doc, err := DecodePluginDocument([]byte(pluginFixture))
	require.NoError(t, err)
	require.Equal(t, "scratchFile", doc.FileKey)
	require.Len(t, doc.EffectStyles, 1)
	require.Empty(t, doc.TextStyles)
	files, err := doc.Inventory.NativeSnapshot(nil)
	require.NoError(t, err)
	require.Len(t, files, 3)
	var mode map[string]any
	require.NoError(t, json.Unmarshal(files["Appearance/light.tokens.json"], &mode))
	token := mode["color"].(map[string]any)["text"].(map[string]any)
	ext := token["$extensions"].(map[string]any)
	require.Equal(t, "v2", ext["com.figma.variableId"])
	require.Equal(t, map[string]any{"targetVariableId": "v1", "targetVariableName": "ink", "targetVariableSetId": "c1", "targetVariableSetName": "Primitives"}, ext["com.figma.aliasData"])
	require.Equal(t, []any{"TEXT_FILL"}, ext["com.figma.scopes"])
	require.Equal(t, "tier: semantic", token["$description"])
}

func TestPluginSnapshotRejectsMalformedAndAmbiguousInputs(t *testing.T) {
	cases := []string{
		`{"format":"other","version":1,"fileKey":null,"fileName":"x","collections":[],"variables":[],"effectStyles":[],"textStyles":[]}`,
		`{"format":"uijig.figma","version":2,"fileKey":null,"fileName":"x","collections":[],"variables":[],"effectStyles":[],"textStyles":[]}`,
		`{"format":"uijig.figma","version":1,"version":1,"fileKey":null,"fileName":"x","collections":[],"variables":[],"effectStyles":[],"textStyles":[]}`,
		`{"format":"uijig.figma","version":1,"fileKey":null,"fileName":"x","collections":[],"variables":[{"id":"v1","collectionId":"missing","name":"ink","type":"COLOR","valuesByMode":{}}],"effectStyles":[],"textStyles":[]}`,
		`{"format":"uijig.figma","version":1,"fileKey":null,"fileName":"x","collections":[{"id":"c1"},{"id":"c1"}],"variables":[],"effectStyles":[],"textStyles":[]}`,
		`{"format":"uijig.figma","version":1,"fileKey":null,"fileName":"x","collections":[],"variables":[],"effectStyles":[{"type":"EFFECT","id":"e1","name":"a"},{"type":"EFFECT","id":"e1","name":"b"}],"textStyles":[]}`,
		`{"format":"uijig.figma","version":1,"fileKey":null,"fileName":"x","collections":[],"variables":[],"effectStyles":[{"type":"TEXT","id":"e1","name":"a"}],"textStyles":[]}`,
	}
	for _, source := range cases {
		result, err := DecodePluginDocument([]byte(source))
		require.Error(t, err, source)
		require.Nil(t, result)
	}
}
