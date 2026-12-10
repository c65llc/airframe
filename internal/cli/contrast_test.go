// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/lint"
)

// contrastProject copies testdata/minimal, whose invariants declare one
// contrast pair over appearance, into a temp dir.
func contrastProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.CopyFS(dir, os.DirFS("../../testdata/minimal")))
	return dir
}

func TestContrastText(t *testing.T) {
	code, stdout, stderr := run("--root", contrastProject(t), "contrast")
	require.Equal(t, ExitOK, code, stderr)
	assert.Equal(t, "ink-on-surface: ink on surface (min 4.5:1)\n"+
		"  appearance:light  17.09:1  pass\n"+
		"  appearance:dark   17.09:1  pass\n"+
		"\n2 cells, 0 failing\n", stdout)
}

// --json prints lint.Matrix as the web app's contrast view reads it, and a
// failing cell exits 1 as lint would.
func TestContrastJSONFailing(t *testing.T) {
	dir := contrastProject(t)
	inv := filepath.Join(dir, "design-system/invariants.yaml")
	src, err := os.ReadFile(inv)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(inv, append(src, []byte("- id: too-strict\n  kind: contrast\n  fg: ink\n  bg: surface\n  min: 21\n")...), 0o644))

	code, stdout, stderr := run("--root", dir, "contrast", "--json")
	require.Equal(t, ExitFindings, code, stderr)
	var cells []lint.ContrastCell
	require.NoError(t, json.Unmarshal([]byte(stdout), &cells))
	require.Len(t, cells, 3)
	assert.Equal(t, "too-strict", cells[2].Invariant)
	assert.Empty(t, cells[2].Context, "no forEach: one cell")
	assert.False(t, cells[2].Pass)
	assert.Equal(t, 21.0, cells[2].Min)

	code, stdout, _ = run("--root", dir, "contrast")
	assert.Equal(t, ExitFindings, code)
	assert.Contains(t, stdout, "too-strict: ink on surface (min 21:1)\n  (every context)  17.09:1  FAIL\n")
	assert.Contains(t, stdout, "3 cells, 1 failing\n")
}

func TestContrastNone(t *testing.T) {
	dir := contrastProject(t)
	require.NoError(t, os.Remove(filepath.Join(dir, "design-system/invariants.yaml")))
	code, stdout, stderr := run("--root", dir, "contrast")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, stdout, "no contrast pairs")

	code, stdout, _ = run("--root", dir, "contrast", "--json")
	assert.Equal(t, ExitOK, code)
	assert.Equal(t, "[]\n", stdout)

	code, _, stderr = run("--root", dir, "contrast", "extra")
	assert.Equal(t, ExitUsage, code)
	assert.Contains(t, stderr, "takes no arguments")
}
