// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Package mcpgit is airframe_diff's access to git, which the command line's
// MCP server passes in mcp.Options. It is apart from internal/mcp because
// the WebAssembly bridge links that package, and must link neither git nor
// os/exec.
package mcpgit

import (
	"errors"
	"io/fs"

	"github.com/c65llc/airframe/internal/gitfs"
	"github.com/c65llc/airframe/internal/refdiff"
	"github.com/c65llc/airframe/internal/report"
)

// Git is mcp.Git over the git on PATH.
type Git struct{}

// Diff is refdiff.Diff, with no notes: airframe_diff's document marks a
// missing side itself.
func (Git) Diff(dir string, work fs.FS, refs []string) (report.Compared, error) {
	return refdiff.Diff(dir, work, refs, nil)
}

// Public is the text of an error of Diff that may go to the model, and
// whether err is one of those. Each quotes at most the caller's refs.
func (Git) Public(err error) (string, bool) {
	var (
		refErr      *gitfs.RefError
		notLoaded   *refdiff.NotLoadedError
		notWorkTree *refdiff.NotWorkTreeError
		bothMissing *refdiff.BothMissingError
	)
	switch {
	case errors.As(err, &refErr):
		return refErr.Error(), true // it quotes the caller's ref, and says what is wrong with it
	case errors.As(err, &notLoaded):
		return notLoaded.Error() + "; airframe_lint reports why", true
	case errors.As(err, &notWorkTree):
		return "the project is not inside a git work tree; airframe_diff compares git refs", true
	case errors.As(err, &bothMissing):
		return "neither ref has airframe.yaml at the project's directory; check the refs, or the server's project root", true
	case errors.Is(err, gitfs.ErrNoGit):
		return "git is not installed (no git on PATH); airframe_diff needs it", true
	case errors.Is(err, gitfs.ErrDenied):
		return "git access is turned off (" + gitfs.DenyEnv + " is set); airframe_diff needs git: turn Git access on in Airframe's Settings, or unset " + gitfs.DenyEnv, true
	}
	return "", false
}
