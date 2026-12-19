// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package component

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestContractSourceRefusesMinimumPrecisionLoss(t *testing.T) {
	for _, literal := range []string{
		"1.00000000000000000001", "0.10000000000000000001",
		"-9007199254740993", "1e-10000",
	} {
		t.Run(literal, func(t *testing.T) {
			source := fmt.Sprintf("id: tabstrip\nshared: true\ncontract:\n  properties:\n    level: {type: integer, default: 2, minimum: %s}\n", literal)
			record, diagnostics := Parse(file, []byte(source))
			require.Nil(t, record)
			require.NotEmpty(t, diagnostics, "the original minimum must not silently round")
			require.Equal(t, "contract.properties.level.minimum", diagnostics[0].Path)
			require.Equal(t, 5, diagnostics[0].Line)
			require.Contains(t, diagnostics[0].Message, "minimum")
			require.Contains(t, diagnostics[0].Message, "precision")
		})
	}
}

func TestContractSourceRetainsSupportedMinimumSpellings(t *testing.T) {
	for _, literal := range []string{
		"0.1", "0.5", "1.5", "-1.5", "1.00", "1e0", "+1.5", ".5", "1.",
		"0x10", "0o10", "010", "08", "01.5", "-01.5", "1_0", "0e10000000000000000000000",
	} {
		t.Run(literal, func(t *testing.T) {
			source := fmt.Sprintf("id: tabstrip\nshared: true\ncontract:\n  properties:\n    level: {type: integer, default: 32, minimum: %s}\n", literal)
			record, diagnostics := Parse(file, []byte(source))
			require.Empty(t, diagnostics)
			require.NotNil(t, record)
		})
	}
}

func TestContractSourceRefusesRoundedDefaultsAndStateAssignments(t *testing.T) {
	for _, fragment := range []string{
		"properties: {level: {type: integer, default: 1.00000000000000000001}}",
		"properties: {level: {type: integer, default: 2}}\n  states: {rounded: {level: 1.00000000000000000001}}",
	} {
		record, diagnostics := Parse(file, []byte("id: tabstrip\nshared: true\ncontract:\n  "+fragment+"\n"))
		require.Nil(t, record)
		require.NotEmpty(t, diagnostics)
		require.Contains(t, diagnostics[0].Message, "precision")
		require.Contains(t, diagnostics[0].Message, "level")
	}
}

func TestContractSourceRetainsAliasedNumericConstraints(t *testing.T) {
	source := "id: tabstrip\nshared: true\ncontract:\n  properties:\n    level: {type: integer, default: 2, minimum: &bound 1.50}\n    other: {type: integer, default: 2, minimum: *bound}\n"
	record, diagnostics := Parse(file, []byte(source))
	require.Empty(t, diagnostics)
	require.NotNil(t, record)
	require.Equal(t, 1.5, *record.Contract.Properties["other"].Minimum)
}
