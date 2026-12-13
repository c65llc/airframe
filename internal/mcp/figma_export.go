// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"encoding/json"
	"slices"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/emit"
)

var figmaExportTool = tool{
	name: "airframe_figma_export", title: "Export native Figma variables",
	description: "Return native Figma variable mode files and IMPORT.md as text, with emitter diagnostics naming skipped tokens and their reasons. Select a configured Figma platform when more than one exists. Uses the default Figma projection if none is configured. Applies platform filters and options; writes no files and makes no network request. Review diagnostics and plan limits before importing the returned files into Figma.",
	input:       object(nil, map[string]any{"platform": str("Configured platform emitting figma; optional when at most one exists.")}),
	run:         figmaExport,
}

func figmaExport(s *server, raw json.RawMessage) (toolResult, error) {
	var args struct {
		Platform string `json:"platform"`
	}
	if err := decodeArgs(raw, &args); err != nil {
		return toolResult{}, err
	}
	dir, err := s.absDir()
	if err != nil {
		return toolResult{}, err
	}
	original, diagnostics, err := loadIn(s.fsys, dir)
	if err != nil {
		return toolResult{}, forMCP(err)
	}
	if hasErrors(diagnostics) {
		return toolResult{}, failf("project cannot be exported (%s); run airframe lint and fix the named findings, then retry", ruleList(diagnostics))
	}
	candidates := []config.Platform{}
	for _, platform := range original.Config.Platforms {
		if slices.Contains(platform.Emit, "figma") && (args.Platform == "" || args.Platform == platform.Name) {
			candidates = append(candidates, platform)
		}
	}
	if args.Platform != "" && len(candidates) == 0 {
		return toolResult{}, failf("platform %s does not emit figma; select a configured Figma platform, then retry", args.Platform)
	}
	if len(candidates) > 1 {
		return toolResult{}, failf("more than one platform emits figma; pass platform with the configured platform name, then retry")
	}
	if len(candidates) == 0 {
		candidates = append(candidates, config.Platform{Name: "figma", Emit: []string{"figma"}})
	}
	// The source may emit several formats. A private config selects only Figma,
	// preserving its filters/options without changing the loaded project.
	selected := candidates[0]
	selected.Emit = []string{"figma"}
	configuration := *original.Config
	configuration.Platforms = []config.Platform{selected}
	projection := *original
	projection.Config = &configuration
	files, findings := emit.Build(&projection, []string{"figma"})
	diagnostics = append(diagnostics, findings...)
	if hasErrors(diagnostics) {
		return toolResult{}, failf("Figma export failed (%s); run airframe build --platform figma and correct its findings, then retry", ruleList(diagnostics))
	}
	if diagnostics == nil {
		diagnostics = []diag.Diagnostic{}
	}
	diag.Sort(diagnostics)
	text := map[string]string{}
	for name, data := range files {
		text[name] = string(data)
	}
	return fencedJSON(encodeJSON(struct {
		Version     int               `json:"version"`
		Files       map[string]string `json:"files"`
		Diagnostics []diag.Diagnostic `json:"diagnostics"`
	}{1, text, diagnostics})), nil
}
