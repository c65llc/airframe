// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"encoding/json"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestShadowSourceModelKeepsTypedReferences(t *testing.T) {
	p, ds, err := project.Load(project.MemFS{
		"airframe.yaml":    "version: 1\ncontent: ds\n",
		"ds/a.tokens.json": `{"ink":{"$type":"color","$value":{"colorSpace":"oklch","components":[0.2,0,0]}},"distance":{"$type":"dimension","$value":{"value":2,"unit":"px"}}}`,
	})
	require.NoError(t, err)
	require.Empty(t, ds)
	value := &tokens.Value{Lit: []tokens.Shadow{{}}}
	for _, key := range []string{"color", "offsetX", "offsetY", "blur", "spread"} {
		target := "distance"
		if key == "color" {
			target = "ink"
		}
		value.ShadowRefs = append(value.ShadowRefs, tokens.ShadowRef{Layer: 0, Key: key, V: &tokens.Value{Alias: target}})
	}
	assert.Equal(t, "var(--distance) var(--distance) var(--distance) var(--distance) var(--ink)", CSSValue(value))
	source, err := json.Marshal(ShadowValueDTCG(value, nil))
	require.NoError(t, err)
	assert.Contains(t, string(source), `"color":"{ink}"`)
	assert.Contains(t, string(source), `"blur":"{distance}"`)
	builder, err := newTSBuilder(p, config.Platform{Name: "design", Emit: []string{"tokens-studio"}})
	require.NoError(t, err)
	studio, err := builder.value(&tokens.Token{Type: "shadow"}, value)
	require.NoError(t, err)
	encoded, err := json.Marshal(studio)
	require.NoError(t, err)
	assert.Contains(t, string(encoded), `"x":"{distance}"`)
	p.Tokens.Tokens["lift"] = &tokens.Token{Name: "lift", Type: "shadow", Default: value}
	resolved, err := p.Tokens.Resolve("lift", nil)
	require.NoError(t, err)
	layers := resolved.Lit.([]tokens.Shadow)
	assert.Equal(t, tokens.Dim{V: 2, Unit: "px"}, layers[0].Spread)
}
