// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolverImportPreviewsProvesAndWrites(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "design.resolver.json")
	require.NoError(t, os.WriteFile(input, []byte(`{"version":"2025.10","resolutionOrder":[{"type":"set","name":"base","sources":[{"gap":{"$type":"number","$value":4}}]},{"type":"modifier","name":"density","default":"normal","contexts":{"normal":[],"touch":[{"gap":{"$type":"number","$value":8}}]}}]}`), 0o644))
	code, out, stderr := run("--root", dir, "import", "resolver", input, "--dry-run")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, out, "equivalent in 2 contexts across 1 tokens (2 comparisons)")
	_, err := os.Stat(filepath.Join(dir, "airframe.yaml"))
	require.True(t, os.IsNotExist(err))
	code, out, stderr = run("--root", dir, "import", "resolver", input)
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, out, "wrote airframe.yaml")
	target := filepath.Join(dir, "design-system/tokens/imported-resolver.tokens.json")
	before, err := os.ReadFile(target)
	require.NoError(t, err)
	code, _, stderr = run("--root", dir, "import", "resolver", input, "--dry-run")
	require.Equal(t, ExitUsage, code, stderr)
	code, _, stderr = run("--root", dir, "import", "resolver", input, "--force", "--dry-run")
	require.Equal(t, ExitOK, code, stderr)
	after, err := os.ReadFile(target)
	require.NoError(t, err)
	require.Equal(t, before, after)
}

func TestResolverImportRefusesWritesForInvalidSource(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "design.resolver.json")
	require.NoError(t, os.WriteFile(input, []byte(`{"version":"2025.10","resolutionOrder":[{"type":"set","name":"base","sources":[{"$ref":"../secret.json"}]}]}`), 0o644))
	code, _, stderr := run("--root", dir, "import", "resolver", input)
	require.NotEqual(t, ExitOK, code, stderr)
	assert.Contains(t, stderr, "local relative JSON file")
	_, err := os.Stat(filepath.Join(dir, "airframe.yaml"))
	require.True(t, os.IsNotExist(err))
}
