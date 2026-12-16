// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package wasmbridge

import (
	"encoding/json"
	"errors"
	"fmt"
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
// is only how findings cite them) and files is the project. order is the
// sheets' names in the order they were picked, which matters because a
// later sheet's declaration wins, as with the paths `airframe import css`
// takes; it must name every sheet once. Without it the sheets go in name
// order.
func runImportCSS(files, sheets Files, order []string) (any, error) {
	if len(sheets) == 0 {
		return nil, errors.New("choose one or more stylesheets to import")
	}
	names, err := sheetOrder(sheets, order)
	if err != nil {
		return nil, err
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
	for _, name := range names {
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

// sheetOrder is the order the sheets are parsed in: order when it names
// each sheet exactly once, else name order when order is empty.
func sheetOrder(sheets Files, order []string) ([]string, error) {
	if len(order) == 0 {
		return slices.Sorted(maps.Keys(sheets)), nil
	}
	seen := make(map[string]bool, len(order))
	for _, name := range order {
		if _, ok := sheets[name]; !ok {
			return nil, fmt.Errorf("the stylesheet order names %s, which is not among the stylesheets; choose the stylesheets again", name)
		}
		if seen[name] {
			return nil, fmt.Errorf("the stylesheet order names %s twice; choose the stylesheets again", name)
		}
		seen[name] = true
	}
	if len(order) != len(sheets) {
		return nil, errors.New("the stylesheet order leaves out some of the stylesheets; choose the stylesheets again")
	}
	return order, nil
}
