// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"os"
	"testing"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/require"
)

// The fixture was exported from the actual Penpot 2.20.0 editor after it
// imported app-design's Penpot-profile ZIP. Both inputs must produce the same
// neutral Airframe contract, including the font-family aliases.
func TestStudioRealPenpotAppDesignExportMatchesOriginalProfile(t *testing.T) {
	original, diagnostics, err := project.Load(os.DirFS("../../app-design"))
	require.NoError(t, err)
	require.Empty(t, diagnostics)
	platform := config.Platform{Name: "penpot", Emit: []string{"tokens-studio"}, Out: map[string]string{"tokens-studio": "export"}, Options: map[string]any{"profile": emit.ProfilePenpot}}
	out, err := emit.TokensStudio(original, platform)
	require.NoError(t, err)
	exported := project.MemFS{}
	for name, data := range out {
		exported[name] = string(data)
	}
	before, err := ImportTokensStudio(exported, "export", nil, StudioOptions{})
	require.NoError(t, err)
	after, err := ImportTokensStudio(os.DirFS("testdata"), "penpot-2.20.0-app-design.json", nil, StudioOptions{})
	require.NoError(t, err)
	require.Equal(t, 251, after.Tokens)
	require.Equal(t, 16, after.Contexts)
	require.Equal(t, 4016, after.Comparisons)
	contract := func(result StudioResult) map[string][]byte {
		fsys := project.MemFS{}
		for name, data := range result.Files {
			fsys[name] = string(data)
		}
		loaded, diagnostics, err := project.Load(fsys)
		require.NoError(t, err)
		require.Empty(t, diagnostics)
		files, diagnostics := emit.Build(loaded, nil)
		require.Empty(t, diagnostics)
		return files
	}
	require.Equal(t, contract(before), contract(after))
}
