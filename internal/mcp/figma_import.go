// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"encoding/json"
	"io/fs"
	"maps"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/importer"
	"github.com/c65llc/airframe/internal/project"
	"golang.org/x/text/unicode/norm"
)

// FigmaImportOptions selects projection policy and explicit native mappings.
// Platform is a configured platform emitting figma. Empty selects the sole
// configured Figma platform, or a transient default if none exists. Values'
// identities must belong to one selected Figma file, established by the caller.
type FigmaImportOptions struct {
	Platform string
	Values   importer.FigmaValueOptions
}

// FigmaImportPlan is a read-only canonical source proposal, generated outputs,
// lint and mapping evidence. Findings describe native metadata that canonical
// policy cannot represent. It carries no identity-lock changes or authorization
// to write; adapters must check source/input versions and ownership separately.
type FigmaImportPlan struct {
	Edit               *Plan
	Mappings           []importer.FigmaValueMapping
	Findings           []importer.FigmaMetadataFinding
	AdditionalFindings int
	Proof              *importer.FigmaValueProof
}

// PlanFigmaImport composes bounded native reading, value and metadata planning,
// shared source editing, full build/lint and sealed equivalence proofs. Input
// paths are relative to native. Neither filesystem is written or mutated. Errors
// preserve the original cause and return no partial proposal. For example, pass
// os.DirFS(projectDir), os.DirFS(exportDir), FigmaImportOptions{} and ".".
// Identity persistence and conflict-checked writes are separate adapter steps.
func PlanFigmaImport(fsys, native fs.FS, options FigmaImportOptions, paths ...string) (*FigmaImportPlan, error) {
	before, ds, err := loadIn(fsys, "")
	if err != nil {
		return nil, err
	}
	if hasErrors(ds) {
		return nil, failf("the original project has errors (%s); run lint and correct them before importing", ruleList(ds))
	}
	platform, err := figmaImportPlatform(before, options.Platform)
	if err != nil {
		return nil, err
	}
	values, err := importer.PlanFigmaValues(native, before, platform, options.Values, paths...)
	if err != nil {
		return nil, err
	}
	provisional, err := figmaImportEdits(fsys, before, values.Edits)
	if err != nil {
		return nil, err
	}
	proposed, err := figmaImportProject(fsys, provisional)
	if err != nil {
		return nil, err
	}
	metadata, err := importer.PlanFigmaMetadata(before, proposed, platform, values)
	if err != nil {
		return nil, err
	}
	combined, err := figmaImportEdits(fsys, before, metadata.Edits)
	if err != nil {
		return nil, err
	}
	after, err := figmaImportProject(fsys, combined)
	if err != nil {
		return nil, err
	}
	proof, err := importer.CheckFigmaValues(before, after, platform, values)
	if err != nil {
		return nil, err
	}
	if err := importer.CheckFigmaMetadata(after, metadata); err != nil {
		return nil, err
	}
	var report struct {
		Errors []diag.Diagnostic `json:"errors"`
	}
	if err := json.Unmarshal(combined.Lint, &report); err != nil {
		return nil, &importer.FigmaError{Problem: "cannot read the final lint report; retry the import preview", Cause: err}
	}
	if len(report.Errors) > 0 {
		return nil, failf("the proposed import has lint errors (%s); correct the source or mapping choices and preview again", ruleList(report.Errors))
	}
	// Protect unchanged and proposed canonical files before generated writes.
	// macOS also aliases canonically equivalent Unicode spellings.
	protected := map[string]string{}
	for _, sources := range []map[string][]byte{combined.Current, combined.Sources} {
		for _, name := range slices.Sorted(maps.Keys(sources)) {
			protected[norm.NFD.String(strings.ToLower(name))] = name
		}
	}
	for _, name := range slices.Sorted(maps.Keys(combined.Outputs)) {
		if source, exists := protected[norm.NFD.String(strings.ToLower(name))]; exists {
			return nil, &importer.FigmaError{File: name, Problem: "generated output collides with canonical source " + source, NextStep: "choose a separate platform output path and preview again"}
		}
	}
	return &FigmaImportPlan{Edit: combined, Mappings: values.Mappings, Findings: metadata.Findings, AdditionalFindings: metadata.AdditionalFindings, Proof: proof}, nil
}

func figmaImportPlatform(p *project.Project, name string) (config.Platform, error) {
	var candidates []config.Platform
	for _, platform := range p.Config.Platforms {
		if name != "" && platform.Name == name {
			if !slices.Contains(platform.Emit, "figma") {
				return config.Platform{}, failf("platform %s does not emit Figma; select a configured Figma platform", name)
			}
			return platform, nil
		}
		if slices.Contains(platform.Emit, "figma") {
			candidates = append(candidates, platform)
		}
	}
	if name != "" {
		return config.Platform{}, failf("platform %s does not exist; select a configured Figma platform", name)
	}
	if len(candidates) > 1 {
		return config.Platform{}, failf("several platforms emit Figma; select one by name and preview again")
	}
	if len(candidates) == 1 {
		return candidates[0], nil
	}
	return config.Platform{Name: "figma"}, nil
}

func figmaImportEdits(fsys fs.FS, before *project.Project, edits []importer.FigmaValueEdit) (*Plan, error) {
	var result *Plan
	var err error
	if len(edits) == 0 {
		result, err = plan(fsys, "", before, nil, nil, func(*project.Project) string { return "" }, true)
	} else {
		requests := make([]TokenSetArgs, 0, len(edits))
		for _, edit := range edits {
			requests = append(requests, TokenSetArgs{Name: edit.Name, File: edit.File, Create: edit.Create, Set: edit.Set})
		}
		result, err = PlanTokenBatch(fsys, requests)
	}
	if err != nil {
		return nil, err
	}
	if result.Refused != "" {
		return nil, failf("%s", result.Refused)
	}
	return result, nil
}

func figmaImportProject(fsys fs.FS, proposal *Plan) (*project.Project, error) {
	sources := project.MemFS{}
	for name, data := range proposal.Sources {
		sources[name] = string(data)
	}
	p, ds, err := loadIn(overlay{base: fsys, files: sources}, "")
	if err != nil {
		return nil, err
	}
	if hasErrors(ds) {
		return nil, failf("the proposed source cannot load (%s); correct the mappings and preview again", ruleList(ds))
	}
	return p, nil
}
