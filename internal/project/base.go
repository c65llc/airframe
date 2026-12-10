// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package project

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/c65llc/airframe/internal/component"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/invariants"
	"github.com/c65llc/airframe/internal/retired"
	"github.com/c65llc/airframe/internal/tokens"
)

// BaseInfo describes the base project an app extends, as its BaseSource
// found it. Local is the directory read in place of the pinned commit,
// "" when the pin was read: the base repo's working tree, which Path is
// under. Path is extends.path, the base's directory in its repo ("" for
// the root). Config is the base's own airframe.yaml, nil until the loader
// has read it.
type BaseInfo struct {
	Name, Repo, Commit, Local string
	Path                      string
	Config                    *config.Config
}

// BaseSource turns an app's extends block into the base repo's files:
// the whole tree from the repo's root, whatever e.Path says. The loader
// descends into e.Path itself, so every source serves a base in a
// subfolder alike. appDir is the app's absolute root when known, ""
// otherwise. A source that cannot supply the base returns a nil FS and
// at least one error diagnostic on airframe.yaml's extends line.
type BaseSource interface {
	Base(e *config.Extends, appDir string) (fs.FS, BaseInfo, []diag.Diagnostic)
}

// Unsupported is the BaseSource of a build that cannot run git: every
// base is refused with extends-unsupported.
type Unsupported struct{}

// Base refuses e with one extends-unsupported error.
func (Unsupported) Base(e *config.Extends, _ string) (fs.FS, BaseInfo, []diag.Diagnostic) {
	return nil, BaseInfo{}, []diag.Diagnostic{onExtends(diag.Diagnostic{Rule: "extends-unsupported", Severity: diag.Error,
		Message: "extends needs git, which this build of Airframe does not have; run the airframe CLI"}, "extends", e.Line)}
}

// DefaultBase is the BaseSource Load uses. It refuses every base; the
// airframe CLI replaces it with the git-backed source.
var DefaultBase BaseSource = Unsupported{}

// baseLayer is what loadBase read from a base: its token files by virtual
// path, and its invariants and retired treatments, which name their files
// by virtual path too.
type baseLayer struct {
	info       BaseInfo
	tokens     map[string][]byte
	invariants []invariants.Invariant
	retired    []retired.Treatment
	components map[string]*component.Component
}

// onExtends places d (its rule, severity and message set) on airframe.yaml
// at path and line in the extends block, linked to its rule's page.
func onExtends(d diag.Diagnostic, path string, line int) diag.Diagnostic {
	d.File, d.Path, d.Line, d.Docs = config.File, path, line, diag.DocsURL(d.Rule)
	return d
}

// invalidBase is an extends-invalid error: the base cannot be used.
func invalidBase(e *config.Extends, format string, a ...any) diag.Diagnostic {
	return diag.Diagnostic{
		Rule: "extends-invalid", Severity: diag.Error, File: config.File, Path: "extends", Line: e.Line,
		Message: e.Label() + ": " + fmt.Sprintf(format, a...), Docs: diag.DocsURL("extends-invalid"),
	}
}

// relay is extends-invalid for each diagnostic the base's own files gave:
// the base is the app's to use, not to fix, so its problems stop the load
// on the app's extends line, naming where in the base they are.
func relay(e *config.Extends, ds []diag.Diagnostic) []diag.Diagnostic {
	out := make([]diag.Diagnostic, 0, len(ds))
	for _, d := range ds {
		at := d.File
		if d.Line > 0 {
			at = fmt.Sprintf("%s:%d", d.File, d.Line)
		}
		out = append(out, invalidBase(e, "%s: %s (%s)", at, d.Message, d.Rule))
	}
	return out
}

