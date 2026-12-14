// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package report

import (
	"encoding/json"
	"testing"

	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestComponentVariantDefinitionsPreserveAuthoredFieldsAndOrigins(t *testing.T) {
	const file = "design-system/components/outline-row.yaml"
	const variants = "variants:\n  - id: plain\n  - id: explicit\n    description: ''\n    tokens: []\n"
	for _, scenario := range []struct {
		name, base, local, expected string
		origin, override            bool
	}{
		{"absent", "", "", "null", false, false},
		{"base empty", "variants: []\n", "", "[]", true, false},
		{"base records", variants, "", `[{"id":"plain"},{"id":"explicit","description":"","tokens":[]}]`, true, false},
		{"local metadata", variants, "noun: Local row\n", `[{"id":"plain"},{"id":"explicit","description":"","tokens":[]}]`, true, false},
		{"empty override", variants, "variants: []\n", "[]", true, true},
		{"override base empty", "variants: []\n", "variants: [{id: local}]\n", `[{"id":"local"}]`, true, true},
		{"local without base declaration", "", "variants: [{id: local}]\n", `[{"id":"local"}]`, false, false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			base := project.MemFS{"airframe.yaml": "version: 1\n", file: "id: outline-row\nshared: true\n" + scenario.base}
			app := project.MemFS{"design-system/app.tokens.json": `{"gap":{"$type":"number","$value":8}}`, "airframe.yaml": "version: 1\nextends: {name: foundation, repo: https://example.com/base, commit: aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa}\n"}
			if scenario.local != "" {
				app[file] = "id: outline-row\n" + scenario.local
			}
			p, ds, err := project.LoadWith(app, axisOriginBase{base}, "")
			require.NoError(t, err)
			require.Empty(t, ds)
			described, err := DescribeComponent(p, p.Components["outline-row"])
			require.NoError(t, err)
			encoded, err := json.Marshal(described)
			require.NoError(t, err)
			var fields map[string]json.RawMessage
			require.NoError(t, json.Unmarshal(encoded, &fields))
			if scenario.expected == "null" {
				assert.NotContains(t, fields, "variantDefinitions")
			} else {
				require.Contains(t, fields, "variantDefinitions")
				assert.JSONEq(t, scenario.expected, string(fields["variantDefinitions"]))
			}
			if scenario.origin {
				assert.JSONEq(t, `"foundation"`, string(fields["variantsInheritedFrom"]))
			} else {
				assert.NotContains(t, fields, "variantsInheritedFrom")
			}
			assert.Equal(t, scenario.override, string(fields["variantsIsOverride"]) == "true")
		})
	}
}
