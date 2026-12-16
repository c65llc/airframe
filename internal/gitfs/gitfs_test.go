// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package gitfs

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/gittest"
)

func TestGitFS(t *testing.T) {
	r := gittest.New(t)
	r.Write(map[string]string{
		"README.md":                     "outside the project\n",
		"proj/airframe.yaml":            "version: 1\n",
		"proj/ds/tokens/a.tokens.json":  "{}\n",
		"proj/ds/tokens/b.tokens.json":  "{\"b\": 1}\n",
		"proj/ds/themes/dark.json":      "dark\n",
		"proj-sibling/not-included.txt": "no\n",
	})
	first := r.Commit("one")
	r.Write(map[string]string{"proj/ds/tokens/a.tokens.json": "{\"changed\": true}\n"})
	r.Remove("proj/ds/themes")
	r.Commit("two")

	repo, err := Open(filepath.Join(r.Dir, "proj"))
	require.NoError(t, err)
	assert.Equal(t, "proj/", repo.Prefix)
	sha, err := repo.Resolve("HEAD~1")
	require.NoError(t, err)
	assert.Equal(t, first, sha)

	fsys, err := repo.FS(sha)
	require.NoError(t, err)
	t.Cleanup(func() { _ = fsys.Close() })

	// Read: the file as it was at the first commit, not as it is now.
	b, err := fs.ReadFile(fsys, "ds/tokens/a.tokens.json")
	require.NoError(t, err)
	assert.Equal(t, "{}\n", string(b))

	// Stat: a file's size and a directory.
	fi, err := fs.Stat(fsys, "ds/tokens/b.tokens.json")
	require.NoError(t, err)
	assert.Equal(t, int64(9), fi.Size())
	assert.False(t, fi.IsDir())
	fi, err = fs.Stat(fsys, "ds")
	require.NoError(t, err)
	assert.True(t, fi.IsDir())

	// A directory listing, sorted, and only under the project.
	ents, err := fs.ReadDir(fsys, ".")
	require.NoError(t, err)
	var names []string
	for _, e := range ents {
		names = append(names, e.Name())
	}
	assert.Equal(t, []string{"airframe.yaml", "ds"}, names)
	ents, err = fs.ReadDir(fsys, "ds")
	require.NoError(t, err)
	require.Len(t, ents, 2)
	assert.Equal(t, "themes", ents[0].Name())
	assert.True(t, ents[0].IsDir())

	// A missing path, including one outside the project.
	for _, p := range []string{"nope.txt", "ds/nope", "../README.md", "README.md", "proj-sibling/not-included.txt"} {
		_, err = fs.ReadFile(fsys, p)
		assert.True(t, errors.Is(err, fs.ErrNotExist) || errors.Is(err, fs.ErrInvalid), "%s: %v", p, err)
	}

	// The whole tree passes the standard fs.FS conformance checks.
	require.NoError(t, fstest.TestFS(fsys, "airframe.yaml", "ds/tokens/a.tokens.json", "ds/tokens/b.tokens.json", "ds/themes/dark.json"))

	// At HEAD the theme directory is gone and a.tokens.json changed.
	head, err := repo.Resolve("HEAD")
	require.NoError(t, err)
	now, err := repo.FS(head)
	require.NoError(t, err)
	t.Cleanup(func() { _ = now.Close() })
	_, err = fs.Stat(now, "ds/themes")
	assert.ErrorIs(t, err, fs.ErrNotExist)
	b, err = fs.ReadFile(now, "ds/tokens/a.tokens.json")
	require.NoError(t, err)
	assert.Equal(t, "{\"changed\": true}\n", string(b))
}

func TestGitFSRootProject(t *testing.T) {
	r := gittest.New(t)
	r.Write(map[string]string{"airframe.yaml": "version: 1\n"})
	r.Commit("one")
	repo, err := Open(r.Dir)
	require.NoError(t, err)
	assert.Equal(t, "", repo.Prefix)
	sha, err := repo.Resolve("main")
	require.NoError(t, err)
	fsys, err := repo.FS(sha)
	require.NoError(t, err)
	defer fsys.Close()
	b, err := fs.ReadFile(fsys, "airframe.yaml")
	require.NoError(t, err)
	assert.Equal(t, "version: 1\n", string(b))
}

