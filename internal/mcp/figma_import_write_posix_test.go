//go:build !windows

// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFigmaWritePathsRejectSymlinkedParents(t *testing.T) {
	root := figmaWriteRoot(t)
	require.NoError(t, os.Symlink("ds", filepath.Join(root.Name(), "linked")))
	require.ErrorContains(t, checkFigmaWritePaths(root, map[string][]byte{"linked/file": nil}), "symbolic link")
}
