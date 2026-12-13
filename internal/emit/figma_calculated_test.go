// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"fmt"
	"testing"

	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFigmaShouldResolveCalculationsInsteadOfPreservingSourceAliases(t *testing.T) {
	for _, test := range []struct {
		name, tier, modes string
		values            map[string]float64
	}{
		{"same collection", "semantic", "", map[string]float64{"Tokens/Value.tokens.json": 4}},
		{"different collections", "primitive", "", map[string]float64{"Tokens/Value.tokens.json": 4}},
		{"source-dependent modes", "primitive", `,"modes":{"appearance:dark":3}`, map[string]float64{"Appearance/light.tokens.json": 4, "Appearance/dark.tokens.json": 6}},
	} {
		t.Run(test.name, func(t *testing.T) {
			files := project.MemFS{
				"airframe.yaml": "version: 1\ncontent: ds\nmodes:\n  appearance: {values: [light, dark], base: light, binding: runtime}\nplatforms:\n  figma: {emit: [figma], out: fg/}\n",
				"ds/tokens/a.tokens.json": fmt.Sprintf(`{
     "source":{"$type":"number","$value":2,"$extensions":{"com.c65llc.airframe":{"tier":%q%s}}},
     "double":{"$type":"number","$value":{"from":"{source}","expression":"value * 2"},"$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}}
    }`, test.tier, test.modes),
			}
			out, diagnostics := buildTS(t, files, "figma")
			require.Empty(t, diagnostics)
			for path, want := range test.values {
				doc := figmaJSON(t, out, "fg/"+path)
				value := figmaVar(t, doc, "double")
				assert.Equal(t, want, value["$value"], path)
				if extensions, ok := value["$extensions"].(map[string]any); ok {
					assert.NotContains(t, extensions, "com.figma.aliasData", path)
				}
			}
		})
	}
}
