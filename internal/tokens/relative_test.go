// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package tokens

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/color"
)

// palette is an accent with dark mode, a hover, a pressed state derived
// from the hover (a chain), a translucent tint and a hue-rotated partner.
const palette = `{
  "brand": { "$type": "color",
    "500": { "$value": { "colorSpace": "oklch", "components": [0.55, 0.15, 255] },
      "$extensions": { "com.c65llc.airframe": { "modes": {
        "appearance:dark": { "colorSpace": "oklch", "components": [0.7, 0.13, 255], "alpha": 0.9 } } } } }
  },
  "accent": { "$type": "color",
    "hover": { "$value": { "colorSpace": "oklch", "from": "{brand.500}", "components": ["l - 0.08", "c", "h"] } },
    "pressed": { "$value": { "colorSpace": "oklch", "from": "{accent.hover}", "components": ["l - 0.04", "c * 1.1", "h"] } },
    "tint": { "$value": { "colorSpace": "oklch", "from": "{brand.500}", "components": ["l", "c", "h"], "alpha": "alpha * 0.5" } },
    "partner": { "$value": { "colorSpace": "oklch", "from": "{brand.500}", "components": [0.6, "min(c, 0.1)", "h + 150"] } }
  }
}`

func lch(t *testing.T, s *Set, name, appearance string) color.OKLCH {
	t.Helper()
	v, err := s.Resolve(name, ctx("wiki", appearance))
	require.NoError(t, err)
	c, ok := v.Lit.(color.OKLCH)
	require.True(t, ok, "%s resolves to %T", name, v.Lit)
	return c
}

func TestRelativeColourResolvesPerMode(t *testing.T) {
	s := mustParse(t, map[string]string{"a.tokens.json": palette})
	assert.Empty(t, s.Check())

	hover := lch(t, s, "accent-hover", "light")
	assert.InDelta(t, 0.47, hover.L, 1e-9)
	assert.InDelta(t, 0.15, hover.C, 1e-9)
	assert.InDelta(t, 255, hover.H, 1e-9)
	assert.InDelta(t, 1, hover.Alpha, 1e-9, "an omitted alpha keeps the source's")

	dark := lch(t, s, "accent-hover", "dark")
	assert.InDelta(t, 0.62, dark.L, 1e-9, "the source's dark value is derived from in dark")
	assert.InDelta(t, 0.9, dark.Alpha, 1e-9)

	pressed := lch(t, s, "accent-pressed", "light")
	assert.InDelta(t, 0.43, pressed.L, 1e-9, "a chain applies the inner derivation first")
	assert.InDelta(t, 0.165, pressed.C, 1e-9)

	assert.InDelta(t, 0.5, lch(t, s, "accent-tint", "light").Alpha, 1e-9)
	assert.InDelta(t, 0.45, lch(t, s, "accent-tint", "dark").Alpha, 1e-9)

	partner := lch(t, s, "accent-partner", "light")
	assert.InDelta(t, 0.6, partner.L, 1e-9)
	assert.InDelta(t, 0.1, partner.C, 1e-9)
	assert.InDelta(t, 45, partner.H, 1e-9, "hue wraps mod 360")

	a, _ := s.Resolve("accent-hover", ctx("wiki", "light"))
	b, _ := s.Resolve("accent-hover", ctx("slides", "light"))
	assert.Same(t, a, b, "the same values derive the same Value, so callers can dedupe by pointer")

	v, _ := s.ValueFor("accent-hover", ctx("wiki", "light"))
	assert.Equal(t, "brand-500", v.Alias)
	require.NotNil(t, v.Derive)
	assert.Equal(t, "{brand.500}", v.Derive.From)
}

func TestRelativeColourClamps(t *testing.T) {
	s := mustParse(t, map[string]string{"a.tokens.json": `{ "x": { "$type": "color",
  "src": { "$value": { "colorSpace": "oklch", "components": [0.9, 0.05, 10] } },
  "d": { "$value": { "colorSpace": "oklch", "from": "{x.src}", "components": ["l + 0.5", "c - 1", "h - 30"], "alpha": "alpha * 2" } } } }`})
	c := lch(t, s, "x-d", "light")
	assert.Equal(t, color.OKLCH{L: 1, C: 0, H: 340, Alpha: 1}, c)
}

