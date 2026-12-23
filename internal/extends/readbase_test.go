// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package extends

import (
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/gitfs"
	"github.com/c65llc/airframe/internal/gittest"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var _ project.BaseReader = Source{}

func closeReadBase(t *testing.T, result project.BaseRead) {
	t.Helper()
	if closer, ok := result.FS.(io.Closer); ok {
		t.Cleanup(func() { assert.NoError(t, closer.Close()) })
	}
}

func TestReadBaseCachedPinAndSettings(t *testing.T) {
	base := newBase(t)
	isolate(t)
	_, err := Fetch(base.url, base.first)
	require.NoError(t, err)
	settings := ext(base, base.first)
	settings.Exempt = []config.Exempt{{Tokens: []string{"color.text"}}}
	result, err := (Source{}).ReadBase(nil, settings, t.TempDir())
	closeReadBase(t, result)
	require.NoError(t, err)
	assert.Equal(t, "git-tree", result.Provider)
	assert.Empty(t, result.Diagnostics)
	content, err := fs.ReadFile(result.FS, "ds/a.tokens.json")
	require.NoError(t, err)
	assert.Equal(t, "{}\n", string(content), "the working tree contains the second commit")
	require.NoError(t, result.Revalidate())
	settings.Exempt[0].Tokens[0] = "color.changed"
	require.ErrorIs(t, result.Revalidate(), fs.ErrInvalid)
	settings.Exempt[0].Tokens[0] = "color.text"
	require.NoError(t, result.Revalidate())
	t.Setenv("AIRFRAME_EXTENDS_DIR", base.dir)
	require.ErrorIs(t, result.Revalidate(), fs.ErrInvalid, "a local override cannot inherit a pinned selection")
	t.Setenv("AIRFRAME_EXTENDS_DIR", "")
	require.NoError(t, result.Revalidate())
	t.Setenv(gitfs.DenyEnv, "1")
	require.ErrorIs(t, result.Revalidate(), gitfs.ErrDenied)
	t.Setenv(gitfs.DenyEnv, "0")
	require.NoError(t, result.Revalidate())
	originalCache := os.Getenv("AIRFRAME_CACHE")
	t.Setenv("AIRFRAME_CACHE", t.TempDir())
	_, err = Fetch(base.url, base.first)
	require.NoError(t, err)
	require.ErrorIs(t, result.Revalidate(), fs.ErrInvalid, "another cache holding the same pin is a different provider root")
	t.Setenv("AIRFRAME_CACHE", originalCache)
	require.NoError(t, result.Revalidate())
}

func TestReadBaseMissingCacheNeverFetches(t *testing.T) {
	base := newBase(t)
	isolate(t)
	cache := filepath.Join(t.TempDir(), "not-created")
	t.Setenv("AIRFRAME_CACHE", cache)
	result, err := (Source{}).ReadBase(nil, ext(base, base.first), t.TempDir())
	closeReadBase(t, result)
	require.ErrorIs(t, err, errNoFetch)
	assert.Nil(t, result.FS)
	require.Len(t, result.Diagnostics, 1)
	assert.Equal(t, "extends-unavailable", result.Diagnostics[0].Rule)
	_, statErr := os.Stat(cache)
	require.ErrorIs(t, statErr, fs.ErrNotExist)
	t.Setenv("AIRFRAME_OFFLINE", "1")
	_, err = (Source{}).ReadBase(nil, ext(base, base.first), t.TempDir())
	require.ErrorIs(t, err, ErrOffline)
}

func TestReadBaseLocalIdentityAndOriginalFailure(t *testing.T) {
	base := newBase(t)
	isolate(t)
	t.Setenv("AIRFRAME_EXTENDS_DIR", base.dir)
	result, err := (Source{}).ReadBase(nil, ext(base, base.first), "")
	closeReadBase(t, result)
	require.NoError(t, err)
	assert.Equal(t, "local-directory", result.Provider)
	assert.Equal(t, base.dir, result.Info.Local)
	require.Len(t, result.Diagnostics, 1)
	assert.Equal(t, "extends-local", result.Diagnostics[0].Rule)
	require.NoError(t, result.Revalidate())
	other := t.TempDir()
	t.Setenv("AIRFRAME_EXTENDS_DIR", other)
	require.ErrorIs(t, result.Revalidate(), fs.ErrInvalid)
	t.Setenv("AIRFRAME_EXTENDS_DIR", base.dir)
	require.NoError(t, result.Revalidate())
	missing := filepath.Join(other, "missing")
	t.Setenv("AIRFRAME_EXTENDS_DIR", missing)
	_, err = (Source{}).ReadBase(nil, ext(base, base.first), "")
	require.ErrorIs(t, err, fs.ErrNotExist)
	var pathError *fs.PathError
	require.ErrorAs(t, err, &pathError)
	assert.Equal(t, missing, pathError.Path)
}

func TestReadBaseThisRepoFallbackAndRootReplacement(t *testing.T) {
	isolate(t)
	repo := gittest.New(t)
	repo.Write(map[string]string{"base/airframe.yaml": "version: 1\n", "app/airframe.yaml": "version: 1\n"})
	pin := repo.Commit("base and app")
	settings := &config.Extends{Name: "base", Repo: ".", Commit: pin, Path: "base"}
	app := filepath.Join(repo.Dir, "app")
	result, err := (Source{}).ReadBase(nil, settings, app)
	closeReadBase(t, result)
	require.NoError(t, err)
	assert.Equal(t, "git-tree", result.Provider)
	require.NoError(t, result.Revalidate())
	settings.Commit = strings.Repeat("0", 40)
	fallback, err := (Source{}).ReadBase(nil, settings, app)
	closeReadBase(t, fallback)
	require.NoError(t, err)
	assert.Equal(t, "local-directory", fallback.Provider)
	assert.Equal(t, repo.Dir, fallback.Info.Local)
	require.Len(t, fallback.Diagnostics, 1)
	assert.Equal(t, "extends-local", fallback.Diagnostics[0].Rule)
	require.NoError(t, fallback.Revalidate())
	moved := repo.Dir + "-moved"
	require.NoError(t, os.Rename(repo.Dir, moved))
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(moved)) })
	require.NoError(t, os.MkdirAll(app, 0o755))
	require.Error(t, fallback.Revalidate())
}

