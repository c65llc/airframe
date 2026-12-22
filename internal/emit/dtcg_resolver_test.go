// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"os"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

const resolverTestFile = "output/design.resolver.json"

func TestDTCGResolverAppDesignAllInputsAgreeWithAirframe(t *testing.T) {
	p := loadFS(t, os.DirFS(appDesignDir))
	platform := config.Platform{Name: "design", Out: map[string]string{"resolver": resolverTestFile}}
	files, err := Resolver(p, platform)
	require.NoError(t, err)
	again, err := Resolver(p, platform)
	require.NoError(t, err)
	assert.Equal(t, files, again)
	assertResolverSchema(t, files)
	compareResolverContexts(t, p, files)
}

func TestDTCGResolverCombinedOverridesApplyOnlyToMatchingInputs(t *testing.T) {
	p := loadFS(t, project.MemFS{
		"airframe.yaml":        "version: 1\ncontent: ds\nmodes:\n  appearance: {values: [light, dark], base: light, binding: runtime, web: {attr: data-theme}}\n  density: {values: [standard, touch], base: standard, binding: runtime, web: {attr: data-density}}\n",
		"ds/space.tokens.json": `{"gap":{"$type":"number","$value":4,"$extensions":{"com.c65llc.airframe":{"tier":"primitive","modes":{"density:touch":8,"appearance:dark+density:touch":12}}}},"spacing":{"$type":"number","$value":"{gap}","$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}}}`,
	})
	files, err := Resolver(p, config.Platform{Name: "design", Out: map[string]string{"resolver": resolverTestFile}})
	require.NoError(t, err)
	assertResolverSchema(t, files)
	document := testResolverObject(t, files[resolverTestFile])
	modifiers := document["modifiers"].(map[string]any)
	combined := modifiers["airframe-combined"].(map[string]any)
	assert.NotContains(t, combined, "default", "combined requires a consistent explicit choice")
	contexts := combined["contexts"].(map[string]any)
	require.Len(t, contexts, 4)
	assert.Len(t, contexts["appearance:dark+density:touch"].([]any), 1)
	assert.Empty(t, contexts["appearance:light+density:touch"])
	compareResolverContexts(t, p, files)
}

func TestDTCGResolverFixedAxesAndFilteredReferences(t *testing.T) {
	p := loadFS(t, project.MemFS{
		"airframe.yaml":         "version: 1\ncontent: ds\nmodes:\n  first: {values: [only], base: only, binding: build}\n  second: {values: [one], base: one, binding: build}\n",
		"ds/source.tokens.json": `{"gap":{"$type":"number","$value":4,"$extensions":{"com.c65llc.airframe":{"tier":"primitive","modes":{"first:only+second:one":12}}}},"spacing":{"$type":"number","$value":"{gap}","$extensions":{"com.c65llc.airframe":{"tier":"semantic","modes":{}}}}}`,
	})
	p.Tokens.Tokens["gap"].Retired = true
	files, err := Resolver(p, config.Platform{Name: "design", Out: map[string]string{"resolver": resolverTestFile}})
	require.NoError(t, err)
	assertResolverSchema(t, files)
	compareResolverContexts(t, p, files)
	merged := referenceMerge(t, testResolverObject(t, files[resolverTestFile]), files, map[string]string{})
	assert.Equal(t, float64(12), merged["spacing"])
	assert.NotContains(t, merged, "gap")
}

func TestDTCGResolverSafePathsAndBuildIntegration(t *testing.T) {
	p := loadFS(t, project.MemFS{
		"airframe.yaml":         "version: 1\ncontent: ds\nplatforms:\n  portable: {emit: resolver, out: ds/review/one.resolver.json}\n  second: {emit: resolver, out: ds/review/two.resolver.json}\nmodes:\n  appearance: {values: ['../base', 'other'], base: '../base', binding: build}\n",
		"ds/source.tokens.json": `{"gap":{"$type":"number","$value":4,"$extensions":{"com.c65llc.airframe":{"tier":"primitive","modes":{"appearance:../base":12}}}}}`,
	})
	files, findings := Build(p, nil)
	require.Empty(t, findings)
	for name := range files {
		assert.True(t, strings.HasPrefix(name, "ds/review/"))
		assert.NotContains(t, name, "../")
	}
	assert.Contains(t, files, "ds/review/one.resolver.json")
	assert.Contains(t, files, "ds/review/two.resolver.json")
	require.Len(t, files, 6)
}