func TestResolveRefs(t *testing.T) {
	r := gittest.New(t)
	r.Write(map[string]string{"a.txt": "1\n"})
	one := r.Commit("one")
	r.Git("branch", "feature/slash")
	r.Git("tag", "v1.0.0")
	r.Git("tag", "-a", "-m", "annotated", "v1.0.1")
	r.Write(map[string]string{"a.txt": "2\n"})
	two := r.Commit("two")

	repo, err := Open(r.Dir)
	require.NoError(t, err)
	for ref, want := range map[string]string{
		"feature/slash": one, "v1.0.0": one, "v1.0.1": one, one[:7]: one,
		"HEAD~1": one, "HEAD": two, "main": two, "HEAD^{tree}^{}": "",
	} {
		got, err := repo.Resolve(ref)
		if want == "" {
			assert.Error(t, err, ref)
			continue
		}
		require.NoError(t, err, ref)
		assert.Equal(t, want, got, ref)
	}

	for _, ref := range []string{"--output=/tmp/x", "-h", "-", "", "ma\x00in", "nope", "HEAD~99"} {
		_, err := repo.Resolve(ref)
		var re *RefError
		require.ErrorAs(t, err, &re, "%q", ref)
		assert.Equal(t, ref, re.Ref)
	}
}

func TestOpenOutsideWorkTree(t *testing.T) {
	r := gittest.New(t)
	_, err := Open(t.TempDir())
	assert.ErrorIs(t, err, ErrNotWorkTree)
	_, err = Open(filepath.Join(r.Dir, ".git"))
	assert.ErrorIs(t, err, ErrNotWorkTree)
}

// UIJIG_DENY_GIT turns every git command off, before git is even looked
// up, as the desktop apps' Git access setting does for their CLI.
func TestDenyEnvRefusesGit(t *testing.T) {
	r := gittest.New(t) // skips when git is absent
	for _, v := range []string{"", "0"} {
		t.Setenv(DenyEnv, v)
		assert.False(t, Denied(), "%q", v)
	}
	t.Setenv(DenyEnv, "1")
	assert.True(t, Denied())
	_, err := Open(r.Dir)
	assert.ErrorIs(t, err, ErrDenied)
	_, err = OpenBare(r.Dir)
	assert.ErrorIs(t, err, ErrDenied)
	_, err = Binary()
	assert.ErrorIs(t, err, ErrDenied)
	assert.Contains(t, ErrDenied.Error(), "turn Git access on in Settings")
}

func TestOpenNoGit(t *testing.T) {
	gittest.New(t) // skips when git is absent
	t.Setenv("PATH", "")
	_, err := Open(t.TempDir())
	assert.ErrorIs(t, err, ErrNoGit)
}

// The variables that point git at another repository, another config file
// or inject config never reach git; the rest of the environment does.
func TestEnvScrubs(t *testing.T) {
	for _, name := range []string{
		"GIT_DIR", "GIT_WORK_TREE", "GIT_CONFIG_PARAMETERS", "GIT_CONFIG_COUNT",
		"GIT_CONFIG_KEY_0", "GIT_CONFIG_VALUE_0",
		"GIT_CONFIG_GLOBAL", "GIT_CONFIG_SYSTEM", "GIT_CONFIG",
	} {
		t.Setenv(name, "/elsewhere")
	}
	t.Setenv("AIRFRAME_KEPT", "1")
	got := env()
	for _, kv := range got {
		name, _, _ := strings.Cut(kv, "=")
		assert.NotContains(t, []string{
			"GIT_DIR", "GIT_WORK_TREE", "GIT_CONFIG_PARAMETERS", "GIT_CONFIG_COUNT",
			"GIT_CONFIG_KEY_0", "GIT_CONFIG_VALUE_0",
			"GIT_CONFIG_GLOBAL", "GIT_CONFIG_SYSTEM", "GIT_CONFIG",
		}, name)
	}
	assert.Contains(t, got, "AIRFRAME_KEPT=1")
}

