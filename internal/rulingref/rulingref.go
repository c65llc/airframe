// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Package rulingref resolves @ruling:<id> references against a Gantry
// project: the rulings/<id>.md records under its gantry.yaml's content
// root. It reads files only; Gantry is not a dependency. Only the front
// matter fields Airframe needs (id, status, supersededBy) are checked (its
// noun is only shown), and
// a ruling that does not read is a diagnostic, never a crash.
package rulingref

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/schema"
)

// DefaultFile is the gantry.yaml looked for next to airframe.yaml when
// airframe.yaml has no gantry key.
const DefaultFile = "gantry.yaml"

// defaultContent is Gantry's content root when gantry.yaml sets none.
const defaultContent = "docs/design"

// RulingRule is the rule a ruling record that does not read is reported
// under: component-unruled is the rule that needs the record.
const RulingRule = "component-unruled"

// RefRE is a well-formed ruling reference, @ruling:<id>; group 1 is the
// ruling id. Lint and show both judge references by it.
var RefRE = regexp.MustCompile(`^@ruling:([a-z0-9][a-z0-9-]*)$`)

// Statuses are a Gantry ruling's statuses, in Gantry's order.
var Statuses = []string{"proposed", "ruled", "superseded", "retired"}

type ruling struct{ status, supersededBy, noun string }

// Index is the rulings of one Gantry project. A nil *Index is no Gantry
// project: every Lookup misses and resolution is syntax only.
type Index struct {
	file       string
	rulings    map[string]ruling
	unreadable map[string]bool
}

// Lookup returns ruling id's status and, for a superseded ruling, its
// supersededBy ("" when unset). ok is false when there is no readable
// rulings/<id>.md.
func (ix *Index) Lookup(id string) (status, supersededBy string, ok bool) {
	if ix == nil {
		return "", "", false
	}
	r, ok := ix.rulings[id]
	return r.status, r.supersededBy, ok
}

// Noun is what ruling id rules on, as its record names it; "" when the
// record has none, or there is no such ruling.
func (ix *Index) Noun(id string) string {
	if ix == nil {
		return ""
	}
	return ix.rulings[id].noun
}

// Nearest is the ID of the ruling whose name is most like id, for a
// reference that names none; "" when none is close.
func (ix *Index) Nearest(id string) string {
	if ix == nil {
		return ""
	}
	return closest(id, maps.Keys(ix.rulings))
}

// Unreadable reports whether rulings/<id>.md exists but did not read: its
// diagnostic is already among Resolve's, so a reference to it need not
// also be reported as a missing ruling.
func (ix *Index) Unreadable(id string) bool { return ix != nil && ix.unreadable[id] }

// File is the repo-relative path of the project's gantry.yaml.
func (ix *Index) File() string {
	if ix == nil {
		return ""
	}
	return ix.file
}

func problem(rule, file, at string, line int, format string, a ...any) diag.Diagnostic {
	return diag.Diagnostic{
		Rule: rule, Severity: diag.Error, File: file, Path: at, Line: line,
		Message: fmt.Sprintf(format, a...), Docs: diag.DocsURL(rule),
	}
}

// Resolve finds cfg's Gantry project in fsys (the repository root, where
// airframe.yaml is) and reads its rulings. The Index is nil when there is
// no Gantry project, or when its gantry.yaml does not load.
//
// A problem with gantry.yaml itself (the configured file is missing, its
// content root escapes the project) is schema-invalid, or yaml-syntax when
// it does not parse. A ruling record that does not read is a RulingRule
// diagnostic at the record; it is left out of the Index and marked
// Unreadable. Diagnostics come in file order.
func Resolve(fsys fs.FS, cfg *config.Config) (*Index, []diag.Diagnostic) {
	return resolve(fsys, cfg, nil)
}

// TokenCitations lists the lines a rename will leave for the owner of
// the ruling. Use Resolve's project boundaries and symlink policy.
func TokenCitations(fsys fs.FS, cfg *config.Config, token string) (places []string, problems []diag.Diagnostic) {
	match := regexp.MustCompile(`@token:` + regexp.QuoteMeta(token) + `($|[^\w.-]|\.($|[^\w]))`)
	_, problems = resolve(fsys, cfg, func(file string, data []byte) {
		for i, line := range bytes.Split(data, []byte("\n")) {
			if match.Match(line) {
				places = append(places, fmt.Sprintf("%s:%d", file, i+1))
			}
		}
	})
	return places, problems
}

