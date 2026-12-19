// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Package wasmbridge is the JSON boundary between the core and JavaScript,
// ported from Starboard's. cmd/airframe-wasm exposes each of Names as
// globalThis.__airframe[name], a function from one JSON string to one JSON
// string, and calls Call; all the decoding, dispatch and error handling
// lives here, where the normal test run measures it.
//
// The argument is a JSON object holding the named arguments. Every
// function but diff takes the project as {"files": {path: content}}, paths
// from the project root, and loads it with project.LoadWith over a MemFS, as
// the CLI loads a directory, through baseSource, which reads a base from
// the app's vendored copy (.airframe/base/<name>/, in files like the rest). Unknown fields are refused, so a misspelt
// argument fails loudly instead of being ignored. The result is
// {"ok":true,"value":…} or {"ok":false,"error":"…"}. Call never panics.
//
// The values are the documents the CLI prints with --json and the MCP
// server returns, built by the same code (internal/report, internal/mcp,
// lint, find, tokendiff, specimen). values has no CLI command: it is show
// and canRead for every token at once, in the contexts asked for, which the
// app's token table needs in one call. refs, complete and literals have
// none either: they are the VS Code extension's questions about one
// consumer file (editor.go). gamut has none: it is the colour picker's
// question, what each platform writes for one colour (gamut.go). triggers
// has none: it is where each adapter's references open, which the
// extension builds completion from, and needs no project (editor.go). The
// bridge never writes: tokenSet and componentSet return the files an edit
// would write, for the app to write.
package wasmbridge

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/format"
	"github.com/c65llc/airframe/internal/lint"
	"github.com/c65llc/airframe/internal/mcp"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/report"
	"github.com/c65llc/airframe/internal/scaffold"
	"github.com/c65llc/airframe/internal/specimen"
	"github.com/c65llc/airframe/internal/tokendiff"
	"github.com/c65llc/airframe/internal/treatment"
	"github.com/c65llc/airframe/internal/widget"
)

// baseSource is the bridge's project.BaseSource. The WASM core has no git,
// so a base is read from the app's vendored copy, which airframe extends
// vendor writes and the loader checks against airframe.lock.json; a
// project with no copy reports extends-unsupported and does not load. It
// is never project.DefaultBase, which a host could replace.
var baseSource project.BaseSource = project.Vendored{}

// Names are the functions the bridge exposes.
var Names = []string{"lint", "format", "build", "show", "find", "usages", "canRead", "matrix", "contrastRules", "contrastRuleSet", "components", "diff", "specimen", "tokenSet", "componentSet", "axisSet", "scope", "values", "refs", "complete", "literals", "gamut", "triggers", "agentTools", "agentCall", "exportFigma", "exportSpecimen", "declareWidget", "retireTreatment", "importCSS", "extract", "init", "rename"}

// Files is a project as the bridge takes it: each file's content by its
// slash path from the project root.
type Files map[string]string

// fs is f as a MemFS, refusing a path that is not one from the root
// (absolute, with .. or empty), which the loader could never reach. arg
// names the argument for the error.
func (f Files) fs(arg string) (project.MemFS, error) {
	for _, name := range slices.Sorted(maps.Keys(f)) {
		if !fs.ValidPath(name) || name == "." {
			return nil, fmt.Errorf("%s: %q is not a path from the project root", arg, name)
		}
	}
	return project.MemFS(f), nil
}

// project is f as a MemFS for a function that needs a configured project.
func (f Files) project() (project.MemFS, error) {
	m, err := f.fs("files")
	if err != nil {
		return nil, err
	}
	if _, ok := m[config.File]; !ok {
		return nil, fmt.Errorf("no %s in files: open the project's root, the folder that holds it", config.File)
	}
	return m, nil
}