func TestRelativeColourNotFinite(t *testing.T) {
	s := mustParse(t, map[string]string{"a.tokens.json": `{ "x": { "$type": "color",
  "src": { "$value": { "colorSpace": "oklch", "components": [0.9, 0, 10] } },
  "d": { "$value": { "colorSpace": "oklch", "from": "{x.src}", "components": ["l", "c", "h / c"] } } } }`})
	_, err := s.Resolve("x-d", ctx("wiki", "light"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), `token "x-d": h = h / c is not a finite number`)
}

func TestRelativeColourAliasChecks(t *testing.T) {
	s := mustParse(t, map[string]string{"a.tokens.json": `{
  "a": { "$type": "color", "$value": { "colorSpace": "oklch", "from": "{missing.thing}", "components": ["l", "c", "h"] } }
}`})
	d := only(t, s.Check(), "alias-unresolved")
	assert.Contains(t, d.Message, `token "a" derives from "missing-thing", which is not defined`)
	_, err := s.Resolve("a", ctx("wiki", "light"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "derives from")

	s = mustParse(t, map[string]string{"a.tokens.json": `{
  "gap": { "$type": "dimension", "$value": { "value": 4, "unit": "px" } },
  "a": { "$type": "color", "$value": { "colorSpace": "oklch", "from": "{gap}", "components": ["l", "c", "h"] } }
}`})
	d = only(t, s.Check(), "alias-type-mismatch")
	assert.Contains(t, d.Message, `token "a" (color) derives from "gap" (dimension`)
	_, err = s.Resolve("a", ctx("wiki", "light"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "resolves to no colour")

	// A cycle through from is an alias cycle, in a plain alias and a
	// derivation alike.
	s = mustParse(t, map[string]string{"a.tokens.json": `{
  "a": { "$type": "color", "$value": { "colorSpace": "oklch", "from": "{b}", "components": ["l - 0.1", "c", "h"] } },
  "b": { "$type": "color", "$value": "{a}" }
}`})
	d = only(t, s.Check(), "alias-cycle")
	assert.Contains(t, d.Message, "a → b → a")
	_, err = s.Resolve("a", ctx("wiki", "light"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "alias cycle")
}

func TestRelativeColourShape(t *testing.T) {
	for _, tc := range []struct{ value, want string }{
		{`{ "colorSpace": "oklch", "from": "{b}", "components": ["l", "c", "h"], "hex": "#fff" }`, "hex is not allowed with from"},
		{`{ "colorSpace": "srgb", "from": "{b}", "components": ["l", "c", "h"] }`, `colorSpace must be "oklch"`},
		{`{ "colorSpace": "oklch", "from": "b", "components": ["l", "c", "h"] }`, `from must name a colour token as "{group.token}"`},
		{`{ "colorSpace": "oklch", "from": "{b..x}", "components": ["l", "c", "h"] }`, "empty path segment"},
		{`{ "colorSpace": "oklch", "from": "{b}", "components": ["l", "c"] }`, "components must be [L, C, H]"},
		{`{ "colorSpace": "oklch", "from": "{b}", "components": ["l", "c", true] }`, "a channel must be a number or an expression"},
		{`{ "colorSpace": "oklch", "from": "{b}", "components": ["l -", "c", "h"] }`, `expression "l -": expected a number, a channel (l, c, h, alpha) or ( at the end`},
		{`{ "colorSpace": "oklch", "from": "{b}", "components": ["l", "s", "h"] }`, `unknown name "s"`},
		{`{ "colorSpace": "oklch", "from": "{b}", "components": ["l", "c", "(h + 1"] }`, "expected ) at the end"},
		{`{ "colorSpace": "oklch", "from": "{b}", "components": ["clamp(0, l)", "c", "h"] }`, "clamp takes 3 argument(s), not 2"},
		{`{ "colorSpace": "oklch", "from": "{b}", "components": ["l", "c", "h"], "alpha": "2 alpha" }`, `unexpected "a" at column 3`},
		{`{ "colorSpace": "oklch", "from": "{b}", "components": ["l", "c", "h"], "mix": 1 }`, `unknown key "mix"`},
	} {
		_, ds := parse(t, map[string]string{"a.tokens.json": `{
  "b": { "$type": "color", "$value": { "colorSpace": "oklch", "components": [0.5, 0.1, 10] } },
  "a": { "$type": "color", "$value": ` + tc.value + ` } }`})
		d := only(t, ds, "schema-invalid")
		assert.Contains(t, d.Message, tc.want, tc.value)
	}

	// from is a token's own value only: never inside a shadow.
	_, ds := parse(t, map[string]string{"a.tokens.json": `{ "s": { "$type": "shadow", "$value": {
  "color": { "colorSpace": "oklch", "from": "{b}", "components": ["l", "c", "h"] },
  "offsetX": { "value": 0, "unit": "px" }, "offsetY": { "value": 1, "unit": "px" },
  "blur": { "value": 2, "unit": "px" }, "spread": { "value": 0, "unit": "px" } } } }`})
	assert.Contains(t, only(t, ds, "schema-invalid").Message, "a relative colour (from) is only allowed")
	_, err := ParseColor([]byte(`{"colorSpace": "oklch", "from": "{b}", "components": ["l", "c", "h"]}`))
	require.Error(t, err)
}

func TestRelativeColourSpelling(t *testing.T) {
	s := mustParse(t, map[string]string{"a.tokens.json": palette})
	v, _ := s.ValueFor("accent-tint", ctx("wiki", "light"))
	assert.Equal(t, "oklch(from var(--brand-500) l c h / calc(alpha * 0.5))", v.Derive.CSS("var(--brand-500)"))
	lchs, alpha := v.Derive.Components()
	assert.Equal(t, [3]any{"l", "c", "h"}, lchs)
	assert.Equal(t, "alpha * 0.5", alpha)

	for in, want := range map[string]string{
		"l-0.08":             "l - 0.08",
		"calc( l - .08 )":    "l - 0.08",
		"-c":                 "-1 * c",
		"- 0.5":              "-0.5",
		"(l - 0.1) * 2":      "(l - 0.1) * 2",
		"l - (c - h)":        "l - (c - h)",
		"l * c / (h * 2)":    "l * c / (h * 2)",
		"clamp(0.2, l, 0.8)": "clamp(0.2, l, 0.8)",
		"max(l, 0.5) + +0.1": "max(l, 0.5) + 0.1",
		"-(l + c)":           "-1 * (l + c)",
		"0.00001 + l":        "0.00001 + l",
	} {
		e, err := parseExpr(in)
		require.NoError(t, err, in)
		assert.Equal(t, want, e.String(), in)
		again, err := parseExpr(e.String())
		require.NoError(t, err)
		assert.Equal(t, e.String(), again.String(), "the canonical text reads back as itself")
	}

	e, err := parseExpr("clamp(0.2, l * 2, 0.8) - min(c, 0.01, 1) + max(h, alpha)")
	require.NoError(t, err)
	assert.InDelta(t, 0.8-0.01+200, e.eval([4]float64{0.5, 0.1, 200, 1}), 1e-9)
}

// A mode value that derives the same way as another ties with it, not
// against it, and differing derivations are ambiguous.
func TestRelativeColourModeAmbiguous(t *testing.T) {
	derived := func(expr string) string {
		return `{ "colorSpace": "oklch", "from": "{b}", "components": ["` + expr + `", "c", "h"] }`
	}
	files := func(x, y string) map[string]string {
		return map[string]string{"a.tokens.json": `{
  "b": { "$type": "color", "$value": { "colorSpace": "oklch", "components": [0.5, 0.1, 10] } },
  "a": { "$type": "color", "$value": "{b}", "$extensions": { "com.c65llc.airframe": { "modes": {
    "app:slides": ` + x + `, "appearance:dark": ` + y + ` } } } } }`}
	}
	assert.Empty(t, mustParse(t, files(derived("l"), derived("l"))).Check())
	only(t, mustParse(t, files(derived("l"), derived("l - 0.1"))).Check(), "mode-ambiguous")
}