func resolve(fsys fs.FS, cfg *config.Config, visit func(string, []byte)) (*Index, []diag.Diagnostic) {
	file := cfg.Gantry
	// Symlinks are never followed (as in the consumer scan): a link could
	// lead the resolver out of the repository.
	if l, err := symlinkIn(fsys, cmpOr(file, DefaultFile)); err != nil || l != "" {
		return nil, []diag.Diagnostic{linkProblem(cmpOr(file, DefaultFile), l, err)}
	}
	data, err := fs.ReadFile(fsys, cmpOr(file, DefaultFile))
	switch {
	case err == nil:
	case file == "" && errors.Is(err, fs.ErrNotExist):
		return nil, nil
	case errors.Is(err, fs.ErrNotExist):
		return nil, []diag.Diagnostic{problem(schema.RuleID, config.File, "gantry", 0,
			"gantry %s does not exist", file)}
	default:
		return nil, []diag.Diagnostic{problem(schema.RuleID, cmpOr(file, DefaultFile), "", 0,
			"gantry.yaml cannot be read: %v", err)}
	}
	file = cmpOr(file, DefaultFile)

	content, bad := contentRoot(file, data)
	if bad != nil {
		return nil, []diag.Diagnostic{*bad}
	}
	ix := &Index{file: file, rulings: map[string]ruling{}, unreadable: map[string]bool{}}
	ds, bad := ix.read(fsys, file, path.Join(content, "rulings"), visit)
	if bad != nil {
		return nil, []diag.Diagnostic{*bad}
	}
	// A project that extends a Gantry base holds the base's rulings too,
	// from the copy `gantry extends vendor` keeps in .gantry/base/<name>/.
	// Its own records win: they are read first and never overwritten. A
	// base that is not vendored, or whose gantry.yaml does not load, adds
	// nothing here; Gantry's own lint reports that.
	if baseFile := BaseFile(file, data); baseFile != "" {
		if l, err := symlinkIn(fsys, baseFile); err != nil || l != "" {
			return ix, append(ds, linkProblem(baseFile, l, err))
		}
		if b, err := fs.ReadFile(fsys, baseFile); err == nil {
			if baseContent, bad := contentRoot(baseFile, b); bad == nil {
				if more, bad := ix.read(fsys, baseFile, path.Join(baseContent, "rulings"), visit); bad == nil {
					ds = append(ds, more...)
				}
			}
		}
	}
	return ix, ds
}

// read adds the ruling records in dir to ix, skipping an id ix already
// holds. A missing dir adds nothing; a dir that is a symlink or does not
// list is the one diagnostic returned as bad.
func (ix *Index) read(fsys fs.FS, file, dir string, visit func(string, []byte)) (ds []diag.Diagnostic, bad *diag.Diagnostic) {
	if l, err := symlinkIn(fsys, dir); err != nil || l != "" {
		d := linkProblem(file, l, err)
		return nil, &d
	}
	entries, err := fs.ReadDir(fsys, dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		d := problem(schema.RuleID, dir, "", 0, "rulings directory cannot be read: %v", err)
		return nil, &d
	}
	for _, e := range entries { // ReadDir sorts by name
		name := e.Name()
		// Every .md file directly in rulings/ is a ruling record, as it is
		// to Gantry, which lints a README.md there as one too; a file named
		// just ".md" has no id, and Gantry skips it.
		if e.IsDir() || !strings.HasSuffix(name, ".md") || name == ".md" {
			continue
		}
		id, rf := strings.TrimSuffix(name, ".md"), path.Join(dir, name)
		if _, own := ix.rulings[id]; own || ix.unreadable[id] {
			continue
		}
		if e.Type()&fs.ModeSymlink != 0 {
			ix.unreadable[id] = true
			ds = append(ds, problem(RulingRule, rf, "", 0, "ruling is a symlink, which is not followed"))
			continue
		}
		b, err := fs.ReadFile(fsys, rf)
		if err != nil {
			ix.unreadable[id] = true
			ds = append(ds, problem(RulingRule, rf, "", 0, "ruling cannot be read: %v", err))
			continue
		}
		if visit != nil {
			visit(rf, b)
		}
		r, d := parseRuling(rf, id, b)
		if d != nil {
			ix.unreadable[id] = true
			ds = append(ds, *d)
			continue
		}
		ix.rulings[id] = r
	}
	return ds, nil
}