// load is the project in f, refusing one that did not load at all.
func (f Files) load() (*project.Project, []diag.Diagnostic, error) {
	m, err := f.project()
	if err != nil {
		return nil, nil, err
	}
	p, ds, err := project.LoadWith(m, baseSource, "")
	if err != nil {
		return nil, nil, err
	}
	if p == nil {
		return nil, nil, errors.New("the project does not load; run lint for details")
	}
	return p, ds, nil
}

// lintReport is ds as lint --json prints them.
func lintReport(ds []diag.Diagnostic) json.RawMessage {
	var b bytes.Buffer
	_ = diag.WriteJSON(&b, ds) // a bytes.Buffer never fails a write
	return b.Bytes()
}

func hasErrors(ds []diag.Diagnostic) bool {
	return slices.ContainsFunc(ds, func(d diag.Diagnostic) bool { return d.Severity == diag.Error })
}

// lf is b with CRLF line endings made LF, as build and fmt compare files.
func lf(b []byte) []byte { return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")) }

// stringsOf is m with each value as a string.
func stringsOf(m map[string][]byte) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = string(v)
	}
	return out
}

// funcs maps each of Names to its decoder and core call.
var funcs = map[string]func(arg []byte) (any, error){
	"lint": func(arg []byte) (any, error) {
		var a struct {
			Files  Files `json:"files"`
			Strict bool  `json:"strict"`
		}
		if err := decode(arg, &a); err != nil {
			return nil, err
		}
		m, err := a.Files.fs("files")
		if err != nil {
			return nil, err
		}
		// As lint --json: a project that did not load reports why.
		p, ds, err := project.LoadWith(m, baseSource, "")
		if err != nil {
			return nil, err
		}
		res := report.Lint(p, ds, lint.Options{Strict: a.Strict})
		if res.Err != nil {
			return nil, res.Err
		}
		return lintReport(res.Diagnostics), nil
	},
	"format": filesOnly(runFormat),
	"build":  filesOnly(runBuild),
	"show": func(arg []byte) (any, error) {
		var a struct {
			Files Files `json:"files"`
			mcp.ShowArgs
		}
		return withProject(arg, &a, &a.Files, func(m fs.FS) (any, error) { return mcp.Show(m, a.ShowArgs) })
	},
	"find": func(arg []byte) (any, error) {
		var a struct {
			Files Files `json:"files"`
			mcp.FindArgs
		}
		return withProject(arg, &a, &a.Files, func(m fs.FS) (any, error) { return mcp.Find(m, a.FindArgs) })
	},
	"usages": func(arg []byte) (any, error) {
		var a struct {
			Files Files `json:"files"`
			mcp.UsagesArgs
		}
		return withProject(arg, &a, &a.Files, func(m fs.FS) (any, error) { return mcp.Usages(m, a.UsagesArgs) })
	},
	"canRead": func(arg []byte) (any, error) {
		var a struct {
			Files Files `json:"files"`
			mcp.CanReadArgs
		}
		return withProject(arg, &a, &a.Files, func(m fs.FS) (any, error) { return mcp.CanRead(m, a.CanReadArgs) })
	},
	"matrix": func(arg []byte) (any, error) {
		var a struct {
			Files   Files `json:"files"`
			Repairs bool  `json:"repairs"`
		}
		if err := decode(arg, &a); err != nil {
			return nil, err
		}
		p, _, err := a.Files.load()
		if err != nil {
			return nil, err
		}
		if a.Repairs {
			return lint.MatrixWithRepairs(p), nil
		}
		return lint.Matrix(p), nil
	},
	"components": filesOnly(func(f Files) (any, error) {
		p, _, err := f.load()
		if err != nil {
			return nil, err
		}
		cs, err := report.Components(p)
		if err != nil {
			return nil, err
		}
		// The configured platforms come with them, so a coverage table has
		// a column for a platform no component implements or reads on.
		platforms := []string{}
		for _, pl := range p.Config.Platforms {
			platforms = append(platforms, pl.Name)
		}
		return struct {
			Platforms  []string           `json:"platforms"`
			Components []report.Component `json:"components"`
		}{platforms, cs}, nil
	}),
	"diff": func(arg []byte) (any, error) {
		var a struct {
			Base             Files `json:"base"`
			Head             Files `json:"head"`
			AliasPropagation bool  `json:"aliasPropagation"`
		}
		if err := decode(arg, &a); err != nil {
			return nil, err
		}
		return runDiff(a.Base, a.Head, a.AliasPropagation)
	},
	"specimen": func(arg []byte) (any, error) {
		var a struct {
			Files Files `json:"files"`
			mcp.SpecimenArgs
		}
		return withProject(arg, &a, &a.Files, func(m fs.FS) (any, error) { return mcp.Specimen(m, a.SpecimenArgs) })
	},
	"contrastRules": func(arg []byte) (any, error) {
		var a struct {
			Files Files `json:"files"`
		}
		return withProject(arg, &a, &a.Files, func(m fs.FS) (any, error) { return mcp.ContrastRules(m) })
	},
	"contrastRuleSet": func(arg []byte) (any, error) {
		var a struct {
			Files Files `json:"files"`
			mcp.ContrastRuleSetArgs
		}
		return withProject(arg, &a, &a.Files, func(m fs.FS) (any, error) {
			pl, err := mcp.PlanContrastRuleSet(m, a.ContrastRuleSetArgs)
			return edited(m, pl, err)
		})
	},
	"tokenSet": func(arg []byte) (any, error) {
		var a struct {
			Files Files `json:"files"`
			mcp.TokenSetArgs
		}
		return withProject(arg, &a, &a.Files, func(m fs.FS) (any, error) {
			pl, err := mcp.PlanTokenSet(m, a.TokenSetArgs)
			return edited(m, pl, err)
		})
	},
	"scope":          filesOnly(func(f Files) (any, error) { return scope(f) }),
	"exportFigma":    filesOnly(runExportFigma),
	"exportSpecimen": filesOnly(runExportSpecimen),
	"importCSS": func(arg []byte) (any, error) {
		var a struct {
			Files  Files    `json:"files"`
			Sheets Files    `json:"sheets"`
			Order  []string `json:"order"`
		}
		if err := decode(arg, &a); err != nil {
			return nil, err
		}
		return runImportCSS(a.Files, a.Sheets, a.Order)
	},
	// init is `airframe init --profile`'s files, for the app's New Project.
	"init": func(arg []byte) (any, error) {
		var a struct {
			Profile string `json:"profile"`
		}
		if err := decode(arg, &a); err != nil {
			return nil, err
		}
		files, err := scaffold.Init(a.Profile)
		if err != nil {
			return nil, err
		}
		return stringsOf(files), nil
	},
	"declareWidget": func(arg []byte) (any, error) {
		var a struct {
			Files     Files  `json:"files"`
			Starboard Files  `json:"starboard"`
			ID        string `json:"id"`
		}
		if err := decode(arg, &a); err != nil {
			return nil, err
		}
		return runDeclareWidget(a.Files, a.Starboard, a.ID)
	},
	"retireTreatment": func(arg []byte) (any, error) {
		var a struct {
			Files Files `json:"files"`
			treatment.Request
		}
		if err := decode(arg, &a); err != nil {
			return nil, err
		}
		return runRetireTreatment(a.Files, a.Request)
	},
	"extract": func(arg []byte) (any, error) {
		var a struct {
			Files Files  `json:"files"`
			Board string `json:"board"`
		}
		if err := decode(arg, &a); err != nil {
			return nil, err
		}
		return runExtract(a.Files, a.Board)
	},
	"rename": func(arg []byte) (any, error) {
		var a struct {
			Files Files  `json:"files"`
			Old   string `json:"old"`
			New   string `json:"new"`
			Path  string `json:"path"`
		}
		if err := decode(arg, &a); err != nil {
			return nil, err
		}
		return runRename(a.Files, a.Old, a.New, a.Path)
	},
	"gamut": gamut,
	// agentTools and agentCall are the app's agent chat panel's tools: the
	// MCP server's, run on the files the page holds (internal/mcp/agent.go).
	"agentTools": func(arg []byte) (any, error) {
		var a struct{}
		if err := decode(arg, &a); err != nil {
			return nil, err
		}
		return mcp.AgentTools(), nil
	},
	"agentCall": func(arg []byte) (any, error) {
		var a struct {
			Files Files           `json:"files"`
			Name  string          `json:"name"`
			Args  json.RawMessage `json:"args"`
		}
		if err := decode(arg, &a); err != nil {
			return nil, err
		}
		if _, err := a.Files.fs("files"); err != nil {
			return nil, err
		}
		return mcp.AgentCall(a.Files, a.Name, a.Args)
	},
	"triggers": func(arg []byte) (any, error) {
		var a struct{}
		if err := decode(arg, &a); err != nil {
			return nil, err
		}
		return triggers(), nil
	},
	"values": func(arg []byte) (any, error) {
		var a struct {
			Files       Files            `json:"files"`
			Contexts    []config.Context `json:"contexts"`
			File        *string          `json:"file"`
			UsageCounts bool             `json:"usageCounts"`
			Origins     bool             `json:"origins"`
		}
		if err := decode(arg, &a); err != nil {
			return nil, err
		}
		if a.File != nil {
			file, err := mcp.ProjectFile("file", *a.File)
			if err != nil {
				return nil, err
			}
			a.File = &file
		}
		p, _, err := a.Files.load()
		if err != nil {
			return nil, err
		}
		values, err := report.Values(p, a.Contexts, a.File, a.Origins)
		if err != nil {
			return nil, err
		}
		if a.UsageCounts {
			counts, scanErr := report.UsageCounts(p)
			if scanErr == nil {
				values.UsageCounts = &counts
			} else {
				values.UsageError = scanErr.Error()
			}
		}
		return values, nil
	},
	"refs": func(arg []byte) (any, error) {
		var a struct {
			Files Files  `json:"files"`
			File  string `json:"file"`
		}
		return withFile(arg, &a, &a.File, func() (any, error) { return refs(a.Files, a.File) })
	},
	"complete": func(arg []byte) (any, error) {
		var a struct {
			Files Files  `json:"files"`
			File  string `json:"file"`
		}
		return withFile(arg, &a, &a.File, func() (any, error) { return complete(a.Files, a.File) })
	},
	"literals": func(arg []byte) (any, error) {
		var a struct {
			Files Files  `json:"files"`
			File  string `json:"file"`
			Text  string `json:"text"`
		}
		return withFile(arg, &a, &a.File, func() (any, error) { return literals(a.Files, a.File, a.Text) })
	},
	"axisSet": func(arg []byte) (any, error) {
		var a struct {
			Files Files `json:"files"`
			mcp.AxisSetArgs
		}
		return withProject(arg, &a, &a.Files, func(m fs.FS) (any, error) { pl, err := mcp.PlanAxisSet(m, a.AxisSetArgs); return edited(m, pl, err) })
	},
	"componentSet": func(arg []byte) (any, error) {
		var a struct {
			Files Files `json:"files"`
			mcp.ComponentSetArgs
		}
		return withProject(arg, &a, &a.Files, func(m fs.FS) (any, error) {
			pl, err := mcp.PlanComponentSet(m, a.ComponentSetArgs)
			return edited(m, pl, err)
		})
	},
}

