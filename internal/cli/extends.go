// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/extends"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokendiff"
)

// extendsSubcommands are the words extends takes first.
var extendsSubcommands = []string{"fetch", "status", "vendor", "diff", "update"}

// extendsCommand is extends' entry in Commands.
var extendsCommand = Command{
	Name:  "extends",
	Args:  "<fetch|status|vendor|diff|update> [<from>] [<to>]",
	Short: "<fetch|status|vendor|diff|update> …",
	Summary: "Manage the pinned base airframe.yaml extends: fetch it into the cache, show its status, vendor a copy of it " +
		"into .airframe/base/<name>/ for the web, desktop and VS Code apps (which have no git), diff the base alone " +
		"between the pin (or <from>) and <to> with the app impact, or update the pin to --to (default: the remote's HEAD) " +
		"and, with --path, move the base to another folder of its repository.",
	Flags: []Flag{
		{Name: "to", Arg: "R", Summary: "diff or update to R: a full commit SHA, a branch or a tag of the base's repo (default: its HEAD)"},
		{Name: "path", Arg: "P", Summary: "diff or update with the base at P, its folder in the repository (. for the root); update rewrites extends.path too"},
		{Name: "dry-run", Summary: "update: print the report and the new pin, and write nothing"},
		{Name: "format", Arg: "F", Summary: "diff or update: print the report as F: text, md or json"},
		{Name: "exit-code", Summary: "diff or update: exit 1 when the base's tokens changed or the app is affected"},
	},
}

func init() { handlers["extends"] = runExtends }

// runExtends runs one of extends' subcommands. fetch and status read only
// airframe.yaml's extends block; diff and update load the project at the
// pin and again with the base at the target commit.
func runExtends(inv *invocation) int {
	if len(inv.args) == 0 || !slices.Contains(extendsSubcommands, inv.args[0]) {
		problem := "missing subcommand"
		if len(inv.args) > 0 {
			problem = "unknown subcommand " + inv.args[0]
		}
		return inv.usageError("%s; use fetch, status, vendor, diff or update", problem)
	}
	sub, rest := inv.args[0], inv.args[1:]
	given := func(name string) bool {
		if b, ok := inv.bools[name]; ok {
			return *b
		}
		return inv.value(name) != ""
	}
	allowed := map[string][]string{
		"fetch": nil, "status": nil, "vendor": nil,
		"diff":   {"to", "path", "format", "exit-code"},
		"update": {"to", "path", "format", "exit-code", "dry-run"},
	}[sub]
	for _, f := range inv.cmd.Flags {
		if given(f.Name) && !slices.Contains(allowed, f.Name) {
			return inv.usageError("--%s does not apply to extends %s", f.Name, sub)
		}
	}
	switch sub {
	case "vendor":
		if len(rest) > 0 {
			return inv.usageError("extends vendor takes no arguments")
		}
		return inv.extendsVendor()
	case "fetch", "status":
		if len(rest) > 0 {
			return inv.usageError("extends %s takes no arguments", sub)
		}
		e, code := inv.extendsBlock()
		if e == nil {
			return code
		}
		if sub == "fetch" {
			return inv.extendsFetch(e)
		}
		return inv.extendsStatus(e)
	}
	return inv.extendsMove(sub, rest)
}

// extendsBlock reads airframe.yaml's extends block, reporting why there
// is none: a config that does not load exits 1, no extends block 2. Its
// Repo is where git finds the base (extends.RepoLocation): a relative
// path is made the project root's.
func (inv *invocation) extendsBlock() (*config.Extends, int) {
	dir, err := inv.rootDir()
	if err != nil {
		return nil, inv.fail(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, config.File))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, inv.fail(fmt.Errorf("no %s in %s", config.File, dir))
	}
	if err != nil {
		return nil, inv.fail(err)
	}
	cfg, ds := config.Load(data)
	if len(ds) > 0 {
		diag.WriteText(inv.stderr, ds, nil)
		return nil, ExitFindings
	}
	if cfg.Extends == nil {
		return nil, inv.fail(errors.New("airframe.yaml has no extends block"))
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, inv.fail(err)
	}
	if cfg.Extends.Repo, err = extends.RepoLocation(cfg.Extends.Repo, abs); err != nil {
		return nil, inv.fail(err)
	}
	return cfg.Extends, ExitOK
}

