// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package extends

import (
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/gitfs"
)

// Cached reports whether the cache for repo already holds commit, so
// loading the base needs no network.
func Cached(repo, commit string) bool {
	bin, err := exec.LookPath("git")
	if err != nil || !shaRE.MatchString(commit) {
		return false
	}
	dir, err := CacheDir(repo)
	if err != nil {
		return false
	}
	if _, err := os.Stat(dir); err != nil {
		return false
	}
	return has(bin, dir, commit)
}

// Resolve names the commit ref is at in repo. A full commit SHA is
// itself, with no network. Any other ref ("" for HEAD, the remote's
// default branch) is looked up with git ls-remote under fetching's
// environment: a full ref name ("refs/tags/v1") exactly, otherwise as
// HEAD, refs/heads/<ref>, refs/tags/<ref> or refs/<ref>. An annotated tag
// names the commit it tags. A ref matching more than one commit is
// ambiguous; spell it in full. AIRFRAME_OFFLINE=1 forbids the lookup
// (ErrOffline).
func Resolve(repo, ref string) (string, error) {
	if ref == "" {
		ref = "HEAD"
	}
	if shaRE.MatchString(ref) {
		return ref, nil
	}
	if strings.HasPrefix(ref, "-") || strings.ContainsAny(ref, "\x00\n") {
		return "", fmt.Errorf("%q is not a ref", ref)
	}
	if repo == "" || strings.HasPrefix(repo, "-") || strings.ContainsRune(repo, 0) {
		return "", fmt.Errorf("repo %q is not a repository URL", repo)
	}
	if os.Getenv("AIRFRAME_OFFLINE") == "1" {
		return "", fmt.Errorf("resolve %q: %w; give a full commit SHA", ref, ErrOffline)
	}
	bin, err := exec.LookPath("git")
	if err != nil {
		return "", gitfs.ErrNoGit
	}
	dir, err := CacheDir(repo)
	if err != nil {
		return "", err
	}
	if err := initCache(bin, dir); err != nil {
		return "", err
	}
	// ls-remote lists a tag's peeled line only when a pattern matches it.
	out, err := gitNet(bin, dir, "ls-remote", "--", repo, ref, ref+"^{}")
	if err != nil {
		return "", fmt.Errorf("git ls-remote %s: %w", repo, err)
	}
	// Each line is "<sha>\t<ref>"; an annotated tag's "<ref>^{}" line
	// names the commit it tags.
	commits := map[string]string{}
	for line := range strings.SplitSeq(strings.TrimSpace(string(out)), "\n") {
		sha, name, ok := strings.Cut(line, "\t")
		if !ok {
			continue
		}
		if tagged, peeled := strings.CutSuffix(name, "^{}"); peeled {
			commits[tagged] = sha
		} else if _, seen := commits[name]; !seen {
			commits[name] = sha
		}
	}
	wanted := []string{ref}
	if !strings.HasPrefix(ref, "refs/") && ref != "HEAD" {
		wanted = append(wanted, "refs/heads/"+ref, "refs/tags/"+ref, "refs/"+ref)
	}
	var names []string
	shas := map[string]bool{}
	for _, name := range wanted {
		if sha, ok := commits[name]; ok && !slices.Contains(names, name) {
			names = append(names, name)
			shas[sha] = true
		}
	}
	switch {
	case len(names) == 0:
		return "", fmt.Errorf("no ref %q in %s; give a full commit SHA, a branch or a tag", ref, repo)
	case len(shas) > 1:
		return "", fmt.Errorf("ref %q is ambiguous in %s: %s name different commits; spell the one you mean in full", ref, repo, strings.Join(names, " and "))
	}
	sha := commits[names[0]]
	if !shaRE.MatchString(sha) {
		return "", fmt.Errorf("git ls-remote %s gave %q for %s, not a commit SHA", repo, sha, names[0])
	}
	return sha, nil
}
