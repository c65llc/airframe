// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package tokens

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/schema"
)

// srgbTokens writes one colour in each of the sRGB spellings, beside its
// OKLCH twin as airframe import would write #3366ff.
const srgbTokens = `{
  "c": { "$type": "color",
    "comps": { "$value": { "colorSpace": "srgb", "components": [0.2, 0.4, 1] } },
    "hex": { "$value": { "colorSpace": "srgb", "hex": "#3366FF" } },
    "short": { "$value": { "colorSpace": "srgb", "hex": "#36f" } },
    "both": { "$value": { "colorSpace": "srgb", "components": [0.2, 0.4, 1], "hex": "#3366ff" } },
    "veil": { "$value": { "colorSpace": "srgb", "hex": "#3366ff80" } },
    "veil-alpha": { "$value": { "colorSpace": "srgb", "hex": "#3366ff80", "alpha": 0.25 } },
    "veil-comps": { "$value": { "colorSpace": "srgb", "components": [0.2, 0.4, 1], "alpha": 0.5 } },
    "grey": { "$value": { "colorSpace": "srgb", "hex": "#808080" } },
    "white": { "$value": { "colorSpace": "srgb", "components": [1, 1, 1] } },
    "black": { "$value": { "colorSpace": "srgb", "hex": "#000" } }
  }
}`

func TestSRGBColourIsOKLCHOnceRead(t *testing.T) {
	s := mustParse(t, map[string]string{"a.tokens.json": srgbTokens})
	assert.Empty(t, s.Check())
	want := color.OKLCH{L: 0.572594, C: 0.233752, H: 265.283559, Alpha: 1}
	for _, name := range []string{"c-comps", "c-hex", "c-short", "c-both"} {
		assert.Equal(t, want, s.Tokens[name].Default.Lit, name)
	}
	assert.Equal(t, 0.501961, s.Tokens["c-veil"].Default.Lit.(color.OKLCH).Alpha, "an 8-digit hex alone gives the alpha (0x80/255)")
	assert.Equal(t, 0.25, s.Tokens["c-veil-alpha"].Default.Lit.(color.OKLCH).Alpha, "an alpha key wins over the hex's")
	assert.Equal(t, 0.5, s.Tokens["c-veil-comps"].Default.Lit.(color.OKLCH).Alpha)

	grey := s.Tokens["c-grey"].Default.Lit.(color.OKLCH)
	assert.Equal(t, color.OKLCH{L: 0.599871, C: 0, H: 0, Alpha: 1}, grey, "a grey is achromatic: no chroma, hue 0")
	assert.Equal(t, color.OKLCH{L: 1, Alpha: 1}, s.Tokens["c-white"].Default.Lit)
	assert.Equal(t, color.OKLCH{Alpha: 1}, s.Tokens["c-black"].Default.Lit)

	// Back to sRGB, every spelling is the colour it was written as.
	r, g, b := want.ToSRGB(color.CSSColor4)
	assert.Equal(t, [3]int{0x33, 0x66, 0xff}, [3]int{byte8(r), byte8(g), byte8(b)})

	// Only a hex beside components (or an alpha beside an 8-digit hex) is
	// kept for color-hex-mismatch; a hex that is the colour is not.
	for name, n := range map[string]int{"c-comps": 0, "c-hex": 0, "c-veil": 0, "c-both": 1, "c-veil-alpha": 1} {
		assert.Len(t, s.Tokens[name].Default.Hexes, n, name)
	}
	h := s.Tokens["c-both"].Default.Hexes[0]
	assert.Equal(t, "#3366ff", h.Hex)
	assert.Equal(t, 6, h.Line)
	assert.Equal(t, "c.both.$value.hex", h.Path)
	assert.Empty(t, h.Mismatch())
	assert.Equal(t, "#3366ff40", s.Tokens["c-veil-alpha"].Default.Hexes[0].Mismatch())
}