// extendsFetch makes sure the cache holds the pinned commit. A fetch that
// fails is the extends-unavailable finding lint would report.
func (inv *invocation) extendsFetch(e *config.Extends) int {
	cache, err := extends.CacheDir(e.Repo)
	if err != nil {
		diag.WriteText(inv.stderr, []diag.Diagnostic{extends.Unavailable(e, "(none)", err)}, nil)
		return ExitFindings
	}
	was := extends.Cached(e.Repo, e.Commit)
	dir, err := extends.Fetch(e.Repo, e.Commit)
	if err != nil {
		diag.WriteText(inv.stderr, []diag.Diagnostic{extends.Unavailable(e, cache, err)}, nil)
		return ExitFindings
	}
	if was {
		_, _ = fmt.Fprintf(inv.stdout, "%s %s is already cached in %s\n", e.Name, e.Commit, dir)
		return ExitOK
	}
	_, _ = fmt.Fprintf(inv.stdout, "fetched %s %s into %s\n", e.Name, e.Commit, dir)
	return ExitOK
}

// extendsStatus prints the base's name, repo, pin, path in the repo (when
// it has one), cache and whether the cache holds the pin, and any local
// override.
func (inv *invocation) extendsStatus(e *config.Extends) int {
	cache, err := extends.CacheDir(e.Repo)
	if err != nil {
		cache = "none (" + err.Error() + ")"
	}
	cached := "no"
	if extends.Cached(e.Repo, e.Commit) {
		cached = "yes"
	}
	local := "none"
	if dir := os.Getenv("AIRFRAME_EXTENDS_DIR"); dir != "" {
		local = dir + " (AIRFRAME_EXTENDS_DIR: its working tree is read in place of the pin)"
		if e.Path != "" {
			local = dir + " (AIRFRAME_EXTENDS_DIR: the base repo's working tree, read at " + e.Path + "/ in place of the pin)"
		}
	}
	path := ""
	if e.Path != "" {
		path = "path: " + e.Path + "\n"
	}
	_, _ = fmt.Fprintf(inv.stdout, "name: %s\nrepo: %s\ncommit: %s\n%scache: %s\ncached: %s\nlocal: %s\n",
		e.Name, e.Repo, e.Commit, path, cache, cached, local)
	return ExitOK
}

