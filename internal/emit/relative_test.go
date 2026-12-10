// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
)

// derivedTokens derives an accent hover from accent (amber 500, amber 300
// in dark), a pressed state from the hover, a translucent tint, and a
// primitive step from a primitive.
const derivedTokens = `{
  "accent-hover": { "$type": "color",
    "$value": { "colorSpace": "oklch", "from": "{accent}", "components": ["l - 0.08", "c", "h"] },
    "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } },
  "accent-pressed": { "$type": "color",
    "$value": { "colorSpace": "oklch", "from": "{accent-hover}", "components": ["l - 0.04", "c", "h"] },
    "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } },
  "accent-tint": { "$type": "color",
    "$value": { "colorSpace": "oklch", "from": "{accent}", "components": ["l", "c", "h"], "alpha": "alpha * 0.25" },
    "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } },
  "amber-700": { "$type": "color",
    "$value": { "colorSpace": "oklch", "from": "{amber.500}", "components": ["l - 0.2", "c * 0.9", "h - 5"] },
    "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } }
}`

func derivedProject(t *testing.T) *project.Project {
	t.Helper()
	fsys := memFS(t, minimalDir)
	fsys["design-system/tokens/derived.tokens.json"] = derivedTokens
	fsys["airframe.yaml"] = strings.Replace(fsys["airframe.yaml"], "platforms:", "platforms:\n  apple: {emit: [swift, colorsets]}\n  android: {emit: [kotlin], options: {package: com.example.design}}\n  windows: {emit: [xaml]}", 1)
	return loadFS(t, fsys)
}

// Every platform gets the literal a derived colour resolves to in each
// context, so none needs relative colour syntax; CSS writes it again in
// every mode key its source varies by.
func TestDerivedColoursEmitAsLiterals(t *testing.T) {
	p := derivedProject(t)
	out, ds := Build(p, nil)
	require.Empty(t, ds)

	resolvedCSS := func(name string, ctx config.Context) string {
		v, err := p.Tokens.Resolve(name, ctx)
		require.NoError(t, err)
		return CSSValue(v)
	}
	dark := config.Context{"appearance": "dark"}
	hoverLight, hoverDark := resolvedCSS("accent-hover", config.Context{}), resolvedCSS("accent-hover", dark)
	assert.Equal(t, "oklch(55% 0.13 75)", hoverLight, "amber 500 at L 0.63, less 0.08")
	assert.Equal(t, "oklch(70% 0.12 75)", hoverDark, "amber 300 at L 0.78, less 0.08")
	assert.Equal(t, "oklch(51% 0.13 75)", resolvedCSS("accent-pressed", config.Context{}))
	assert.Equal(t, "oklch(63% 0.13 75 / 0.25)", resolvedCSS("accent-tint", config.Context{}))

	css := string(out[minimalCSS])
	assert.NotContains(t, css, "oklch(from", "no relative colour syntax reaches the CSS")
	root, darkBlock, ok := strings.Cut(css, "@media (prefers-color-scheme: dark)")
	require.True(t, ok)
	assert.Contains(t, root, "--accent-hover: "+hoverLight+";")
	assert.Contains(t, root, "--amber-700: oklch(43% 0.117 70);")
	assert.Contains(t, darkBlock, "--accent-hover: "+hoverDark+";")
	assert.Contains(t, darkBlock, "--accent-pressed: oklch(66% 0.12 75);")
	assert.NotContains(t, darkBlock, "--amber-700", "a primitive whose source has no modes is written once")

	var doc struct {
		Tokens map[string]struct {
			Value   any            `json:"value"`
			Modes   map[string]any `json:"modes"`
			Derived map[string]any `json:"derived"`
		} `json:"tokens"`
	}
	require.NoError(t, json.Unmarshal(out[minimalJSON], &doc))
	hover := doc.Tokens["accent-hover"]
	assert.Equal(t, []any{0.55, 0.13, 75.0}, hover.Value.(map[string]any)["components"])
	assert.Equal(t, []any{0.7, 0.12, 75.0}, hover.Modes["appearance:dark"].(map[string]any)["components"])
	assert.Equal(t, map[string]any{"colorSpace": "oklch", "from": "{accent}", "components": []any{"l - 0.08", "c", "h"}}, hover.Derived)
	assert.Equal(t, "alpha * 0.25", doc.Tokens["accent-tint"].Derived["alpha"])
	assert.Nil(t, doc.Tokens["accent"].Derived)

	for path, b := range out {
		if strings.Contains(path, "/apple/") || strings.Contains(path, "/android/") || strings.Contains(path, "/windows/") {
			assert.NotContains(t, string(b), "l - 0.08", path)
		}
	}
	assert.Contains(t, string(out["design-system/generated/apple/Assets.xcassets/Tokens/AccentHover.colorset/Contents.json"]), `"appearances"`,
		"the colorset has a dark appearance: the derived colour follows its source")
}

func TestCSSValueSpellsADerivedColour(t *testing.T) {
	p := derivedProject(t)
	v, _ := p.Tokens.ValueFor("accent-tint", config.Context{})
	assert.Equal(t, "oklch(from var(--accent) l c h / calc(alpha * 0.25))", CSSValue(v))
}
