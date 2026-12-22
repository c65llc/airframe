// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package report

import (
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"os"
	"testing"
)

func TestCalculatedInspectionRetainsRecipeAndResolvedValues(t *testing.T) {
	p, ds, err := project.Load(os.DirFS("../../testdata/calculations"))
	require.NoError(t, err)
	require.Empty(t, ds)
	shown := DescribeToken(p.Tokens, p.Tokens.Tokens["step"])
	require.Len(t, shown.Values, 1)
	assert.Equal(t, "4px", shown.Values[0].Resolved)
	assert.Equal(t, "calc(var(--unit) * 2)", shown.Values[0].Value)
	values, err := Values(p, []config.Context{{"appearance": "light"}, {"appearance": "dark"}}, nil, false)
	require.NoError(t, err)
	step := tokenNamed(t, values, "step")
	assert.Equal(t, map[string]any{"from": "{unit}", "expression": "value * 2"}, step.Set["$value"])
	assert.Equal(t, "8px", step.Values[1].Value)
}
