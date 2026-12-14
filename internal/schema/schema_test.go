// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package schema

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSourceEveryKind(t *testing.T) {
	for _, kind := range Kinds {
		b, ok := Source(kind)
		require.True(t, ok, kind)
		var doc map[string]any
		require.NoError(t, json.Unmarshal(b, &doc), kind)
		assert.Contains(t, doc, "$schema", kind)
		// Validate names each schema by kind; none names itself.
		assert.NotContains(t, doc, "$id", kind)
	}
	assert.Len(t, sources, len(Kinds))
	_, ok := Source("widgets")
	assert.False(t, ok)
}

func TestTokensSchemaTakesModeValuesWithoutValue(t *testing.T) {
	validate := func(doc string) int {
		root, err := DecodeYAML([]byte(doc))
		require.Nil(t, err)
		return len(Validate("tokens", &root))
	}
	assert.Zero(t, validate(`{"surface": {"$extensions": {"com.c65llc.airframe": {"modes": {"appearance:dark": "{gray.900}"}}}}}`))
	assert.Zero(t, validate(`{"gap": {"$extensions": {"com.c65llc.airframe": {"density": {"compact": 4}}}}}`))
	assert.NotZero(t, validate(`{"surface": {"$extensions": {"com.c65llc.airframe": {"modes": {}}}, "$bogus": 1}}`), "only token keys")
	assert.NotZero(t, validate(`{"space": {"$extensions": {"com.c65llc.airframe": {"tier": "core"}}, "gap": {"$value": 4}}}`), "still not on a group")
}
