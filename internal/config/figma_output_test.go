// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package config

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestFigmaOutputPathsMatchConfiguredAndDefaultFolders(t *testing.T) {
	assert.Equal(t, "ds/generated/figma", (Platform{}).FigmaOutputPath("ds"))
	assert.Equal(t, "generated/figma", (Platform{}).FigmaOutputPath("."))
	assert.Equal(t, "design/native", (Platform{Out: map[string]string{"figma": "design/native/"}}).FigmaOutputPath("ds"))
}
