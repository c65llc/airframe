// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"os"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/require"
)

func TestResolverImportRoundTripsAppDesign(t *testing.T) {
	original, problems, err := project.Load(os.DirFS("../../app-design"))
	require.NoError(t, err)
	require.Empty(t, problems)
	files, err := emit.Resolver(original, config.Platform{Name: "design", Out: map[string]string{"resolver": "dist/design.resolver.json"}})
	require.NoError(t, err)
	disk := fstest.MapFS{}
	for name, data := range files {
		disk[name] = &fstest.MapFile{Data: data}
	}
	result, err := ImportResolver(disk, "dist/design.resolver.json", nil)
	require.NoError(t, err)
	for name, data := range result.Files {
		disk[name] = &fstest.MapFile{Data: data}
	}
	imported, problems, err := project.Load(disk)
	require.NoError(t, err)
	require.Empty(t, problems)
	require.Equal(t, original.Tokens.Widgets, imported.Tokens.Widgets)
	var axes []string
	for _, axis := range original.Config.Axes {
		if !axis.Deferred() {
			axes = append(axes, axis.Name)
		}
	}
	contexts := original.Config.Contexts(axes)
	require.Equal(t, len(contexts), result.Contexts)
	count := 0
	for name, token := range original.Tokens.Tokens {
		if token.Retired {
			continue
		}
		count++
		other := imported.Tokens.Tokens[name]
		require.NotNil(t, other, name)
		require.Equal(t, token.Path, other.Path, name)
		require.Equal(t, token.Type, other.Type, name)
		require.Equal(t, token.Tier, other.Tier, name)
		require.Equal(t, token.Widget, other.Widget, name)
		require.Equal(t, token.Component, other.Component, name)
		for _, ctx := range contexts {
			expected, err := original.Tokens.Resolve(name, ctx)
			require.NoError(t, err)
			actual, err := imported.Tokens.Resolve(name, ctx)
			require.NoError(t, err)
			require.Equal(t, emit.DTCGValue(expected.Lit), emit.DTCGValue(actual.Lit), "%s %v", name, ctx)
		}
	}
	require.Len(t, imported.Tokens.Tokens, count)
	require.Equal(t, count*len(contexts), result.Comparisons)
	for _, axis := range imported.Config.Axes {
		index := slices.IndexFunc(original.Config.Axes, func(a config.Axis) bool { return a.Name == axis.Name })
		require.GreaterOrEqual(t, index, 0)
		require.Equal(t, original.Config.Axes[index].Base, axis.Base)
	}
}

// An existing project whose axes have CSS selectors refuses a mode key that
// names an axis's base value, so the import must write its keys without one.
func TestResolverImportKeepsCSSModeKeysValidInAnExistingProject(t *testing.T) {
	original, problems, err := project.Load(os.DirFS("../../app-design"))
	require.NoError(t, err)
	require.Empty(t, problems)
	disk, err := emit.Resolver(original, config.Platform{Name: "design", Out: map[string]string{"resolver": "dist/design.resolver.json"}})
	require.NoError(t, err)
	files := fstest.MapFS{}
	for name, data := range disk {
		files[name] = &fstest.MapFile{Data: data}
	}
	cfg, err := os.ReadFile("../../app-design/airframe.yaml")
	require.NoError(t, err)
	result, err := ImportResolver(files, "dist/design.resolver.json", cfg)
	require.NoError(t, err)
	require.Equal(t, len(original.Tokens.Tokens)*result.Contexts, result.Comparisons)
}

