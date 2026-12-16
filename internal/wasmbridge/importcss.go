// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package wasmbridge

import (
	"encoding/json"
	"errors"
	"maps"
	"slices"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/css"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/importer"
)

// cssImported is importCSS's answer: `airframe import css` planned.
type cssImported struct {
	// Files are the token files to write; empty when the import failed.
	Files map[string]string `json:"files"`
	// Existing are the import's targets the project already has, which the
	// CLI overwrites only with --force; Stale are those of them the import
	// does not write, which --force removes.
	Existing    []string        `json:"existing"`
	Stale       []string        `json:"stale"`
	Summary     string          `json:"summary"`
	Failed      bool            `json:"failed"`
	Diagnostics json.RawMessage `json:"diagnostics"`
}

// runImportCSS is importCSS: sheets are the stylesheets by name (the name
// is only how findings cite them), in name order, as `airframe import css`
// takes them; files is the project.
func runImportCSS(files, sheets Files) (any, error) {
	if len(sheets) == 0 {
		return nil, errors.New("choose one or more stylesheets to import")
	}
	cfgText, ok := files[config.File]
	if !ok {
		return nil, errors.New("no airframe.yaml at the project root; import runs inside a project")
	}
	out := cssImported{Files: map[string]string{}, Existing: []string{}, Stale: []string{}}
	cfgData := []byte(cfgText)
	cfg, ds := config.Load(cfgData)
	if cfg == nil {
		out.Failed, out.Summary, out.Diagnostics = true, "airframe.yaml does not load; fix what lint reports, then import", lintReport(ds)
		return out, nil
	}
	var parsed []*css.Sheet
	var parseDiags []diag.Diagnostic
	for _, name := range slices.Sorted(maps.Keys(sheets)) {
		sh, pds := css.Parse(name, []byte(sheets[name]))
		parsed = append(parsed, sh)
		parseDiags = append(parseDiags, pds...)
	}
	plan := importer.PlanCSS(cfg, cfgData, parsed, parseDiags)
	out.Summary, out.Failed, out.Diagnostics = plan.Summary, plan.Failed, lintReport(plan.Diagnostics)
	if plan.Failed {
		return out, nil
	}
	existing, stale, _ := importer.CSSLeftovers(cfg.Content, plan.Files, func(name string) (bool, error) {
		_, there := files[name]
		return there, nil
	})
	out.Files = stringsOf(plan.Files)
	out.Existing = append(out.Existing, existing...)
	out.Stale = append(out.Stale, stale...)
	return out, nil
}