// loadBase resolves cfg's base through src and reads it as a read-only
// layer, adding every base file it reads to sources under
// extends/<name>/. It returns a nil layer, with why, when the base cannot
// be used: src could not supply it, it is the app itself, its config does
// not load or extends a base of its own, its modes or tiers disagree with
// the app's (extends-mode-mismatch, extends-tier-mismatch), or its
// invariants or retired treatments do not load. src's warnings come back
// with a usable layer. The base's FS is closed, when it can be, before
// loadBase returns.
func loadBase(cfg *config.Config, src BaseSource, appDir string, sources map[string][]byte) (*baseLayer, []diag.Diagnostic, error) {
	e := cfg.Extends
	fsys, info, ds := src.Base(e, appDir)
	// IsBase keys on the name, so it is the app's, whatever src echoed.
	info.Name, info.Path = e.Name, e.Path
	if c, ok := fsys.(io.Closer); ok {
		defer c.Close()
	}
	if slices.ContainsFunc(ds, func(d diag.Diagnostic) bool { return d.Severity == diag.Error }) {
		return nil, ds, nil
	}
	if fsys == nil {
		return nil, append(ds, invalidBase(e, "the base could not be read")), nil
	}
	if info.Local != "" && appDir != "" {
		if dir := filepath.Join(info.Local, filepath.FromSlash(e.Path)); sameDir(dir, appDir) {
			return nil, append(ds, invalidBase(e, "the base directory %s points at this project; a project cannot extend itself", dir)), nil
		}
	}
	if e.Path != "" {
		// config.Load checked that Path is a clean relative path, so
		// fs.Sub accepts it.
		fi, err := fs.Stat(fsys, e.Path)
		switch {
		case errors.Is(err, fs.ErrNotExist) || err == nil && !fi.IsDir():
			return nil, append(ds, invalidBase(e, "no directory %s in %s", e.Path, where(e, info))), nil
		case err != nil:
			return nil, nil, fmt.Errorf("read base %s: %w", e.Path, err)
		}
		if fsys, err = fs.Sub(fsys, e.Path); err != nil {
			return nil, nil, fmt.Errorf("read base %s: %w", e.Path, err)
		}
	}
	prefix := BasePrefix + e.Name + "/"
	read := func(name string) ([]byte, bool, error) {
		b, err := fs.ReadFile(fsys, name)
		if errors.Is(err, fs.ErrNotExist) {
			return nil, false, nil
		}
		if err != nil {
			return nil, false, fmt.Errorf("read base %s: %w", prefix+name, err)
		}
		sources[prefix+name] = b
		return b, true, nil
	}

	cfgData, ok, err := read(config.File)
	if err != nil {
		return nil, nil, err
	}
	if !ok {
		at := "at the root"
		if e.Path != "" {
			at = "in " + e.Path + "/"
		}
		return nil, append(ds, invalidBase(e, "no %s %s of %s", config.File, at, where(e, info))), nil
	}
	bcfg, cds := config.Load(cfgData)
	if len(cds) > 0 {
		for i := range cds {
			cds[i].File = prefix + cds[i].File
		}
		return nil, append(ds, relay(e, cds)...), nil
	}
	info.Config = bcfg
	if bcfg.Extends != nil {
		return nil, append(ds, invalidBase(e, "it extends %q itself, and a base may not extend another project", bcfg.Extends.Name)), nil
	}
	inheritAxes(bcfg, cfg)
	if bad := slices.Concat(modeMismatches(e, bcfg, cfg), tierMismatches(e, bcfg, cfg)); len(bad) > 0 {
		return nil, append(ds, bad...), nil
	}

	l := &baseLayer{info: info, tokens: map[string][]byte{}}
	files, err := doublestar.Glob(fsys, bcfg.Content+"/**/*.tokens.json")
	if err != nil {
		return nil, nil, fmt.Errorf("find base token files: %w", err)
	}
	for _, f := range files {
		b, _, err := read(f)
		if err != nil {
			return nil, nil, err
		}
		l.tokens[prefix+f] = b
	}

	var bad []diag.Diagnostic
	invPath := path.Join(bcfg.Content, invariants.File)
	invData, ok, err := read(invPath)
	if err != nil {
		return nil, nil, err
	}
	if ok {
		invs, ids := invariants.Parse(invData)
		for i := range ids {
			ids[i].File = prefix + invPath
		}
		bad = append(bad, ids...)
		for i := range invs {
			invs[i].File = prefix + invPath
		}
		l.invariants = invs
	}
	retPath := path.Join(bcfg.Content, retired.File)
	retData, ok, err := read(retPath)
	if err != nil {
		return nil, nil, err
	}
	if ok {
		ts, rds := retired.Parse(prefix+retPath, retData)
		bad = append(bad, rds...)
		l.retired = ts
	}
	// The base's components are the app's defaults (see loadComponents).
	l.components = map[string]*component.Component{}
	cfiles, err := doublestar.Glob(fsys, path.Join(bcfg.Content, component.Dir)+"/*.yaml")
	if err != nil {
		return nil, nil, fmt.Errorf("find base component files: %w", err)
	}
	for _, f := range cfiles {
		b, _, err := read(f)
		if err != nil {
			return nil, nil, err
		}
		c, cds := component.Parse(prefix+f, b)
		bad = append(bad, cds...)
		if c != nil {
			l.components[c.ID] = component.FromBase(c)
		}
	}
	if len(bad) > 0 {
		return nil, append(ds, relay(e, bad)...), nil
	}
	return l, ds, nil
}

