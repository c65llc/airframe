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

func TestResolverReimportRetiresOnlyGeneratedWidgets(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "design.resolver.json")
	source := func(widgets string) []byte {
		return []byte(`{"version":"2025.10","resolutionOrder":[{"type":"set","name":"base","$extensions":{"com.c65llc.airframe":{"widgets":` + widgets + `}},"sources":[{"gap":{"$type":"number","$value":4}}]}]}`)
	}
	require.NoError(t, os.WriteFile(input, source(`["old","kept","custom"]`), 0o644))
	code, _, stderr := run("--root", dir, "import", "resolver", input)
	require.Equal(t, ExitOK, code, stderr)
	widgetDir := filepath.Join(dir, "design-system/tokens/resolver-widgets")
	old := filepath.Join(widgetDir, "old.tokens.json")
	kept := filepath.Join(widgetDir, "kept.tokens.json")
	custom := filepath.Join(widgetDir, "custom.tokens.json")
	original, err := os.ReadFile(old)
	require.NoError(t, err)
	authored := []byte(`{"$extensions":{"com.c65llc.airframe":{"widget":"custom"}},"extra":{"$type":"number","$value":2,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`)
	require.NoError(t, os.WriteFile(custom, authored, 0o644))
	require.NoError(t, os.WriteFile(input, source(`["kept","new"]`), 0o644))
	code, out, stderr := run("--root", dir, "import", "resolver", input, "--force", "--dry-run")
	require.Equal(t, ExitOK, code, stderr)
	require.Contains(t, out, "would remove design-system/tokens/resolver-widgets/old.tokens.json")
	stillThere, err := os.ReadFile(old)
	require.NoError(t, err)
	require.Equal(t, original, stillThere)
	code, out, stderr = run("--root", dir, "import", "resolver", input, "--force")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, out, "removed design-system/tokens/resolver-widgets/old.tokens.json")
	assert.NoFileExists(t, old)
	assert.FileExists(t, kept)
	assert.FileExists(t, filepath.Join(widgetDir, "new.tokens.json"))
	got, err := os.ReadFile(custom)
	require.NoError(t, err)
	assert.Equal(t, authored, got)
}

func TestResolverImportComparesTheCompleteStagedProject(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "design.resolver.json")
	require.NoError(t, os.WriteFile(input, []byte(`{"version":"2025.10","resolutionOrder":[{"type":"set","name":"base","sources":[{"gap":{"$type":"number","$value":4}}]},{"type":"modifier","name":"appearance","default":"light","contexts":{"light":[],"dark":[]}}]}`), 0o644))
	code, _, stderr := run("--root", dir, "import", "resolver", input)
	require.Equal(t, ExitOK, code, stderr)
	target := filepath.Join(dir, "design-system/tokens/imported-resolver.tokens.json")
	require.NoError(t, os.Remove(target))
	override := filepath.Join(dir, "design-system/tokens/dark.tokens.json")
	declare := func(value string) {
		require.NoError(t, os.WriteFile(override, []byte(`{"$extensions":{"com.c65llc.airframe":{"mode":"appearance:dark"}},"gap":{"$type":"number","$value":`+value+`}}`), 0o644))
	}
	declare("100")
	code, out, stderr := run("--root", dir, "import", "resolver", input, "--force")
	require.Equal(t, ExitFindings, code, stderr)
	assert.Contains(t, out, "changes its value in context appearance:dark")
	require.NoFileExists(t, target)
	declare("4")
	code, out, stderr = run("--root", dir, "import", "resolver", input, "--force")
	require.Equal(t, ExitOK, code, out+stderr)
	require.FileExists(t, target)
}
