// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package extends

import (
	"io/fs"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/gittest"
)

// TestSourceThisRepo: repo . reads the base from the app's own
// repository at the pin, with no fetch and no cache; a clone without the
// commit reads the working tree, with extends-local saying why.
func TestSourceThisRepo(t *testing.T) {
	isolate(t)
	t.Setenv("AIRFRAME_OFFLINE", "1") // nothing may be fetched
	r := gittest.New(t)
	r.Write(map[string]string{"app-design/airframe.yaml": "version: 1\n", "app-design/ds/a.tokens.json": "{}\n", "web/app/airframe.yaml": "version: 1\n"})
	pin := r.Commit("one")
	r.Write(map[string]string{"app-design/ds/a.tokens.json": "{\"b\": 1}\n"})
	r.Commit("two")
	r.Write(map[string]string{"app-design/ds/a.tokens.json": "{\"c\": 1}\n"}) // uncommitted

	app := filepath.Join(r.Dir, "web", "app")
	e := &config.Extends{Name: "app-design", Repo: ".", Commit: pin, Path: "app-design", Line: 2}
	fsys, info, ds := Source{}.Base(e, app)
	require.Empty(t, ds)
	if c, ok := fsys.(interface{ Close() error }); ok {
		t.Cleanup(func() { _ = c.Close() })
	}
	got, err := fs.ReadFile(fsys, "app-design/ds/a.tokens.json")
	require.NoError(t, err)
	assert.Equal(t, "{}\n", string(got), "the pinned commit's file")
	assert.Equal(t, "", info.Local)

	loc, err := RepoLocation(".", app)
	require.NoError(t, err)
	assert.Equal(t, r.Dir, loc, "the work tree's root, for extends diff and update")

	// A project cannot extend itself.
	_, _, ds = Source{}.Base(&config.Extends{Name: "x", Repo: ".", Commit: pin, Path: "web/app"}, app)
	require.Len(t, ds, 1)
	assert.Equal(t, "extends-invalid", ds[0].Rule)

	// A shallow clone without the pin falls back to its working tree.
	shallow := filepath.Join(t.TempDir(), "shallow")
	cmd := exec.Command("git", "clone", "-q", "--depth", "1", "file://"+filepath.ToSlash(r.Dir), shallow)
	cmd.Env = gittest.Env(t.TempDir())
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	fsys, info, ds = Source{}.Base(e, filepath.Join(shallow, "web", "app"))
	require.Len(t, ds, 1)
	assert.Equal(t, "extends-local", ds[0].Rule)
	assert.Contains(t, ds[0].Message, "does not have the pinned commit "+pin)
	assert.Equal(t, shallow, info.Local)
	got, err = fs.ReadFile(fsys, "app-design/ds/a.tokens.json")
	require.NoError(t, err)
	assert.Equal(t, "{\"b\": 1}\n", string(got), "the clone's working tree")

	// Outside a repository, repo . names nothing.
	_, _, ds = Source{}.Base(e, t.TempDir())
	require.Len(t, ds, 1)
	assert.Equal(t, "extends-unavailable", ds[0].Rule)
}
