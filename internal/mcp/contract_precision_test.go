// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"encoding/json"
	"fmt"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestComponentContractRefusesRoundedProposalNumbersWithoutWrites(t *testing.T) {
	for _, preview := range []bool{true, false} {
		for _, literal := range []string{"1.00000000000000000001", "9007199254740993", "1e-10000"} {
			t.Run(fmt.Sprintf("preview=%t/%s", preview, literal), func(t *testing.T) {
				root := fixture(t, "consumers")
				before := snapshot(t, root)
				failure := fails(t, root, "airframe_component_set", map[string]any{
					"id": "button", "preview": preview,
					"set": map[string]json.RawMessage{"contract": json.RawMessage(`{"properties":{"level":{"type":"integer","default":2,"minimum":` + literal + `}}}`)},
				})
				require.Contains(t, failure, "contract.properties.level.minimum")
				require.Contains(t, failure, "precision")
				require.Contains(t, failure, "preview again")
				require.Equal(t, before, snapshot(t, root))
			})
		}
	}
}

func TestComponentContractRefusesRoundedPartialPropertyAndStateProposals(t *testing.T) {
	for key, raw := range map[string]string{
		"contract.properties": `{"level":{"type":"integer","default":9007199254740993}}`,
		"contract.states":     `{"active":{"level":9007199254740993}}`,
	} {
		t.Run(key, func(t *testing.T) {
			_, err := componentValue(key, json.RawMessage(raw))
			require.Error(t, err)
			require.Contains(t, err.Error(), key)
			require.Contains(t, err.Error(), "precision")
		})
	}
}

func TestComponentContractKeepsOrdinaryProposalNumberSpellings(t *testing.T) {
	for _, literal := range []string{"0.1", "1.5", "15e-1", "-0.0", "0e1000000000000000000000"} {
		t.Run(literal, func(t *testing.T) {
			value, err := componentValue("contract.properties", json.RawMessage(`{"level":{"type":"integer","default":2,"minimum":`+literal+`}}`))
			require.NoError(t, err)
			encoded, err := json.Marshal(value)
			require.NoError(t, err)
			var decoded struct {
				Level struct {
					Minimum float64 `json:"minimum"`
				} `json:"level"`
			}
			require.NoError(t, json.Unmarshal(encoded, &decoded))
			expected, err := strconv.ParseFloat(literal, 64)
			require.NoError(t, err)
			require.Equal(t, expected, decoded.Level.Minimum)
		})
	}
}

func TestComponentContractProposalPreservesDecodeCauseAndRejectsTrailingData(t *testing.T) {
	_, err := componentValue("contract.properties", json.RawMessage(`{"level":{"minimum":1e400}}`))
	require.Error(t, err)
	require.Contains(t, err.Error(), "contract.properties.level.minimum")
	require.Contains(t, err.Error(), "value out of range")
	require.Contains(t, err.Error(), "preview again")
	for _, raw := range []string{`{"level":{}} {}`, `[]`, `"text"`} {
		_, err := componentValue("contract.properties", json.RawMessage(raw))
		require.Error(t, err)
		require.Contains(t, err.Error(), "must be an object")
	}
}
