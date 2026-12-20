// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package lint

import (
	"bytes"
	"io/fs"
	"maps"
	"slices"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/project"
)

// ruleEmittedStale compares every generated output with the file on disk:
// a missing file or different bytes is stale. It uses the outputs the
// caller generated (Options.Generated) so lint and build cannot disagree,
// and builds them itself only when none were given. CRLF line endings on
// disk do not count as a difference. The outputs include
// airframe.lock.json in a project that extends a base, so a pin moved
// without a rebuild is stale, and a lock left behind once extends is
// dropped is stale too (emit.StaleLock). A colorset left in an airframe
// catalog folder that no token makes any more is stale as well
// (emit.StaleColorsets). A build failure is reported, never
// read as clean.
func ruleEmittedStale(p *project.Project, c *Context) ([]diag.Diagnostic, diag.Tally) {
	const id = "emitted-stale"
	tally := diag.Tally{Noun: "files"}
	// A lock left behind once extends is dropped is stale, platforms or
	// not; build removes it.
	var out []diag.Diagnostic
	staleLock, ours, err := emit.StaleLock(p)
	switch {
	case err != nil:
		out = append(out, diag.Diagnostic{
			Rule: id, Severity: diag.Error, File: emit.LockFile, Message: "cannot read " + emit.LockFile + ": " + err.Error(), Docs: diag.DocsURL(id),
		})
	case staleLock:
		tally.Files++
		tally.Items++
		out = append(out, diag.Diagnostic{
			Rule: id, Severity: diag.Error, File: emit.LockFile, Message: StaleLockMessage(ours), Docs: diag.DocsURL(id),
		})
	}
	gen := c.Generated
	if gen == nil {
		var bds []diag.Diagnostic
		gen, bds = emit.BuildExpected(p, nil)
		out = append(out, bds...)
	}
	staleConnect, err := emit.StaleFigmaConnect(p, gen)
	if err != nil {
		out = append(out, diag.Diagnostic{Rule: id, Severity: diag.Error, Message: "cannot scan for stale Code Connect templates: " + err.Error(), Docs: diag.DocsURL(id)})
	}
	for _, file := range staleConnect {
		tally.Files++
		tally.Items++
		out = append(out, diag.Diagnostic{Rule: id, Severity: diag.Error, File: file, Message: file + " is stale — run `airframe figma connect` to remove the obsolete template", Docs: diag.DocsURL(id)})
	}
	if len(gen) == 0 && len(out) == 0 {
		tally.NotApplicable = "no configured platform emits a format airframe builds"
		if len(p.Config.Platforms) == 0 && p.Base == nil {
			tally.NotApplicable = "no platforms configured"
		}
		return nil, tally
	}
	for _, path := range slices.Sorted(maps.Keys(gen)) {
		tally.Files++
		tally.Items++
		// A file that cannot be read, missing or not, is stale: the build rewrites it.
		disk, err := fs.ReadFile(p.FS, path)
		if err == nil && bytes.Equal(bytes.ReplaceAll(disk, []byte("\r\n"), []byte("\n")), gen[path]) {
			continue
		}
		out = append(out, diag.Diagnostic{
			Rule: id, Severity: diag.Error, File: path,
			Message: path + " is stale — run `airframe build`", Docs: diag.DocsURL(id),
		})
	}
	// A colorset no token makes any more is stale too; build removes it.
	stale, err := emit.StaleColorsets(p.FS, gen)
	if err != nil {
		out = append(out, diag.Diagnostic{
			Rule: id, Severity: diag.Error, Message: "cannot scan for stale colorsets: " + err.Error(), Docs: diag.DocsURL(id),
		})
	}
	for _, path := range stale {
		out = append(out, diag.Diagnostic{
			Rule: id, Severity: diag.Error, File: path, Message: StaleColorsetMessage(path), Docs: diag.DocsURL(id),
		})
	}
	return out, tally
}

// StaleLockMessage says what to do about an airframe.lock.json left at the
// root of a project that no longer extends a base: build removes it when
// it is airframe's own (ours), and keeps any other file there.
func StaleLockMessage(ours bool) string {
	if ours {
		return emit.LockFile + " is stale: the project no longer extends a base or emits Tokens Studio — run `airframe build`, which removes it"
	}
	return emit.LockFile + " is stale: the project no longer extends a base or emits Tokens Studio, but it is not airframe's lock, so build keeps it — delete it by hand"
}

// StaleColorsetMessage says what to do about a colorset no token makes.
func StaleColorsetMessage(path string) string {
	return path + " is stale: no token makes this colorset — run `airframe build`, which removes it unless it holds files airframe did not write"
}

func ruleStudioUnreconciled(p *project.Project, _ *Context) ([]diag.Diagnostic, diag.Tally) {
	return emit.StudioReviewFindings(p, nil)
}
