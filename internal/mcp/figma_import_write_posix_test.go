//go:build !windows

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFigmaOutputFailurePreservesCanonicalSuccessAndCause(t *testing.T) {
	root := figmaWriteRoot(t)
	preview, err := PreviewFigmaImportRoot(root, versionPreviewNative(), FigmaImportOptions{}, ".")
	require.NoError(t, err)
	require.NoError(t, os.Chmod(root.Name(), 0555))
	t.Cleanup(func() { require.NoError(t, os.Chmod(root.Name(), 0755)) })
	result, err := ApplyFigmaImportRoot(root, versionPreviewNative(), FigmaImportOptions{}, preview.PlanVersion, true, ".")
	require.NoError(t, err)
	assert.Contains(t, result.Written, "ds/tokens/main.tokens.json")
	require.Error(t, result.OutputError)
	assert.True(t, errors.Is(result.OutputError, fs.ErrPermission))
}

func TestFigmaWritePathsRejectSymlinkedParents(t *testing.T) {
	root := figmaWriteRoot(t)
	require.NoError(t, os.Symlink("ds", filepath.Join(root.Name(), "linked")))
	require.ErrorContains(t, checkFigmaWritePaths(root, map[string][]byte{"linked/file": nil}), "symbolic link")
}
