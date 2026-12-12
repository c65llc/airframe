// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package tokens

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/schema"
)

// compositeScale is a scale for composites to alias: a family, sizes (body
// varying by appearance), a weight, spacing, a leading, a colour, a width
// and a stroke style.
const compositeScale = `{
  "sans": { "$type": "fontFamily", "$value": ["Inter", "sans-serif"] },
  "size": { "$type": "dimension",
    "body": { "$value": { "value": 16, "unit": "px" },
      "$extensions": { "com.c65llc.airframe": { "modes": { "appearance:dark": { "value": 17, "unit": "px" } } } } } },
  "bold": { "$type": "fontWeight", "$value": "bold" },
  "tight": { "$type": "dimension", "$value": { "value": -0.5, "unit": "px" } },
  "leading": { "$type": "number", "$value": 1.4 },
  "ink": { "$type": "color", "$value": { "colorSpace": "oklch", "components": [0.2, 0, 0] } },
  "thin": { "$type": "dimension", "$value": { "value": 1, "unit": "px" } },
  "solid": { "$type": "strokeStyle", "$value": "solid" }
}`

func TestCompositeParse(t *testing.T) {
	s := mustParse(t, map[string]string{
		"scale.tokens.json": compositeScale,
		"c.tokens.json": `{
  "heading": { "$type": "typography", "$value": {
    "fontFamily": "{sans}", "fontSize": { "value": 2, "unit": "rem" }, "fontWeight": 700,
    "letterSpacing": "{tight}", "lineHeight": 1.2 } },
  "edge": { "$type": "border", "$value": {
    "color": { "colorSpace": "srgb", "hex": "#000000" }, "width": "{thin}", "style": "dashed" } }
}`,
	})
	h, ok := s.Tokens["heading"].Default.Lit.(Composite)
	require.True(t, ok)
	assert.Equal(t, "typography", h.Type)
	var keys []string
	for _, p := range h.Parts {
		keys = append(keys, p.Key)
	}
	assert.Equal(t, []string{"fontFamily", "fontSize", "fontWeight", "letterSpacing", "lineHeight"}, keys)
	assert.Equal(t, "sans", h.Part("fontFamily").Alias)
	assert.Equal(t, Dim{2, "rem"}, h.Part("fontSize").Lit)
	assert.Equal(t, 700.0, h.Part("fontWeight").Lit)
	assert.Equal(t, 1.2, h.Part("lineHeight").Lit)
	e := s.Tokens["edge"].Default.Lit.(Composite)
	assert.Equal(t, StrokeStyle("dashed"), e.Part("style").Lit)
	assert.Equal(t, "thin", e.Part("width").Alias)

	refs := s.Tokens["heading"].Default.Refs()
	require.Len(t, refs, 2)
	assert.Equal(t, "fontFamily", refs[0].Part)
	assert.Equal(t, "fontFamily", refs[0].Type)
	assert.Equal(t, "letterSpacing", refs[1].Part)
	assert.Equal(t, "dimension", refs[1].Type)
	assert.Equal(t, s.Tokens["heading"].Default, refs[1].Owner)
}

