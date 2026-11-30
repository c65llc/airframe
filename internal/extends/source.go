// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package extends

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/gitfs"
	"github.com/c65llc/airframe/internal/project"
)

// Source is the git-backed project.BaseSource: the base at its pinned
// commit from the cache, fetched when missing, or the working tree named
// by AIRFRAME_EXTENDS_DIR.
type Source struct{}

var _ project.BaseSource = Source{}

// Base returns the base e names. Under AIRFRAME_EXTENDS_DIR it reads that
// directory's working tree, with one extends-local warning. Otherwise it
// fetches the pinned commit and serves its tree from the cache as a
// *gitfs.FS, which the caller closes. Any failure is one
// extends-unavailable error naming the repo, commit, cache path and cause,
// with a nil FS.
func (Source) Base(e *config.Extends, _ string) (fs.FS, project.BaseInfo, []diag.Diagnostic) {
	info := project.BaseInfo{Name: e.Name, Repo: e.Repo, Commit: e.Commit}
	if local := os.Getenv("AIRFRAME_EXTENDS_DIR"); local != "" {
		abs, err := filepath.Abs(local)
		if err == nil {
			var fi os.FileInfo
			if fi, err = os.Stat(abs); err == nil && !fi.IsDir() {
				err = fmt.Errorf("%s is not a directory", abs)
			}
		}
		if err != nil {
			return nil, info, []diag.Diagnostic{finding(e, "extends-unavailable", diag.Error,
				fmt.Sprintf("base %q: AIRFRAME_EXTENDS_DIR=%s cannot be read: %v", e.Name, local, err))}
		}
		info.Local = abs
		return os.DirFS(abs), info, []diag.Diagnostic{finding(e, "extends-local", diag.Warn,
			fmt.Sprintf("base %q is read from the working tree at %s (AIRFRAME_EXTENDS_DIR), not from the pinned commit %s of %s", e.Name, abs, e.Commit, e.Repo))}
	}

	cache, err := CacheDir(e.Repo)
	if err != nil {
		return nil, info, []diag.Diagnostic{unavailable(e, "(none)", err)}
	}
	dir, err := Fetch(e.Repo, e.Commit)
	if err != nil {
		return nil, info, []diag.Diagnostic{unavailable(e, cache, err)}
	}
	repo, err := gitfs.OpenBare(dir)
	if err != nil {
		return nil, info, []diag.Diagnostic{unavailable(e, cache, err)}
	}
	fsys, err := repo.FS(e.Commit)
	if err != nil {
		return nil, info, []diag.Diagnostic{unavailable(e, cache, err)}
	}
	return fsys, info, nil
}

// unavailable is the extends-unavailable error for a base that could not
// be fetched or read.
func unavailable(e *config.Extends, cache string, cause error) diag.Diagnostic {
	return finding(e, "extends-unavailable", diag.Error,
		fmt.Sprintf("base %q (%s at commit %s) is unavailable: %v (cache %s)", e.Name, e.Repo, e.Commit, cause, cache))
}

// finding is a diagnostic on airframe.yaml's extends line.
func finding(e *config.Extends, rule string, sev diag.Severity, msg string) diag.Diagnostic {
	return diag.Diagnostic{
		Rule: rule, Severity: sev, File: config.File, Path: "extends", Line: e.Line,
		Message: msg, Docs: diag.DocsURL(rule),
	}
}
