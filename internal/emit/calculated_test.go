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
	"os"
	"strings"
	"testing"
)

func TestCalculatedValuesEmitAsModeAwareLiterals(t *testing.T) {
	p, ds, err := project.Load(os.DirFS("../../testdata/calculations"))
	require.NoError(t, err)
	require.Empty(t, ds)
	files, ds := Build(p, nil)
	require.Empty(t, ds)
	formats := map[string]bool{}
	var studioSteps []string
	for name, data := range files {
		text := string(data)
		assert.NotContains(t, text, `"expression"`, name)
		switch {
		case strings.HasSuffix(name, ".css"):
			formats["css"] = true
			assert.Contains(t, text, "--step: 4px;")
			assert.Contains(t, text, "--step: 8px;")
			assert.NotContains(t, text, "--step: var(")
		case strings.HasSuffix(name, ".swift"):
			formats["swift"] = true
			assert.Contains(t, text, "4")
			assert.Contains(t, text, "8")
		case strings.HasSuffix(name, ".kt"):
			formats["kotlin"] = true
		case strings.HasSuffix(name, ".xaml"):
			formats["xaml"] = true
		case strings.HasSuffix(name, ".json"):
			if strings.Contains(name, "tokens-studio") {
				formats["tokens-studio"] = true
				if strings.HasSuffix(name, "$themes.json") {
					continue
				}
				var set map[string]any
				require.NoError(t, json.Unmarshal(data, &set))
				if step, ok := set["step"].(map[string]any); ok {
					value, ok := step["$value"].(string)
					require.True(t, ok)
					studioSteps = append(studioSteps, value)
				}
			} else {
				formats["json"] = true
			}
		}
	}
	assert.ElementsMatch(t, []string{"4px", "8px"}, studioSteps)
	for _, format := range []string{"css", "swift", "kotlin", "xaml", "tokens-studio", "json"} {
		assert.True(t, formats[format], format)
	}
}

func TestCalculatedShadowPropertiesResolveAcrossModesAndFilters(t *testing.T) {
	files := project.MemFS{}
	for _, name := range []string{"airframe.yaml", "ds/a.tokens.json"} {
		data, err := os.ReadFile("../../testdata/shadow-references/" + name)
		require.NoError(t, err)
		files[name] = string(data)
	}
	var source map[string]any
	require.NoError(t, json.Unmarshal([]byte(files["ds/a.tokens.json"]), &source))
	source["unit"] = map[string]any{"$type": "dimension", "$value": map[string]any{"value": 1, "unit": "px"}, "$extensions": map[string]any{tokens.Namespace: map[string]any{"modes": map[string]any{"appearance:dark": map[string]any{"value": 3, "unit": "px"}}}}}
	source["distance"] = map[string]any{"$type": "dimension", "$value": map[string]any{"from": "{unit}", "expression": "value * 2"}}
	data, err := json.Marshal(source)
	require.NoError(t, err)
	files["ds/a.tokens.json"] = string(data)
	p, ds, err := project.Load(files)
	require.NoError(t, err)
	require.Empty(t, ds)
	value, err := p.Tokens.Resolve("lift", config.Context{"appearance": "dark"})
	require.NoError(t, err)
	assert.Equal(t, tokens.Dim{V: 6, Unit: "px"}, value.Lit.([]tokens.Shadow)[0].Blur)
	output, ds := Build(p, nil)
	require.Empty(t, ds)
	assert.Contains(t, string(output["generated/tokens.css"]), "--distance: 6px;")
	assert.Contains(t, string(output["export/semantic.json"]), `"x": "{distance}"`)
	p.Config.Platforms[0].Tokens.Include = []string{"lift"}
	output, ds = Build(p, nil)
	require.Empty(t, ds)
	assert.Contains(t, string(output["generated/tokens.css"]), "--lift: 6px 6px 6px 6px oklch(80% 0 0);")
	assert.NotContains(t, string(output["export/semantic.json"]), "{distance}")
}
