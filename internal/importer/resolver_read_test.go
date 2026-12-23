// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"github.com/stretchr/testify/require"
	"testing"
	"testing/fstest"
)

func TestResolverReadsOrderedSetsAndContexts(t *testing.T) {
	files := fstest.MapFS{
		"exports/design.resolver.json": {Data: []byte(`{
          "version":"2025.10",
          "sets":{"base/primary":{"sources":[{"$ref":"tokens.json"}]},"fixed":{"sources":[{}],"$extensions":{"com.c65llc.airframe":{"fixedAxis":{"axis":"platform","value":"web"}}}}},
          "modifiers":{"appearance":{"default":"light","contexts":{"light":[],"dark":[{"gap":{"$value":8,"$type":"number"}}]}}},
          "resolutionOrder":[{"$ref":"#/sets/base~1primary"},{"$ref":"#/sets/fixed"},{"$ref":"#/modifiers/appearance"},{"type":"set","name":"last","sources":[{"alias":{"$value":"{gap}","$type":"number"}}]}]
        }`)},
		"exports/tokens.json": {Data: []byte(`{"$type":"number","gap":{"$value":4},"size":{"$value":2}}`)},
	}
	result, err := readResolver(files, "exports/design.resolver.json")
	require.NoError(t, err)
	require.Len(t, result.groups, 2)
	require.Equal(t, "light", result.groups[0].base)
	require.Equal(t, []string{"web"}, result.groups[1].values)
	require.Len(t, result.contexts, 2)
	for _, context := range result.contexts {
		expected := float64(4)
		if context.selection["appearance"] == "dark" {
			expected = 8
		}
		require.Equal(t, expected, context.tokens["gap"]["$value"])
		require.Equal(t, "number", context.tokens["size"]["$type"])
		require.Equal(t, "{gap}", context.tokens["alias"]["$value"])
	}
}

func TestResolverRefusesUnsafeAndAmbiguousInputs(t *testing.T) {
	cases := map[string]string{
		"wrong version":                 `{"version":"2024","resolutionOrder":[]}`,
		"duplicate JSON":                `{"version":"2025.10","version":"2025.10","resolutionOrder":[]}`,
		"network":                       `{"version":"2025.10","resolutionOrder":[{"type":"set","name":"base","sources":[{"$ref":"https://example.com/a.json"}]}]}`,
		"traversal":                     `{"version":"2025.10","resolutionOrder":[{"type":"set","name":"base","sources":[{"$ref":"../a.json"}]}]}`,
		"encoded traversal":             `{"version":"2025.10","resolutionOrder":[{"type":"set","name":"base","sources":[{"$ref":"%2E%2E/a.json"}]}]}`,
		"absolute":                      `{"version":"2025.10","resolutionOrder":[{"type":"set","name":"base","sources":[{"$ref":"/a.json"}]}]}`,
		"cycle":                         `{"version":"2025.10","sets":{"a":{"sources":[{"$ref":"#/sets/b"}]},"b":{"sources":[{"$ref":"#/sets/a"}]}},"resolutionOrder":[{"$ref":"#/sets/a"}]}`,
		"bad pointer":                   `{"version":"2025.10","sets":{"base":{"sources":[]}},"resolutionOrder":[{"$ref":"#/sets/~2"}]}`,
		"repeated order":                `{"version":"2025.10","sets":{"a":{"sources":[]}},"resolutionOrder":[{"$ref":"#/sets/a"},{"$ref":"#/sets/a"}]}`,
		"wrong source kind":             `{"version":"2025.10","resolutionOrder":[{"type":"set","name":"base","sources":[{"$ref":"#/modifiers/a"}]}]}`,
		"missing default choice":        `{"version":"2025.10","resolutionOrder":[{"type":"modifier","name":"appearance","default":"missing","contexts":{"light":[],"dark":[]}}]}`,
		"invalid combined":              `{"version":"2025.10","resolutionOrder":[{"type":"modifier","name":"appearance","contexts":{"light":[],"dark":[]}},{"type":"modifier","name":"airframe-combined","contexts":{"appearance:light":[],"appearance:wrong":[]}}]}`,
		"unsupported group inheritance": `{"version":"2025.10","resolutionOrder":[{"type":"set","name":"base","sources":[{"a":{"$extends":"{b}"}}]}]}`,
	}
	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			files := fstest.MapFS{"exports/design.resolver.json": {Data: []byte(data)}}
			result, err := readResolver(files, "exports/design.resolver.json")
			require.Error(t, err)
			require.Nil(t, result)
		})
	}
}

func TestResolverCombinedUsesCanonicalCompleteSelections(t *testing.T) {
	files := fstest.MapFS{"design.resolver.json": {Data: []byte(`{
      "version":"2025.10",
      "resolutionOrder":[
        {"type":"set","name":"base","sources":[{"gap":{"$type":"number","$value":4}}]},
        {"type":"modifier","name":"density","default":"roomy","contexts":{"compact":[{"gap":{"$type":"number","$value":2}}],"roomy":[]}},
        {"type":"modifier","name":"appearance","default":"light","contexts":{"dark":[],"light":[]}},
        {"type":"modifier","name":"airframe-combined","contexts":{
          "appearance:dark+density:compact":[{"gap":{"$type":"number","$value":1}}],
          "appearance:dark+density:roomy":[],"appearance:light+density:compact":[],"appearance:light+density:roomy":[]
        }}
      ]}`)}}
	result, err := readResolver(files, "design.resolver.json")
	require.NoError(t, err)
	require.Len(t, result.groups, 2)
	require.Len(t, result.contexts, 4)
	for _, ctx := range result.contexts {
		n := float64(4)
		if ctx.selection["density"] == "compact" {
			n = 2
			if ctx.selection["appearance"] == "dark" {
				n = 1
			}
		}
		require.Equal(t, n, ctx.tokens["gap"]["$value"])
	}
}