func TestDTCGResolverShadowReferencesAndWidgetInventory(t *testing.T) {
	p := loadFS(t, os.DirFS("../../testdata/shadow-references"))
	p.Tokens.Widgets = []string{"empty-widget"}
	files, err := Resolver(p, config.Platform{Name: "design", Out: map[string]string{"resolver": resolverTestFile}})
	require.NoError(t, err)
	assertResolverSchema(t, files)
	compareResolverContexts(t, p, files)
	document := testResolverObject(t, files[resolverTestFile])
	sets := document["sets"].(map[string]any)
	primitive := sets["base/primitive"].(map[string]any)
	assert.Equal(t, map[string]any{"com.c65llc.airframe": map[string]any{"widgets": []any{"empty-widget"}}}, primitive["$extensions"])
	assert.Contains(t, string(files["output/design.sets/base/semantic.json"]), `"color": "{ink}"`)
}

func TestDTCGResolverPreservesActualFailureCause(t *testing.T) {
	p := loadFS(t, project.MemFS{
		"airframe.yaml":         "version: 1\ncontent: ds\n",
		"ds/source.tokens.json": `{"gap":{"$type":"number","$value":4,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`,
	})
	p.Tokens.Tokens["gap"].Default = &tokens.Value{Alias: "missing"}
	_, err := Resolver(p, config.Platform{Name: "design"})
	require.ErrorContains(t, err, "missing")
}

func TestDTCGResolverRejectsInvalidProjections(t *testing.T) {
	p := loadFS(t, project.MemFS{
		"airframe.yaml":         "version: 1\ncontent: ds\n",
		"ds/source.tokens.json": `{"gap":{"$type":"number","$value":4,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`,
	})
	pl := config.Platform{Name: "design"}
	files, err := Resolver(p, pl)
	require.NoError(t, err)
	require.Contains(t, files, "ds/generated/resolver/design.resolver.json")

	p.Tokens.Tokens["gap"].Default = nil
	_, err = Resolver(p, pl)
	require.ErrorContains(t, err, "unconstrained fallback")
	p.Tokens.Tokens["gap"].Default = &tokens.Value{Lit: float64(4)}
	p.Config.Axes = []config.Axis{{Name: resolverCombined, Values: []string{"a", "b"}}}
	_, err = Resolver(p, pl)
	require.ErrorContains(t, err, "reserved")
	p.Config.Axes = []config.Axis{{Name: "large", Values: make([]string, resolverContextLimit+1)}}
	_, err = Resolver(p, pl)
	require.ErrorContains(t, err, "4096")
	p.Config.Axes = []config.Axis{{Name: "deferred", Source: "loaded-later.yaml"}}
	_, err = Resolver(p, pl)
	require.NoError(t, err)
}

type localResolverSchemas struct{}

func (localResolverSchemas) Load(url string) (any, error) {
	return nil, fmt.Errorf("no remote schema fetch: %s", url)
}

func assertResolverSchema(t *testing.T, files map[string][]byte) {
	t.Helper()
	const schemaURL = "https://www.designtokens.org/schemas/2025.10/resolver.json"
	const formatURL = "https://www.designtokens.org/schemas/2025.10/format.json"
	data, err := os.ReadFile("testdata/dtcg-2025.10/resolver.schema.json")
	require.NoError(t, err)
	assert.Equal(t, "a5acd14318f3c347ea2d12b4ab0f873d1340e74e957c454d112672e58b1da977", fmt.Sprintf("%x", sha256.Sum256(data)))
	raw, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	require.NoError(t, err)
	compiler := jsonschema.NewCompiler()
	compiler.UseLoader(localResolverSchemas{})
	// The official bundle includes the exact format and resolver subresources.
	require.NoError(t, compiler.AddResource(schemaURL, raw))
	definitions := raw.(map[string]any)["definitions"].(map[string]any)
	for id, definition := range definitions {
		require.NoError(t, compiler.AddResource(id, definition))
	}
	resolver, err := compiler.Compile(schemaURL)
	require.NoError(t, err)
	format, err := compiler.Compile(formatURL)
	require.NoError(t, err)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		document, err := jsonschema.UnmarshalJSON(bytes.NewReader(files[name]))
		require.NoError(t, err, name)
		if name == resolverTestFile {
			require.NoError(t, resolver.Validate(document), name)
		} else {
			require.NoError(t, format.Validate(document), name)
		}
	}
}

func testResolverObject(t *testing.T, data []byte) map[string]any {
	t.Helper()
	var object map[string]any
	require.NoError(t, json.Unmarshal(data, &object))
	return object
}

