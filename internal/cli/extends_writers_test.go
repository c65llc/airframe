// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/project"
)

// memBase serves one fixed base, as a test's stand-in for git.
type memBase struct{ fsys fs.FS }

func (m memBase) Base(e *config.Extends, _ string) (fs.FS, project.BaseInfo, []diag.Diagnostic) {
	return m.fsys, project.BaseInfo{Name: e.Name, Repo: e.Repo, Commit: e.Commit}, nil
}

// baseRaw is the base's token file as the base wrote it: not in canonical
// form, so fmt would rewrite it were it the app's to write.
const baseRaw = `{"ink":{"$type":"color","$value":{"colorSpace":"oklch","components":[0.2,0,0]},"$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}}}`

// extendsApp writes an app extending reef-ui, with one token of its own, to
// a temporary directory and serves the base from memory for the test.
func extendsApp(t *testing.T) string {
	t.Helper()
	old := project.DefaultBase
	project.DefaultBase = memBase{project.MemFS{
		"airframe.yaml": "version: 1\n",
		"design-system/tokens/semantic.tokens.json": baseRaw,
	}}
	t.Cleanup(func() { project.DefaultBase = old })
	dir := t.TempDir()
	files := map[string]string{
		"airframe.yaml": "version: 1\nextends:\n  name: reef-ui\n  repo: https://github.com/dalbrecht/reef-ui.git\n  commit: 254d15f0123456789abcdef0123456789abcdef0\n",
		"design-system/tokens/app.tokens.json": `{
  "brand": {
    "$type": "color",
    "$value": "{ink}",
    "$extensions": {
      "com.c65llc.airframe": {
        "tier": "semantic"
      }
    }
  }
}
`,
	}
	for name, data := range files {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600))
	}
	return dir
}

func TestFmtSkipsBase(t *testing.T) {
	dir := extendsApp(t)
	code, stdout, stderr := run("--root", dir, "fmt", "--check")
	assert.NotContains(t, stdout, "extends/")
	assert.NotContains(t, stderr, "extends/")
	_, err := os.Stat(filepath.Join(dir, "extends"))
	assert.True(t, os.IsNotExist(err))
	code2, stdout, stderr := run("--root", dir, "fmt")
	assert.Equal(t, code, code2, stderr)
	assert.NotContains(t, stdout, "extends/")
	_, err = os.Stat(filepath.Join(dir, "extends"))
	assert.True(t, os.IsNotExist(err), "fmt wrote the base into the app")
}

func TestRenameRefusesBase(t *testing.T) {
	dir := extendsApp(t)
	code, _, stderr := run("--root", dir, "rename", "ink", "text")
	assert.Equal(t, ExitFindings, code)
	assert.Contains(t, stderr, "rename: ink belongs to reef-ui; rename it there, then airframe extends update and airframe rename --base ink text")
	_, err := os.Stat(filepath.Join(dir, "extends"))
	assert.True(t, os.IsNotExist(err))
}

func TestRetireRefusesBase(t *testing.T) {
	dir := extendsApp(t)
	code, _, stderr := run("--root", dir, "retire", "ink")
	assert.Equal(t, ExitFindings, code)
	assert.Contains(t, stderr, "retire: ink belongs to reef-ui; retire it there")
	_, err := os.Stat(filepath.Join(dir, "extends"))
	assert.True(t, os.IsNotExist(err))
}

func TestHookIgnoresBaseFile(t *testing.T) {
	dir := extendsApp(t)
	p, _, err := project.LoadWith(os.DirFS(dir), project.DefaultBase, dir)
	require.NoError(t, err)
	require.NotNil(t, p)
	assert.False(t, isProjectFile("extends/reef-ui/design-system/tokens/semantic.tokens.json", p.Config, p))
	assert.True(t, isProjectFile("design-system/tokens/app.tokens.json", p.Config, p))
}

func TestReferenceCommandsMarkBase(t *testing.T) {
	dir := extendsApp(t)

	_, out, _ := run("--root", dir, "find", "ink")
	assert.Contains(t, out, "  [reef-ui]\n")
	_, out, _ = run("--root", dir, "find", "brand")
	assert.NotContains(t, out, "[reef-ui]")

	_, out, _ = run("--root", dir, "find", "--json", "ink")
	assert.Contains(t, out, `"layer": "reef-ui"`)
	_, out, _ = run("--root", dir, "find", "--json", "brand")
	assert.NotContains(t, out, `"layer"`)

	_, out, _ = run("--root", dir, "usages", "--json", "ink")
	assert.Contains(t, out, `"layer": "reef-ui"`)
	_, out, _ = run("--root", dir, "usages", "--json", "brand")
	assert.NotContains(t, out, `"layer"`)
	_, out, _ = run("--root", dir, "usages", "ink")
	assert.True(t, strings.HasPrefix(out, "ink  [reef-ui]\n"), out)

	_, out, _ = run("--root", dir, "show", "--json", "ink")
	assert.Contains(t, out, `"layer": "reef-ui"`)
	_, out, _ = run("--root", dir, "show", "--json", "brand")
	assert.NotContains(t, out, `"layer"`)
	_, out, _ = run("--root", dir, "show", "ink")
	assert.True(t, strings.HasPrefix(out, "ink  [reef-ui]\n"), out)
}