func TestReadBaseRejectsInvalidAndDeniedSelection(t *testing.T) {
	isolate(t)
	_, err := (Source{}).ReadBase(nil, nil, "")
	require.ErrorIs(t, err, fs.ErrInvalid)
	base := newBase(t)
	t.Setenv(gitfs.DenyEnv, "1")
	result, err := (Source{}).ReadBase(nil, ext(base, base.first), t.TempDir())
	assert.Nil(t, result.FS)
	require.ErrorIs(t, err, gitfs.ErrDenied)
	t.Setenv(gitfs.DenyEnv, "0")
	_, err = (Source{}).ReadBase(nil, &config.Extends{Name: "base", Repo: ".", Path: "app", Commit: base.first}, "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "project root is unknown")
}

func TestReadBaseRejectsReplacementAtSameLocalPath(t *testing.T) {
	isolate(t)
	parent := t.TempDir()
	directory := filepath.Join(parent, "base")
	require.NoError(t, os.Mkdir(directory, 0o755))
	t.Setenv("AIRFRAME_EXTENDS_DIR", directory)
	settings := &config.Extends{Name: "base", Repo: "unused", Commit: strings.Repeat("0", 40)}
	result, err := (Source{}).ReadBase(nil, settings, "")
	require.NoError(t, err)
	moved := filepath.Join(parent, "original")
	require.NoError(t, os.Rename(directory, moved))
	require.NoError(t, os.Mkdir(directory, 0o755))
	require.ErrorIs(t, result.Revalidate(), fs.ErrInvalid)
	require.NoError(t, os.Remove(directory))
	require.NoError(t, os.Rename(moved, directory))
	require.NoError(t, result.Revalidate())
}

// A git before 2.44 ignores GIT_NO_LAZY_FETCH, so asking whether a partial
// cache holds a commit would fetch it. The wrapper leaves that variable out.
func TestReadBaseNeverFetchesFromAPromisorRemoteOnAnOldGit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the git wrapper is a shell script")
	}
	base := newBase(t)
	isolate(t)
	directory, err := Fetch(base.url, base.first)
	require.NoError(t, err)
	for _, setting := range [][]string{
		{"core.repositoryFormatVersion", "1"},
		{"extensions.partialClone", "origin"},
		{"remote.origin.url", base.url},
		{"remote.origin.promisor", "true"},
		{"remote.origin.partialclonefilter", "blob:none"},
	} {
		out, err := gitIn(t, directory, append([]string{"config"}, setting...)...)
		require.NoError(t, err, out)
	}
	actual, err := exec.LookPath("git")
	require.NoError(t, err)
	wrapper := t.TempDir()
	script := "#!/bin/sh\nunset GIT_NO_LAZY_FETCH\nexec '" + actual + "' \"$@\"\n"
	require.NoError(t, os.WriteFile(filepath.Join(wrapper, "git"), []byte(script), 0o755))
	t.Setenv("PATH", wrapper+string(os.PathListSeparator)+os.Getenv("PATH"))

	_, err = (Source{}).ReadBase(nil, ext(base, base.second), t.TempDir())
	require.ErrorIs(t, err, errNoFetch)
	t.Setenv("GIT_NO_LAZY_FETCH", "1")
	out, err := exec.Command(actual, "--git-dir="+directory, "cat-file", "-e", base.second).CombinedOutput()
	require.Error(t, err, "the selection fetched the missing commit: %s", out)

	cached, err := (Source{}).ReadBase(nil, ext(base, base.first), t.TempDir())
	closeReadBase(t, cached)
	require.NoError(t, err)
}