// filesOnly adapts a function whose only argument is the project.
func filesOnly(fn func(Files) (any, error)) func([]byte) (any, error) {
	return func(arg []byte) (any, error) {
		var a struct {
			Files Files `json:"files"`
		}
		if err := decode(arg, &a); err != nil {
			return nil, err
		}
		return fn(a.Files)
	}
}

// withFile decodes arg into a, checks its file argument *file (a path
// from the project root) and runs fn.
func withFile(arg []byte, a any, file *string, fn func() (any, error)) (any, error) {
	if err := decode(arg, a); err != nil {
		return nil, err
	}
	f, err := fileArg(*file)
	if err != nil {
		return nil, err
	}
	*file = f
	return fn()
}

// withProject decodes arg into a, whose project is *files, and runs fn on
// that project.
func withProject(arg []byte, a any, files *Files, fn func(fs.FS) (any, error)) (any, error) {
	if err := decode(arg, a); err != nil {
		return nil, err
	}
	m, err := files.project()
	if err != nil {
		return nil, err
	}
	return fn(m)
}

// runFormat is format: the files airframe fmt would rewrite, formatted.
// errors holds why a file could not be formatted, as fmt reports it and
// goes on; it is left out when there are none.
func runFormat(f Files) (any, error) {
	p, _, err := f.load()
	if err != nil {
		return nil, err
	}
	out := struct {
		Files  map[string]string `json:"files"`
		Errors map[string]string `json:"errors,omitempty"`
	}{Files: map[string]string{}}
	for _, name := range format.Paths(p) {
		src := p.Sources[name]
		got, err := format.File(name, src)
		if err != nil {
			if out.Errors == nil {
				out.Errors = map[string]string{}
			}
			out.Errors[name] = err.Error()
			continue
		}
		if !bytes.Equal(got, lf(src)) { // CRLF-only differences stay as they are
			out.Files[name] = string(got)
		}
	}
	return out, nil
}

