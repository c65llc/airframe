// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package tokens

import (
	"encoding/json"
	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"os"
	"strings"
	"testing"
)

const shadowReferenceSource = `{
 "ink":{"$type":"color","$value":{"colorSpace":"oklch","components":[0.2,0,0]},"$extensions":{"com.c65llc.airframe":{"modes":{"appearance:dark":{"colorSpace":"oklch","components":[0.8,0,0]}}}}},
 "distance":{"$type":"dimension","$value":{"value":2,"unit":"px"},"$extensions":{"com.c65llc.airframe":{"modes":{"appearance:dark":{"value":4,"unit":"px"}}}}},
 "lift":{"$type":"shadow","$value":{"color":"{ink}","offsetX":{"value":0,"unit":"px"},"offsetY":"{distance}","blur":"{distance}","spread":{"value":0,"unit":"px"},"inset":true}}
}`

func TestShadowPropertiesReferenceTypedTokensAcrossModes(t *testing.T) {
	set := mustParse(t, map[string]string{"a.tokens.json": shadowReferenceSource})
	require.Empty(t, set.Check())
	refs := set.Tokens["lift"].Default.Refs()
	require.Len(t, refs, 3)
	assert.Equal(t, "[0].color", refs[0].Part)
	assert.Equal(t, "color", refs[0].Type)
	for _, tc := range []struct {
		mode                string
		lightness, distance float64
	}{{"light", 0.2, 2}, {"dark", 0.8, 4}} {
		value, err := set.Resolve("lift", config.Context{"appearance": tc.mode})
		require.NoError(t, err)
		layers := value.Lit.([]Shadow)
		require.Len(t, layers, 1)
		assert.Equal(t, color.OKLCH{L: tc.lightness, Alpha: 1}, layers[0].Color)
		assert.Equal(t, Dim{V: tc.distance, Unit: "px"}, layers[0].Blur)
		assert.True(t, layers[0].Inset)
		again, err := set.Resolve("lift", config.Context{"appearance": tc.mode})
		require.NoError(t, err)
		assert.Same(t, value, again)
	}
	var doc any
	require.NoError(t, json.Unmarshal([]byte(shadowReferenceSource), &doc))
	assert.Empty(t, schema.Validate("tokens", doc))
}

func TestShadowPropertyAliasesAreCheckedAndCompared(t *testing.T) {
	for _, tc := range []struct{ replace, rule string }{{`"blur":"{ink}"`, "alias-type-mismatch"}, {`"blur":"{missing}"`, "alias-unresolved"}} {
		source := strings.Replace(shadowReferenceSource, `"blur":"{distance}"`, tc.replace, 1)
		set := mustParse(t, map[string]string{"a.tokens.json": source})
		findings := set.Check()
		require.NotEmpty(t, findings)
		assert.Equal(t, tc.rule, findings[0].Rule)
	}
	first := mustParse(t, map[string]string{"a.tokens.json": shadowReferenceSource})
	second := mustParse(t, map[string]string{"a.tokens.json": strings.Replace(shadowReferenceSource, `"blur":"{distance}"`, `"blur":"{other}"`, 1)})
	assert.False(t, SameValue(first.Tokens["lift"].Default, second.Tokens["lift"].Default))
}

func TestShadowPartAccessAndResolutionFailures(t *testing.T) {
	set := mustParse(t, map[string]string{"a.tokens.json": shadowReferenceSource})
	value, err := set.Resolve("lift", nil)
	require.NoError(t, err)
	for _, key := range []string{"color", "offsetX", "offsetY", "blur", "spread"} {
		assert.NotNil(t, value.ShadowPart(0, key))
	}
	assert.Nil(t, value.ShadowPart(-1, "color"))
	assert.Nil(t, value.ShadowPart(1, "color"))
	assert.Nil(t, value.ShadowPart(0, "inset"))
	assert.Nil(t, (&Value{Lit: float64(1)}).ShadowPart(0, "color"))
	var absent *Value
	assert.Nil(t, absent.ShadowPart(0, "color"))
	for _, target := range []string{"missing", "ink"} {
		source := strings.Replace(shadowReferenceSource, `"blur":"{distance}"`, `"blur":"{`+target+`}"`, 1)
		broken := mustParse(t, map[string]string{"a.tokens.json": source})
		_, err := broken.Resolve("lift", nil)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "[0].blur")
	}
	assert.False(t, SameValue(set.Tokens["lift"].Default, value))
}

func TestShadowReferencesCoverEveryLayerAndDimension(t *testing.T) {
	data, err := os.ReadFile("../../testdata/shadow-references/ds/a.tokens.json")
	require.NoError(t, err)
	var doc map[string]any
	require.NoError(t, json.Unmarshal(data, &doc))
	lift := doc["lift"].(map[string]any)
	layer := lift["$value"]
	lift["$value"] = []any{layer, layer}
	data, err = json.Marshal(doc)
	require.NoError(t, err)
	set := mustParse(t, map[string]string{"a.tokens.json": string(data)})
	require.Len(t, set.Tokens["lift"].Default.Refs(), 10)
	assert.Equal(t, "ink", set.Tokens["lift"].Default.ShadowPart(1, "color").Alias)
	value, err := set.Resolve("lift", config.Context{"appearance": "dark"})
	require.NoError(t, err)
	layers := value.Lit.([]Shadow)
	require.Len(t, layers, 2)
	assert.Equal(t, Dim{V: 4, Unit: "px"}, layers[1].OffsetX)
	assert.Equal(t, Dim{V: 4, Unit: "px"}, layers[1].Spread)
}