// where names the tree the base was read from, for a message: its repo at
// the pinned commit, or the working tree that replaced it.
func where(e *config.Extends, info BaseInfo) string {
	if info.Local != "" {
		return fmt.Sprintf("the working tree at %s (AIRFRAME_EXTENDS_DIR)", info.Local)
	}
	return fmt.Sprintf("%s at commit %s", e.Repo, e.Commit)
}

// sameDir reports whether a and b name one directory once symlinks are
// resolved (on macOS /var is /private/var).
func sameDir(a, b string) bool {
	ra, err1 := filepath.EvalSymlinks(a)
	rb, err2 := filepath.EvalSymlinks(b)
	if err1 != nil || err2 != nil {
		return filepath.Clean(a) == filepath.Clean(b)
	}
	return ra == rb
}

// inheritAxes appends to app each loaded axis of base that app does not
// declare, as the base declares it, web spellings included. An axis that
// takes its values from a file is left for modeMismatches: the file is
// the base's.
func inheritAxes(base, app *config.Config) {
	for _, b := range base.Axes {
		if !b.Deferred() && !slices.ContainsFunc(app.Axes, func(a config.Axis) bool { return a.Name == b.Name }) {
			app.Axes = append(app.Axes, b)
		}
	}
}

// modeMismatches is extends-mode-mismatch for each axis of the base the
// app declares otherwise: the same values in the same order and the same
// base value. The app may add axes of its own, and spell an axis for the
// web its own way. An axis it does not declare is the base's (inheritAxes),
// unless the base's takes its values from a file.
func modeMismatches(e *config.Extends, base, app *config.Config) []diag.Diagnostic {
	var out []diag.Diagnostic
	bad := func(format string, a ...any) {
		out = append(out, onExtends(diag.Diagnostic{Rule: "extends-mode-mismatch", Severity: diag.Error,
			Message: e.Label() + ": " + fmt.Sprintf(format, a...)}, "extends", e.Line))
	}
	for _, b := range base.Axes {
		i := slices.IndexFunc(app.Axes, func(a config.Axis) bool { return a.Name == b.Name })
		if i < 0 {
			bad("the base has mode axis %q, which takes its values from %s, a file of the base's; declare the axis in this project", b.Name, b.Source)
			continue
		}
		a := app.Axes[i]
		switch {
		case a.Deferred() != b.Deferred() || a.Source != b.Source:
			bad("mode axis %q takes its values from %s here but from %s in the base", b.Name, axisSource(a), axisSource(b))
		case !slices.Equal(a.Values, b.Values):
			bad("mode axis %q has values [%s] here but [%s] in the base", b.Name, strings.Join(a.Values, ", "), strings.Join(b.Values, ", "))
		case a.Base != b.Base:
			bad("mode axis %q has base %q here but %q in the base", b.Name, a.Base, b.Base)
		}
	}
	return out
}

func axisSource(a config.Axis) string {
	if a.Deferred() {
		return a.Source
	}
	return "its values list"
}

// tierMismatches is extends-tier-mismatch for each tier of the base the
// app does not declare alike: the same name, readable by the same tiers.
func tierMismatches(e *config.Extends, base, app *config.Config) []diag.Diagnostic {
	var out []diag.Diagnostic
	for _, name := range slices.Sorted(maps.Keys(base.Tiers)) {
		b := base.Tiers[name]
		a, ok := app.Tiers[name]
		msg := ""
		switch {
		case !ok:
			msg = fmt.Sprintf("the base has tier %q, which this project does not declare", name)
		case !slices.Equal(sortedCopy(a.ReadableBy), sortedCopy(b.ReadableBy)):
			msg = fmt.Sprintf("tier %q is readable by [%s] here but by [%s] in the base",
				name, strings.Join(a.ReadableBy, ", "), strings.Join(b.ReadableBy, ", "))
		default:
			continue
		}
		out = append(out, onExtends(diag.Diagnostic{Rule: "extends-tier-mismatch", Severity: diag.Error,
			Message: e.Label() + ": " + msg}, "extends", e.Line))
	}
	return out
}

