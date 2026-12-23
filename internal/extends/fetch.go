// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Package extends fetches the base project an app extends into a bare git
// cache and serves it, at its pinned commit, as an fs.FS. The commit SHA is
// the verification: git addresses every object by its content, so a cache
// holding the commit holds exactly the pinned tree.
//
// Fetching keeps the user's git config and credential helpers, so a
// private base works with whatever auth the machine has, but allows only
// the https, ssh and file transports and runs no hooks. Reading the cache
// goes through gitfs and its scrubbed, transport-free environment.
package extends

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/rogpeppe/go-internal/lockedfile"

	"github.com/c65llc/airframe/internal/gitfs"
)

// ErrOffline is returned by Fetch when AIRFRAME_OFFLINE=1 and the cache
// lacks the commit.
var ErrOffline = errors.New("AIRFRAME_OFFLINE=1 forbids fetching, and the commit is not in the cache")

// errNoFetch is returned when the caller loads offline (Source.Offline)
// and the cache lacks the commit.
var errNoFetch = errors.New("this run does not fetch, and the commit is not in the cache; run airframe extends fetch")

// errTimedOut is the cause of a network git command stopped at
// netTimeout.
var errTimedOut = errors.New("timed out")

// netTimeout bounds each git command that reaches the network (fetch and
// ls-remote), so an unreachable host or a prompt nobody answers cannot
// hang a run. Tests shorten it.
var netTimeout = 2 * time.Minute

// ErrNotFound is returned by Fetch when the repository was reached but
// has no such commit.
var ErrNotFound = errors.New("the repository has no such commit")

// shaRE is a full SHA-1 or SHA-256 commit name.
var shaRE = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)

// unsafeRE is a run of characters a cache directory name leaves out.
var unsafeRE = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// CacheDir is the bare repository caching repo: under $AIRFRAME_CACHE when
// set, otherwise os.UserCacheDir()/airframe/extends, named for the URL
// made filesystem-safe plus the first 12 hex digits of its SHA-256, so two
// URLs never share a cache.
func CacheDir(repo string) (string, error) {
	root := os.Getenv("AIRFRAME_CACHE")
	if root == "" {
		user, err := os.UserCacheDir()
		if err != nil {
			return "", fmt.Errorf("no cache directory (set AIRFRAME_CACHE): %w", err)
		}
		root = filepath.Join(user, "airframe", "extends")
	}
	name := strings.Trim(unsafeRE.ReplaceAllString(repo, "-"), "-.")
	for strings.Contains(name, "..") {
		name = strings.ReplaceAll(name, "..", ".")
	}
	if len(name) > 64 {
		name = strings.TrimRight(name[:64], "-.")
	}
	sum := sha256.Sum256([]byte(repo))
	key := hex.EncodeToString(sum[:])[:12]
	if name != "" {
		key = name + "-" + key
	}
	return filepath.Join(root, key+".git"), nil
}

// Fetch makes sure the bare cache for repo holds commit and returns the
// cache's path. A commit already cached is never fetched again, so this
// works offline. Otherwise, unless AIRFRAME_OFFLINE=1 (ErrOffline), it
// fetches the commit alone and, if the server refuses that, every branch.
// A repository that has no such commit gives ErrNotFound.
func Fetch(repo, commit string) (string, error) {
	return fetch(repo, commit, false)
}

// fetch is Fetch; offline also forbids fetching (errNoFetch), as
// AIRFRAME_OFFLINE=1 does.
func fetch(repo, commit string, offline bool) (string, error) {
	if !shaRE.MatchString(commit) {
		return "", fmt.Errorf("commit %q is not a full lowercase commit SHA", commit)
	}
	if repo == "" || strings.HasPrefix(repo, "-") || strings.ContainsRune(repo, 0) {
		return "", fmt.Errorf("repo %q is not a repository URL", repo)
	}
	bin, err := gitfs.Binary()
	if err != nil {
		return "", err
	}
	dir, err := CacheDir(repo)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(dir); err == nil && has(bin, dir, commit) {
		return dir, nil
	}
	if os.Getenv("AIRFRAME_OFFLINE") == "1" {
		return "", ErrOffline
	}
	if offline {
		return "", errNoFetch
	}
	if err := initCache(bin, dir); err != nil {
		return "", err
	}
	// Git changes the shallow boundary and writes pin refs in this shared
	// cache. Other invocations may be opening the same base at the same time.
	unlock, err := lockedfile.MutexAt(filepath.Join(dir, "airframe-fetch.lock")).Lock()
	if err != nil {
		return "", fmt.Errorf("lock base cache %s: %w", dir, err)
	}
	defer unlock()
	if has(bin, dir, commit) {
		return dir, nil
	}
	_, ferr := gitNet(bin, dir, "fetch", "--depth=1", "--no-tags", "--", repo, commit)
	if ferr == nil && has(bin, dir, commit) {
		return dir, pin(bin, dir, commit)
	}
	if errors.Is(ferr, errTimedOut) {
		return "", fmt.Errorf("git fetch %s: %w", repo, ferr)
	}
	// The server would not serve the commit by its SHA: fetch every
	// branch, with the whole history a shallow cache has cut off.
	args := []string{"fetch", "--no-tags"}
	if _, err := os.Stat(filepath.Join(dir, "shallow")); err == nil {
		args = append(args, "--unshallow")
	}
	if _, err := gitNet(bin, dir, append(args, "--", repo, "+refs/heads/*:refs/remotes/origin/*")...); err != nil {
		return "", fmt.Errorf("git fetch %s: %w", repo, err)
	}
	if !has(bin, dir, commit) {
		return "", ErrNotFound
	}
	return dir, pin(bin, dir, commit)
}