// extendsMove runs diff or update: it resolves the target ref (and diff's
// <from>), loads the project at the pin, compares the base alone at both
// commits (the second at --path, when given) with the app impact and
// prints the report. update then rewrites extends.commit and, with
// --path, extends.path, unless --dry-run, and suggests a rename --base
// line per possible rename. A ref that does not resolve, a --path
// airframe.yaml would refuse, or the pin not in use under
// AIRFRAME_EXTENDS_DIR, exits 2; a project that does not load at
// either commit exits 1 and writes nothing.
func (inv *invocation) extendsMove(sub string, rest []string) int {
	format := inv.value("format")
	if format == "" {
		format = "text"
	}
	if !slices.Contains(diffFormats, format) {
		return inv.usageError("unknown format %s; use %s", format, strings.Join(diffFormats, ", "))
	}
	fromRef, toRef := "", inv.value("to")
	switch {
	case sub == "update" && len(rest) > 0:
		return inv.usageError("extends update takes no arguments; name the target with --to")
	case len(rest) > 2:
		return inv.usageError("extends diff takes at most two refs, <from> and <to>")
	case len(rest) > 0 && toRef != "":
		return inv.usageError("give <to> as an argument or as --to, not both")
	case len(rest) == 1:
		toRef = rest[0]
	case len(rest) == 2:
		fromRef, toRef = rest[0], rest[1]
	}
	if toRef == "" {
		toRef = "HEAD"
	}
	if local := os.Getenv("AIRFRAME_EXTENDS_DIR"); local != "" {
		return inv.fail(fmt.Errorf("AIRFRAME_EXTENDS_DIR=%s reads the base from a working tree, so the pin is not in use; unset it to %s the pin", local, sub))
	}
	e, code := inv.extendsBlock()
	if e == nil {
		return code
	}
	toPath, moving := e.Path, inv.value("path") != ""
	if moving {
		if toPath, code = inv.checkPath(); code != ExitOK {
			return code
		}
	}
	to, err := extends.Resolve(e.Repo, toRef)
	if err != nil {
		return inv.fail(err)
	}
	from := e.Commit
	if fromRef != "" {
		if from, err = extends.Resolve(e.Repo, fromRef); err != nil {
			return inv.fail(err)
		}
	} else {
		fromRef = "pin"
	}
	if sub == "update" && to == e.Commit && toPath == e.Path {
		at := ""
		if moving {
			at = " in " + pathName(toPath)
		}
		_, _ = fmt.Fprintf(inv.stdout, "%s is already at %s (%s)%s; nothing to update\n", e.Name, to, toRef, at)
		return ExitOK
	}

	dir, err := inv.rootDir()
	if err != nil {
		return inv.fail(err)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return inv.fail(err)
	}
	p, ds, err := project.LoadWith(os.DirFS(dir), extends.AtCommit(project.DefaultBase, from), abs)
	if err != nil {
		return inv.fail(err)
	}
	if p == nil {
		_, _ = fmt.Fprintf(inv.stderr, "airframe %s: the project does not load with the base at %s:\n", inv.cmd.Name, from)
		diag.WriteText(inv.stderr, ds, nil)
		return ExitFindings
	}
	imp, err := extends.CompareAt(p, to, toPath, project.DefaultBase, abs)
	var notLoaded *extends.NotLoadedError
	if errors.As(err, &notLoaded) {
		at := ""
		if moving {
			at = " in " + pathName(toPath)
		}
		_, _ = fmt.Fprintf(inv.stderr, "airframe %s: the project does not load with the base at %s (%s)%s; the pin is unchanged:\n", inv.cmd.Name, to, toRef, at)
		diag.WriteText(inv.stderr, notLoaded.Diagnostics, nil)
		return ExitFindings
	}
	if err != nil {
		return inv.fail(err)
	}

	// A move to another folder names each side's folder.
	moved := toPath != e.Path
	side := func(ref, commit, dir string) tokendiff.Side {
		label := e.Name + "@" + commit[:min(12, len(commit))]
		if ref != commit {
			label += " (" + ref + ")"
		}
		if moved {
			label += " in " + pathName(dir)
		}
		return tokendiff.Side{Ref: label, Commit: commit}
	}
	pin := func(ref, commit, dir string) tokendiff.Pin {
		p := tokendiff.Pin{Ref: ref, Commit: commit}
		if moved {
			p.Path = pathName(dir)
		}
		return p
	}
	switch format {
	case "md":
		_ = tokendiff.WriteMarkdown(inv.stdout, imp.Diff, side(fromRef, from, e.Path), side(toRef, to, toPath))
		_ = tokendiff.WriteImpactMarkdown(inv.stdout, imp.Diff, imp.App())
	case "json":
		_ = tokendiff.WriteImpactJSON(inv.stdout, e.Name, e.Repo, e.Path,
			pin(fromRef, from, e.Path), pin(toRef, to, toPath), imp.Diff, imp.App())
	default:
		_ = tokendiff.WriteText(inv.stdout, imp.Diff, side(fromRef, from, e.Path), side(toRef, to, toPath))
		_ = tokendiff.WriteImpactText(inv.stdout, imp.Diff, imp.App())
	} // a write error is Main's to report

	if sub == "update" {
		// After a JSON report, the rest goes to stderr so stdout stays
		// one document.
		w := inv.stdout
		if format == "json" {
			w = inv.stderr
		}
		if code := inv.repin(w, dir, e.Commit, to, e.Path, toPath); code != ExitOK {
			return code
		}
		// A vendored copy follows the pin, so it is not left stale.
		if !*inv.bools["dry-run"] {
			if code := inv.revendor(w, dir, e.Name); code != ExitOK {
				return code
			}
		}
		writeRenameSuggestions(w, imp.Diff.Renamed)
	}
	if *inv.bools["exit-code"] && !imp.Empty() {
		return ExitFindings
	}
	return ExitOK
}