func TestCompositeShapeErrors(t *testing.T) {
	for name, tc := range map[string]struct{ typ, value, msg string }{
		"missing part":     {"typography", `{ "fontFamily": "x", "fontSize": { "value": 1, "unit": "rem" }, "fontWeight": 400, "letterSpacing": { "value": 0, "unit": "px" } }`, "needs lineHeight"},
		"unknown key":      {"border", `{ "color": "{ink}", "width": "{thin}", "style": "solid", "radius": 2 }`, `unknown key "radius"`},
		"not an object":    {"border", `[1, 2]`, "a border must be an alias or an object"},
		"bad part":         {"typography", `{ "fontFamily": "x", "fontSize": 12, "fontWeight": 400, "letterSpacing": { "value": 0, "unit": "px" }, "lineHeight": 1 }`, "dimension"},
		"relative colour":  {"border", `{ "color": { "colorSpace": "oklch", "from": "{ink}", "components": ["l", "c", "h"] }, "width": "{thin}", "style": "solid" }`, "relative colour"},
		"stroke object":    {"border", `{ "color": "{ink}", "width": "{thin}", "style": { "dashArray": [], "lineCap": "round" } }`, "not supported"},
		"stroke keyword":   {"strokeStyle", `"wavy"`, "strokeStyle must be one of"},
		"empty alias part": {"typography", `{ "fontFamily": "{a..b}", "fontSize": { "value": 1, "unit": "rem" }, "fontWeight": 400, "letterSpacing": { "value": 0, "unit": "px" }, "lineHeight": 1 }`, "empty path segment"},
	} {
		t.Run(name, func(t *testing.T) {
			_, ds := parse(t, map[string]string{
				"scale.tokens.json": compositeScale,
				"c.tokens.json":     `{ "c": { "$type": "` + tc.typ + `", "$value": ` + tc.value + ` } }`,
			})
			d := only(t, ds, "schema-invalid")
			assert.Contains(t, d.Message, tc.msg)
		})
	}
}

func TestCompositeResolvesParts(t *testing.T) {
	s := mustParse(t, map[string]string{
		"scale.tokens.json": compositeScale,
		"c.tokens.json": `{
  "body": { "$type": "typography", "$value": {
    "fontFamily": "{sans}", "fontSize": "{size.body}", "fontWeight": "{bold}",
    "letterSpacing": "{tight}", "lineHeight": "{leading}" } },
  "copy": { "$type": "typography", "$value": "{body}" }
}`,
	})
	light, err := s.Resolve("copy", config.Context{"appearance": "light"})
	require.NoError(t, err)
	c := light.Lit.(Composite)
	for _, p := range c.Parts {
		assert.Empty(t, p.V.Alias, "%s is resolved", p.Key)
	}
	assert.Equal(t, []string{"Inter", "sans-serif"}, c.Part("fontFamily").Lit)
	assert.Equal(t, Dim{16, "px"}, c.Part("fontSize").Lit)
	assert.Equal(t, 700.0, c.Part("fontWeight").Lit)
	dark, err := s.Resolve("copy", config.Context{"appearance": "dark"})
	require.NoError(t, err)
	assert.Equal(t, Dim{17, "px"}, dark.Lit.(Composite).Part("fontSize").Lit, "a part follows its target's mode")

	again, err := s.Resolve("body", config.Context{"appearance": "light"})
	require.NoError(t, err)
	assert.Same(t, light, again, "the same values resolve to the same pointer")
	assert.Contains(t, s.reach("body"), "size-body", "a part's target is reachable")
}

func TestCompositeLiteralResolvesToItself(t *testing.T) {
	s := mustParse(t, map[string]string{"c.tokens.json": `{
  "edge": { "$type": "border", "$value": {
    "color": { "colorSpace": "oklch", "components": [0.2, 0, 0] }, "width": { "value": 1, "unit": "px" }, "style": "solid" } }
}`})
	v, err := s.Resolve("edge", config.Context{})
	require.NoError(t, err)
	assert.Same(t, s.Tokens["edge"].Default, v)
}

func TestCompositePartChecks(t *testing.T) {
	s := mustParse(t, map[string]string{
		"scale.tokens.json": compositeScale,
		"c.tokens.json": `{
  "edge": { "$type": "border", "$value": {
    "color": "{ink}", "width": "{ink}", "style": "{missing}" } }
}`,
	})
	ds := s.Check()
	require.Len(t, ds, 2, "%v", ds)
	assert.Equal(t, "alias-type-mismatch", ds[0].Rule)
	assert.Contains(t, ds[0].Message, `token "edge" width (dimension) aliases "ink" (color`)
	assert.Equal(t, "c.tokens.json", ds[0].File)
	assert.Equal(t, 3, ds[0].Line)
	assert.Equal(t, "alias-unresolved", ds[1].Rule)
	assert.Contains(t, ds[1].Message, `token "edge" style aliases "missing"`)

	_, err := s.Resolve("edge", config.Context{})
	assert.ErrorContains(t, err, "width")
}