// pin points refs/airframe/pins/<commit> at commit, so the commit stays
// reachable and git gc, which git runs on its own after fetches, never
// prunes it: once cached, a commit is never fetched again.
func pin(bin, dir, commit string) error {
	if _, err := git(bin, dir, "update-ref", "refs/airframe/pins/"+commit, commit); err != nil {
		return fmt.Errorf("pin %s in the cache: %w", commit, err)
	}
	return nil
}

// initCache creates the bare repository at dir if it is missing. It is
// built in a temporary directory beside dir and renamed into place, so a
// concurrent run never sees a half-made cache; losing that race is fine.
func initCache(bin, dir string) error {
	if _, err := os.Stat(dir); err == nil {
		return nil
	}
	parent := filepath.Dir(dir)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return fmt.Errorf("create cache: %w", err)
	}
	tmp, err := os.MkdirTemp(parent, ".tmp-"+filepath.Base(dir)+"-")
	if err != nil {
		return fmt.Errorf("create cache: %w", err)
	}
	if _, err := git(bin, tmp, "init", "--quiet", "--bare"); err != nil {
		_ = os.RemoveAll(tmp)
		return fmt.Errorf("git init --bare: %w", err)
	}
	if err := os.Rename(tmp, dir); err != nil {
		_ = os.RemoveAll(tmp)
		if _, serr := os.Stat(dir); serr == nil {
			return nil // another run made it first
		}
		return fmt.Errorf("create cache: %w", err)
	}
	return nil
}

// has reports whether the cache at dir holds commit.
func has(bin, dir, commit string) bool {
	_, err := git(bin, dir, "cat-file", "-e", commit+"^{commit}")
	return err == nil
}

// removed are the variables that would point git at a repository other
// than the cache. The user's config and credentials stay.
var removed = []string{
	"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR",
	"GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES",
	"GIT_ALLOW_PROTOCOL",
}

// networkTransports are what fetching may use. noTransport names none git
// has: it also stops the lazy fetch a git before 2.44, which does not know
// GIT_NO_LAZY_FETCH, makes for an object a partial clone lacks.
const (
	networkTransports = "https:ssh:file"
	noTransport       = "none"
)

// gitEnv is the environment git runs in, allowed only transports.
func gitEnv(transports string) []string {
	var out []string
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if !slices.Contains(removed, name) {
			out = append(out, kv)
		}
	}
	return append(out,
		// Only these transports, overriding any protocol.<name>.allow in
		// the user's config (which would beat -c protocol.allow=never).
		"GIT_ALLOW_PROTOCOL="+transports,
		// Never wait on a terminal; credential helpers still answer.
		"GIT_TERMINAL_PROMPT=0",
		"GIT_NO_LAZY_FETCH=1",
	)
}

// git runs git on the bare repository at dir, named explicitly, with
// every transport refused and hooks off, and returns its stdout; the error
// carries its stderr.
func git(bin, dir string, args ...string) ([]byte, error) {
	return runGit(context.Background(), noTransport, bin, dir, args...)
}

// gitNet is git for a command that reaches the network: it is stopped
// after netTimeout, with an error wrapping errTimedOut.
func gitNet(bin, dir string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), netTimeout)
	defer cancel()
	out, err := runGit(ctx, networkTransports, bin, dir, args...)
	if err != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return nil, fmt.Errorf("%w after %s", errTimedOut, netTimeout)
	}
	return out, err
}

// runGit is git under ctx, allowed only transports.
func runGit(ctx context.Context, transports, bin, dir string, args ...string) ([]byte, error) {
	full := append([]string{
		"--no-pager",
		"-c", "protocol.allow=never",
		"-c", "protocol.https.allow=always",
		"-c", "protocol.ssh.allow=always",
		"-c", "protocol.file.allow=always",
		"-c", "core.hooksPath=" + os.DevNull,
		"--git-dir=" + dir,
	}, args...)
	cmd := exec.CommandContext(ctx, bin, full...)
	// A process git started (an ssh connection master, say) may outlive
	// git and hold its output open; stop waiting for it.
	cmd.WaitDelay = time.Second
	cmd.Env = gitEnv(transports)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	// ErrWaitDelay means git itself succeeded and only that process
	// lingered.
	if err := cmd.Run(); err != nil && !errors.Is(err, exec.ErrWaitDelay) {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, errors.New(msg)
	}
	return stdout.Bytes(), nil
}
