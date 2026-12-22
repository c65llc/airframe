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

func TestFigmaConnectBuildLintAndFormatShareTemplates(t *testing.T) {
	dir := t.TempDir()
	writeApp(t, dir, map[string]string{
		"ds/a.tokens.json":          `{"gap":{"$type":"number","$value":4,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`,
		"airframe.yaml":             "version: 1\ncontent: ds\n",
		"ds/components/button.yaml": "id: button\nshared: true\nfigma: https://www.figma.com/design/abc/Button?node-id=1-2\nimplementations: {web: src/Button.tsx}\ncontract: {properties: {label: {type: string, default: Save}}}\n",
		"src/Button.tsx":            "export const Button = () => null\n",
	})
	const template = "ds/generated/figma-connect/web/button.figma.ts"
	target := filepath.Join(dir, template)
	code, stdout, stderr := run("--root", dir, "figma", "connect", "--check")
	assert.Equal(t, ExitFindings, code, stdout, stderr)
	assert.Contains(t, stdout, template)
	assert.NoFileExists(t, target)
	code, stdout, stderr = run("--root", dir, "figma", "connect", "--json")
	require.Equal(t, ExitOK, code, stdout, stderr)
	assert.Equal(t, []string{template}, readBuildJSON(t, stdout).Written)
	original, err := os.ReadFile(target)
	require.NoError(t, err)
	code, stdout, stderr = run("--root", dir, "fmt")
	require.Equal(t, ExitOK, code, stdout, stderr)
	actual, err := os.ReadFile(target)
	require.NoError(t, err)
	assert.Equal(t, original, actual)
	require.NoError(t, os.WriteFile(target, []byte("stale\n"), 0644))
	_, stdout, stderr = run("--root", dir, "lint", "--json")
	assert.Contains(t, stdout+stderr, template+" is stale")
	code, stdout, stderr = run("--root", dir, "build")
	require.Equal(t, ExitOK, code, stdout, stderr)
	actual, err = os.ReadFile(target)
	require.NoError(t, err)
	assert.Equal(t, original, actual)
	writeApp(t, dir, map[string]string{"ds/components/button.yaml": "id: button\nshared: true\nimplementations: {web: src/Button.tsx}\n"})
	_, stdout, stderr = run("--root", dir, "lint", "--json")
	assert.Contains(t, stdout+stderr, template)
	code, stdout, stderr = run("--root", dir, "figma", "connect", "--check")
	assert.Equal(t, ExitFindings, code, stdout, stderr)
	assert.FileExists(t, target)
	code, stdout, stderr = run("--root", dir, "figma", "connect")
	require.Equal(t, ExitOK, code, stdout, stderr)
	assert.NoFileExists(t, target)
}

func TestFigmaConnectRejectsPositionalArgumentsAndMissingProject(t *testing.T) {
	code, _, _ := run("figma", "connect", "unknown")
	assert.Equal(t, ExitUsage, code)
	code, _, stderr := run("--root", filepath.Join(t.TempDir(), "missing"), "figma", "connect")
	assert.NotEqual(t, ExitOK, code)
	assert.NotEmpty(t, stderr)
}