// runBuild is build: the outputs airframe build would write (those that
// differ from the files, CRLF aside), and its diagnostics as a lint report,
// with a warning for each colorset no token makes any more. A project that
// does not load cleanly builds nothing, and its diagnostics say why.
func runBuild(f Files) (any, error) {
	m, err := f.fs("files")
	if err != nil {
		return nil, err
	}
	type result struct {
		Files       map[string]string `json:"files"`
		Diagnostics json.RawMessage   `json:"diagnostics"`
	}
	p, ds, err := project.LoadWith(m, baseSource, "")
	if err != nil {
		return nil, err
	}
	if p == nil || hasErrors(ds) {
		return result{Files: map[string]string{}, Diagnostics: lintReport(ds)}, nil
	}
	gen, bds := emit.Build(p, nil)
	files := map[string]string{}
	for name, data := range gen {
		if disk, ok := m[name]; ok && bytes.Equal(lf([]byte(disk)), data) {
			continue
		}
		files[name] = string(data)
	}
	stale, err := emit.StaleColorsets(m, gen)
	if err != nil {
		return nil, err
	}
	for _, name := range stale {
		bds = append(bds, diag.Diagnostic{
			Rule: "emitted-stale", Severity: diag.Warn, File: name,
			Message: lint.StaleColorsetMessage(name), Docs: diag.DocsURL("emitted-stale"),
		})
	}
	return result{Files: files, Diagnostics: lintReport(bds)}, nil
}

