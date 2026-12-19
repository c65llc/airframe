// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"github.com/c65llc/airframe/internal/importer"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func figmaWriteRoot(t *testing.T) *os.Root {
	t.Helper()
	dir := t.TempDir()
	for name, data := range formattedFigmaImportFiles(t) {
		target := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(target), 0755))
		require.NoError(t, os.WriteFile(target, []byte(data), 0644))
	}
	root, err := os.OpenRoot(dir)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, root.Close()) })
	return root
}

func TestFigmaRootApplyRequiresFreshReviewAndForce(t *testing.T) {
	root := figmaWriteRoot(t)
	native := versionPreviewNative()
	before, err := root.ReadFile("ds/tokens/main.tokens.json")
	require.NoError(t, err)
	preview, err := PreviewFigmaImportRoot(root, native, FigmaImportOptions{}, ".")
	require.NoError(t, err)
	_, err = ApplyFigmaImportRoot(root, native, FigmaImportOptions{}, preview.PlanVersion, false, ".")
	require.ErrorContains(t, err, "force")
	current, err := root.ReadFile("ds/tokens/main.tokens.json")
	require.NoError(t, err)
	assert.Equal(t, before, current)
	native["Tokens/Value.json"] += "\n"
	_, err = ApplyFigmaImportRoot(root, native, FigmaImportOptions{}, preview.PlanVersion, true, ".")
	require.Error(t, err)
	preview, err = PreviewFigmaImportRoot(root, native, FigmaImportOptions{}, ".")
	require.NoError(t, err)
	result, err := ApplyFigmaImportRoot(root, native, FigmaImportOptions{}, preview.PlanVersion, true, ".")
	require.NoError(t, err)
	assert.Contains(t, result.Written, "ds/tokens/main.tokens.json")
	current, err = root.ReadFile("ds/tokens/main.tokens.json")
	require.NoError(t, err)
	assert.NotEqual(t, before, current)
}

func TestFigmaRootPreviewBindsRootAndReadsActualIdentityLock(t *testing.T) {
	first, second := figmaWriteRoot(t), figmaWriteRoot(t)
	options := FigmaImportOptions{FileKey: "selected"}
	preview, err := PreviewFigmaImportRoot(first, versionPreviewNative(), options, ".")
	require.NoError(t, err)
	_, err = ApplyFigmaImportRoot(second, versionPreviewNative(), options, preview.PlanVersion, true, ".")
	require.Error(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(first.Name(), FigmaIdentityFile), []byte(`{"version":1,"files":{},"stamp":2}`), 0644))
	_, err = ApplyFigmaImportRoot(first, versionPreviewNative(), options, preview.PlanVersion, true, ".")
	require.Error(t, err)
	options.IdentityLock = []byte(`{}`)
	_, err = PreviewFigmaImportRoot(first, versionPreviewNative(), options, ".")
	require.ErrorContains(t, err, "IdentityLock")
}

func TestFigmaWritePathsRejectUnsafeTargetsBeforeWriting(t *testing.T) {
	root := figmaWriteRoot(t)
	for _, files := range []map[string][]byte{
		{"../escape": nil}, {".git/config": nil}, {"DS/a": nil, "ds/A": nil},
		{"ds/tokens/main.tokens.json/child": nil},
		{"ds/tokens": nil}, {"ds/./a": nil},
		{"new/caf\u00e9.json": nil, "new/cafe\u0301.json": nil},
		{"new/parent": nil, "new/parent/child.json": nil},
		{"new/PARENT/child.json": nil, "new/parent": nil},
	} {
		require.Error(t, checkFigmaWritePaths(root, files), "%v", files)
	}
	require.NoError(t, checkFigmaWritePaths(root, map[string][]byte{"new/file.json": nil}))
}

func TestFigmaRootApplyRejectsSourceEditsAndInvalidDiskLock(t *testing.T) {
	root := figmaWriteRoot(t)
	preview, err := PreviewFigmaImportRoot(root, versionPreviewNative(), FigmaImportOptions{}, ".")
	require.NoError(t, err)
	data, err := root.ReadFile("ds/tokens/main.tokens.json")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(root.Name(), "ds/tokens/main.tokens.json"), append(data, '\n'), 0644))
	_, err = ApplyFigmaImportRoot(root, versionPreviewNative(), FigmaImportOptions{}, preview.PlanVersion, true, ".")
	require.Error(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(root.Name(), FigmaIdentityFile), []byte("{"), 0644))
	_, err = PreviewFigmaImportRoot(root, versionPreviewNative(), FigmaImportOptions{FileKey: "selected"}, ".")
	var nativeError *importer.FigmaError
	require.ErrorAs(t, err, &nativeError)
	assert.NotNil(t, nativeError.Cause)
	_, err = PreviewFigmaImportRoot(nil, versionPreviewNative(), FigmaImportOptions{}, ".")
	require.Error(t, err)
}
