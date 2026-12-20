// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package wasmbridge

import (
	"cmp"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/extract"
	"github.com/c65llc/airframe/internal/lint"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/rulingref"
)

// Scope is which of a folder's files the project reaches, so a host (the
// PWA's) reads those and no others, as Starboard's core.scope does. It is
// asked with what the host has so far: airframe.yaml in full, and every
// other path it has listed, read in full or given as "". Each answer can
// name more, as more is read (a component's implementations once its file
// is, the rulings once gantry.yaml is, the outputs once the tokens load),
// so the host asks again until nothing new comes.
type Scope struct {
	// Content is the content root, cleaned; "" when airframe.yaml is not
	// there or does not load.
	Content string `json:"content"`
	// Walk are the directories to list every file of: the content root,
	// the vendored copy of the base airframe.yaml extends, each consumer
	// glob's fixed prefix ("." when a glob has none), each colorset
	// catalog, each Figma output folder, the rulings directory and the Gantry base's.
	Walk []string `json:"walk"`
	// Named are single files to look for: gantry.yaml and the vendored
	// gantry.yaml of the base it extends, airframe.lock.json
	// when airframe.yaml extends a base, each build output and each
	// component implementation.
	Named []string `json:"named"`
	// Read are the listed files the core reads in full: the content root's,
	// the vendored base's and the lock, the consumer files, gantry.yaml,
	// the ruling records and the outputs.
	Read []string `json:"read"`
	// Present are listed files the core only checks exist: component
	// implementations not otherwise read. A host gives them as "".
	Present []string `json:"present"`
	// Outputs are the files of Read that build writes or may regenerate after
	// a mode changes, which a host may
	// leave out when large (the PWA skips one over 1 MiB).
	Outputs []string `json:"outputs"`
}