// runExportFigma is the folder Figma's variables import reads, built
// whether or not airframe.yaml asks for it (emit.ExportFigma): every file
// of it, changed or not, so the app can write or download it whole. A
// project that does not build gives no files and its findings.
func runExportFigma(f Files) (any, error) {
	m, err := f.fs("files")
	if err != nil {
		return nil, err
	}
	type result struct {
		Dir         string            `json:"dir"`
		Configured  bool              `json:"configured"`
		Files       map[string]string `json:"files"`
		Diagnostics json.RawMessage   `json:"diagnostics"`
	}
	p, ds, err := project.LoadWith(m, baseSource, "")
	if err != nil {
		return nil, err
	}
	if p == nil || hasErrors(ds) {
		return result{Files: map[string]string{}, Diagnostics: lintReport(ds)}, nil
	}
	x, bds := emit.ExportFigma(p)
	return result{Dir: x.Dir, Configured: x.Configured, Files: stringsOf(x.Files), Diagnostics: lintReport(bds)}, nil
}

// runExportSpecimen is `airframe specimen`'s sheets, every one, at
// <content>/generated/specimen/ where the CLI writes them: dir is that
// folder from the project root. A project that does not load cleanly
// gives no files, and its findings, as the CLI refuses it.
func runExportSpecimen(f Files) (any, error) {
	m, err := f.fs("files")
	if err != nil {
		return nil, err
	}
	type result struct {
		Dir         string            `json:"dir"`
		Files       map[string]string `json:"files"`
		Diagnostics json.RawMessage   `json:"diagnostics"`
	}
	p, ds, err := project.LoadWith(m, baseSource, "")
	if err != nil {
		return nil, err
	}
	if p == nil || hasErrors(ds) {
		return result{Files: map[string]string{}, Diagnostics: lintReport(ds)}, nil
	}
	sheets, err := specimen.Render(p)
	if err != nil {
		return nil, err
	}
	dir := path.Join(p.Config.Content, "generated", "specimen")
	files := make(map[string]string, len(sheets))
	for name, data := range sheets {
		files[path.Join(dir, name)] = string(data)
	}
	return result{Dir: dir, Files: files, Diagnostics: lintReport(ds)}, nil
}

