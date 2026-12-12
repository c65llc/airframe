// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package extends

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/consumer"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokendiff"
	"github.com/c65llc/airframe/internal/tokens"
)

// Impact is how an extended base's tokens differ between the app's pin and
// another commit, the base alone, and what that move does to the app.
// Readers maps each removed (or possibly renamed) base token the app reads
// to where, as sorted "file:line" (a consumer read, or an app token
// aliasing it). Overrides are the declared overrides that break, each
// "token: why". Collisions are the app's own tokens whose names the base
// adds without letting the app override them, sorted.
type Impact struct {
	Diff       tokendiff.Diff
	Readers    map[string][]string
	Overrides  []string
	Collisions []string
}

// App is the part of i about the app, for tokendiff's writers.
func (i Impact) App() tokendiff.Impact {
	return tokendiff.Impact{Readers: i.Readers, Overrides: i.Overrides, Collisions: i.Collisions}
}

// Empty reports whether the base's tokens are the same at both commits and
// the move breaks nothing in the app.
func (i Impact) Empty() bool {
	return i.Diff.Empty() && i.App().Empty()
}

// NotLoadedError is Compare's error when the app does not load with the
// base at Commit: Diagnostics say why.
type NotLoadedError struct {
	Commit      string
	Diagnostics []diag.Diagnostic
}

func (e *NotLoadedError) Error() string {
	return fmt.Sprintf("the project does not load with the base at %s", short(e.Commit))
}

// AtCommit is src serving the base at commit, whatever commit the app's
// extends block pins.
func AtCommit(src project.BaseSource, commit string) project.BaseSource {
	return atCommit{src, commit}
}

type atCommit struct {
	src    project.BaseSource
	commit string
}

func (a atCommit) Base(e *config.Extends, appDir string) (fs.FS, project.BaseInfo, []diag.Diagnostic) {
	moved := *e
	moved.Commit = a.commit
	return a.src.Base(&moved, appDir)
}

// Compare loads app a second time from its FS with src serving the base
// at toCommit, and reports how the base alone changed from the commit app
// was loaded with, and the impact on app. appDir is the app's absolute
// root, as project.LoadWith takes it ("" when unknown), so a repo given
// as a relative path is found. app must extend a base read from its pin,
// not from AIRFRAME_EXTENDS_DIR. The error is a *NotLoadedError when the
// app does not load at toCommit, or an I/O failure.
func Compare(app *project.Project, toCommit string, src project.BaseSource, appDir string) (Impact, error) {
	return compare(app, app.FS, AtCommit(src, toCommit), toCommit, appDir)
}

// CompareAt is Compare with the base also moved to toPath in its
// repository ("" for the root), as extends update --path moves it: the
// app is loaded the second time with its airframe.yaml's extends.path
// rewritten (Repath), so the move is validated as the pin is.
func CompareAt(app *project.Project, toCommit, toPath string, src project.BaseSource, appDir string) (Impact, error) {
	e := app.Config.Extends
	if e == nil || toPath == e.Path {
		return Compare(app, toCommit, src, appDir)
	}
	data, err := fs.ReadFile(app.FS, config.File)
	if err != nil {
		return Impact{}, err
	}
	if data, err = Repath(data, toPath); err != nil {
		return Impact{}, err
	}
	return compare(app, withConfig{app.FS, data}, AtCommit(src, toCommit), toCommit, appDir)
}

// withConfig is fsys with airframe.yaml's bytes replaced by cfg.
type withConfig struct {
	fs.FS
	cfg []byte
}

func (w withConfig) Open(name string) (fs.File, error) {
	if name == config.File {
		return project.MemFS{config.File: string(w.cfg)}.Open(name)
	}
	return w.FS.Open(name)
}

func (w withConfig) ReadFile(name string) ([]byte, error) {
	if name == config.File {
		return slices.Clone(w.cfg), nil
	}
	return fs.ReadFile(w.FS, name)
}

func (w withConfig) Stat(name string) (fs.FileInfo, error) {
	if name == config.File {
		return project.MemFS{config.File: string(w.cfg)}.Stat(name)
	}
	return fs.Stat(w.FS, name)
}

