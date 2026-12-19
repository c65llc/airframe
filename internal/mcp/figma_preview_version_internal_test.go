// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/c65llc/airframe/internal/importer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFigmaVersionFramingSeparatesArbitraryBytes(t *testing.T) {
	first := newFigmaVersionHash("test")
	first.frame([]byte("ab"))
	first.frame([]byte("c"))
	second := newFigmaVersionHash("test")
	second.frame([]byte("a"))
	second.frame([]byte("bc"))
	assert.NotEqual(t, first.version(), second.version())
	third := newFigmaVersionHash("test")
	third.files("files", map[string][]byte{"a": {0, 1}, "b": {2}})
	fourth := newFigmaVersionHash("test")
	fourth.files("files", map[string][]byte{"b": {2}, "a": {0, 1}})
	assert.Equal(t, third.version(), fourth.version())
}
func TestFigmaVersionEncodingRetainsAnUnsupportedValueCause(t *testing.T) {
	version := newFigmaVersionHash("test")
	err := version.record(math.NaN())
	require.Error(t, err)
	var cause *json.UnsupportedValueError
	require.ErrorAs(t, err, &cause)
	var located *importer.FigmaError
	require.ErrorAs(t, err, &located)
	assert.NotEmpty(t, located.NextStep)
}
