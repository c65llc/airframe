// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package scaffold

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInit(t *testing.T) {
	for _, profile := range Profiles() {
		files, err := Init(profile)
		require.NoError(t, err, profile)
		assert.Contains(t, files, "airframe.yaml", profile)
		raw, _ := Files(profile)
		for name := range raw {
			assert.Contains(t, files, name, "%s: every profile file is written", profile)
		}
	}
	def, err := Init("")
	require.NoError(t, err)
	minimal, err := Init(Default)
	require.NoError(t, err)
	assert.Equal(t, minimal, def)
	assert.Contains(t, def, "design-system/generated/css/tokens.css", "the build's outputs are among the files")

	_, err = Init("nope")
	assert.True(t, errors.Is(err, ErrUnknownProfile))
	assert.EqualError(t, err, "unknown profile nope; use base, minimal")
}
