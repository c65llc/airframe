// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package lint

import (
	"fmt"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/importer"
	"github.com/c65llc/airframe/internal/project"
)

func ruleFigmaDrift(p *project.Project, c *Context) ([]diag.Diagnostic, diag.Tally) {
	const id = "figma-drift"
	tally := diag.Tally{Noun: "variable contexts"}
	if p.Config.Figma == nil {
		tally.NotApplicable = "no figma.snapshot configured"
		return nil, tally
	}
	snapshot := p.Config.Figma.Snapshot
	tally.Note = "snapshot " + snapshot
	failure := func(err error) ([]diag.Diagnostic, diag.Tally) {
		return []diag.Diagnostic{{Rule: id, File: snapshot, Message: fmt.Sprintf("Could not compare Figma snapshot %s: %v", snapshot, err)}}, tally
	}
	platform, err := importer.FigmaDriftPlatform(p.Config, p.Config.Figma.Platform)
	if err != nil {
		return failure(err)
	}
	report, err := importer.CompareFigmaSnapshot(p, platform, snapshot)
	if err != nil {
		return failure(err)
	}
	tally.Files, tally.Items = report.Files, report.Compared
	findings := make([]diag.Diagnostic, 0, len(report.Differences))
	for _, difference := range report.Differences {
		if token := p.Tokens.Tokens[difference.Token]; token != nil && c.exempt(id, token) {
			continue
		}
		findings = append(findings, diag.Diagnostic{Rule: id, File: difference.File, Path: difference.Context, Token: difference.Token,
			Message: fmt.Sprintf("Figma snapshot %s: %s (%s): %s. Review the design and token, then refresh the snapshot or import the intended change.", snapshot, difference.Token, difference.Context, difference.Detail)})
	}
	return findings, tally
}
