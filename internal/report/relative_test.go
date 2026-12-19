// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package report

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
)

func derivedProject(t *testing.T) *project.Project {
	t.Helper()
	p, ds, err := project.Load(project.MemFS{
		"airframe.yaml": `version: 1
content: design-system
modes:
  appearance: {values: [light, dark], binding: runtime, web: {light: ":root", dark: ":root[data-theme='dark']"}}
platforms:
  web: {emit: css}
`,
		"design-system/a.tokens.json": `{
  "brand": { "$type": "color", "$value": { "colorSpace": "oklch", "components": [0.55, 0.15, 255] },
    "$extensions": { "com.c65llc.airframe": { "tier": "primitive", "modes": {
      "appearance:dark": { "colorSpace": "oklch", "components": [0.7, 0.13, 255] } } } } },
  "accent": { "$type": "color", "$value": "{brand}", "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } },
  "accent-hover": { "$type": "color",
    "$value": { "colorSpace": "oklch", "from": "{accent}", "components": ["l - 0.05", "c", "h"], "alpha": 0.5 },
    "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } }
}`,
	})
	require.NoError(t, err)
	require.Empty(t, ds)
	return p
}

// show and values report a derived colour as written, with what it
// resolves to in each context and the axes its source varies by.
func TestDerivedColourShownAndValued(t *testing.T) {
	p := derivedProject(t)
	shown := DescribeToken(p.Tokens, p.Tokens.Tokens["accent-hover"])
	require.Len(t, shown.Values, 1)
	assert.Equal(t, Value{
		Key: "default", Value: "oklch(from var(--accent) calc(l - 0.05) c h / 0.5)",
		Chain: []string{"accent-hover", "accent", "brand"}, Resolved: "oklch(50% 0.15 255 / 0.5)",
	}, shown.Values[0])

	v, err := Values(p, []config.Context{{"appearance": "light"}, {"appearance": "dark"}}, nil, false)
	require.NoError(t, err)
	hover := tokenNamed(t, v, "accent-hover")
	assert.Equal(t, []string{"appearance"}, hover.Varies)
	assert.Equal(t, "oklch(50% 0.15 255 / 0.5)", hover.Values[0].Value)
	assert.Equal(t, "oklch(65% 0.13 255 / 0.5)", hover.Values[1].Value)
	assert.NotEmpty(t, hover.Values[1].Hex)
	assert.JSONEq(t, `{"colorSpace": "oklch", "from": "{accent}", "components": ["l - 0.05", "c", "h"], "alpha": 0.5}`,
		string(mustJSON(t, hover.Set["$value"])))
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return b
}
