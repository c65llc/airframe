// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package tokens

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/schema"
)

const (
	baseSemantic = "extends/reef-ui/design-system/tokens/semantic.tokens.json"
	basePalette  = "extends/reef-ui/design-system/tokens/palette.tokens.json"
)

// baseFiles is a read-only base: ink is locked, page-inset is overridable
// and has a dark value, azure-500 is a primitive the app may build on.
func baseFiles() map[string][]byte {
	return map[string][]byte{
		baseSemantic: []byte(`{
  "ink": { "$type": "color",
    "$value": { "colorSpace": "oklch", "components": [0.2, 0, 0] },
    "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } },
  "page-inset": { "$type": "dimension",
    "$value": { "value": 24, "unit": "px" },
    "$extensions": { "com.c65llc.airframe": { "tier": "semantic", "overridable": true,
      "modes": { "appearance:dark": { "value": 24, "unit": "px" } } } } }
}`),
		basePalette: []byte(`{
  "azure-500": { "$type": "color",
    "$value": { "colorSpace": "oklch", "components": [0.6, 0.15, 250] },
    "$extensions": { "com.c65llc.airframe": { "tier": "core" } } }
}`),
	}
}

// parseLayers parses app files over baseFiles with declared overrides.
func parseLayers(t *testing.T, app map[string]string, declared ...string) (*Set, []diag.Diagnostic) {
	t.Helper()
	raw := map[string][]byte{}
	for k, v := range app {
		raw[k] = []byte(v)
	}
	l := Layers{Base: baseFiles(), Declared: map[string]bool{}}
	for _, name := range declared {
		l.Declared[name] = true
	}
	s, ds := ParseLayers(testConfig(), raw, l)
	require.NotNil(t, s)
	return s, ds
}

func TestBaseParsedFirst(t *testing.T) {
	s, ds := parseLayers(t, map[string]string{
		"a.tokens.json": `{ "gap": { "$type": "number", "$value": 4 } }`,
	})
	require.Empty(t, ds)
	ink := s.Tokens["ink"]
	require.NotNil(t, ink)
	assert.Equal(t, "base", ink.Layer)
	assert.Equal(t, baseSemantic, ink.File)
	assert.False(t, ink.Overridable)
	assert.True(t, s.Tokens["page-inset"].Overridable)
	assert.Equal(t, "", s.Tokens["gap"].Layer)
	assert.Equal(t, []string{"azure-500", "ink", "page-inset", "gap"}, s.Order, "base files come first")
	assert.Empty(t, s.Restated())
}

func TestAppRestatesLockedBaseToken(t *testing.T) {
	s, ds := parseLayers(t, map[string]string{
		"semantic.tokens.json": `{ "ink": { "$type": "color",
  "$value": { "colorSpace": "oklch", "components": [0.9, 0, 0] } } }`,
	}, "ink")
	d := only(t, ds, "token-base-collision")
	assert.Equal(t, "semantic.tokens.json", d.File)
	assert.Equal(t, 1, d.Line)
	assert.Contains(t, d.Message, baseSemantic)
	assert.Contains(t, d.Message, "semantic.tokens.json")
	assert.Contains(t, d.Message, `"ink"`)
	ink := s.Tokens["ink"]
	assert.False(t, ink.Overridden)
	assert.Equal(t, baseSemantic, s.FileOf(ink.Default))
	assert.True(t, s.Restated()["ink"])
}

func TestOverrideUndeclared(t *testing.T) {
	s, ds := parseLayers(t, map[string]string{
		"semantic.tokens.json": `{ "page-inset": { "$value": { "value": 16, "unit": "px" } } }`,
	})
	d := only(t, ds, "override-undeclared")
	assert.Equal(t, "semantic.tokens.json", d.File)
	assert.Contains(t, d.Message, `"page-inset"`)
	tok := s.Tokens["page-inset"]
	assert.Equal(t, 24.0, tok.Default.Lit.(Dim).V)
	assert.False(t, tok.Overridden)
}

func TestOverridePerKey(t *testing.T) {
	s, ds := parseLayers(t, map[string]string{
		"semantic.tokens.json": `{ "page-inset": { "$value": { "value": 16, "unit": "px" } } }`,
	}, "page-inset")
	require.Empty(t, ds)
	tok := s.Tokens["page-inset"]
	assert.Equal(t, Dim{V: 16, Unit: "px"}, tok.Default.Lit)
	assert.Equal(t, "semantic.tokens.json", s.FileOf(tok.Default))
	dark := tok.Modes["appearance:dark"]
	require.NotNil(t, dark)
	assert.Equal(t, Dim{V: 24, Unit: "px"}, dark.Lit, "a key the app doesn't give keeps the base value")
	assert.Equal(t, baseSemantic, s.FileOf(dark))
	assert.True(t, tok.Overridden)
	assert.Equal(t, "base", tok.Layer)
	assert.Equal(t, baseSemantic, tok.File, "the token is still located at its base declaration")
	assert.Equal(t, map[string]bool{"page-inset": true}, s.Restated())
}