func TestSRGBColourShape(t *testing.T) {
	for _, tc := range []struct{ value, want string }{
		{`{ "colorSpace": "srgb" }`, "an srgb color needs components [R, G, B] or a hex"},
		{`{ "colorSpace": "srgb", "components": [255, 0, 0] }`, "srgb components must be [R, G, B], each a number from 0 to 1"},
		{`{ "colorSpace": "srgb", "components": [1, 0] }`, "srgb components must be [R, G, B]"},
		{`{ "colorSpace": "srgb", "components": [1, 0, "0"] }`, "srgb components must be [R, G, B]"},
		{`{ "colorSpace": "srgb", "hex": "3366ff" }`, `hex must be a CSS hex colour, "#rrggbb" or "#rrggbbaa"`},
		{`{ "colorSpace": "srgb", "hex": "#3366f" }`, "hex must be a CSS hex colour"},
		{`{ "colorSpace": "srgb", "hex": "#3366gg" }`, "hex must be a CSS hex colour"},
		{`{ "colorSpace": "srgb", "hex": "#+3366f" }`, "hex must be a CSS hex colour"},
		{`{ "colorSpace": "srgb", "hex": 3366 }`, "hex must be a CSS hex colour"},
		{`{ "colorSpace": "oklch", "components": [0.5, 0.1, 250], "hex": "blue" }`, "hex must be a CSS hex colour"},
		{`{ "colorSpace": "srgb", "hex": "#fff", "alpha": 2 }`, "alpha must be a number between 0 and 1"},
		{`{ "colorSpace": "rgb", "components": [1, 0, 0] }`, `colorSpace must be "oklch" or "srgb"`},
		{`{ "colorSpace": "srgb", "hex": "#fff", "mix": 1 }`, `unknown key "mix"`},
	} {
		_, ds := parse(t, map[string]string{"a.tokens.json": `{ "x": { "$type": "color", "$value": ` + tc.value + ` } }`})
		d := only(t, ds, "schema-invalid")
		assert.Contains(t, d.Message, tc.want, tc.value)

		// The token schema refuses what the parser refuses.
		var doc any
		require.NoError(t, json.Unmarshal([]byte(`{ "x": { "$type": "color", "$value": `+tc.value+` } }`), &doc))
		assert.NotEmpty(t, schema.Validate("tokens", doc), tc.value)
	}
	var doc any
	require.NoError(t, json.Unmarshal([]byte(srgbTokens), &doc))
	assert.Empty(t, schema.Validate("tokens", doc), "the token schema takes every sRGB spelling")
}

// A shadow layer's colour may be sRGB too, and its hex is kept.
func TestSRGBShadowColour(t *testing.T) {
	s := mustParse(t, map[string]string{"a.tokens.json": `{ "lift": { "$type": "shadow", "$value": {
  "color": { "colorSpace": "srgb", "components": [0, 0, 0], "alpha": 0.2, "hex": "#00000033" },
  "offsetX": { "value": 0, "unit": "px" }, "offsetY": { "value": 1, "unit": "px" },
  "blur": { "value": 2, "unit": "px" }, "spread": { "value": 0, "unit": "px" } } } }`})
	sh := s.Tokens["lift"].Default.Lit.([]Shadow)
	assert.Equal(t, color.OKLCH{Alpha: 0.2}, sh[0].Color)
	require.Len(t, s.Tokens["lift"].Default.Hexes, 1)
	assert.Equal(t, "lift.$value.color.hex", s.Tokens["lift"].Default.Hexes[0].Path)
	assert.Empty(t, s.Tokens["lift"].Default.Hexes[0].Mismatch(), "0.2 × 255 = 51 = 0x33")
}

// An sRGB token is OKLCH once read, so it may be a relative colour's
// source; from itself stays OKLCH.
func TestRelativeColourFromSRGB(t *testing.T) {
	s := mustParse(t, map[string]string{"a.tokens.json": `{
  "brand": { "$type": "color", "$value": { "colorSpace": "srgb", "hex": "#3366ff" },
    "$extensions": { "com.c65llc.airframe": { "modes": { "appearance:dark": { "colorSpace": "srgb", "components": [0.4, 0.6, 1] } } } } },
  "hover": { "$type": "color", "$value": { "colorSpace": "oklch", "from": "{brand}", "components": ["l - 0.08", "c", "h"], "alpha": 0.5 } }
}`})
	assert.Empty(t, s.Check())
	light := lch(t, s, "hover", "light")
	assert.Equal(t, color.OKLCH{L: 0.492594, C: 0.233752, H: 265.283559, Alpha: 0.5}, light)
	dark := lch(t, s, "hover", "dark")
	src := fromSRGB([3]float64{0.4, 0.6, 1}, 1)
	assert.InDelta(t, src.L-0.08, dark.L, 1e-9, "the dark source is the dark sRGB value")
	assert.Equal(t, src.H, dark.H)

	_, ds := parse(t, map[string]string{"a.tokens.json": `{ "x": { "$type": "color",
  "$value": { "colorSpace": "srgb", "from": "{brand}", "components": ["l", "c", "h"] } } }`})
	assert.Contains(t, only(t, ds, "schema-invalid").Message, `colorSpace must be "oklch": a relative colour's channels are OKLCH's`)
}

func TestParseColorTakesSRGB(t *testing.T) {
	c, err := ParseColor([]byte(`{"colorSpace": "srgb", "hex": "#3366ff"}`))
	require.NoError(t, err)
	assert.Equal(t, color.OKLCH{L: 0.572594, C: 0.233752, H: 265.283559, Alpha: 1}, c)
	_, err = ParseColor([]byte(`{"colorSpace": "srgb", "components": [2, 0, 0]}`))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "$value.components: srgb components must be [R, G, B]")
}
