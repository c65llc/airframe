// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestComponentSetRejectsNullOptionalVariantFieldsWithoutWrites(t *testing.T) {
	for _, field := range []string{"description", "tokens"} {
		t.Run(field, func(t *testing.T) {
			root := fixture(t, "consumers")
			before := snapshot(t, root)
			failure := fails(t, root, "airframe_component_set", map[string]any{"id": "button", "set": map[string]any{"variants": []any{map[string]any{"id": "plain", field: nil}}}})
			assert.Contains(t, failure, field)
			assert.Equal(t, before, snapshot(t, root))
		})
	}
}

func TestComponentSetRejectsNonObjectVariantRecordsWithoutWrites(t *testing.T) {
	root := fixture(t, "consumers")
	before := snapshot(t, root)
	failure := fails(t, root, "airframe_component_set", map[string]any{"id": "button", "set": map[string]any{"variants": []any{"plain"}}})
	assert.Contains(t, failure, "variants must be a list")
	assert.Equal(t, before, snapshot(t, root))
}