func TestOverrideDarkOnly(t *testing.T) {
	s, ds := parseLayers(t, map[string]string{
		"themes/dark.tokens.json": `{ "$extensions": { "com.c65llc.airframe": { "mode": "appearance:dark" } },
  "page-inset": { "$value": { "value": 12, "unit": "px" } } }`,
	}, "page-inset")
	require.Empty(t, ds)
	tok := s.Tokens["page-inset"]
	assert.Equal(t, Dim{V: 24, Unit: "px"}, tok.Default.Lit)
	assert.Equal(t, Dim{V: 12, Unit: "px"}, tok.Modes["appearance:dark"].Lit)
	assert.True(t, tok.Overridden)
}

func TestOverrideTwiceInAppConflicts(t *testing.T) {
	_, ds := parseLayers(t, map[string]string{
		"a.tokens.json": `{ "page-inset": { "$value": { "value": 16, "unit": "px" } } }`,
		"b.tokens.json": `{ "page-inset": { "$value": { "value": 12, "unit": "px" } } }`,
	}, "page-inset")
	d := only(t, ds, "token-duplicate")
	assert.Contains(t, d.Message, "a.tokens.json")
	assert.Contains(t, d.Message, "b.tokens.json")
}

func TestModeFileRestatingBaseToken(t *testing.T) {
	s, ds := parseLayers(t, map[string]string{
		"themes/dark.tokens.json": `{ "$extensions": { "com.c65llc.airframe": { "mode": "appearance:dark" } },
  "ink": { "$value": { "colorSpace": "oklch", "components": [0.95, 0, 0] } } }`,
	})
	d := only(t, ds, "token-base-collision")
	assert.Equal(t, "themes/dark.tokens.json", d.File)
	assert.Contains(t, d.Message, baseSemantic)
	assert.Empty(t, s.Tokens["ink"].Modes)
}

func TestOverridableOnlyFirstDeclaration(t *testing.T) {
	s, ds := parseLayers(t, map[string]string{
		"semantic.tokens.json": `{ "page-inset": { "$value": { "value": 16, "unit": "px" },
  "$extensions": { "com.c65llc.airframe": { "overridable": false } } } }`,
	}, "page-inset")
	d := only(t, ds, "schema-invalid")
	assert.Equal(t, `only $value, modes and density may appear on an override of "page-inset"`, d.Message)
	assert.Equal(t, "page-inset.$extensions.com.c65llc.airframe.overridable", d.Path)
	assert.True(t, s.Tokens["page-inset"].Overridable)
}

func TestOverridableParsed(t *testing.T) {
	s := mustParse(t, map[string]string{"a.tokens.json": `{ "x": { "$type": "number", "$value": 1,
  "$extensions": { "com.c65llc.airframe": { "overridable": true } } } }`})
	assert.True(t, s.Tokens["x"].Overridable)
	assert.Equal(t, "", s.Tokens["x"].Layer)

	_, ds := parse(t, map[string]string{"a.tokens.json": `{ "x": { "$type": "number", "$value": 1,
  "$extensions": { "com.c65llc.airframe": { "overridable": "yes" } } } }`})
	d := only(t, ds, "schema-invalid")
	assert.Equal(t, "overridable must be true or false", d.Message)
}

func TestAppAliasesBasePrimitive(t *testing.T) {
	s, ds := parseLayers(t, map[string]string{
		"semantic.tokens.json": `{ "chart-1": { "$type": "color", "$value": "{azure-500}",
  "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } } }`,
	})
	require.Empty(t, ds)
	v, err := s.Resolve("chart-1", ctx("wiki", "light"))
	require.NoError(t, err)
	assert.Equal(t, s.Tokens["azure-500"].Default.Lit, v.Lit)
	assert.Empty(t, s.Check())
}

func TestParseIsParseLayersWithoutBase(t *testing.T) {
	files := map[string][]byte{"a.tokens.json": []byte(`{ "x": { "$type": "number", "$value": 1 } }`)}
	a, ads := Parse(testConfig(), files)
	b, bds := ParseLayers(testConfig(), files, Layers{})
	assert.Equal(t, ads, bds)
	assert.Equal(t, a.Order, b.Order)
	assert.Equal(t, a.Tokens["x"].Default, b.Tokens["x"].Default)
	assert.Equal(t, "", b.Tokens["x"].Layer)
}

func TestSchemaOverridable(t *testing.T) {
	var ok, bad any
	require.NoError(t, json.Unmarshal([]byte(`{ "x": { "$type": "number", "$value": 1,
  "$extensions": { "com.c65llc.airframe": { "overridable": true } } } }`), &ok))
	assert.Empty(t, schema.Validate("tokens", ok))
	require.NoError(t, json.Unmarshal([]byte(`{ "x": { "$type": "number", "$value": 1,
  "$extensions": { "com.c65llc.airframe": { "overridable": "yes" } } } }`), &bad))
	assert.NotEmpty(t, schema.Validate("tokens", bad))
}

