// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package report

import (
	"encoding/json"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"os"
	"testing"
)

func TestShadowSourceValuesKeepPropertyReferences(t *testing.T) {
	p, ds, err := project.Load(os.DirFS("../../testdata/shadow-references"))
	require.NoError(t, err)
	require.Empty(t, ds)
	values, err := Values(p, []config.Context{{}}, nil, false)
	require.NoError(t, err)
	for _, token := range values.Tokens {
		if token.Name == "lift" {
			source, err := json.Marshal(token.Set["$value"])
			require.NoError(t, err)
			assert.Contains(t, string(source), `"color":"{ink}"`)
			assert.Contains(t, string(source), `"blur":"{distance}"`)
		}
	}
	usages, err := DescribeUsages(p, p.Tokens.Tokens["distance"], "")
	require.NoError(t, err)
	assert.Len(t, usages.AliasedBy, 4)
}

func TestShadowShowResolvesPropertyReferences(t *testing.T) {
	p, ds, err := project.Load(os.DirFS("../../testdata/shadow-references"))
	require.NoError(t, err)
	require.Empty(t, ds)
	shown := DescribeToken(p.Tokens, p.Tokens.Tokens["lift"])
	require.Len(t, shown.Values, 1)
	assert.Equal(t, "2px 2px 2px 2px oklch(20% 0 0)", shown.Values[0].Resolved)
}
