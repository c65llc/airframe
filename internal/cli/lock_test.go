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

// dirBase serves one base directory at whatever commit is pinned.
type dirBase struct{ dir string }

func (d dirBase) Base(e *config.Extends, _ string) (fs.FS, project.BaseInfo, []diag.Diagnostic) {
	return os.DirFS(d.dir), project.BaseInfo{Name: e.Name, Repo: e.Repo, Commit: e.Commit}, nil
}

// TestBuildCheckCoversLock: build writes airframe.lock.json for a project
// that extends a base; build --check names it while it is missing and
// again once the pin moves without a rebuild.
func TestBuildCheckCoversLock(t *testing.T) {
	base, dir := t.TempDir(), t.TempDir()
	write := func(root, name, data string) {
		p := filepath.Join(root, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(data), 0o644))
	}
	write(base, "airframe.yaml", "version: 1\n")
	write(base, "design-system/tokens.tokens.json", `{
  "gap": { "$type": "dimension", "$value": { "value": 4, "unit": "px" }, "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } }
}`)
	const pin = "254d15f0123456789abcdef0123456789abcdef0"
	cfg := "version: 1\nextends:\n  name: reef-ui\n  repo: https://github.com/dalbrecht/reef-ui.git\n  commit: %s\nplatforms:\n  web: {emit: [css]}\n"
	write(dir, "airframe.yaml", strings.Replace(cfg, "%s", pin, 1))

	prev := project.DefaultBase
	project.DefaultBase = dirBase{base}
	t.Cleanup(func() { project.DefaultBase = prev })

	code, stdout, stderr := run("--root", dir, "build", "--check")
	assert.Equal(t, ExitFindings, code, stderr)
	assert.Contains(t, stdout, "airframe.lock.json\n", "a missing lock is stale")
	assert.NoFileExists(t, filepath.Join(dir, "airframe.lock.json"))

	code, stdout, stderr = run("--root", dir, "build")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, stdout, "wrote airframe.lock.json\n")
	lock, err := os.ReadFile(filepath.Join(dir, "airframe.lock.json"))
	require.NoError(t, err)
	assert.Contains(t, string(lock), `"commit": "`+pin+`"`)
	assert.Contains(t, string(lock), `"name": "gap"`)
	code, stdout, stderr = run("--root", dir, "build", "--check")
	assert.Equal(t, ExitOK, code, stderr)
	assert.Empty(t, stdout)

	write(dir, "airframe.yaml", strings.Replace(cfg, "%s", strings.Repeat("ab", 20), 1))
	code, stdout, stderr = run("--root", dir, "build", "--check")
	assert.Equal(t, ExitFindings, code, stderr)
	assert.Equal(t, "airframe.lock.json\ndesign-system/generated/css/tokens.css\n", stdout, "the lock, and the CSS whose header names the pin")
	code, stdout, stderr = run("--root", dir, "lint")
	assert.Equal(t, ExitFindings, code)
	assert.Contains(t, stdout+stderr, "airframe.lock.json is stale")
}
