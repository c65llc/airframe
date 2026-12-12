// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package report

import (
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestShadowSourceModelInspectionResolvesProperties(t *testing.T) {
	p, ds, err := project.Load(project.MemFS{"airframe.yaml": "version: 1\ncontent: ds\n", "ds/a.tokens.json": `{"ink":{"$type":"color","$value":{"colorSpace":"oklch","components":[0.2,0,0]}}}`})
	require.NoError(t, err)
	require.Empty(t, ds)
	value := &tokens.Value{Lit: []tokens.Shadow{{OffsetX: tokens.Dim{Unit: "px"}, OffsetY: tokens.Dim{V: 2, Unit: "px"}, Blur: tokens.Dim{V: 4, Unit: "px"}, Spread: tokens.Dim{Unit: "px"}}}, ShadowRefs: []tokens.ShadowRef{{Layer: 0, Key: "color", V: &tokens.Value{Alias: "ink"}}}}
	token := &tokens.Token{Name: "lift", Type: "shadow", Default: value}
	p.Tokens.Tokens["lift"] = token
	shown := DescribeToken(p.Tokens, token)
	require.Len(t, shown.Values, 1)
	assert.Equal(t, "0 2px 4px 0 var(--ink)", shown.Values[0].Value)
	assert.Equal(t, "0 2px 4px 0 oklch(20% 0 0)", shown.Values[0].Resolved)
}
