// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/tokens"
)

func TestDesktopChromeResolvesToNeutralSurfacesAndReadableText(t *testing.T) {
	design := loadFS(t, memFS(t, appDesignDir))
	context := config.Context{"appearance": "dark", "titlebar": "mac-overlay"}
	resolveColour := func(t *testing.T, name string) color.OKLCH {
		t.Helper()
		resolved, err := design.Tokens.Resolve(name, context)
		require.NoError(t, err)
		colour, ok := resolved.Lit.(color.OKLCH)
		require.True(t, ok, "%s must resolve to a colour", name)
		return colour
	}
	for name, hex := range map[string]string{
		"suite-surface-canvas": "#121212", "suite-surface-panel": "#1b1b1b",
		"suite-surface-elevated": "#222222", "suite-surface-active": "#282828",
		"suite-border-hairline": "#2e2e2e", "suite-border-strong": "#424242",
		"suite-action-primary-bg": "#f2f2f2", "suite-action-primary-ink": "#121212",
		"backdrop-mid": "#767676", "backdrop-light": "#ebebeb",
	} {
		t.Run(name, func(t *testing.T) {
			colour := resolveColour(t, name)
			assert.Equal(t, 0.0, colour.C)
			assert.Equal(t, hex, colour.SRGB().Hex())
		})
	}
	for _, surface := range []string{"suite-surface-panel", "suite-surface-elevated", "suite-surface-active"} {
		for _, label := range []string{"suite-text-primary", "suite-text-secondary", "suite-text-muted"} {
			assert.GreaterOrEqual(t, color.Contrast(resolveColour(t, label), resolveColour(t, surface)), 4.5, "%s on %s", label, surface)
		}
	}
	for name, height := range map[string]float64{"suite-titlebar-height": 38, "suite-workspace-height": 42} {
		value, err := design.Tokens.Resolve(name, context)
		require.NoError(t, err)
		assert.Equal(t, tokens.Dim{V: height, Unit: "px"}, value.Lit)
	}
}
