// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/importer"
)

func runFigmaDiff(inv *invocation) int {
	if !inv.noArgs() {
		return ExitUsage
	}
	format := inv.value("format")
	if format == "" {
		format = "text"
	}
	if !slices.Contains(diffFormats, format) {
		return inv.usageError("unknown format %s; use %s", format, strings.Join(diffFormats, ", "))
	}
	if selected := inv.value("snapshot"); selected != "" {
		snapshot, err := config.FigmaSnapshotPath(selected)
		if err != nil {
			return inv.usageError("--snapshot needs a project-relative file or folder: %v", err)
		}
		inv.figmaSnapshot = snapshot
	}
	inv.offline = true
	_, p, diagnostics, err := inv.load()
	if err != nil {
		return inv.fail(err)
	}
	if p == nil || hasErrors(diagnostics) {
		diag.WriteText(inv.stderr, diagnostics, nil)
		return ExitUsage
	}
	snapshot, platformName := inv.figmaSnapshot, inv.value("platform")
	if p.Config.Figma != nil {
		if snapshot == "" {
			snapshot = p.Config.Figma.Snapshot
		}
		if platformName == "" {
			platformName = p.Config.Figma.Platform
		}
	}
	if snapshot == "" {
		return inv.usageError("set figma.snapshot in airframe.yaml or select a native file or folder with --snapshot")
	}
	platform, err := importer.FigmaDriftPlatform(p.Config, platformName)
	if err != nil {
		return inv.fail(err)
	}
	report, err := importer.CompareFigmaSnapshot(p, platform, snapshot)
	if err != nil {
		return inv.fail(err)
	}
	switch format {
	case "json":
		output := struct {
			Version int `json:"version"`
			importer.FigmaDriftReport
		}{1, report}
		encoder := json.NewEncoder(inv.stdout)
		encoder.SetIndent("", "  ")
		_ = encoder.Encode(output)
	case "md":
		// Quoted text keeps snapshot-controlled strings on a single line,
		// so a value or path cannot introduce a Markdown fence or HTML.
		_, _ = fmt.Fprintln(inv.stdout, "## Figma variable drift\n\n```text")
		writeFigmaDriftText(inv.stdout, report)
		_, _ = fmt.Fprintln(inv.stdout, "```")
	default:
		writeFigmaDriftText(inv.stdout, report)
	}
	if len(report.Differences) != 0 {
		return ExitFindings
	}
	return ExitOK
}

func writeFigmaDriftText(w io.Writer, report importer.FigmaDriftReport) {
	_, _ = fmt.Fprintf(w, "Figma snapshot %q: %d mode files, %d variable contexts, %d differences\n", report.Snapshot, report.Files, report.Compared, len(report.Differences))
	for _, difference := range report.Differences {
		_, _ = fmt.Fprintf(w, "%s %q (%q) in %q: %q\n", difference.Kind, difference.Token, difference.Context, difference.File, difference.Detail)
	}
}
