// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"os"
	"path/filepath"
	"testing"
)

func TestStudioImportPreviewsAndWritesOnlyAfterProof(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "export.json")
	require.NoError(t, os.WriteFile(input, []byte(`{"global":{"gap":{"type":"spacing","value":"4px"}}}`), 0o644))
	code, out, stderr := run("--root", dir, "import", "tokens-studio", input, "--dry-run")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, out, "equivalent in 1 contexts across 1 tokens")
	assert.Contains(t, out, "gap: inferred primitive")
	_, err := os.Stat(filepath.Join(dir, "airframe.yaml"))
	assert.True(t, os.IsNotExist(err))
	code, out, stderr = run("--root", dir, "import", "tokens-studio", input)
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, out, "wrote airframe.yaml")
	target := filepath.Join(dir, "design-system/tokens/imported.tokens.json")
	before, err := os.ReadFile(target)
	require.NoError(t, err)
	code, _, stderr = run("--root", dir, "import", "tokens-studio", input, "--dry-run")
	assert.Equal(t, ExitUsage, code)
	assert.Contains(t, stderr, "--force")
	code, _, stderr = run("--root", dir, "import", "tokens-studio", input, "--force", "--dry-run")
	require.Equal(t, ExitOK, code, stderr)
	after, err := os.ReadFile(target)
	require.NoError(t, err)
	assert.Equal(t, before, after)
}

func TestStudioImportRejectsInvalidAndOutsideInputsWithoutWrites(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "export.json")
	require.NoError(t, os.WriteFile(input, []byte(`{"global":{"gap":{"type":"spacing","value":"4px 8px"}}}`), 0o644))
	code, _, _ := run("--root", dir, "import", "tokens-studio", input)
	assert.Equal(t, ExitFindings, code)
	_, err := os.Stat(filepath.Join(dir, "airframe.yaml"))
	assert.True(t, os.IsNotExist(err))
	code, _, stderr := run("--root", t.TempDir(), "import", "tokens-studio", input)
	assert.Equal(t, ExitUsage, code)
	assert.Contains(t, stderr, "outside the project")
}

func TestStudioImportReportsMalformedJSONAsFindings(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "export.json")
	require.NoError(t, os.WriteFile(input, []byte(`{broken`), 0o644))
	code, out, _ := run("--root", dir, "import", "tokens-studio", input)
	assert.Equal(t, ExitFindings, code)
	assert.Contains(t, out, "json-syntax")
	assert.Contains(t, out, "fix the export and retry")
}

func TestStudioImportForceDoesNotHideOtherSourceCollisions(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "export.json")
	require.NoError(t, os.WriteFile(input, []byte(`{"global":{"gap":{"type":"spacing","value":"4px"}}}`), 0o644))
	code, _, stderr := run("--root", dir, "import", "tokens-studio", input)
	require.Equal(t, ExitOK, code, stderr)
	target := filepath.Join(dir, "design-system/tokens/imported.tokens.json")
	before, err := os.ReadFile(target)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "design-system/tokens/other.tokens.json"), []byte(`{"gap":{"$type":"dimension","$value":{"value":8,"unit":"px"}}}`), 0o644))
	code, out, _ := run("--root", dir, "import", "tokens-studio", input, "--force")
	assert.Equal(t, ExitFindings, code)
	assert.Contains(t, out, "token-duplicate")
	after, err := os.ReadFile(target)
	require.NoError(t, err)
	assert.Equal(t, before, after)
}