// compareResolverContexts resolves the standard document independently of its
// producer. It loads references, merges whole DTCG tokens in order, then
// follows alias values recursively in the complete merged graph.
func compareResolverContexts(t *testing.T, p *project.Project, files map[string][]byte) {
	t.Helper()
	document := testResolverObject(t, files[resolverTestFile])
	modifiers := document["modifiers"].(map[string]any)
	axes := []string{}
	for _, axis := range p.Config.Axes {
		if !axis.Deferred() {
			axes = append(axes, axis.Name)
		}
	}
	contexts := p.Config.Contexts(axes)
	require.NotEmpty(t, contexts)
	for _, context := range contexts {
		selected := map[string]string{}
		pairs := []string{}
		for _, name := range slices.Sorted(maps.Keys(context)) {
			selected[name] = context[name]
			pairs = append(pairs, name+":"+context[name])
		}
		if _, combined := modifiers["airframe-combined"]; combined {
			selected["airframe-combined"] = strings.Join(pairs, "+")
		}
		merged := referenceMerge(t, document, files, selected)
		for _, name := range slices.Sorted(maps.Keys(p.Tokens.Tokens)) {
			token := p.Tokens.Tokens[name]
			if token.Retired {
				continue
			}
			key := strings.Join(token.Path, ".")
			require.Contains(t, merged, key)
			actual := resolveReferenceValue(t, merged, merged[key], map[string]bool{key: true})
			expected, err := p.Tokens.Resolve(name, context)
			require.NoError(t, err, pairs, name)
			bytes, err := json.Marshal(DTCGValue(expected.Lit))
			require.NoError(t, err)
			var expectedValue any
			require.NoError(t, json.Unmarshal(bytes, &expectedValue))
			assert.Equal(t, expectedValue, actual, "%v %s", pairs, name)
		}
	}
}

func referenceMerge(t *testing.T, document map[string]any, files map[string][]byte, context map[string]string) map[string]any {
	t.Helper()
	sets := document["sets"].(map[string]any)
	modifiers := document["modifiers"].(map[string]any)
	tokens := map[string]any{}
	keyOf := func(ref, prefix string) string {
		require.True(t, strings.HasPrefix(ref, prefix), ref)
		p, err := url.PathUnescape(strings.TrimPrefix(ref, prefix))
		require.NoError(t, err)
		return strings.ReplaceAll(strings.ReplaceAll(p, "~1", "/"), "~0", "~")
	}
	var addSources func([]any)
	addSources = func(sources []any) {
		for _, entry := range sources {
			reference := entry.(map[string]any)["$ref"].(string)
			if strings.HasPrefix(reference, "#/sets/") {
				set := sets[keyOf(reference, "#/sets/")].(map[string]any)
				addSources(set["sources"].([]any))
				continue
			}
			data := files[path.Join(path.Dir(resolverTestFile), reference)]
			require.NotEmpty(t, data, reference)
			flattenReferenceTokens(testResolverObject(t, data), "", tokens)
		}
	}
	for _, item := range document["resolutionOrder"].([]any) {
		ref := item.(map[string]any)["$ref"].(string)
		if strings.HasPrefix(ref, "#/modifiers/") {
			name := keyOf(ref, "#/modifiers/")
			modifier := modifiers[name].(map[string]any)
			contexts := modifier["contexts"].(map[string]any)
			require.Contains(t, contexts, context[name])
			addSources(contexts[context[name]].([]any))
		} else {
			addSources([]any{item})
		}
	}
	return tokens
}
func flattenReferenceTokens(group map[string]any, prefix string, result map[string]any) {
	if value, ok := group["$value"]; ok {
		result[prefix] = value
		return
	}
	for name, child := range group {
		if strings.HasPrefix(name, "$") {
			continue
		}
		key := name
		if prefix != "" {
			key = prefix + "." + name
		}
		flattenReferenceTokens(child.(map[string]any), key, result)
	}
}
func resolveReferenceValue(t *testing.T, merged map[string]any, value any, active map[string]bool) any {
	t.Helper()
	switch value := value.(type) {
	case string:
		if strings.HasPrefix(value, "{") && strings.HasSuffix(value, "}") {
			target := value[1 : len(value)-1]
			require.False(t, active[target], "reference cycle %s", target)
			require.Contains(t, merged, target)
			active[target] = true
			resolved := resolveReferenceValue(t, merged, merged[target], active)
			delete(active, target)
			return resolved
		}
	case map[string]any:
		resolved := map[string]any{}
		for key, item := range value {
			resolved[key] = resolveReferenceValue(t, merged, item, active)
		}
		return resolved
	case []any:
		resolved := make([]any, len(value))
		for index, item := range value {
			resolved[index] = resolveReferenceValue(t, merged, item, active)
		}
		return resolved
	}
	return value
}