// widgetRef is a Starboard widget as declareWidget lists it.
type widgetRef struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// mintedToken is one token a widget declaration writes: its name, the
// token it aliases and, for a component's token, the component.
type mintedToken struct {
	Name      string `json:"name"`
	Target    string `json:"target"`
	Component string `json:"component,omitempty"`
}

// declared is declareWidget's result. Needs, when set, is a file of the
// Starboard project to read and pass in starboard (starboard.yaml, then its
// screens.yaml); nothing else is set then. Widgets lists the widgets. With
// an id, File, Files, Minted and Diagnostics are widget.Plan's, and Refused
// says the files must not be written.
type declared struct {
	Needs       []string          `json:"needs,omitempty"`
	Widgets     []widgetRef       `json:"widgets"`
	File        string            `json:"file,omitempty"`
	Files       map[string]string `json:"files,omitempty"`
	Minted      []mintedToken     `json:"minted,omitempty"`
	Diagnostics json.RawMessage   `json:"diagnostics,omitempty"`
	Refused     bool              `json:"refused,omitempty"`
}

// runDeclareWidget is `airframe widget declare` on files, with the
// Starboard project in the same folder given as starboard, writing
// nothing. A Starboard file starboard lacks is asked for in Needs; the host
// that cannot read it has no Starboard project. Without id it lists the
// widgets; with one it plans the declaration. The CLI's refusals (no such
// widget, picks the design system lacks, a name clash, a component that
// cannot list a token, a project with errors) are errors.
func runDeclareWidget(files, starboard Files, id string) (any, error) {
	sb, err := starboard.fs("starboard")
	if err != nil {
		return nil, err
	}
	widgets, err := widget.ReadStarboard(sb)
	var missing *fs.PathError
	if errors.As(err, &missing) && errors.Is(err, fs.ErrNotExist) {
		return declared{Needs: []string{missing.Path}, Widgets: []widgetRef{}}, nil
	}
	if err != nil {
		return nil, err
	}
	out := declared{Widgets: []widgetRef{}}
	var w *widget.Widget
	for _, c := range widgets {
		out.Widgets = append(out.Widgets, widgetRef{ID: c.ID, Title: c.Title})
		if c.ID == id {
			w = c
		}
	}
	if id == "" {
		return out, nil
	}
	if w == nil {
		ids := make([]string, len(widgets))
		for i, c := range widgets {
			ids[i] = c.ID
		}
		if len(ids) == 0 {
			return nil, errors.New("the Starboard project defines no widgets")
		}
		return nil, fmt.Errorf("no widget %s; the Starboard project defines %s", id, strings.Join(ids, ", "))
	}
	m, err := files.fs("files")
	if err != nil {
		return nil, err
	}
	p, ds, err := project.LoadWith(m, baseSource, "")
	if err != nil {
		return nil, err
	}
	if p == nil || hasErrors(ds) {
		return nil, errors.New("the project has errors; fix what lint reports, then declare the widget")
	}
	d, err := widget.Plan(p, w)
	if err != nil {
		return nil, err
	}
	out.File, out.Files, out.Diagnostics, out.Refused = d.File, stringsOf(d.Files), lintReport(d.Diagnostics), d.Refused()
	for _, t := range d.Minted {
		out.Minted = append(out.Minted, mintedToken{Name: t.Name, Target: t.Target, Component: t.Component})
	}
	return out, nil
}

