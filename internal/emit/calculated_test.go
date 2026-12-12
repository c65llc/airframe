// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"encoding/json"
	"github.com/c65llc/airframe/internal/project"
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
