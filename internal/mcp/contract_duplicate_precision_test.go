// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/require"
)

const validNumericContract = `{"properties":{"level":{"type":"integer","default":2,"minimum":0}}}`
const lossyNumericContract = `{"properties":{"level":{"type":"integer","default":2,"minimum":1.00000000000000000001}}}`
const duplicateNumericContract = `{"properties":{"level":{"type":"integer","default":2,"minimum":1.00000000000000000001,"minimum":0}}}`

func TestComponentContractPlanRefusesDuplicateOriginalNumericMembers(t *testing.T) {
	files := project.MemFS{
		"airframe.yaml":                     "version: 1\ncontent: design-system\nplatforms:\n  macos: {emit: [swift], out: {swift: out.swift}}\n",
		"design-system/a.tokens.json":       `{"gap":{"$type":"number","$value":8}}`,
		"design-system/components/row.yaml": "id: row\nshared: true\n",
	}
	valid, err := PlanComponentSet(files, ComponentSetArgs{ID: "row", Set: map[string]json.RawMessage{"contract": json.RawMessage(validNumericContract)}})
	require.NoError(t, err)
	require.Empty(t, valid.Refused)
	_, err = PlanComponentSet(files, ComponentSetArgs{ID: "row", Set: map[string]json.RawMessage{"contract": json.RawMessage(duplicateNumericContract)}})
	require.Error(t, err)
	require.Contains(t, err.Error(), "duplicate")
	require.Contains(t, err.Error(), "minimum")
}

func TestComponentContractToolRefusesDuplicateMembersWithoutWrites(t *testing.T) {
	for _, preview := range []bool{true, false} {
		for name, raw := range map[string]string{
			"constraint":     fmt.Sprintf(`{"id":"button","preview":%t,"set":{"contract":%s}}`, preview, duplicateNumericContract),
			"set member":     fmt.Sprintf(`{"id":"button","preview":%t,"set":{"contract":%s,"contract":%s}}`, preview, lossyNumericContract, validNumericContract),
			"argument alias": fmt.Sprintf(`{"id":"button","preview":%t,"set":{"contract":%s},"Set":{"contract":%s}}`, preview, lossyNumericContract, validNumericContract),
			"preset":         fmt.Sprintf(`{"id":"button","preview":%t,"set":{"contract":{"properties":{"level":{"type":"integer","default":2}},"states":{"active":{"level":9007199254740993,"level":1}}}}}`, preview),
		} {
			t.Run(fmt.Sprintf("preview=%t/%s", preview, name), func(t *testing.T) {
				root := fixture(t, "consumers")
				before := snapshot(t, root)
				failure := fails(t, root, "airframe_component_set", json.RawMessage(raw))
				require.Contains(t, failure, "duplicate")
				require.Contains(t, failure, "preview again")
				require.Equal(t, before, snapshot(t, root))
			})
		}
	}
}

func TestComponentContractToolPreservesSingleArgumentSpellings(t *testing.T) {
	root := fixture(t, "consumers")
	before := snapshot(t, root)
	var result writeResult
	ok(t, root, "airframe_component_set", json.RawMessage(`{"ID":"button","Preview":true,"Set":{"contract":`+validNumericContract+`}}`), &result)
	require.True(t, result.Preview)
	require.Empty(t, result.Refused)
	require.Equal(t, []string{buttonYAML}, result.Written)
	require.Equal(t, before, snapshot(t, root))
}

func TestComponentContractMalformedJSONPreservesCauseAndNextStep(t *testing.T) {
	for _, raw := range []string{`{"properties":`, `{"properties":{"level":`, `{"properties":{} "events":{}}`, `{"properties":{}].`, `{"properties":{},"events":[`, `{"properties":{},"events":[true,]}`, `{"properties":{}} false`} {
		t.Run(raw, func(t *testing.T) {
			_, err := componentValue("contract", json.RawMessage(raw))
			require.Error(t, err)
			require.Contains(t, err.Error(), "contract")
			require.Contains(t, err.Error(), "preview again")
		})
	}
}