// runDiff is diff: how the tokens changed from base to head, as diff
// --format json prints it. Neither side is a git ref, so both are written
// as working trees. A side with no airframe.yaml is an empty token set, as
// a ref from before the project was adopted is; a side that does not load
// cleanly is refused.
func runDiff(base, head Files, aliasPropagation bool) (any, error) {
	projects := make([]*project.Project, 2)
	missing := 0
	for i, side := range []struct {
		name  string
		files Files
	}{{"base", base}, {"head", head}} {
		m, err := side.files.fs(side.name)
		if err != nil {
			return nil, err
		}
		if _, ok := m[config.File]; !ok {
			missing++
			continue
		}
		p, ds, err := project.LoadWith(m, baseSource, "")
		if err != nil {
			return nil, fmt.Errorf("%s: %w", side.name, err)
		}
		if p == nil || hasErrors(ds) {
			return nil, fmt.Errorf("the %s project does not load; lint reports why", side.name)
		}
		projects[i] = p
	}
	if missing == 2 {
		return nil, fmt.Errorf("neither side has %s: open the project's root", config.File)
	}
	diff := tokendiff.Compare(projects[0], projects[1])
	if aliasPropagation {
		diff = tokendiff.MarkAliasPropagation(diff, projects[0], projects[1])
	}
	var b bytes.Buffer
	_ = tokendiff.WriteJSON(&b, diff, tokendiff.Side{}, tokendiff.Side{}) // a bytes.Buffer never fails a write
	return json.RawMessage(b.Bytes()), nil
}

// edited is an edit's plan as tokenSet and componentSet return it: the
// sources it changes and the outputs build would regenerate, whole; the
// unified diff of each from what is there now (from /dev/null for a new
// file), as the MCP preview's diff format gives it; the lint report they
// would give, and how its findings differ from the project's now
// (lintDelta); and why it would be refused, if it would.
func edited(m fs.FS, pl *mcp.Plan, err error) (any, error) {
	if err != nil {
		return nil, err
	}
	written := map[string][]byte{}
	current := map[string][]byte{}
	for name, data := range pl.Sources {
		written[name] = data
		if old, ok := pl.Current[name]; ok {
			current[name] = old
		}
	}
	for name, data := range pl.Outputs {
		written[name] = data
		if old, err := fs.ReadFile(m, name); err == nil {
			current[name] = old
		}
	}
	changes, err := lintDelta(m, pl.Lint)
	if err != nil {
		return nil, err
	}
	return struct {
		Files     map[string]string `json:"files"`
		Generated map[string]string `json:"generated"`
		Diffs     map[string]string `json:"diffs"`
		Lint      json.RawMessage   `json:"lint"`
		LintDelta delta             `json:"lintDelta"`
		Refused   string            `json:"refused,omitempty"`
	}{stringsOf(pl.Sources), stringsOf(pl.Outputs), mcp.PreviewDiffs(current, written), pl.Lint, changes, pl.Refused}, nil
}

