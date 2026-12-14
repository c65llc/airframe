// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"encoding/json"
	"maps"
	"testing"

	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTokenScopeEditUsesSharedSourceEditorAndVersion(t *testing.T) {
	files := tokenBatchFiles()
	original := maps.Clone(files)
	before, ds, err := project.Load(files)
	require.NoError(t, err)
	require.Empty(t, ds)
	plan, err := PlanTokenSet(files, TokenSetArgs{Name: "original", Set: map[string]json.RawMessage{"figma.scopes": json.RawMessage(`["GAP"]`)}})
	require.NoError(t, err)
	require.Empty(t, plan.Refused, "%s", plan.Lint)
	assert.Equal(t, original, files)
	assert.NotEmpty(t, plan.RecordVersion)
	assert.NotEqual(t, tokenVersion(before, before.Tokens.Tokens["original"]), plan.RecordVersion)
	for name, data := range plan.Sources {
		files[name] = string(data)
	}
	loaded, ds, err := project.Load(files)
	require.NoError(t, err)
	require.Empty(t, ds)
	assert.Equal(t, []string{"GAP"}, loaded.Tokens.Tokens["original"].FigmaScopes)
	assert.Contains(t, files["ds/tokens/main.tokens.json"], "example.custom")
	assert.Contains(t, files["ds/tokens/main.tokens.json"], "Keep this")
	for _, test := range []struct {
		raw    string
		scopes []string
	}{{`[]`, []string{}}, {`null`, nil}} {
		plan, err = PlanTokenBatch(files, []TokenSetArgs{{Name: "original", Set: map[string]json.RawMessage{"figma.scopes": json.RawMessage(test.raw)}}})
		require.NoError(t, err)
		require.Empty(t, plan.Refused, "%s", plan.Lint)
		for name, data := range plan.Sources {
			files[name] = string(data)
		}
		loaded, ds, err = project.Load(files)
		require.NoError(t, err)
		require.Empty(t, ds)
		assert.Equal(t, test.scopes, loaded.Tokens.Tokens["original"].FigmaScopes)
	}
	assert.NotContains(t, files["ds/tokens/main.tokens.json"], `"figma"`)
	assert.Contains(t, files["ds/tokens/main.tokens.json"], "example.custom")
}
func TestTokenScopeEditRefusesMalformedOrInvalidScopes(t *testing.T) {
	for _, raw := range []string{`"GAP"`, `[1]`, `["UNKNOWN"]`, `["GAP","GAP"]`, `["ALL_SCOPES","GAP"]`, `["TEXT_FILL"]`} {
		files := tokenBatchFiles()
		original := maps.Clone(files)
		plan, err := PlanTokenBatch(files, []TokenSetArgs{{Name: "original", Set: map[string]json.RawMessage{"figma.scopes": json.RawMessage(raw)}}})
		if err == nil {
			require.NotNil(t, plan)
			assert.NotEmpty(t, plan.Refused)
			assert.Empty(t, plan.Outputs)
		} else {
			assert.Nil(t, plan)
		}
		assert.Equal(t, original, files)
	}
	plan, err := PlanTokenSet(tokenBatchFiles(), TokenSetArgs{Name: "original", Set: map[string]json.RawMessage{"figma.scopes.extra": json.RawMessage(`[]`)}})
	require.Error(t, err)
	assert.Nil(t, plan)
}
