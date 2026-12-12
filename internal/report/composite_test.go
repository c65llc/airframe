// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package report

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/project"
)

// TestDescribeTokenComposite: a composite whose parts alias shows its
// resolved parts, and an alias that leads nowhere is a problem, not a
// panic.
func TestDescribeTokenComposite(t *testing.T) {
	p, _, err := project.Load(project.MemFS{
		"airframe.yaml": "version: 1\ncontent: ds\n",
		"ds/a.tokens.json": `{
  "thin": {"$type": "dimension", "$value": {"value": 1, "unit": "px"}},
  "edge": {"$type": "border", "$value": {"color": {"colorSpace": "oklch", "components": [0.2, 0, 0]}, "width": "{thin}", "style": "solid"}},
  "lost": {"$type": "border", "$value": "{missing}"}
}`,
	})
	require.NoError(t, err)
	require.NotNil(t, p)
	edge := DescribeToken(p.Tokens, p.Tokens.Tokens["edge"])
	require.Len(t, edge.Values, 1)
	assert.Equal(t, "var(--thin) solid oklch(20% 0 0)", edge.Values[0].Value)
	assert.Equal(t, "1px solid oklch(20% 0 0)", edge.Values[0].Resolved)
	lost := DescribeToken(p.Tokens, p.Tokens.Tokens["lost"])
	require.Len(t, lost.Values, 1)
	assert.Contains(t, lost.Values[0].Problem, "missing")
}