func TestOverrideModeValuesInline(t *testing.T) {
	s, ds := parseLayers(t, map[string]string{
		"semantic.tokens.json": `{ "page-inset": { "$extensions": { "com.c65llc.airframe": {
  "modes": { "appearance:dark": { "value": 12, "unit": "px" } } } } } }`,
	}, "page-inset")
	require.Empty(t, ds)
	tok := s.Tokens["page-inset"]
	assert.Equal(t, Dim{V: 24, Unit: "px"}, tok.Default.Lit, "no $value keeps the base's default")
	assert.Equal(t, baseSemantic, s.FileOf(tok.Default))
	assert.Equal(t, Dim{V: 12, Unit: "px"}, tok.Modes["appearance:dark"].Lit)
	assert.Equal(t, "semantic.tokens.json", s.FileOf(tok.Modes["appearance:dark"]))
	assert.True(t, tok.Overridden)
}

func TestOverrideModeValuesInlineStillNeedDeclaring(t *testing.T) {
	_, ds := parseLayers(t, map[string]string{
		"semantic.tokens.json": `{ "page-inset": { "$extensions": { "com.c65llc.airframe": {
  "modes": { "appearance:dark": { "value": 12, "unit": "px" } } } } } }`,
	})
	only(t, ds, "override-undeclared")
}

func TestModeValuesWithoutAnyDefault(t *testing.T) {
	_, ds := parseLayers(t, map[string]string{
		"semantic.tokens.json": `{ "gap": { "$type": "number", "$extensions": { "com.c65llc.airframe": {
  "modes": { "appearance:dark": 4 } } } } }`,
	})
	d := only(t, ds, "schema-invalid")
	assert.Contains(t, d.Message, `"gap"`)
	assert.Contains(t, d.Message, "$value")
}

func TestModeValuesForAnAppTokenDeclaredElsewhere(t *testing.T) {
	s, ds := parseLayers(t, map[string]string{
		"a.tokens.json":      `{ "gap": { "$type": "number", "$value": 8 } }`,
		"0-dark.tokens.json": `{ "gap": { "$extensions": { "com.c65llc.airframe": { "modes": { "appearance:dark": 4 } } } } }`,
	})
	require.Empty(t, ds)
	assert.Equal(t, 4.0, s.Tokens["gap"].Modes["appearance:dark"].Lit)
}

func TestExtensionOnAGroupWithTokensStaysAnError(t *testing.T) {
	_, ds := parseLayers(t, map[string]string{
		"a.tokens.json": `{ "space": { "$extensions": { "com.c65llc.airframe": { "modes": { "appearance:dark": 4 } } },
  "gap": { "$type": "number", "$value": 8 } } }`,
	})
	d := only(t, ds, "schema-invalid")
	assert.Contains(t, d.Message, "not allowed on a group")
}

// A theme file gives each token's $value for its mode, so mode values
// alone have no place in one: give them in a base file.
func TestModeValuesAloneInAModeFileAreAnError(t *testing.T) {
	_, ds := parseLayers(t, map[string]string{
		"a.tokens.json": `{ "gap": { "$type": "number", "$value": 8 } }`,
		"dark.tokens.json": `{ "$extensions": { "com.c65llc.airframe": { "mode": "appearance:dark" } },
  "gap": { "$extensions": { "com.c65llc.airframe": { "density": { "compact": 4 } } } } }`,
	})
	d := only(t, ds, "schema-invalid")
	assert.Contains(t, d.Message, `"gap"`)
	assert.Contains(t, d.Message, "appearance:dark")
}

// One file declares a token once: mode values alone go in a file other
// than the declaration's, and at most once a file, so every edit and
// rename has one place for them.
func TestModeValuesAloneTwiceInOneFileAreAnError(t *testing.T) {
	_, ds := parseLayers(t, map[string]string{
		"a.tokens.json": `{ "gray": { "50": { "$type": "number", "$value": 8 } },
  "gray-50": { "$extensions": { "com.c65llc.airframe": { "modes": { "appearance:dark": 4 } } } } }`,
	})
	d := only(t, ds, "schema-invalid")
	assert.Contains(t, d.Message, `"gray-50"`)
	assert.Contains(t, d.Message, "a.tokens.json")

	_, ds = parseLayers(t, map[string]string{
		"a.tokens.json": `{ "gray-50": { "$type": "number", "$value": 8 } }`,
		"b.tokens.json": `{ "gray-50": { "$extensions": { "com.c65llc.airframe": { "modes": { "appearance:dark": 4 } } } },
  "gray": { "50": { "$extensions": { "com.c65llc.airframe": { "modes": { "appearance:light": 6 } } } } } }`,
	})
	d = only(t, ds, "schema-invalid")
	assert.Contains(t, d.Message, "b.tokens.json")
}
