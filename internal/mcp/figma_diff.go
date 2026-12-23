// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"encoding/json"
	"errors"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/importer"
	"github.com/c65llc/airframe/internal/project"
)

var figmaDiffTool = tool{
	name: "airframe_figma_diff", title: "Compare a native Figma snapshot",
	description: "Compare native Figma mode files with the project's current Figma projection, reporting changed, missing and extra variables by context. Uses figma.snapshot and figma.platform unless explicitly overridden. Reads a project-relative file or folder and the offline design base; writes nothing and makes no network request. In the agent panel, configure the snapshot in airframe.yaml so its files are available.",
	input: object(nil, map[string]any{
		"snapshot": str("Native mode file or collection folder relative to the project root; defaults to figma.snapshot."),
		"platform": str("Configured Figma platform; defaults to figma.platform or the sole/default Figma projection."),
	}),
	run: figmaDiff,
}

func figmaDiff(s *server, raw json.RawMessage) (toolResult, error) {
	var args struct {
		Snapshot string `json:"snapshot"`
		Platform string `json:"platform"`
	}
	if err := decodeArgs(raw, &args); err != nil {
		return toolResult{}, err
	}
	if args.Snapshot != "" {
		clean, err := config.FigmaSnapshotPath(args.Snapshot)
		if err != nil {
			return toolResult{}, errors.Join(failf("snapshot must be a native file or folder under the project root; correct the snapshot and retry"), err)
		}
		args.Snapshot = clean
	}
	dir, err := s.absDir()
	if err != nil {
		return toolResult{}, err
	}
	base := s.opts.OfflineBase
	if base == nil {
		base = project.Vendored{}
	}
	p, diagnostics, err := project.LoadWithFigmaSnapshot(s.fsys, base, dir, args.Snapshot)
	if err != nil {
		return toolResult{}, errors.Join(failf("cannot read the project for Figma drift; check the project and snapshot paths, then retry"), err)
	}
	if p == nil || hasErrors(diagnostics) {
		return toolResult{}, failf("project cannot be compared (%s); run airframe_lint and correct its findings, then retry", ruleList(diagnostics))
	}
	if p.Config.Figma != nil {
		if args.Snapshot == "" {
			args.Snapshot = p.Config.Figma.Snapshot
		}
		if args.Platform == "" {
			args.Platform = p.Config.Figma.Platform
		}
	}
	if args.Snapshot == "" {
		return toolResult{}, failf("set figma.snapshot in airframe.yaml or pass a project-relative native snapshot, then retry")
	}
	platform, err := importer.FigmaDriftPlatform(p.Config, args.Platform)
	if err != nil {
		return toolResult{}, errors.Join(failf("cannot choose the Figma platform; select a configured platform that emits figma and retry"), err)
	}
	comparison, err := importer.CompareFigmaSnapshot(p, platform, args.Snapshot)
	if err != nil {
		return toolResult{}, errors.Join(failf("cannot compare the Figma snapshot; check that the selected native mode files are present, valid and mapped, then retry"), err)
	}
	return fencedJSON(encodeJSON(struct {
		Version int `json:"version"`
		importer.FigmaDriftReport
	}{1, comparison})), nil
}
