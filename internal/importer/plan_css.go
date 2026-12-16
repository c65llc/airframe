// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"fmt"
	"path"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/css"
	"github.com/c65llc/airframe/internal/diag"
)

// CSSTargets are the token files "import css" writes, under <content>/.
// One existing refuses the import unless --force.
var CSSTargets = []string{"tokens/primitive.tokens.json", "tokens/semantic.tokens.json"}

// CSSPlan is "import css" planned, as the CLI and the app both run it.
type CSSPlan struct {
	// Diagnostics are the parse and import findings, sorted, then the
	// equivalence check's in its own order (a capped list ends with its
	// "… and N more" line): the order the CLI prints them.
	Diagnostics []diag.Diagnostic
	// Summary is the CLI's last line: how many tokens, and whether the
	// generated CSS was proved equivalent to the stylesheets.
	Summary string
	// Failed is whether any diagnostic is an error; Files is then not to be written.
	Failed bool
	// Files are the token files to write, by slash path from the project root.
	Files map[string][]byte
}

// PlanCSS maps sheets (parsed, with parseDiags their parse findings) onto
// cfg's mode axes and proves the CSS Airframe would generate from the
// result equivalent to them. cfgData is airframe.yaml's bytes.
func PlanCSS(cfg *config.Config, cfgData []byte, sheets []*css.Sheet, parseDiags []diag.Diagnostic) CSSPlan {
	res := Import(cfg, sheets)
	ds := append(append([]diag.Diagnostic{}, parseDiags...), res.Diagnostics...)
	diag.Sort(ds)
	plan := CSSPlan{Files: res.Files}
	plan.Summary = fmt.Sprintf("imported %d tokens from %d declarations (%d non-custom ignored)", res.Tokens, res.Declarations, res.Ignored)
	plan.Failed = hasError(ds)
	if plan.Failed {
		plan.Summary += "; equivalence not checked (import errors)"
		plan.Diagnostics = ds
		return plan
	}
	chk := Check(cfg, cfgData, res.Files, sheets)
	plan.Diagnostics = append(ds, chk.Diagnostics...)
	plan.Failed = hasError(chk.Diagnostics)
	switch {
	case !plan.Failed:
		plan.Summary += fmt.Sprintf("; equivalent in %d environments across %d properties", chk.Environments, chk.Properties)
	case chk.Comparisons > 0:
		plan.Summary += fmt.Sprintf("; not equivalent: compared %d environments across %d properties", chk.Environments, chk.Properties)
	default:
		plan.Summary += "; equivalence not checked (check errors)"
	}
	return plan
}

// CSSLeftovers are the import's targets under content that exist (per
// exists), and of them the ones plan does not write: an earlier import's,
// which --force removes so the project is what the check proved.
func CSSLeftovers(content string, files map[string][]byte, exists func(name string) (bool, error)) (existing, stale []string, err error) {
	for _, t := range CSSTargets {
		name := path.Join(content, t)
		ok, err := exists(name)
		if err != nil {
			return nil, nil, err
		}
		if !ok {
			continue
		}
		existing = append(existing, name)
		if _, written := files[name]; !written {
			stale = append(stale, name)
		}
	}
	return existing, stale, nil
}