func sortedCopy(s []string) []string {
	out := slices.Clone(s)
	slices.Sort(out)
	return out
}

// baseTokenProblems relays every error the token parser gave on a base
// file as extends-invalid; none means the base's tokens loaded. A warning
// there does not stop the base loading, so it is not relayed.
func (p *Project) baseTokenProblems(ds []diag.Diagnostic) []diag.Diagnostic {
	var bad []diag.Diagnostic
	for _, d := range ds {
		if p.IsBase(d.File) && d.Severity == diag.Error {
			bad = append(bad, d)
		}
	}
	if len(bad) == 0 {
		return nil
	}
	return relay(p.Config.Extends, bad)
}

// dropDuplicates removes each app invariant whose id a base invariant
// already has, with one schema-invalid at the app's entry for each.
func (l *baseLayer) dropDuplicates(invs []invariants.Invariant) ([]invariants.Invariant, []diag.Diagnostic) {
	var out []invariants.Invariant
	var ds []diag.Diagnostic
	for _, inv := range invs {
		i := slices.IndexFunc(l.invariants, func(b invariants.Invariant) bool { return b.ID == inv.ID })
		if i < 0 {
			out = append(out, inv)
			continue
		}
		b := l.invariants[i]
		ds = append(ds, diag.Diagnostic{
			Rule: "schema-invalid", Severity: diag.Error, File: inv.File, Path: inv.ID, Line: inv.Line,
			Message: fmt.Sprintf("invariant id %q is already declared by base %q at %s:%d; ids are unique across the base and the app",
				inv.ID, l.info.Name, b.File, b.Line),
			Docs: diag.DocsURL("schema-invalid"),
		})
	}
	return out, ds
}

// overridableInApp is schema-invalid for each of the app's own tokens that
// sets overridable: nothing extends an app, so the field could only
// mislead.
func overridableInApp(set *tokens.Set) []diag.Diagnostic {
	var out []diag.Diagnostic
	for _, name := range set.Order {
		t := set.Tokens[name]
		if t.Layer == tokens.LayerBase || !t.Overridable {
			continue
		}
		out = append(out, diag.Diagnostic{
			Rule: "schema-invalid", Severity: diag.Error, File: t.File, Path: strings.Join(t.Path, "."), Line: t.Line,
			Message: fmt.Sprintf("token %q sets overridable, which only a base's tokens may: this project extends a base, and nothing extends it", name),
			Docs:    diag.DocsURL("schema-invalid"),
		})
	}
	return out
}

// overrideChecks checks each extends.overrides entry against the merged
// set, at the entry's line: override-unknown when the base has no such
// token, override-not-allowed when the base token is not overridable,
// override-unused (a warning) when no app file restates it, and
// override-without-reason when its reason is blank.
func overrideChecks(e *config.Extends, set *tokens.Set) []diag.Diagnostic {
	var out []diag.Diagnostic
	add := func(o config.Override, d diag.Diagnostic) {
		out = append(out, onExtends(d, "extends.overrides", o.Line))
	}
	restated := set.Restated()
	for _, o := range e.Overrides {
		t := set.Tokens[o.Token]
		switch {
		case t == nil || t.Layer != tokens.LayerBase:
			add(o, diag.Diagnostic{Rule: "override-unknown", Severity: diag.Error,
				Message: fmt.Sprintf("override of %q: base %q has no token %q", o.Token, e.Name, o.Token)})
		case !t.Overridable:
			add(o, diag.Diagnostic{Rule: "override-not-allowed", Severity: diag.Error,
				Message: fmt.Sprintf("override of %q: base %q does not mark it overridable (%s:%d)", o.Token, e.Name, t.File, t.Line)})
		case !restated[o.Token]:
			add(o, diag.Diagnostic{Rule: "override-unused", Severity: diag.Warn,
				Message: fmt.Sprintf("override of %q is declared, but no app token file restates it", o.Token)})
		}
		if strings.TrimSpace(o.Reason) == "" {
			add(o, diag.Diagnostic{Rule: "override-without-reason", Severity: diag.Error,
				Message: fmt.Sprintf("override of %q gives no reason; say why this app needs its own value", o.Token)})
		}
	}
	return out
}
