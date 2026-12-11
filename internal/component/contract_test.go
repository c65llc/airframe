// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package component

import (
	"github.com/stretchr/testify/require"
	"testing"
)

const runtimeContract = `id: tabstrip
shared: true
contract:
  properties:
    text: {type: string, default: ""}
    enabled: {type: boolean, default: true}
    level: {type: integer, default: 0, minimum: 0}
    editing: {type: boolean, default: false}
  states:
    disabled: {enabled: false}
    editing: {editing: true}
  events:
    commit: [text]
    select: []
`

func TestRuntimeContractValidatesAndResolvesStates(t *testing.T) {
	c, ds := Parse(file, []byte(runtimeContract))
	require.Empty(t, ds)
	require.NotNil(t, c.Contract)
	values, err := ResolveContract(c.Contract, "disabled", map[string]any{"text": "Café 🐟"})
	require.NoError(t, err)
	require.Equal(t, false, values["enabled"])
	require.Equal(t, "Café 🐟", values["text"])
	_, err = ResolveContract(c.Contract, "disabled", map[string]any{"level": float64(-1)})
	require.Error(t, err)
}
func TestRuntimeContractRejectsInvalidDefaultsStatesAndEvents(t *testing.T) {
	for _, fragment := range []string{
		"properties: {enabled: {type: boolean, default: nope}}",
		"properties: {level: {type: integer, default: -1, minimum: 0}}",
		"properties: {mode: {type: enum, default: x, values: [a, b]}}",
		"properties: {enabled: {type: boolean, default: true}}\n  states: {disabled: {enabled: wrong}}",
		"properties: {enabled: {type: boolean, default: true}}\n  states: {disabled: {unknown: false}}",
		"properties: {enabled: {type: boolean, default: true}}\n  events: {commit: [unknown]}",
	} {
		_, ds := Parse(file, []byte("id: tabstrip\nshared: true\ncontract:\n  "+fragment+"\n"))
		require.NotEmpty(t, ds, fragment)
	}
}

func TestRuntimeContractRejectsNativeNameCollisions(t *testing.T) {
	for _, fragment := range []string{
		"properties: {state: {type: string, default: x}}",
		"properties: {mode: {type: enum, default: x, values: [x, bad-value!]}}",
		"properties: {mode: {type: enum, default: a-b, values: [a-b, a--b]}}",
		"properties: {text: {type: string, default: x}}\n  states: {a-b: {}, a--b: {}}",
	} {
		_, ds := Parse(file, []byte("id: tabstrip\nshared: true\ncontract:\n  "+fragment+"\n"))
		require.NotEmpty(t, ds, fragment)
	}
}

func TestComponentOverlayInheritsContractUnlessItDeclaresReplacement(t *testing.T) {
	base, ds := Parse(file, []byte(runtimeContract))
	require.Empty(t, ds)
	overlay, ds := Over(base, file, []byte("id: tabstrip\nowners: [src/**]\nimplementations: {macos: src/row.swift}\n"))
	require.Empty(t, ds)
	require.NotNil(t, overlay.Contract)
	require.Equal(t, base.Contract, overlay.Contract)
	replacement, ds := Over(base, file, []byte("id: tabstrip\ncontract:\n  properties: {text: {type: string, default: Own}}\n"))
	require.Empty(t, ds)
	require.NotNil(t, replacement.Contract)
	require.Equal(t, "Own", replacement.Contract.Properties["text"].Default)
	require.Empty(t, replacement.Contract.States)
	require.Equal(t, "", base.Contract.Properties["text"].Default)
}