// repin rewrites extends.commit in dir's airframe.yaml from old to new,
// and extends.path from oldPath to newPath when they differ, every other
// byte as it was, through the project's root, or with --dry-run says
// what it would write.
func (inv *invocation) repin(w io.Writer, dir, old, new, oldPath, newPath string) int {
	var what []string
	if old != new {
		what = append(what, fmt.Sprintf("extends.commit %s → %s", old, new))
	}
	if oldPath != newPath {
		what = append(what, fmt.Sprintf("extends.path %s → %s", pathName(oldPath), pathName(newPath)))
	}
	if *inv.bools["dry-run"] {
		_, _ = fmt.Fprintf(w, "\nwould set %s in %s (dry run: nothing written)\n", strings.Join(what, " and "), config.File)
		return ExitOK
	}
	if code := inv.refuseLinks(dir, map[string][]byte{config.File: nil}); code != ExitOK {
		return code
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return inv.fail(err)
	}
	defer func() { _ = root.Close() }()
	src, err := root.ReadFile(config.File)
	if err != nil {
		return inv.fail(err)
	}
	out := src
	if old != new {
		if out, err = extends.Repin(out, old, new); err != nil {
			return inv.fail(err)
		}
	}
	if oldPath != newPath {
		if out, err = extends.Repath(out, newPath); err != nil {
			return inv.fail(err)
		}
	}
	if err := writeFile(root, config.File, out); err != nil {
		return inv.fail(err)
	}
	_, _ = fmt.Fprintf(w, "\n%s: %s\nrun airframe build and airframe lint next.\n", config.File, strings.Join(what, ", "))
	return ExitOK
}

// pathName is a base's folder in its repository as the reports spell it:
// "." for the root.
func pathName(p string) string {
	if p == "" {
		return "."
	}
	return p
}

// checkPath is --path as extends.path would hold it ("" for the root),
// refused with exit 2 when airframe.yaml would not load with it, so a
// move is validated as the config validates the pin, before anything is
// fetched or compared.
func (inv *invocation) checkPath() (string, int) {
	want := inv.value("path")
	if want == "." {
		want = ""
	}
	dir, err := inv.rootDir()
	if err != nil {
		return "", inv.fail(err)
	}
	src, err := os.ReadFile(filepath.Join(dir, config.File))
	if err != nil {
		return "", inv.fail(err)
	}
	out, err := extends.Repath(src, want)
	if err != nil {
		return "", inv.fail(err)
	}
	if _, ds := config.Load(out); len(ds) > 0 {
		return "", inv.usageError("--path %s: %s", inv.value("path"), ds[0].Message)
	}
	return want, ExitOK
}

// writeRenameSuggestions prints one airframe rename --base line per
// possible rename, for the user to review and run.
func writeRenameSuggestions(w io.Writer, renames []tokendiff.Rename) {
	if len(renames) == 0 {
		return
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\nthe base possibly renamed %d token(s); to follow, review and run:\n", len(renames))
	for _, r := range renames {
		fmt.Fprintf(&b, "airframe rename --base %s %s\n", r.From, r.To)
	}
	_, _ = io.WriteString(w, b.String())
}

// extendsVendor writes the base, as the loader reads it at the pin, into
// the app's vendored copy (project.VendorPath), and the lock that records
// its digest, so a build of Airframe with no git (the web, desktop and VS
// Code apps) reads the base from there. A base read from a working tree
// is refused (exit 2): the copy must be the pin's. A project whose base
// does not load exits 1 and writes nothing.
func (inv *invocation) extendsVendor() int {
	if local := os.Getenv("AIRFRAME_EXTENDS_DIR"); local != "" {
		return inv.fail(fmt.Errorf("AIRFRAME_EXTENDS_DIR=%s reads the base from a working tree, so the pin is not in use; unset it to vendor the pin", local))
	}
	dir, p, ds, err := inv.load()
	if err != nil {
		return inv.fail(err)
	}
	if p == nil {
		diag.WriteText(inv.stderr, ds, nil)
		return ExitFindings
	}
	if p.Base == nil {
		return inv.fail(errors.New("airframe.yaml has no extends block"))
	}
	return inv.vendor(inv.stdout, dir, p)
}

// revendor refreshes dir's vendored copy of base name, when it has one,
// after extends update moved the pin: the project is loaded again, with
// the base at the new pin.
func (inv *invocation) revendor(w io.Writer, dir, name string) int {
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(project.VendorPath(name)))); err != nil {
		return ExitOK
	}
	p, ds, err := loadDir(dir, inv.offline)
	if err != nil {
		return inv.fail(err)
	}
	if p == nil || p.Base == nil {
		_, _ = fmt.Fprintf(inv.stderr, "airframe %s: the vendored copy in %s/ was not refreshed: the project does not load at the new pin:\n", inv.cmd.Name, project.VendorPath(name))
		diag.WriteText(inv.stderr, ds, nil)
		return ExitFindings
	}
	return inv.vendor(w, dir, p)
}

