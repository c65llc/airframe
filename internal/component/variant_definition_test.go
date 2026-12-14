// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package component_test

import (
	"github.com/c65llc/airframe/internal/component"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestVariantDefinitionsAreIndependentOfCallersAndDerivedComponents(t *testing.T) {
	source := []byte("id: row\nshared: true\ntokens: [row-ink]\nvariants: [{id: plain}, {id: accent, description: Café, tokens: [row-ink]}]\n")
	base, ds := component.Parse("extends/foundation/design-system/components/row.yaml", source)
	require.Empty(t, ds)
	inherited := component.FromBase(base)
	local, ds := component.Over(inherited, "design-system/components/row.yaml", []byte("id: row\nnoun: Local row\n"))
	require.Empty(t, ds)
	for _, current := range []*component.Component{base, inherited, local} {
		definitions := current.VariantDefinitions()
		require.Len(t, definitions, 2)
		assert.Nil(t, definitions[0].Description)
		assert.Nil(t, definitions[0].Tokens)
		assert.Equal(t, "Café", *definitions[1].Description)
		assert.Equal(t, []string{"row-ink"}, *definitions[1].Tokens)
		definitions[0].ID = "changed"
		*definitions[1].Description = "Changed"
		(*definitions[1].Tokens)[0] = "changed"
		assert.Equal(t, "plain", current.VariantDefinitions()[0].ID)
		assert.Equal(t, "Café", *current.VariantDefinitions()[1].Description)
		assert.Equal(t, []string{"row-ink"}, *current.VariantDefinitions()[1].Tokens)
	}
}