// A partial clone's missing blob makes git fetch it from the promisor
// remote, through the repository's own core.sshCommand, unless lazy
// fetching is off, and git before 2.44 does not know GIT_NO_LAZY_FETCH.
// With that variable left out, as such a git would ignore it, reading the
// blob runs nothing and fails cleanly.
func TestAHostilePromisorRemoteRunsNothingOnAGitWithoutNoLazyFetch(t *testing.T) {
	r := gittest.New(t)
	r.Write(map[string]string{"airframe.yaml": "version: 1\n"})
	r.Commit("one")
	r.Git("config", "uploadpack.allowFilter", "true")
	parent := t.TempDir()
	url := "file://" + filepath.ToSlash(r.Dir)
	if !strings.HasPrefix(filepath.ToSlash(r.Dir), "/") {
		url = "file:///" + filepath.ToSlash(r.Dir)
	}
	clone := exec.Command("git", "clone", "-q", "--no-checkout", "--filter=blob:none", url, "b")
	clone.Dir = parent
	clone.Env = gittest.Env(parent)
	out, err := clone.CombinedOutput()
	require.NoError(t, err, "%s", out)
	b := filepath.Join(parent, "b")
	for _, kv := range [][]string{{"remote.origin.url", "ssh://localhost/x"}, {"core.sshCommand", "touch PWNED"}} {
		cfg := exec.Command("git", "-C", b, "config", kv[0], kv[1])
		cfg.Env = gittest.Env(parent)
		out, err := cfg.CombinedOutput()
		require.NoError(t, err, "%s", out)
	}

	saved := unset
	unset = []string{"GIT_NO_LAZY_FETCH"}
	t.Cleanup(func() { unset = saved })
	repo, err := Open(b)
	require.NoError(t, err)
	sha, err := repo.Resolve("HEAD")
	require.NoError(t, err)
	if fsys, err := repo.FS(sha); err == nil {
		t.Cleanup(func() { _ = fsys.Close() })
		_, err = fs.ReadFile(fsys, "airframe.yaml")
		assert.Error(t, err, "the missing blob is not read")
	}
	assert.NoFileExists(t, filepath.Join(b, "PWNED"), "git ran the repository's core.sshCommand")
}

// A bare repository opens with no prefix and serves a commit's whole
// tree, even when the user's config allows only explicit bare
// repositories; a work tree is not bare.
func TestOpenBare(t *testing.T) {
	r := gittest.New(t)
	r.Write(map[string]string{"airframe.yaml": "version: 1\n", "ds/a.tokens.json": "{}\n"})
	first := r.Commit("one")
	r.Write(map[string]string{"ds/a.tokens.json": "{\"b\": 1}\n"})
	r.Commit("two")
	bare := filepath.Join(t.TempDir(), "base.git")
	r.Git("clone", "-q", "--bare", r.Dir, bare)

	home := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(home, ".gitconfig"), []byte("[safe]\n\tbareRepository = explicit\n"), 0o644))
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)

	repo, err := OpenBare(bare)
	require.NoError(t, err)
	assert.Equal(t, "", repo.Prefix)
	fsys, err := repo.FS(first)
	require.NoError(t, err)
	t.Cleanup(func() { _ = fsys.Close() })
	b, err := fs.ReadFile(fsys, "ds/a.tokens.json")
	require.NoError(t, err)
	assert.Equal(t, "{}\n", string(b))
	b, err = fs.ReadFile(fsys, "airframe.yaml")
	require.NoError(t, err)
	assert.Equal(t, "version: 1\n", string(b))

	_, err = OpenBare(r.Dir)
	assert.ErrorIs(t, err, ErrNotBare)
	_, err = OpenBare(t.TempDir())
	assert.ErrorIs(t, err, ErrNotBare)

	t.Setenv("PATH", "")
	_, err = OpenBare(bare)
	assert.ErrorIs(t, err, ErrNoGit)
}
