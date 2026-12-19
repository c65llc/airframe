// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Package project loads a whole Airframe project (config, token files,
// invariants and components) from any fs.FS, so the linter, emitters and CLI share one entry.
package project

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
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

// Project is everything Airframe reads from a repository.
type Project struct {
	FS         fs.FS
	Config     *config.Config
	Tokens     *tokens.Set
	Invariants []invariants.Invariant
	Components map[string]*component.Component // by id; a file that did not load is absent
	// Retired holds the base's retired.yaml treatments, then the app's
	// <content>/retired.yaml; a file that is absent or invalid adds none.
	Retired []retired.Treatment
	// Sources maps the repo-relative path of every file loaded to its
	// bytes; a base's files are under their virtual paths.
	Sources map[string][]byte
	// TokenFiles are the sorted repo-relative token file paths, a base's
	// under their virtual paths (extends/<name>/…).
	TokenFiles []string
	// ComponentFiles are the sorted repo-relative paths of every
	// <content>/components/*.yaml, whether or not it loaded: the app's
	// own, never a base's.
	ComponentFiles []string
	// Base is the base project airframe.yaml extends, nil without extends.
	Base *BaseInfo

	// src and dir are how the project was loaded, so Reload finds the
	// same base (a relative repo resolves against dir).
	src BaseSource
	dir string
}

// Reload loads fsys (the project with some files replaced, typically an
// overlay on p.FS) the way p was loaded: from the same base source and
// project root. Writers check a planned edit with it.
func (p *Project) Reload(fsys fs.FS) (*Project, []diag.Diagnostic, error) {
	src := p.src
	if src == nil {
		src = DefaultBase
	}
	return LoadWith(fsys, src, p.dir)
}

// LayerName is the name of the base t was declared in ("reef-ui"), or "" for
// a token of the app's own.
func (p *Project) LayerName(t *tokens.Token) string {
	if p.Base == nil || t == nil || t.Layer != tokens.LayerBase {
		return ""
	}
	return p.Base.Name
}

// BasePrefix is the virtual directory a base's files are read under: base
// reef-ui's design-system/a.tokens.json is
// extends/reef-ui/design-system/a.tokens.json in TokenFiles, Sources and
// diagnostics. Nothing is written there.
const BasePrefix = "extends/"

// IsBase reports whether file is one of the base's, read-only to the app:
// the single test for a path under extends/<name>/.
func (p *Project) IsBase(file string) bool {
	return p.Base != nil && strings.HasPrefix(file, BasePrefix+p.Base.Name+"/")
}

func diagnostic(rule, file, msg string) diag.Diagnostic {
	return diag.Diagnostic{
		Rule: rule, Severity: diag.Error, File: file,
		Message: msg, Docs: diag.DocsURL(rule),
	}
}

// Load is LoadWith over DefaultBase, with the app's directory unknown.
func Load(fsys fs.FS) (*Project, []diag.Diagnostic, error) {
	return LoadWith(fsys, DefaultBase, "")
}

// LoadWith reads airframe.yaml, every <content>/**/*.tokens.json, the
// optional <content>/invariants.yaml, the optional <content>/retired.yaml
// and every <content>/components/*.yaml, then checks the components
// against the parsed tokens. When airframe.yaml extends a base, src
// supplies it and its token files, invariants and retired treatments are
// read first, as a read-only layer under BasePrefix (see loadBase). appDir
// is the app's absolute root when known, so a base that is the app itself
// can be refused; "" skips that check. Problems with the project's own
// files come back as diagnostics; the error is reserved for I/O failures
// other than a file not existing.
//
// The Project and the diagnostics together say how far loading got:
//   - A nil Project means loading stopped (config-missing, invalid config,
//     a base that could not be read or does not fit, no-tokens). There is
//     nothing to lint; report the diagnostics.
//   - A non-nil Project with diagnostics is a partial load. Lint what loaded
//     and report these diagnostics too: Tokens holds whatever parsed after
//     token-file errors, Invariants lacks the app's after an invariants
//     error, and Components lacks each component file that did not load.
func LoadWith(fsys fs.FS, src BaseSource, appDir string) (*Project, []diag.Diagnostic, error) {
	return LoadWithFigmaSnapshot(fsys, src, appDir, "")
}

