// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"encoding/json"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestAxisEditPreservesConfigAndRefusesDanglingVariants(t *testing.T) {
	files := project.MemFS{
		"airframe.yaml":               "# keep this comment\nversion: 1\ncontent: design-system\nmodes:\n  density: {values: [compact, standard], base: standard, binding: runtime}\nplatforms:\n  macos: {emit: [swift], out: {swift: out.swift}}\n",
		"design-system/a.tokens.json": `{"gap":{"$type":"dimension","$value":{"value":8,"unit":"px"},"$extensions":{"com.c65llc.airframe":{"tier":"primitive","modes":{"density:compact":{"value":4,"unit":"px"}}}}}}`,
	}
	plan, err := PlanAxisSet(files, AxisSetArgs{Name: "density", Value: json.RawMessage(`{"values":["compact","standard","relaxed"],"base":"standard","binding":"runtime"}`)})
	require.NoError(t, err)
	require.Empty(t, plan.Refused)
	require.Contains(t, string(plan.Sources["airframe.yaml"]), "# keep this comment")
	require.Contains(t, string(plan.Sources["airframe.yaml"]), "platforms:")
	plan, err = PlanAxisSet(files, AxisSetArgs{Name: "density", Value: json.RawMessage(`null`)})
	require.NoError(t, err)
	require.NotEmpty(t, plan.Refused)
	require.Contains(t, files["airframe.yaml"], "density:")
}

func TestComponentFormCanRemoveItsWholeRuntimeContract(t *testing.T) {
	const file = "design-system/components/row.yaml"
	files := project.MemFS{
		"airframe.yaml":               "version: 1\ncontent: design-system\nplatforms:\n  macos: {emit: [swift], out: {swift: out.swift}}\n",
		"design-system/a.tokens.json": `{"gap":{"$type":"number","$value":8}}`,
		file:                          "id: row\nshared: true\ncontract:\n  properties: {text: {type: string, default: ''}}\n  states: {empty: {text: ''}}\n  events: {commit: [text]}\n",
	}
	plan, err := PlanComponentSet(files, ComponentSetArgs{ID: "row", Set: map[string]json.RawMessage{
		"contract.properties": json.RawMessage("null"), "contract.states": json.RawMessage("null"), "contract.events": json.RawMessage("null"),
	}})
	require.NoError(t, err)
	require.Empty(t, plan.Refused)
	require.NotContains(t, string(plan.Sources[file]), "contract:")
	require.Contains(t, string(plan.Sources[file]), "id: row")
}