// scope is Scope for the files a host has so far.
func scope(f Files) (Scope, error) {
	m, err := f.fs("files")
	if err != nil {
		return Scope{}, err
	}
	walk, named, read, present, outputs := set{}, set{}, set{}, set{}, set{}
	content := ""
	out := func() Scope {
		return Scope{Content: content, Walk: walk.sorted(), Named: named.sorted(), Read: read.sorted(), Present: present.minus(read), Outputs: outputs.sorted()}
	}
	data, ok := f[config.File]
	if !ok {
		return out(), nil
	}
	read.add(config.File)
	cfg, _ := config.Load([]byte(data))
	if cfg == nil {
		return out(), nil // lint reports why; nothing else can be known
	}
	content = path.Clean(cfg.Content)
	walk.add(content)
	// A base is read from the app's vendored copy, which the lock checks.
	vendored := ""
	if cfg.Extends != nil {
		vendored = project.VendorPath(cfg.Extends.Name)
		walk.add(vendored)
		named.add(project.LockFile)
		if _, ok := f[project.LockFile]; ok {
			read.add(project.LockFile)
		}
	}
	var globs []string
	var figmaOutputs []string
	var studioFolders []string
	studioFiles := map[string]bool{}
	addStudioLayout := func(out string, single bool) {
		if !fsValid(out) {
			return
		}
		if single {
			named.add(out)
			studioFiles[out] = true
		} else {
			walk.add(out)
			studioFolders = append(studioFolders, out)
		}
	}
	for _, pl := range cfg.Platforms {
		if slices.Contains(pl.Emit, "tokens-studio") {
			output, single := emit.StudioOutputLayout(content, pl)
			addStudioLayout(output, single)
			named.add(project.LockFile)
			if _, ok := f[project.LockFile]; ok {
				read.add(project.LockFile)
			}
		}
		if slices.Contains(pl.Emit, "figma") {
			dir := pl.FigmaOutputPath(content)
			if fsValid(dir) {
				walk.add(dir)
				figmaOutputs = append(figmaOutputs, dir)
			}
		}
		for _, g := range pl.Consumers {
			base, _ := doublestar.SplitPattern(g)
			// Never a directory outside the root, whatever the config
			// says (Load refuses such a glob; a host must not list it).
			if !underRoot(base) {
				continue
			}
			walk.add(path.Clean(base))
			globs = append(globs, g)
		}
	}
	if previous, err := emit.ReadStudioSnapshots(m); err == nil {
		for _, snapshot := range previous {
			addStudioLayout(snapshot.Out, snapshot.SingleFile)
		}
	}
	// The design boards comp-pattern-unmodelled and extract read.
	var comps []string
	for _, g := range cfg.Comps {
		base, _ := doublestar.SplitPattern(g)
		if !underRoot(base) {
			continue
		}
		walk.add(path.Clean(base))
		globs = append(globs, g)
		comps = append(comps, g)
	}
	figmaSnapshot := ""
	if cfg.Figma != nil {
		figmaSnapshot = cfg.Figma.Snapshot
		if strings.HasSuffix(figmaSnapshot, ".json") {
			named.add(figmaSnapshot)
		} else {
			walk.add(figmaSnapshot)
		}
	}
	gantry := cmp.Or(cfg.Gantry, rulingref.DefaultFile)
	named.add(gantry)
	rulings, baseRulings := "", ""
	if text, ok := f[gantry]; ok {
		read.add(gantry)
		if dir, ok := rulingref.RulingsDir(gantry, []byte(text)); ok && text != "" {
			rulings = dir
			walk.add(dir)
		}
		// The rulings of the base gantry.yaml extends, from its vendored copy.
		if baseFile := rulingref.BaseFile(gantry, []byte(text)); baseFile != "" {
			named.add(baseFile)
			if baseText, ok := f[baseFile]; ok {
				read.add(baseFile)
				if dir, ok := rulingref.RulingsDir(baseFile, []byte(baseText)); ok && baseText != "" {
					baseRulings = dir
					walk.add(dir)
				}
			}
		}
	}
	for name := range f {
		if studioFiles[name] || slices.ContainsFunc(studioFolders, func(dir string) bool { return strings.HasPrefix(name, dir+"/") && strings.HasSuffix(name, ".json") }) {
			read.add(name)
			outputs.add(name)
		}
		// A token's mode dependencies can move it to another Figma
		// collection. The old export can still be present and must be
		// read and stamped before a later edit regenerates that path.
		if slices.ContainsFunc(figmaOutputs, func(dir string) bool { return figmaOutputFile(dir, name) }) {
			read.add(name)
			outputs.add(name)
		}
		switch {
		case content == "." || strings.HasPrefix(name, content+"/"):
			read.add(name)
		case figmaSnapshot != "" && (name == figmaSnapshot || strings.HasPrefix(name, figmaSnapshot+"/") && strings.HasSuffix(name, ".json")):
			read.add(name)
		case vendored != "" && strings.HasPrefix(name, vendored+"/"):
			read.add(name)
		case rulings != "" && path.Dir(name) == rulings && strings.HasSuffix(name, ".md"):
			read.add(name)
		case baseRulings != "" && path.Dir(name) == baseRulings && strings.HasSuffix(name, ".md"):
			read.add(name)
		case slices.ContainsFunc(globs, func(g string) bool { ok, _ := doublestar.Match(g, name); return ok }):
			read.add(name)
		}
	}

	// The stylesheets a comps board links, which extract reads beside it
	// wherever they are in the project, once the board itself is read.
	for name, text := range f {
		if text == "" || !lint.IsHTMLBoard(name) || !slices.ContainsFunc(comps, func(g string) bool { ok, _ := doublestar.Match(g, name); return ok }) {
			continue
		}
		for _, href := range extract.LinkedSheets([]byte(text)) {
			sheet, err := extract.SheetPath(name, href)
			if err != nil || !fsValid(sheet) {
				// extract reports it as a sheet it cannot read; a path the
				// desktop host refuses to watch must not stop the project opening.
				continue
			}
			named.add(sheet)
			if _, ok := f[sheet]; ok {
				read.add(sheet)
			}
		}
	}
	// What the project, as far as it is read, names: its outputs and the
	// components' implementations.
	p, _, err := project.LoadWith(m, baseSource, "")
	if err != nil || p == nil {
		return out(), nil
	}
	if p.Tokens != nil {
		gen, _ := emit.BuildExpected(p, nil)
		for name := range gen {
			outputs.add(name)
			named.add(name)
			if dir := path.Dir(name); strings.HasSuffix(dir, ".colorset") {
				walk.add(path.Dir(dir)) // the catalog, for stale colorsets
			}
		}
		for name := range f {
			if outputs[name] || underCatalog(name, outputs) {
				read.add(name)
			}
		}
	}
	for _, c := range p.Components {
		for _, impl := range c.Implementations {
			if strings.HasPrefix(impl, "n/a") || !fsValid(impl) {
				continue
			}
			named.add(impl)
			if _, ok := f[impl]; ok {
				present.add(impl)
			}
		}
	}
	return out(), nil
}

// figmaOutputFile recognizes the emitter's single collection-directory layer
// and mode document naming, without reading arbitrary files in the output folder.
func figmaOutputFile(dir, name string) bool {
	relative, inside := strings.CutPrefix(name, dir+"/")
	return inside && (relative == "IMPORT.md" ||
		strings.Count(relative, "/") == 1 && strings.HasSuffix(relative, ".tokens.json"))
}

// underCatalog reports whether name lies in a generated colorset catalog,
// where build's stale-colorset check reads every Contents.json.
func underCatalog(name string, outputs set) bool {
	for out := range outputs {
		if d := path.Dir(out); strings.HasSuffix(d, ".colorset") && strings.HasPrefix(name, path.Dir(d)+"/") {
			return true
		}
	}
	return false
}

// underRoot reports whether dir, cleaned, is the root or under it.
func underRoot(dir string) bool {
	c := path.Clean(dir)
	return !path.IsAbs(c) && c != ".." && !strings.HasPrefix(c, "../") && !strings.Contains(dir, `\`) && !(len(c) >= 2 && c[1] == ':')
}

// fsValid reports whether p is a clean slash path from the project root.
func fsValid(p string) bool { return fs.ValidPath(p) && p != "." && !strings.Contains(p, `\`) }

// set is a set of paths.
type set map[string]bool

func (s set) add(p string) { s[p] = true }

func (s set) sorted() []string { return append([]string{}, slices.Sorted(maps.Keys(s))...) }

// minus is s without the paths in t, sorted.
func (s set) minus(t set) []string {
	out := []string{}
	for _, p := range s.sorted() {
		if !t[p] {
			out = append(out, p)
		}
	}
	return out
}