// LoadWithFigmaSnapshot additionally recognizes validated native mode files in
// a one-off Figma snapshot selected by a command. It retains the configured
// snapshot and authored token checks and does not change the configuration.
// An empty snapshot uses the normal project-loading behavior.
func LoadWithFigmaSnapshot(fsys fs.FS, src BaseSource, appDir, snapshot string) (*Project, []diag.Diagnostic, error) {
	cfgData, err := fs.ReadFile(fsys, config.File)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, []diag.Diagnostic{diagnostic("config-missing", config.File, "no airframe.yaml at the project root")}, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", config.File, err)
	}
	cfg, ds := config.Load(cfgData)
	if len(ds) > 0 {
		return nil, ds, nil
	}

	p := &Project{FS: fsys, Config: cfg, Sources: map[string][]byte{config.File: cfgData}, src: src, dir: appDir}

	var all []diag.Diagnostic
	var base *baseLayer
	if cfg.Extends != nil {
		b, bds, err := loadBase(cfg, src, fsys, appDir, p.Sources)
		if err != nil {
			return nil, nil, err
		}
		if b == nil {
			return nil, bds, nil
		}
		all = append(all, bds...)
		base = b
		p.Base = &b.info
		if rds := cfg.ResolveDeclarations(); len(rds) > 0 {
			return nil, rds, nil
		}
	}

	files, err := doublestar.Glob(fsys, cfg.Content+"/**/*.tokens.json")
	if err != nil {
		return nil, nil, fmt.Errorf("find token files: %w", err)
	}
	// A vendored base is the base's, not the app's, even where content:
	// takes in the whole project (content: .).
	files = slices.DeleteFunc(files, InVendor)
	tokenData := map[string][]byte{}
	generatedFigma := map[string]bool{}
	for _, f := range files {
		b, err := fs.ReadFile(fsys, f)
		if err != nil {
			return nil, nil, fmt.Errorf("read %s: %w", f, err)
		}
		if isGeneratedFigmaMode(fsys, cfg, f, b, snapshot) {
			generatedFigma[f] = true
			continue
		}
		tokenData[f] = b
		p.Sources[f] = b
	}
	files = slices.DeleteFunc(files, func(file string) bool { return generatedFigma[file] })
	if len(files) == 0 && (base == nil || len(base.tokens) == 0) {
		return nil, append(all, diagnostic("no-tokens", config.File,
			fmt.Sprintf("no *.tokens.json under %s/ (content:)", cfg.Content))), nil
	}
	var layers tokens.Layers
	if base != nil {
		files = append(files, slices.Collect(maps.Keys(base.tokens))...)
		layers = tokens.Layers{Base: base.tokens, Declared: map[string]bool{}}
		for _, o := range cfg.Extends.Overrides {
			layers.Declared[o.Token] = true
		}
	}
	slices.Sort(files)
	p.TokenFiles = files

	set, tds := tokens.ParseLayers(cfg, tokenData, layers)
	if base != nil {
		if bad := p.baseTokenProblems(tds); len(bad) > 0 {
			return nil, append(all, bad...), nil
		}
	}
	all = append(all, tds...)
	p.Tokens = set
	if base != nil {
		all = append(all, overridableInApp(set)...)
		all = append(all, overrideChecks(cfg.Extends, set)...)
	}

	invPath := path.Join(cfg.Content, invariants.File)
	invData, err := fs.ReadFile(fsys, invPath)
	var invs []invariants.Invariant
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return nil, nil, fmt.Errorf("read %s: %w", invPath, err)
	default:
		p.Sources[invPath] = invData
		var ids []diag.Diagnostic
		invs, ids = invariants.Parse(invData)
		for i := range ids {
			ids[i].File = invPath
		}
		for i := range invs {
			invs[i].File = invPath
		}
		all = append(all, ids...)
	}
	if base != nil {
		var dup []diag.Diagnostic
		invs, dup = base.dropDuplicates(invs)
		all = append(all, dup...)
		all = append(all, exemptChecks(cfg.Extends, base.invariants)...)
		invs = slices.Concat(base.invariants, invs)
	}
	p.Invariants = invs

	var baseComps map[string]*component.Component
	if base != nil {
		baseComps = base.components
		p.Base.Components = slices.Sorted(maps.Keys(base.components))
	}
	cds, err := p.loadComponents(baseComps)
	if err != nil {
		return nil, nil, err
	}
	all = append(all, cds...)

	if base != nil {
		p.Retired = slices.Clone(base.retired)
	}
	retPath := path.Join(cfg.Content, retired.File)
	retData, err := fs.ReadFile(fsys, retPath)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return nil, nil, fmt.Errorf("read %s: %w", retPath, err)
	default:
		p.Sources[retPath] = retData
		ts, rds := retired.Parse(retPath, retData)
		all = append(all, rds...)
		p.Retired = append(p.Retired, ts...)
	}
	return p, all, nil
}

// loadComponents reads every <content>/components/*.yaml into p.Components
// and runs the consistency checks, which need p.Tokens. A base's
// components (base, by id) come first; an app file of the same id is laid
// over the base's (component.Over).
func (p *Project) loadComponents(base map[string]*component.Component) ([]diag.Diagnostic, error) {
	p.Components = maps.Clone(base)
	if p.Components == nil {
		p.Components = map[string]*component.Component{}
	}
	dir := path.Join(p.Config.Content, component.Dir)
	files, err := doublestar.Glob(p.FS, dir+"/*.yaml")
	if err != nil {
		return nil, fmt.Errorf("find component files: %w", err)
	}
	slices.Sort(files)
	p.ComponentFiles = files
	var all []diag.Diagnostic
	// Every other file in components/ is reported, never skipped: a
	// component.yml would otherwise declare no owners and say nothing.
	// Dotfiles (.DS_Store) and subdirectories are not component files.
	ents, err := fs.ReadDir(p.FS, dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("read %s: %w", dir, err)
	}
	for _, e := range ents { // sorted by name
		n := e.Name()
		if e.IsDir() || strings.HasPrefix(n, ".") || strings.HasSuffix(n, ".yaml") {
			continue
		}
		all = append(all, diag.Diagnostic{
			Rule: "schema-invalid", Severity: diag.Error, File: path.Join(dir, n),
			Message: fmt.Sprintf("%s/%s: component files end in .yaml", component.Dir, n), Docs: diag.DocsURL("schema-invalid"),
		})
	}
	for _, f := range files {
		b, err := fs.ReadFile(p.FS, f)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", f, err)
		}
		p.Sources[f] = b
		id := strings.TrimSuffix(path.Base(f), ".yaml")
		c, ds := component.Over(base[id], f, b)
		delete(p.Components, id) // an app file that does not load replaces the base's too
		all = append(all, ds...)
		if c != nil {
			p.Components[c.ID] = c
		}
	}
	return append(all, component.Check(p.Components, p.Tokens)...), nil
}