// delta is how an edit changes lint's findings: those it would add and
// those it would remove. A finding is the same finding when its rule,
// severity, file, path and message are; its line may move.
type delta struct {
	Added   []json.RawMessage `json:"added"`
	Removed []json.RawMessage `json:"removed"`
}

// lintDelta compares the project's lint report now with after, the one
// the edit would give. A refused edit that was not linted has no after,
// and so no delta.
func lintDelta(m fs.FS, after json.RawMessage) (delta, error) {
	out := delta{Added: []json.RawMessage{}, Removed: []json.RawMessage{}}
	if len(after) == 0 {
		return out, nil
	}
	p, ds, err := project.LoadWith(m, baseSource, "")
	if err != nil {
		return out, err
	}
	res := report.Lint(p, ds, lint.Options{})
	if res.Err != nil {
		return out, res.Err
	}
	type finding struct {
		Rule     string `json:"rule"`
		Severity string `json:"severity"`
		File     string `json:"file"`
		Path     string `json:"path"`
		Message  string `json:"message"`
	}
	findings := func(doc []byte) ([]json.RawMessage, []finding, error) {
		var r struct {
			Errors   []json.RawMessage `json:"errors"`
			Warnings []json.RawMessage `json:"warnings"`
		}
		if err := json.Unmarshal(doc, &r); err != nil {
			return nil, nil, err
		}
		raw := append(r.Errors, r.Warnings...)
		keys := make([]finding, len(raw))
		for i, d := range raw {
			if err := json.Unmarshal(d, &keys[i]); err != nil {
				return nil, nil, err
			}
		}
		return raw, keys, nil
	}
	beforeRaw, beforeKeys, err := findings(lintReport(res.Diagnostics))
	if err != nil {
		return out, err
	}
	afterRaw, afterKeys, err := findings(after)
	if err != nil {
		return out, err
	}
	for i, k := range afterKeys {
		if !slices.Contains(beforeKeys, k) {
			out.Added = append(out.Added, afterRaw[i])
		}
	}
	for i, k := range beforeKeys {
		if !slices.Contains(afterKeys, k) {
			out.Removed = append(out.Removed, beforeRaw[i])
		}
	}
	return out, nil
}

// errArgs marks an argument that is not the JSON object a function takes.
var errArgs = errors.New("invalid arguments")

// decode reads arg, one JSON object, into v, refusing unknown fields and
// trailing data.
func decode(arg []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(arg))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("%w: %w", errArgs, err)
	}
	// More reports false before a '}' or ']', so ask for the next token:
	// only the end of the input is no trailing data.
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return fmt.Errorf("%w: trailing data after the object", errArgs)
	}
	return nil
}

type success struct {
	OK    bool `json:"ok"`
	Value any  `json:"value"`
}

type failure struct {
	OK    bool   `json:"ok"`
	Error string `json:"error"`
}

// Call runs the bridge function fn on the JSON argument arg and returns
// the JSON envelope. A panic in the core comes back as an internal error.
func Call(fn, arg string) (out string) {
	defer func() {
		if r := recover(); r != nil {
			out = fail(fmt.Errorf("%s: internal error: %v", fn, r))
		}
	}()
	f, ok := funcs[fn]
	if !ok {
		return fail(fmt.Errorf("unknown function %q", fn))
	}
	v, err := f([]byte(arg))
	if err != nil {
		return fail(fmt.Errorf("%s: %w", fn, err))
	}
	b, err := json.Marshal(success{OK: true, Value: v})
	if err != nil {
		return fail(fmt.Errorf("%s: encoding the result: %w", fn, err))
	}
	return string(b)
}

// fail is the error envelope for err. Marshalling a string cannot fail.
func fail(err error) string {
	b, _ := json.Marshal(failure{Error: err.Error()})
	return string(b)
}