// BaseFile is the vendored gantry.yaml of the base that the gantry.yaml at
// file, holding data, extends (.gantry/base/<name>/gantry.yaml beside it),
// or "" when it extends none. A host that reads only what the project
// needs (the PWA's) reads it and the rulings directory it gives.
func BaseFile(file string, data []byte) string {
	name := extendsName(data)
	if name == "" {
		return ""
	}
	return path.Join(path.Dir(file), ".gantry", "base", name, DefaultFile)
}

// extendsName is gantry.yaml's extends.name, or "" when it extends no
// base. Only a plain name is taken: it becomes one path segment.
func extendsName(data []byte) string {
	var g struct {
		Extends struct {
			Name string `yaml:"name"`
		} `yaml:"extends"`
	}
	if yaml.Unmarshal(data, &g) != nil {
		return ""
	}
	n := g.Extends.Name
	if n == "" || n == "." || n == ".." || strings.ContainsAny(n, `/\`) {
		return ""
	}
	return n
}

// symlinkIn returns the first component of repo-relative p (p itself
// included) that is a symlink, or "" when none is. A component that does
// not exist ends the walk: nothing below it can be a link. fs.Lstat is
// fs.Stat on an FS that cannot read links.
func symlinkIn(fsys fs.FS, p string) (string, error) {
	segs := strings.Split(path.Clean(p), "/")
	for i := range segs {
		at := strings.Join(segs[:i+1], "/")
		if at == "." {
			continue
		}
		info, err := fs.Lstat(fsys, at)
		if errors.Is(err, fs.ErrNotExist) {
			return "", nil
		}
		if err != nil {
			return "", err
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return at, nil
		}
	}
	return "", nil
}

// linkProblem is the schema-invalid diagnostic for a Gantry path through
// symlink link, or for the error looking for one, reported at file.
func linkProblem(file, link string, err error) diag.Diagnostic {
	if err != nil {
		return problem(schema.RuleID, file, "", 0, "gantry project cannot be read: %v", err)
	}
	return problem(schema.RuleID, file, "", 0, "%s is a symlink, which is not followed", link)
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

var driveLetter = regexp.MustCompile(`^[A-Za-z]:`)

// contentRoot reads gantry.yaml at file and returns its content root as a
// repo-relative path. Like Gantry, it refuses a content root outside the
// Gantry project (the directory of gantry.yaml), which also keeps it in the
// repository.
func contentRoot(file string, data []byte) (string, *diag.Diagnostic) {
	root, bad := schema.DecodeYAML(data)
	if bad != nil {
		bad.File = file
		return "", bad
	}
	if len(root.Content) == 0 {
		return path.Join(path.Dir(file), defaultContent), nil
	}
	if n := findAnchor(&root); n != nil {
		d := problem(schema.RuleID, file, "", n.Line, "YAML anchors, aliases and merge keys are not allowed in gantry.yaml")
		return "", &d
	}
	doc := root.Content[0]
	if doc.Kind != yaml.MappingNode {
		d := problem(schema.RuleID, file, "", doc.Line, "gantry.yaml must be a mapping")
		return "", &d
	}
	content := defaultContent
	if n := field(doc, "content"); n != nil {
		if !isString(n) {
			d := problem(schema.RuleID, file, "content", n.Line, "content must be a string")
			return "", &d
		}
		clean := path.Clean(n.Value)
		if n.Value == "" || path.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, "../") ||
			strings.Contains(n.Value, `\`) || driveLetter.MatchString(n.Value) {
			d := problem(schema.RuleID, file, "content", n.Line,
				"content %s must be a slash path under the Gantry project root (%s)", n.Value, cmpOr(path.Dir(file), "."))
			return "", &d
		}
		content = clean
	}
	return path.Join(path.Dir(file), content), nil
}

// parseRuling reads one ruling record's front matter. id is the record's
// file name without .md, which its id field must match.
func parseRuling(file, id string, data []byte) (ruling, *diag.Diagnostic) {
	fail := func(line int, format string, a ...any) (ruling, *diag.Diagnostic) {
		d := problem(RulingRule, file, "", line, "ruling "+format, a...)
		return ruling{}, &d
	}
	data = bytes.TrimPrefix(data, []byte("\xEF\xBB\xBF"))
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	if strings.TrimRight(lines[0], " \t") != "---" {
		// The likeliest such file is a README: say why it is read at all.
		return fail(1, "front matter does not start with --- on the first line; every .md file in rulings/ is a ruling record")
	}
	end := slices.IndexFunc(lines[1:], func(l string) bool { return strings.TrimRight(l, " \t") == "---" })
	if end < 0 {
		return fail(1, "front matter has no closing ---")
	}
	end++ // index into lines
	// The fence is line 1, so a front matter line n is file line n+1.
	root, bad := schema.DecodeYAML([]byte(strings.Join(lines[1:end], "\n")))
	if bad != nil {
		line := 1
		if bad.Line > 0 {
			line = bad.Line + 1
		}
		return fail(line, "front matter is not valid YAML: %s", bad.Message)
	}
	if len(root.Content) == 0 || root.Content[0].Kind != yaml.MappingNode {
		line := 1
		if len(root.Content) > 0 {
			line = root.Content[0].Line + 1
		}
		return fail(line, "front matter must be a mapping")
	}
	if n := findAnchor(&root); n != nil {
		return fail(n.Line+1, "front matter: YAML anchors, aliases and merge keys are not allowed")
	}
	if k := findDuplicateKey(&root); k != nil {
		return fail(k.Line+1, "front matter has a duplicate key %q", k.Value)
	}
	doc := root.Content[0]
	str := func(key string) (*yaml.Node, *diag.Diagnostic) {
		n := field(doc, key)
		if n != nil && !isString(n) {
			_, d := fail(n.Line+1, "%s must be a string", key)
			return nil, d
		}
		return n, nil
	}
	idNode, d := str("id")
	if d != nil {
		return ruling{}, d
	}
	if idNode == nil {
		return fail(1, "id is required")
	}
	if idNode.Value != id {
		return fail(idNode.Line+1, "id %q does not match the file name (%s)", idNode.Value, id)
	}
	statusNode, d := str("status")
	if d != nil {
		return ruling{}, d
	}
	if statusNode == nil {
		return fail(1, "status is required")
	}
	if !slices.Contains(Statuses, statusNode.Value) {
		return fail(statusNode.Line+1, "status %q is not one of %s", statusNode.Value, strings.Join(Statuses, ", "))
	}
	r := ruling{status: statusNode.Value}
	// The noun is only shown: one that is not a string is Gantry's to report.
	if n := field(doc, "noun"); n != nil && isString(n) {
		r.noun = n.Value
	}
	// supersededBy with no value is null: unset, not a non-string.
	var byNode *yaml.Node
	if n := field(doc, "supersededBy"); n == nil || n.ShortTag() != "!!null" {
		if byNode, d = str("supersededBy"); d != nil {
			return ruling{}, d
		}
	}
	if byNode != nil {
		r.supersededBy = byNode.Value
	}
	return r, nil
}

func field(n *yaml.Node, name string) *yaml.Node {
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == name {
			return n.Content[i+1]
		}
	}
	return nil
}

// isString is a plain YAML string scalar, not a number, timestamp or null.
func isString(n *yaml.Node) bool { return n.Kind == yaml.ScalarNode && n.ShortTag() == "!!str" }

// findAnchor returns the first anchor, alias or merge key under n, in
// document order: Gantry forbids all three so a record reads the same to
// every parser.
func findAnchor(n *yaml.Node) *yaml.Node {
	if n.Kind == yaml.AliasNode || n.Anchor != "" || (n.Kind == yaml.ScalarNode && n.ShortTag() == "!!merge") {
		return n
	}
	for _, c := range n.Content {
		if a := findAnchor(c); a != nil {
			return a
		}
	}
	return nil
}

// findDuplicateKey returns the second occurrence of the first key repeated
// in a mapping under n, in document order.
func findDuplicateKey(n *yaml.Node) *yaml.Node {
	if n.Kind == yaml.MappingNode {
		seen := map[string]bool{}
		for i := 0; i+1 < len(n.Content); i += 2 {
			k := n.Content[i]
			if seen[k.Value] {
				return k
			}
			seen[k.Value] = true
		}
	}
	for _, c := range n.Content {
		if d := findDuplicateKey(c); d != nil {
			return d
		}
	}
	return nil
}

// RulingsDir is the directory of ruling records of the Gantry project whose
// gantry.yaml, at file, holds data; ok is false when gantry.yaml does not
// give one (Resolve then reports why). A host that reads only what the
// project needs (the PWA's) lists this directory.
func RulingsDir(file string, data []byte) (dir string, ok bool) {
	content, bad := contentRoot(file, data)
	if bad != nil {
		return "", false
	}
	return path.Join(content, "rulings"), true
}
