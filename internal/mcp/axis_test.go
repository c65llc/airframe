// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"encoding/json"
	"fmt"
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

func TestAxisEditKeepsTheRestOfTheDefinitionAsWritten(t *testing.T) {
	line := `  appearance: {values: [light, dark], binding: runtime, web: {light: ":root", dark: ["@media (prefers-color-scheme: dark) :root", ":root[data-theme='dark']"]}} # themes` + "\n"
	files := project.MemFS{
		"airframe.yaml":               "version: 1\ncontent: design-system\nmodes:\n" + line + "platforms:\n  macos: {emit: [swift], out: {swift: out.swift}}\n",
		"design-system/a.tokens.json": `{"gap":{"$type":"number","$value":8}}`,
	}
	plan, err := PlanAxisSet(files, AxisSetArgs{Name: "appearance", Value: json.RawMessage(`{"web":{"light":":root"},"binding":"runtime","values":["light"],"group":"theme"}`)})
	require.NoError(t, err)
	require.Contains(t, string(plan.Sources["airframe.yaml"]), `  appearance: {values: [light], binding: runtime, web: {light: ":root"}, group: theme} # themes`+"\n")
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

func TestFirstContractOverridePreservesTheWholeEffectiveContract(t *testing.T) {
	const file = "design-system/components/row.yaml"
	base := project.MemFS{
		"airframe.yaml": "version: 1\ncontent: design-system\n",
		file:            "id: row\nshared: true\ncontract:\n  properties:\n    text: {type: string, default: ''}\n    enabled: {type: boolean, default: true}\n  states: {disabled: {enabled: false}}\n  events: {commit: [text]}\n",
	}
	previous := project.DefaultBase
	project.DefaultBase = memBase{base}
	t.Cleanup(func() { project.DefaultBase = previous })
	for _, key := range []string{"properties", "states", "events"} {
		t.Run(key, func(t *testing.T) {
			files := project.MemFS{
				"airframe.yaml":               "version: 1\ncontent: design-system\nextends: {name: foundation, repo: 'https://github.com/c65llc/airframe', commit: aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa}\nplatforms:\n  macos: {emit: [swift], out: {swift: out.swift}}\n",
				"design-system/a.tokens.json": `{"gap":{"$type":"number","$value":8}}`,
				file:                          "# keep this comment\nid: row\nnoun: Local row\nshared: true\n",
			}
			value := map[string]string{
				"properties": `{"text":{"type":"string","default":"Café 🐟"},"enabled":{"type":"boolean","default":true}}`,
				"states":     `{"disabled":{"enabled":false},"active":{"enabled":true}}`,
				"events":     `{"commit":["text"],"cancel":["text"]}`,
			}[key]
			plan, err := PlanComponentSet(files, ComponentSetArgs{ID: "row", Set: map[string]json.RawMessage{"contract." + key: json.RawMessage(value)}})
			require.NoError(t, err)
			require.Empty(t, plan.Refused)
			require.Contains(t, string(plan.Sources[file]), "# keep this comment")
			for path, data := range plan.Sources {
				files[path] = string(data)
			}
			loaded, _, err := project.Load(files)
			require.NoError(t, err)
			require.NotNil(t, loaded)
			contract := loaded.Components["row"].Contract
			require.Contains(t, contract.Properties, "text")
			require.Contains(t, contract.States, "disabled")
			require.Contains(t, contract.Events, "commit")
		})
	}
}

func TestAxisEditingAcceptsExistingAndNewSchemaValidNames(t *testing.T) {
	for _, name := range []string{"colorScheme", "font_scale"} {
		for _, existing := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s-existing-%t", name, existing), func(t *testing.T) {
				config := "version: 1\ncontent: design-system\nplatforms:\n  macos: {emit: [swift], out: {swift: out.swift}}\n"
				if existing {
					config += "modes:\n  " + name + ": {values: [standard, increased], base: standard, binding: runtime}\n"
				}
				files := project.MemFS{"airframe.yaml": config, "design-system/a.tokens.json": `{"gap":{"$type":"number","$value":8}}`}
				plan, err := PlanAxisSet(files, AxisSetArgs{Name: name, Value: json.RawMessage(`{"values":["standard","increased","maximum"],"base":"standard","binding":"runtime"}`)})
				require.NoError(t, err)
				require.Empty(t, plan.Refused)
				for path, data := range plan.Sources {
					files[path] = string(data)
				}
				removed, err := PlanAxisSet(files, AxisSetArgs{Name: name, Value: json.RawMessage(`null`)})
				require.NoError(t, err)
				require.Empty(t, removed.Refused)
				require.NotContains(t, string(removed.Sources["airframe.yaml"]), name+":")
			})
		}
	}
}