func TestResolverImportOverridesOnlyContextsThatInheritAnotherValue(t *testing.T) {
	const configuration = `version: 1
content: design-system
modes:
  appearance: {values: [light, dark], base: light, binding: runtime, web: {attr: data-theme}}
  density: {values: [standard, touch], base: standard, binding: runtime, web: {attr: data-density}}
platforms:
  contract: {emit: [json]}
`
	resolver := func(touch, darkTouch string) fstest.MapFS {
		return fstest.MapFS{"design.resolver.json": {Data: []byte(`{
      "version":"2025.10",
      "resolutionOrder":[
        {"type":"set","name":"base","sources":[{"gap":{"$type":"number","$value":4}}]},
        {"type":"modifier","name":"appearance","default":"light","contexts":{"light":[],"dark":[{"gap":{"$type":"number","$value":2}}]}},
        {"type":"modifier","name":"density","default":"standard","contexts":{"standard":[],"touch":[]}},
        {"type":"modifier","name":"airframe-combined","contexts":{
          "appearance:light+density:standard":[],"appearance:dark+density:standard":[],
          "appearance:light+density:touch":[{"gap":{"$type":"number","$value":` + touch + `}}],
          "appearance:dark+density:touch":[{"gap":{"$type":"number","$value":` + darkTouch + `}}]
        }}
      ]}`)}}
	}
	for name, test := range map[string]struct {
		touch, darkTouch string
		modes            map[config.ModeKey]float64
	}{
		"inherits the less specific key": {"4", "2", map[config.ModeKey]float64{"appearance:dark": 2}},
		"returns to the default":         {"4", "4", map[config.ModeKey]float64{"appearance:dark": 2, "appearance:dark+density:touch": 4}},
		"settles two matching keys":      {"3", "2", map[config.ModeKey]float64{"appearance:dark": 2, "density:touch": 3, "appearance:dark+density:touch": 2}},
	} {
		t.Run(name, func(t *testing.T) {
			result, err := ImportResolver(resolver(test.touch, test.darkTouch), "design.resolver.json", []byte(configuration))
			require.NoError(t, err)
			require.Equal(t, 4, result.Comparisons)
			modes := map[config.ModeKey]float64{}
			for key, value := range result.proven.set.Tokens["gap"].Modes {
				modes[key] = emit.DTCGValue(value.Lit).(float64)
			}
			require.Equal(t, test.modes, modes)
		})
	}
}

func TestResolverImportRefusesChangingInventoryAndInvalidReferences(t *testing.T) {
	for _, sources := range []string{
		`{"additional":{"$type":"number","$value":2}}`,
		`{"base":{"$type":"color","$value":"{missing}"}}`,
		`{"base":{"$type":"number","$value":"{missing}"}}`,
		`{"base":{"$type":"number","$value":"{base}"}}`,
	} {
		disk := fstest.MapFS{"design.resolver.json": {Data: []byte(`{
        "version":"2025.10",
        "resolutionOrder":[
          {"type":"set","name":"base","sources":[{"base":{"$value":1,"$type":"number"}}]},
          {"type":"modifier","name":"appearance","default":"light","contexts":{"light":[],"dark":[` + sources + `]}}
        ]}`)}}
		result, err := ImportResolver(disk, "design.resolver.json", nil)
		require.Error(t, err, sources)
		require.Empty(t, result.Files)
	}
}

func TestResolverImportValidatesExactDTCGReferencePaths(t *testing.T) {
	for _, value := range []string{
		`{"a-b":{"$type":"number","$value":1},"alias":{"$type":"number","$value":"{a.b}"}}`,
		`{"a":{"b":{"$type":"number","$value":1}},"alias":{"$type":"number","$value":"{a-b}"}}`,
		`{"a-b":{"$type":"color","$value":{"colorSpace":"srgb","components":[0,0,0]}},"shadow":{"$type":"shadow","$value":{"color":"{a.b}","offsetX":{"value":0,"unit":"px"},"offsetY":{"value":0,"unit":"px"},"blur":{"value":2,"unit":"px"},"spread":{"value":0,"unit":"px"}}}}`,
	} {
		disk := fstest.MapFS{"design.resolver.json": {Data: []byte(`{"version":"2025.10","resolutionOrder":[{"type":"set","name":"base","sources":[` + value + `]}]}`)}}
		result, err := ImportResolver(disk, "design.resolver.json", nil)
		require.ErrorContains(t, err, "DTCG alias target")
		require.Empty(t, result.Files)
	}
	disk := fstest.MapFS{"design.resolver.json": {Data: []byte(`{"version":"2025.10","resolutionOrder":[{"type":"set","name":"base","sources":[{"a":{"b":{"$type":"number","$value":1}},"alias":{"$type":"number","$value":"{a.b}"}}]}]}`)}}
	result, err := ImportResolver(disk, "design.resolver.json", nil)
	require.NoError(t, err)
	require.Equal(t, 2, result.Comparisons)
}