// vendor makes dir's vendored copy of p's base hold exactly the files the
// loader read from it (each base file in p.Sources), writing each that
// differs and removing any other file there, and writes the lock, which
// records their digest. It refuses a base read from a working tree.
func (inv *invocation) vendor(w io.Writer, dir string, p *project.Project) int {
	if p.Base.Local != "" {
		return inv.fail(fmt.Errorf("the base was read from the working tree at %s, not from the pinned commit %s, so it cannot be vendored; fetch the pin first (see airframe explain extends-local)", p.Base.Local, p.Base.Commit))
	}
	vdir := project.VendorPath(p.Base.Name)
	prefix := project.BasePrefix + p.Base.Name + "/"
	want := map[string][]byte{}
	for name, b := range p.Sources {
		if rel, ok := strings.CutPrefix(name, prefix); ok {
			want[vdir+"/"+rel] = b
		}
	}
	lock, err := emit.VendorLock(p)
	if err != nil {
		return inv.fail(err)
	}
	writes := map[string][]byte{emit.LockFile: lock}
	maps.Copy(writes, want)
	if code := inv.refuseLinks(dir, writes); code != ExitOK {
		return code
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return inv.fail(err)
	}
	defer func() { _ = root.Close() }()

	// What is there now: every file of the copy, to keep, rewrite or remove.
	var have []string
	err = fs.WalkDir(root.FS(), vdir, func(name string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) && name == vdir {
			return fs.SkipAll
		}
		if err != nil || d.IsDir() {
			return err
		}
		have = append(have, name)
		return nil
	})
	if err != nil {
		return inv.fail(err)
	}
	changed := 0
	for _, name := range have {
		if _, ok := want[name]; ok {
			continue
		}
		if err := root.Remove(filepath.FromSlash(name)); err != nil {
			return inv.fail(err)
		}
		changed++
	}
	for _, name := range slices.Sorted(maps.Keys(writes)) {
		disk, err := root.ReadFile(filepath.FromSlash(name))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return inv.fail(err)
		}
		if err == nil && bytes.Equal(disk, writes[name]) {
			continue
		}
		if err := writeFile(root, name, writes[name]); err != nil {
			return inv.fail(err)
		}
		if name == emit.LockFile {
			_, _ = fmt.Fprintln(w, "wrote", name)
		} else {
			changed++
		}
	}
	if err := removeEmptyDirs(root, vdir); err != nil {
		return inv.fail(err)
	}
	if changed == 0 {
		_, _ = fmt.Fprintf(w, "%s/ already holds %s at %s (%d files, %s)\n", vdir, p.Base.Name, p.Base.Commit, len(want), p.Base.Digest)
		return ExitOK
	}
	_, _ = fmt.Fprintf(w, "vendored %s at %s into %s/ (%d files, %s); commit it with %s\n", p.Base.Name, p.Base.Commit, vdir, len(want), p.Base.Digest, emit.LockFile)
	return ExitOK
}

// removeEmptyDirs removes every folder under dir, deepest first, that a
// removal left empty.
func removeEmptyDirs(root *os.Root, dir string) error {
	var dirs []string
	err := fs.WalkDir(root.FS(), dir, func(name string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) && name == dir {
			return fs.SkipAll
		}
		if err == nil && d.IsDir() && name != dir {
			dirs = append(dirs, name)
		}
		return err
	})
	if err != nil {
		return err
	}
	for _, d := range slices.Backward(dirs) {
		ents, err := fs.ReadDir(root.FS(), d)
		if err != nil {
			return err
		}
		if len(ents) == 0 {
			if err := root.Remove(filepath.FromSlash(d)); err != nil {
				return err
			}
		}
	}
	return nil
}
