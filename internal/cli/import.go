// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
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
	"github.com/c65llc/airframe/internal/css"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/importer"
)

// runImport is "import css <file>...": it maps the stylesheets onto the
// config's mode axes, proves the CSS Airframe would generate from the
// result equivalent to them, and writes the token files. The stylesheets
// are paths relative to the working directory, inside the project root.
func runImport(inv *invocation) int {
	if len(inv.args) > 0 && inv.args[0] == "figma" {
		return runImportFigma(inv)
	}
	if inv.value("mapping") != "" || inv.value("file-key") != "" || inv.value("plan-version") != "" || inv.value("platform") != "" || *inv.bools["json"] {
		return inv.usageError("--mapping, --file-key, --plan-version, --platform and --json apply only to import figma")
	}
	if len(inv.args) > 0 && (inv.args[0] == "tokens-studio" || inv.args[0] == "resolver") {
		return runTokenSetImport(inv)
	}
	if inv.value("base") != "" || inv.value("tier-map") != "" {
		return inv.usageError("--base applies to import tokens-studio; --tier-map applies to import tokens-studio or figma")
	}

	if len(inv.args) == 0 || inv.args[0] != "css" {
		return inv.usageError("import takes css, tokens-studio, resolver or figma and its export input")
	}
	names := inv.args[1:]
	if len(names) == 0 {
		return inv.usageError("import css takes one or more stylesheets")
	}
	dir, err := inv.rootDir()
	if err != nil {
		return inv.fail(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return inv.fail(err)
	}
	defer func() { _ = root.Close() }()

	cfgData, err := root.ReadFile(config.File)
	if errors.Is(err, fs.ErrNotExist) {
		writeDiags(inv.stdout, []diag.Diagnostic{{
			Rule: "config-missing", Severity: diag.Error, File: config.File,
			Message: "no airframe.yaml at the project root; import runs inside a project", Docs: diag.DocsURL("config-missing"),
		}})
		return ExitFindings
	}
	if err != nil {
		return inv.fail(err)
	}
	cfg, ds := config.Load(cfgData)
	if cfg == nil {
		diag.WriteText(inv.stdout, ds, nil)
		return ExitFindings
	}

	// Parse each stylesheet once: the sheets feed both the import and the
	// equivalence check.
	var sheets []*css.Sheet
	var importDiags []diag.Diagnostic
	for _, name := range names {
		rel, err := projectPath(dir, name)
		if err != nil {
			return inv.fail(err)
		}
		data, err := root.ReadFile(filepath.FromSlash(rel))
		if err != nil {
			return inv.fail(fmt.Errorf("read %s: %w", name, err))
		}
		sh, pds := css.Parse(rel, data)
		sheets = append(sheets, sh)
		importDiags = append(importDiags, pds...)
	}
	plan := importer.PlanCSS(cfg, cfgData, sheets, importDiags)
	writeDiags(inv.stdout, plan.Diagnostics)
	_, _ = fmt.Fprintln(inv.stdout, plan.Summary)
	if plan.Failed {
		return ExitFindings
	}

	outs := slices.Sorted(maps.Keys(plan.Files))
	// The existing-output check runs before --dry-run returns, so a dry
	// run predicts the refusal. Under --force, an existing target this run
	// does not produce (stale) is left over from an earlier import: it is
	// removed, so the project on disk is what the equivalence check proved.
	existing, stale, err := importer.CSSLeftovers(cfg.Content, plan.Files, func(name string) (bool, error) {
		_, err := root.Lstat(filepath.FromSlash(name))
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return err == nil, err
	})
	if err != nil {
		return inv.fail(err)
	}
	if len(existing) > 0 && !*inv.bools["force"] {
		_, _ = fmt.Fprintf(inv.stderr, "airframe import: already exist; use --force to overwrite: %s\n",
			strings.Join(existing, ", "))
		return ExitUsage
	}
	if *inv.bools["dry-run"] {
		for _, name := range outs {
			_, _ = fmt.Fprintln(inv.stdout, "would write", name)
		}
		for _, name := range stale {
			_, _ = fmt.Fprintln(inv.stdout, "would remove", name)
		}
		return ExitOK
	}
	for _, name := range outs {
		if err := writeFile(root, name, plan.Files[name]); err != nil {
			return inv.fail(err)
		}
		_, _ = fmt.Fprintln(inv.stdout, "wrote", name)
	}
	for _, name := range stale {
		err := root.Remove(filepath.FromSlash(name))
		switch {
		case err == nil:
			_, _ = fmt.Fprintln(inv.stdout, "removed", name)
		case !errors.Is(err, fs.ErrNotExist):
			return inv.fail(err)
		}
	}
	return ExitOK
}

// projectPath is name, a path relative to the working directory or
// absolute, as a slash path relative to the project root dir. A path
// outside the project is an error: the import reads only through the root.
func projectPath(dir, name string) (string, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	abs, err := filepath.Abs(name)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(absDir, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%s is outside the project root %s", name, dir)
	}
	return filepath.ToSlash(rel), nil
}

// writeDiags writes ds as text in the order given, one per line.
func writeDiags(w io.Writer, ds []diag.Diagnostic) {
	for _, d := range ds {
		diag.WriteText(w, []diag.Diagnostic{d}, nil)
	}
}
