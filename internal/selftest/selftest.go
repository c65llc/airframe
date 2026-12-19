// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Package selftest proves the linter still catches what it claims to. It
// lints embedded fixture projects: fixtures/flag/<id> exists to trip rule
// <id>, one project per rule ID (IDs that stop loading need a project of
// their own), and each clean fixture must produce no finding at all:
// fixtures/clean (the init scaffold) and fixtures/clean-consumers (consumer
// files on every platform, wrappers of all three shapes and a component
// with owners, a ruling, a file per platform and one n/a, so the consumer
// and component rules are proven silent on real reads; with no gantry.yaml
// its ruling is checked for syntax only; a retired.yaml treatment whose
// spellings match nothing and a retired token nothing reads, so
// retired-used is applicable there and silent; and relative colours, a
// primitive step derived from a primitive and a semantic hover derived per
// appearance, so the tier rules and every emitter are proven quiet on
// derived colours; and sRGB colours, by components and hex and by hex
// alone, one a relative colour's source, beside an oklch colour with its
// hex, so color-hex-mismatch is applicable there and silent). A fixture whose
// airframe.yaml extends a base keeps that base in its base/ directory,
// outside its content directory, and reads it from there instead of
// through git (see fixtureBase); a base-source file beside its
// airframe.yaml stands in for the git source's other outcomes. A gate
// whose self-test fails is not believed, however clean its real run reads.
package selftest

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/extends"
	"github.com/c65llc/airframe/internal/lint"
	"github.com/c65llc/airframe/internal/project"
)

// all: keeps the dot folders, as an app's vendored base is one
// (.airframe/base/<name>/).
//
//go:embed all:fixtures
var fixtures embed.FS

const (
	flagDir  = "fixtures/flag"
	cleanDir = "fixtures/clean"
)

// cleanDirs are the fixtures that must produce no finding, in order.
var cleanDirs = []string{cleanDir, "fixtures/clean-consumers", "fixtures/clean-figma"}

// Result is a self-test run. Flagged counts the rule IDs that fired on
// their flag fixture; Ignored counts the IDs that stayed silent on every
// clean fixture. OK is true when every ID did both. Failures says, one line
// each, what went wrong, naming the rule ID; a finding whose rule ID is not
// in lint.AllIDs is a failure too.
type Result struct {
	Flagged, Ignored int
	OK               bool
	Failures         []string
}

// Run self-tests every rule ID in lint.AllIDs against the embedded fixtures.
func Run() Result { return run(fixtures, lint.AllIDs()) }

func run(fsys fs.FS, ids []string) Result {
	var r Result
	fail := func(format string, a ...any) { r.Failures = append(r.Failures, fmt.Sprintf(format, a...)) }
	unknown := map[string]bool{}
	// checkIDs fails once per rule ID outside ids: it has no fixture and
	// no docs page.
	checkIDs := func(ds []diag.Diagnostic) {
		for _, d := range ds {
			if !slices.Contains(ids, d.Rule) && !unknown[d.Rule] {
				unknown[d.Rule] = true
				fail("unknown rule ID emitted: %s", d.Rule)
			}
		}
	}

	for _, id := range ids {
		dir := path.Join(flagDir, id)
		if _, err := fs.Stat(fsys, dir); err != nil {
			fail("flag: no fixture for %s", id)
			continue
		}
		ds, err := lintDir(fsys, dir)
		if err != nil {
			fail("flag: %s: %v", dir, err)
			continue
		}
		checkIDs(ds)
		if slices.ContainsFunc(ds, func(d diag.Diagnostic) bool { return d.Rule == id }) {
			r.Flagged++
		} else {
			fail("flag: %s did not fire on %s", id, dir)
		}
	}
	ents, err := fs.ReadDir(fsys, flagDir)
	if err != nil {
		fail("flag: %v", err)
	}
	for _, e := range ents {
		if !slices.Contains(ids, e.Name()) {
			fail("flag: %s names no rule ID", path.Join(flagDir, e.Name()))
		}
	}

	fired := map[string]bool{}
	for _, dir := range cleanDirs {
		label := path.Base(dir)
		ds, err := lintDir(fsys, dir)
		if err != nil {
			fail("%s: %s: %v", label, dir, err)
			continue
		}
		checkIDs(ds)
		seen := map[string]bool{}
		for _, d := range ds {
			fired[d.Rule] = true
			if seen[d.Rule] {
				continue
			}
			seen[d.Rule] = true
			at := d.File
			if d.Line > 0 {
				at = fmt.Sprintf("%s:%d", d.File, d.Line)
			}
			fail("%s: %s fired: %s: %s", label, d.Rule, at, d.Message)
		}
	}
	for _, id := range ids {
		if !fired[id] {
			r.Ignored++
		}
	}
	r.OK = len(r.Failures) == 0
	return r
}

// lintDir loads the project rooted at dir and lints it as `airframe lint`
// does, returning every finding: the load diagnostics alone when loading
// stopped, else the load diagnostics and every rule's.
func lintDir(fsys fs.FS, dir string) ([]diag.Diagnostic, error) {
	root, err := fs.Sub(fsys, dir)
	if err != nil {
		return nil, err
	}
	p, ds, err := project.LoadWith(root, fixtureBase{root}, "")
	if err != nil {
		return nil, err
	}
	if p == nil {
		return ds, nil
	}
	res := lint.Run(p, ds, lint.Options{})
	if res.Err != nil {
		return nil, res.Err
	}
	return res.Diagnostics, nil
}

// baseDir is the directory, in a fixture project, of the base its
// airframe.yaml extends.
const baseDir = "base"

// baseSource is the file, beside a fixture's airframe.yaml, that says how
// fixtureBase serves its base when not as the pinned commit (see Base).
const baseSource = "base-source"

// fixtureBase is the self-test's project.BaseSource: a fixture's base is
// its base/ directory, whatever the pin says, so the self-test needs no
// git and runs wherever the linter does.
type fixtureBase struct{ root fs.FS }

// Base serves root's base/ directory as the base e names, at its pin. A
// base-source file in root changes that to another outcome of the CLI's
// git-backed source, with the finding that source gives: "local" serves
// base/ as a working tree named by AIRFRAME_EXTENDS_DIR (extends-local),
// "unavailable" serves nothing, as when the pinned commit is not cached
// and AIRFRAME_OFFLINE=1 forbids fetching it (extends-unavailable), and
// "unsupported" refuses the base as a build without git does
// (extends-unsupported).
func (b fixtureBase) Base(e *config.Extends, appDir string) (fs.FS, project.BaseInfo, []diag.Diagnostic) {
	info := project.BaseInfo{Name: e.Name, Repo: e.Repo, Commit: e.Commit}
	mode, _ := fs.ReadFile(b.root, baseSource)
	switch strings.TrimSpace(string(mode)) {
	case "unsupported":
		return project.Unsupported{}.Base(e, appDir)
	case "unavailable":
		return nil, info, []diag.Diagnostic{extends.Unavailable(e, "(the self-test's fixtures)", extends.ErrOffline)}
	}
	sub, err := fs.Sub(b.root, baseDir)
	if err != nil { // baseDir is a valid path, so never
		return nil, info, nil
	}
	if strings.TrimSpace(string(mode)) == "local" {
		info.Local = baseDir
		return sub, info, []diag.Diagnostic{extends.Local(e, baseDir)}
	}
	return sub, info, nil
}
