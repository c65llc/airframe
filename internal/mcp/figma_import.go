// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"maps"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/importer"
	"github.com/c65llc/airframe/internal/project"
)

// FigmaIdentityFile stores file-scoped native identities at the project root.
const FigmaIdentityFile = "figma.lock.json"

// FigmaImportOptions selects projection policy and explicit native mappings.
// Platform is a configured platform emitting figma. Empty selects the sole
// configured Figma platform, or a transient default if none exists. Values'
// identities must belong to one selected Figma file, established by the caller.
type FigmaImportOptions struct {
	Platform string
	Values   importer.FigmaValueOptions
	// FileKey enables identity-lock planning for the caller-established export
	// file. IdentityLock is its original bytes (nil means absent). With a key,
	// Values.Identities must be empty: the lock supplies the authoritative index.
	FileKey      string
	IdentityLock []byte
	// Styles carries observed style properties from an optional plugin pull.
	Styles *importer.FigmaStyleSnapshot
}

// FigmaImportPlan is a read-only canonical source proposal, generated outputs,
// lint and mapping evidence. Findings describe native metadata that canonical
// policy cannot represent. With FileKey it also plans observed identity changes
// in Edit.Sources, retaining original lock bytes in Edit.Current when present.
// Adapters must check source/input versions and file ownership before writes.
type FigmaImportPlan struct {
	// PlanVersion binds a reviewed preview; apply adapters must freshly replan.
	PlanVersion        string
	sealedVersion      string
	intentVersion      string
	FileKey            string
	Edit               *Plan
	Mappings           []importer.FigmaValueMapping
	Findings           []importer.FigmaMetadataFinding
	AdditionalFindings int
	Proof              *importer.FigmaValueProof
	StyleProof         *importer.FigmaStyleProof
}

// PlanFigmaImport composes bounded native reading, value and metadata planning,
// shared source editing, full build/lint and sealed equivalence proofs. Input
// paths are relative to native. Neither filesystem is written or mutated. Errors
// preserve the original cause and return no partial proposal. For example, pass
// os.DirFS(projectDir), os.DirFS(exportDir), FigmaImportOptions{} and ".".
// FileKey additionally plans observed identity bytes; file ownership and
// conflict-checked persistence remain separate adapter responsibilities.
func PlanFigmaImport(fsys, native fs.FS, options FigmaImportOptions, paths ...string) (*FigmaImportPlan, error) {
	mappingOptions, err := figmaImportIdentityOptions(options)
	if err != nil {
		return nil, err
	}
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
	values, err := importer.PlanFigmaValues(native, before, platform, mappingOptions, paths...)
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
	// Protect unchanged and proposed canonical files before generated writes.
	// macOS also aliases canonically equivalent Unicode spellings.
	protected := map[string]string{}
	for _, sources := range []map[string][]byte{combined.Current, combined.Sources} {
		for _, name := range slices.Sorted(maps.Keys(sources)) {
			protected[normalizeFigmaSourcePath(name)] = name
		}
	}
	for _, name := range slices.Sorted(maps.Keys(combined.Outputs)) {
		if source, exists := protected[normalizeFigmaSourcePath(name)]; exists {
			return nil, &importer.FigmaError{File: name, Problem: "generated output collides with canonical source " + source, NextStep: "choose a separate platform output path and preview again"}
		}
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
	styleProof, err := importer.CheckFigmaStyles(after, options.Styles)
	if err != nil {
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
	// Check every generated path, including unchanged outputs. Portable
	// projects must keep the identity file distinct on case-insensitive hosts.
	generated, findings := emit.Build(after, nil)
	if hasErrors(findings) {
		return nil, failf("cannot validate identity output paths (%s); correct the platform output settings and preview again", ruleList(findings))
	}
	for name := range generated {
		output := strings.ToLower(name)
		if output == FigmaIdentityFile || strings.HasPrefix(output, FigmaIdentityFile+"/") {
			return nil, &importer.FigmaError{File: FigmaIdentityFile, Problem: "a generated output uses the reserved identity file path", NextStep: "choose a different platform output path and preview again"}
		}
	}
	if options.FileKey != "" {
		lock, err := importer.PlanFigmaObservedIdentities(options.IdentityLock, options.FileKey, values)
		if err != nil {
			return nil, err
		}
		if options.IdentityLock != nil {
			combined.Current = maps.Clone(combined.Current)
			combined.Current[FigmaIdentityFile] = bytes.Clone(options.IdentityLock)
		}
		if !bytes.Equal(lock, options.IdentityLock) {
			combined.Sources[FigmaIdentityFile] = lock
		}
	}
	result := &FigmaImportPlan{FileKey: options.FileKey, Edit: combined, Mappings: values.Mappings, Findings: metadata.Findings, AdditionalFindings: metadata.AdditionalFindings, Proof: proof, StyleProof: styleProof}
	if err := sealFigmaImportVersion(result, values.InputVersion(), options, paths); err != nil {
		return nil, err
	}
	return result, nil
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

func figmaImportIdentityOptions(options FigmaImportOptions) (importer.FigmaValueOptions, error) {
	values := options.Values
	if options.FileKey == "" {
		if options.IdentityLock != nil {
			return values, &importer.FigmaError{File: FigmaIdentityFile, Problem: "identity lock bytes require a selected Figma file key", NextStep: "select the native export's Figma file key and preview again"}
		}
		return values, nil
	}
	if len(values.Identities) > 0 {
		return values, &importer.FigmaError{File: FigmaIdentityFile, Problem: "a separate identity index conflicts with selected-file lock provenance", NextStep: "supply identities through the selected file's lock and preview again"}
	}
	identities, err := importer.ReadFigmaIdentities(options.IdentityLock, options.FileKey)
	if err != nil {
		return values, err
	}
	values.Identities = identities
	return values, nil
}
