// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package extends

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/gittest"
)

func TestRepoLocation(t *testing.T) {
	app := filepath.Join(t.TempDir(), "app")
	for _, repo := range []string{
		"https://github.com/c65llc/reef-ui.git",
		"ssh://git@github.com/c65llc/reef-ui.git",
		"file:///srv/reef-ui",
		"git@github.com:c65llc/reef-ui.git",
		"github.com:c65llc/reef-ui.git",
	} {
		got, err := RepoLocation(repo, app)
		require.NoError(t, err, repo)
		assert.Equal(t, repo, got, "a URL is left as it is")
		got, err = RepoLocation(repo, "")
		require.NoError(t, err, repo)
		assert.Equal(t, repo, got)
	}
	abs := filepath.Join(t.TempDir(), "reef-ui")
	got, err := RepoLocation(abs, app)
	require.NoError(t, err)
	assert.Equal(t, abs, got, "an absolute path is left as it is")

	got, err = RepoLocation("../reef-ui", app)
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(filepath.Dir(app), "reef-ui"), got, "a relative path is the app root's")
	got, err = RepoLocation("vendor/reef-ui", app)
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(app, "vendor", "reef-ui"), got)

	_, err = RepoLocation("../reef-ui", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "project root")
}

// TestSourceRelativeRepo: repo: ../base names the base beside the app,
// whatever the process's working directory.
func TestSourceRelativeRepo(t *testing.T) {
	b := newBase(t)
	isolate(t)
	app := filepath.Join(filepath.Dir(b.dir), "app")
	require.NoError(t, os.Mkdir(app, 0o755))
	t.Chdir(t.TempDir())
	e := &config.Extends{Name: "reef", Repo: "../" + filepath.Base(b.dir), Commit: b.first, Line: 3}
	fsys, info, ds := Source{}.Base(e, app)
	require.Empty(t, ds)
	require.NotNil(t, fsys)
	if c, ok := fsys.(interface{ Close() error }); ok {
		t.Cleanup(func() { _ = c.Close() })
	}
	got, err := fs.ReadFile(fsys, "ds/a.tokens.json")
	require.NoError(t, err)
	assert.Equal(t, "{}\n", string(got))
	assert.Equal(t, e.Repo, info.Repo, "the repo is reported as written")

	// With the app's root unknown, a relative repo cannot be placed.
	fsys, _, ds = Source{}.Base(e, "")
	assert.Nil(t, fsys)
	require.Len(t, ds, 1)
	assert.Equal(t, "extends-unavailable", ds[0].Rule)
	assert.Contains(t, ds[0].Message, "project root")
}

// TestSourceOffline: an offline Source never fetches; it serves a commit
// the cache already holds.
func TestSourceOffline(t *testing.T) {
	b := newBase(t)
	isolate(t)
	fsys, _, ds := Source{Offline: true}.Base(ext(b, b.first), t.TempDir())
	assert.Nil(t, fsys)
	require.Len(t, ds, 1)
	assert.Equal(t, "extends-unavailable", ds[0].Rule)
	assert.Contains(t, ds[0].Message, "airframe extends fetch")
	assert.False(t, Cached(b.url, b.first), "nothing was fetched")

	_, err := Fetch(b.url, b.first)
	require.NoError(t, err)
	fsys, _, ds = Source{Offline: true}.Base(ext(b, b.first), t.TempDir())
	require.Empty(t, ds)
	require.NotNil(t, fsys)
	if c, ok := fsys.(interface{ Close() error }); ok {
		_ = c.Close()
	}
}

// TestNetworkTimeout: a fetch or ls-remote that hangs is stopped after
// the network timeout and reported as timed out.
func TestNetworkTimeout(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the hanging git stand-in is a shell script")
	}
	b := newBase(t)
	isolate(t)
	real, err := exec.LookPath("git")
	require.NoError(t, err)
	bin := t.TempDir()
	script := "#!/bin/sh\nfor a in \"$@\"; do case \"$a\" in fetch|ls-remote) exec sleep 30;; esac; done\nexec '" + real + "' \"$@\"\n"
	require.NoError(t, os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	old := netTimeout
	netTimeout = 200 * time.Millisecond
	t.Cleanup(func() { netTimeout = old })

	start := time.Now()
	_, err = Fetch(b.url, b.first)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "timed out")
	_, err = Resolve(b.url, "main")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "timed out")
	fsys, _, ds := Source{}.Base(ext(b, b.first), t.TempDir())
	assert.Nil(t, fsys)
	require.Len(t, ds, 1)
	assert.Equal(t, "extends-unavailable", ds[0].Rule)
	assert.True(t, strings.Contains(ds[0].Message, "timed out"), ds[0].Message)
	assert.Less(t, time.Since(start), 20*time.Second, "nothing waited on the hung git")
}

// TestSourceSubfolder: with extends.path set, Source still serves the
// base repo from its root, at the pin and from AIRFRAME_EXTENDS_DIR alike
// (the loader descends into the path), and its findings name the path.
func TestSourceSubfolder(t *testing.T) {
	r := gittest.New(t)
	r.Write(map[string]string{"airframe.yaml": "version: 1\n", "app-design/airframe.yaml": "version: 1\ncontent: ds\n"})
	pin := r.Commit("one")
	isolate(t)
	e := &config.Extends{Name: "chrome", Repo: fileURL(r.Dir), Commit: pin, Path: "app-design", Line: 3}

	fsys, info, ds := Source{Offline: true}.Base(e, t.TempDir())
	assert.Nil(t, fsys)
	require.Len(t, ds, 1)
	assert.Contains(t, ds[0].Message, `base "chrome" (`+e.Repo+` at commit `+pin+`, path app-design) is unavailable`)
	assert.Equal(t, "", info.Local)

	fsys, _, ds = Source{}.Base(e, t.TempDir())
	require.Empty(t, ds)
	require.NotNil(t, fsys)
	if c, ok := fsys.(interface{ Close() error }); ok {
		t.Cleanup(func() { _ = c.Close() })
	}
	got, err := fs.ReadFile(fsys, "app-design/airframe.yaml")
	require.NoError(t, err)
	assert.Equal(t, "version: 1\ncontent: ds\n", string(got), "the repo is served from its root")

	// AIRFRAME_EXTENDS_DIR names the repo's working tree, not the subfolder.
	t.Setenv("AIRFRAME_EXTENDS_DIR", r.Dir)
	fsys, info, ds = Source{}.Base(e, t.TempDir())
	require.Len(t, ds, 1)
	assert.Equal(t, "extends-local", ds[0].Rule)
	assert.Contains(t, ds[0].Message, `base "chrome" (path app-design) is read from the working tree at `)
	_, err = fs.Stat(fsys, "app-design/airframe.yaml")
	require.NoError(t, err)
	abs, err := filepath.Abs(r.Dir)
	require.NoError(t, err)
	assert.Equal(t, abs, info.Local)
}