// TestCompositePartAliasingItselfEnds: a part aliasing its own composite
// is a type mismatch, and resolving it ends with an error, not a loop.
func TestCompositePartAliasingItselfEnds(t *testing.T) {
	s := mustParse(t, map[string]string{
		"scale.tokens.json": compositeScale,
		"c.tokens.json":     `{ "edge": { "$type": "border", "$value": { "color": "{ink}", "width": "{edge}", "style": "solid" } } }`,
	})
	_, err := s.Resolve("edge", config.Context{})
	assert.ErrorContains(t, err, "resolves to no dimension")
	assert.Equal(t, []string{"alias-type-mismatch"}, rules(s.Check()))
}

// TestCompositeSameValueIgnoresLines: two mode values that write the same
// composite on different lines are the same value, so no mode-ambiguous.
func TestCompositeSameValueIgnoresLines(t *testing.T) {
	a := mustParse(t, map[string]string{"a.tokens.json": `{ "e": { "$type": "border", "$value": { "color": { "colorSpace": "oklch", "components": [0.2, 0, 0] }, "width": { "value": 1, "unit": "px" }, "style": "solid" } } }`})
	b := mustParse(t, map[string]string{"a.tokens.json": `{
  "e": { "$type": "border",
    "$value": { "color": { "colorSpace": "oklch", "components": [0.2, 0, 0] },
      "width": { "value": 1, "unit": "px" }, "style": "solid" } } }`})
	assert.True(t, SameValue(a.Tokens["e"].Default, b.Tokens["e"].Default))
	c := mustParse(t, map[string]string{"a.tokens.json": `{ "e": { "$type": "border", "$value": { "color": { "colorSpace": "oklch", "components": [0.2, 0, 0] }, "width": { "value": 2, "unit": "px" }, "style": "solid" } } }`})
	assert.False(t, SameValue(a.Tokens["e"].Default, c.Tokens["e"].Default))
}

// TestCompositeHexChecked: a border colour's hex is kept for
// color-hex-mismatch, as a colour token's is.
func TestCompositeHexChecked(t *testing.T) {
	s := mustParse(t, map[string]string{"a.tokens.json": `{ "e": { "$type": "border", "$value": {
  "color": { "colorSpace": "srgb", "components": [1, 0, 0], "hex": "#00ff00" }, "width": { "value": 1, "unit": "px" }, "style": "solid" } } }`})
	require.Len(t, s.Tokens["e"].Default.Hexes, 1)
	assert.Equal(t, "e.$value.color.hex", s.Tokens["e"].Default.Hexes[0].Path)
}

func TestCompositeSchema(t *testing.T) {
	var doc any
	require.NoError(t, json.Unmarshal([]byte(`{
  "t": { "$type": "typography", "$value": { "fontFamily": "{sans}", "fontSize": { "value": 1, "unit": "rem" }, "fontWeight": "bold", "letterSpacing": { "value": 0, "unit": "px" }, "lineHeight": 1.5 } },
  "b": { "$type": "border", "$value": { "color": { "colorSpace": "oklch", "components": [0.2, 0, 0] }, "width": "{thin}", "style": "dotted" } },
  "s": { "$type": "strokeStyle", "$value": "double" }
}`), &doc))
	assert.Empty(t, schema.Validate("tokens", doc))
	require.NoError(t, json.Unmarshal([]byte(`{ "b": { "$type": "border", "$value": { "color": "{ink}", "width": "{thin}" } } }`), &doc))
	assert.NotEmpty(t, schema.Validate("tokens", doc), "every part is required")
}