func compare(app *project.Project, fsys fs.FS, at project.BaseSource, toCommit, appDir string) (Impact, error) {
	e := app.Config.Extends
	if e == nil || app.Base == nil {
		return Impact{}, errors.New("airframe.yaml has no extends block")
	}
	if app.Base.Local != "" {
		return Impact{}, fmt.Errorf("the base is read from %s (AIRFRAME_EXTENDS_DIR), so the pin is not in use; unset it to compare commits", app.Base.Local)
	}
	moved, ds, err := project.LoadWith(fsys, at, appDir)
	if err != nil {
		return Impact{}, err
	}
	if moved == nil {
		return Impact{}, &NotLoadedError{Commit: toCommit, Diagnostics: ds}
	}
	from, err := alone(app)
	if err != nil {
		return Impact{}, err
	}
	to, err := alone(moved)
	if err != nil {
		return Impact{}, err
	}
	imp := Impact{Diff: tokendiff.Compare(from, to)}
	if imp.Readers, err = readers(app, imp.Diff.Removed); err != nil {
		return Impact{}, err
	}
	imp.Overrides = brokenOverrides(e, from.Tokens, to.Tokens)
	imp.Collisions = collisions(app, imp.Diff.Added, to.Tokens)
	return imp, nil
}

// alone loads the base p extends by itself, from the base files p read
// under their virtual paths: its own config and token files, with no
// app overrides.
func alone(p *project.Project) (*project.Project, error) {
	prefix := project.BasePrefix + p.Base.Name + "/"
	m := project.MemFS{}
	for name, b := range p.Sources {
		if rest, ok := strings.CutPrefix(name, prefix); ok {
			m[rest] = string(b)
		}
	}
	base, ds, err := project.LoadWith(m, project.Unsupported{}, "")
	if err != nil {
		return nil, err
	}
	if base == nil {
		return nil, fmt.Errorf("base %q at %s does not load by itself: %s", p.Base.Name, short(p.Base.Commit), firstMessage(ds))
	}
	return base, nil
}

func firstMessage(ds []diag.Diagnostic) string {
	if len(ds) == 0 {
		return "no reason given"
	}
	return ds[0].Message
}

// readers maps each of removed the app reads to where: its consumer
// reads, and its app token files' aliases of it, as sorted "file:line".
func readers(app *project.Project, removed []tokendiff.Token) (map[string][]string, error) {
	gone := map[string]bool{}
	for _, t := range removed {
		gone[t.Name] = true
	}
	type at struct {
		file string
		line int
	}
	found := map[string]map[at]bool{}
	add := func(name, file string, line int) {
		if found[name] == nil {
			found[name] = map[at]bool{}
		}
		found[name][at{file, line}] = true
	}
	res, err := consumer.Scan(app)
	if err != nil {
		return nil, fmt.Errorf("scan consumers: %w", err)
	}
	for _, r := range res.Refs {
		if gone[r.Token] {
			add(r.Token, r.File, r.Line)
		}
	}
	for _, name := range app.Tokens.Order {
		_, vals := app.Tokens.Tokens[name].Values()
		for _, v := range vals {
			for _, r := range v.Refs() {
				if file := app.Tokens.FileOf(v); gone[r.Target()] && !app.IsBase(file) {
					add(r.Target(), file, r.V.Line)
				}
			}
		}
	}
	out := map[string][]string{}
	for name, ats := range found {
		sorted := slices.SortedFunc(maps.Keys(ats), func(a, b at) int {
			return cmp.Or(strings.Compare(a.file, b.file), cmp.Compare(a.line, b.line))
		})
		for _, a := range sorted {
			out[name] = append(out[name], a.file+":"+strconv.Itoa(a.line))
		}
	}
	return out, nil
}

// brokenOverrides is each override e declares that worked at the pin
// (from) but not at to: the base removed the token or stopped marking it
// overridable.
func brokenOverrides(e *config.Extends, from, to *tokens.Set) []string {
	var out []string
	for _, o := range e.Overrides {
		was := from.Tokens[o.Token]
		if was == nil || !was.Overridable {
			continue // already broken, and lint says so
		}
		switch now := to.Tokens[o.Token]; {
		case now == nil:
			out = append(out, o.Token+": the base removes it, so the override has nothing to override")
		case !now.Overridable:
			out = append(out, o.Token+": override no longer allowed; the base no longer marks it overridable")
		}
	}
	slices.Sort(out)
	return out
}

// collisions are the app's own tokens among added, the base's new names,
// that the app may not override at to: the base token is not overridable,
// or the app does not declare the override.
func collisions(app *project.Project, added []tokendiff.Token, to *tokens.Set) []string {
	declared := map[string]bool{}
	for _, o := range app.Config.Extends.Overrides {
		declared[o.Token] = true
	}
	var out []string
	for _, a := range added {
		mine := app.Tokens.Tokens[a.Name]
		if mine == nil || mine.Layer == tokens.LayerBase {
			continue
		}
		if t := to.Tokens[a.Name]; t != nil && t.Overridable && declared[a.Name] {
			continue
		}
		out = append(out, a.Name)
	}
	return out
}

// short is a commit's first 12 hex digits.
func short(commit string) string {
	if len(commit) > 12 {
		return commit[:12]
	}
	return commit
}
