// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package report

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/project"
)

func TestComponentContractOriginsFollowBaseAndLocalOwnership(t *testing.T) {
	const file = "design-system/components/outline-row.yaml"
	const contract = "contract:\n  properties: {text: {type: string, default: Shared}}\n"
	for _, scenario := range []struct {
		name, local, baseContract string
		inherited, override       bool
	}{
		{"base only", "", contract, true, false},
		{"local metadata", "id: outline-row\nnoun: Local row\n", contract, false, false},
		{"local override", "id: outline-row\n" + contract, contract, false, true},
		{"local contract without base contract", "id: outline-row\n" + contract, "", false, false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			base := project.MemFS{"airframe.yaml": "version: 1\n", file: "id: outline-row\nshared: true\n" + scenario.baseContract}
			app := project.MemFS{"airframe.yaml": "version: 1\nextends: {name: foundation, repo: https://example.com/base, commit: aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa}\n", "design-system/app.tokens.json": `{"gap":{"$type":"number","$value":8}}`}
			if scenario.local != "" {
				app[file] = scenario.local
			}
			p, ds, err := project.LoadWith(app, axisOriginBase{base}, "")
			require.NoError(t, err)
			require.Empty(t, ds)
			described, err := DescribeComponent(p, p.Components["outline-row"])
			require.NoError(t, err)
			encoded, err := json.Marshal(described)
			require.NoError(t, err)
			var fields map[string]any
			require.NoError(t, json.Unmarshal(encoded, &fields))
			assert.Equal(t, scenario.inherited, fields["inherited"] == true)
			assert.Equal(t, scenario.override, fields["contractIsOverride"] == true)
			if scenario.baseContract != "" {
				assert.Equal(t, "foundation", fields["contractInheritedFrom"])
			} else {
				assert.NotContains(t, fields, "contractInheritedFrom")
			}
			if scenario.inherited {
				assert.Equal(t, project.BasePrefix+"foundation/"+file, fields["file"])
			} else {
				assert.Equal(t, file, fields["file"])
			}
		})
	}
}
