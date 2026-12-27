// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/figmarest"
	"github.com/c65llc/airframe/internal/importer"
	"github.com/c65llc/airframe/internal/mcp"
	"github.com/c65llc/airframe/internal/ojson"
	"github.com/c65llc/airframe/internal/project"
)

func runImportFigma(inv *invocation) int {
	if len(inv.args) != 2 {
		return inv.usageError("import figma takes one native export directory or plugin snapshot JSON file")
	}
	if inv.value("base") != "" {
		return inv.usageError("--base applies only to import tokens-studio; select Figma mode mappings with --mapping")
	}
	if !*inv.bools["dry-run"] && inv.value("plan-version") == "" {
		return inv.usageError("import figma requires --plan-version V; first review import figma <export> --dry-run --json")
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
	native, fileKey, styles, closeSource, err := openFigmaImportSource(inv.args[1])
	if err != nil {
		return inv.fail(err)
	}
	defer closeSource()
	options := mcp.FigmaImportOptions{Platform: inv.value("platform"), FileKey: inv.value("file-key"), Styles: styles}
	if fileKey != "" {
		if options.FileKey != "" && options.FileKey != fileKey {
			return inv.usageError("--file-key differs from the plugin snapshot's file key; select the matching export")
		}
		options.FileKey = fileKey
	}
	if file := inv.value("mapping"); file != "" {
		options.Values, err = readFigmaCLIMapping(file)
		if err != nil {
			return inv.fail(err)
		}
	}
	if file := inv.value("tier-map"); file != "" {
		choices, err := readFigmaCLIMapping(file)
		if err != nil {
			return inv.fail(err)
		}
		if len(choices.Names) > 0 || len(choices.Modes) > 0 || len(choices.Types) > 0 {
			return inv.usageError("Figma --tier-map accepts a JSON object containing only tier choices; use --mapping for other choices")
		}
		if options.Values.Tiers == nil {
			options.Values.Tiers = map[importer.FigmaReference]string{}
		}
		for ref, tier := range choices.Tiers {
			if _, exists := options.Values.Tiers[ref]; exists {
				return inv.usageError("duplicate tier choice in --mapping and --tier-map for %q/%q", ref.Collection, ref.Name)
			}
			options.Values.Tiers[ref] = tier
		}
	}
	preview, err := mcp.PreviewFigmaImportRoot(root, native, options, ".")
	if err != nil {
		return inv.fail(err)
	}
	if *inv.bools["dry-run"] {
		if *inv.bools["json"] {
			return inv.figmaJSON(figmaPreviewReport(preview))
		}
		_, _ = fmt.Fprintln(inv.stdout, "plan version:", preview.PlanVersion)
		for _, name := range slices.Sorted(maps.Keys(preview.Edit.Sources)) {
			_, _ = fmt.Fprintln(inv.stdout, "would write", name)
		}
		for _, name := range slices.Sorted(maps.Keys(preview.Edit.Outputs)) {
			_, _ = fmt.Fprintln(inv.stdout, "would generate", name)
		}
		if preview.StyleProof != nil {
			_, _ = fmt.Fprintf(inv.stdout, "%d effect and %d text styles proved equivalent; %d canonical styles were unobserved\n", preview.StyleProof.Effects, preview.StyleProof.Text, preview.StyleProof.Unobserved)
		}
		_, _ = fmt.Fprintf(inv.stdout, "%d mappings; %d metadata findings (%d additional); review --json for mapping choices and proof\n", len(preview.Mappings), len(preview.Findings), preview.AdditionalFindings)
		return ExitOK
	}
	result, err := mcp.ApplyFigmaImportRoot(root, native, options, inv.value("plan-version"), *inv.bools["force"], ".")
	if err != nil {
		if result != nil {
			for _, name := range result.Written {
				_, _ = fmt.Fprintln(inv.stderr, "wrote before failure", name)
			}
		}
		return inv.fail(err)
	}
	report := struct {
		Written, Generated []string
		OutputError        string `json:",omitempty"`
	}{Written: result.Written, Generated: result.Generated}
	if result.OutputError != nil {
		report.OutputError = result.OutputError.Error()
	}
	if *inv.bools["json"] {
		if code := inv.figmaJSON(report); code != ExitOK {
			return code
		}
	} else {
		for _, name := range result.Written {
			_, _ = fmt.Fprintln(inv.stdout, "wrote", name)
		}
		for _, name := range result.Generated {
			_, _ = fmt.Fprintln(inv.stdout, "generated", name)
		}
	}
	if result.OutputError != nil {
		_, _ = fmt.Fprintln(inv.stderr, result.OutputError)
		return ExitFindings
	}
	return ExitOK
}

// The plugin supplies an observed file identity and the same mode files
// used by the existing reviewed import, without writing an intermediate
// export directory or contacting Figma.
func openFigmaImportSource(name string) (fs.FS, string, *importer.FigmaStyleSnapshot, func(), error) {
	info, err := os.Stat(name)
	if err != nil {
		return nil, "", nil, nil, fmt.Errorf("cannot open Figma import source; check its path: %w", err)
	}
	if info.IsDir() {
		native, err := os.OpenRoot(name)
		if err != nil {
			return nil, "", nil, nil, fmt.Errorf("cannot open native export directory: %w", err)
		}
		return native.FS(), "", nil, func() { _ = native.Close() }, nil
	}
	if !info.Mode().IsRegular() {
		return nil, "", nil, nil, fmt.Errorf("Figma plugin input must be a regular JSON file")
	}
	file, err := os.Open(name)
	if err != nil {
		return nil, "", nil, nil, fmt.Errorf("cannot open Figma plugin snapshot: %w", err)
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, figmarest.MaxPluginDocumentBytes+1))
	if err != nil {
		return nil, "", nil, nil, fmt.Errorf("read Figma plugin snapshot: %w", err)
	}
	document, err := figmarest.DecodePluginDocument(data)
	if err != nil {
		return nil, "", nil, nil, err
	}

	snapshot, err := document.Inventory.NativeSnapshot(nil)
	if err != nil {
		return nil, "", nil, nil, err
	}
	files := project.MemFS{}
	for name, data := range snapshot {
		files[name] = string(data)
	}
	return files, document.FileKey, &importer.FigmaStyleSnapshot{Effects: document.EffectStyles, Text: document.TextStyles}, func() {}, nil
}

func (inv *invocation) figmaJSON(value any) int {
	encoder := json.NewEncoder(inv.stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		return inv.fail(fmt.Errorf("cannot write the Figma report; check the output destination and retry: %w", err))
	}
	return ExitOK
}

// Mapping choices are arrays so collection and slash-group names remain distinct
// JSON strings, rather than lossy concatenated map keys.
func readFigmaCLIMapping(name string) (importer.FigmaValueOptions, error) {
	result := importer.FigmaValueOptions{}
	fail := func(problem string, cause error) (importer.FigmaValueOptions, error) {
		return result, &importer.FigmaError{File: name, Problem: problem, Cause: cause, NextStep: "correct the mapping JSON and preview the import again"}
	}
	file, err := os.Open(name)
	if err != nil {
		return fail("cannot open mapping file", err)
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, (1<<20)+1))
	if err != nil {
		return fail("cannot read mapping file", err)
	}
	if len(data) > 1<<20 {
		return fail("mapping file exceeds 1 MiB", nil)
	}
	parsed, err := ojson.Parse(data)
	if err != nil {
		return fail("invalid mapping JSON", err)
	}
	if parsed.Kind != ojson.Object {
		return fail("mapping must be a JSON object", nil)
	}
	type choice struct {
		Collection, Name string
		Value            *string
	}
	var document struct {
		Names, Modes, Tiers []choice
		Types               map[string]importer.FigmaTypeChoice
	}
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&document); err != nil {
		return fail("invalid mapping JSON", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return fail("mapping must contain exactly one JSON object", err)
	}
	result.Names = map[importer.FigmaReference]string{}
	result.Modes = map[importer.FigmaReference]config.ModeKey{}
	result.Tiers = map[importer.FigmaReference]string{}
	result.Types = document.Types
	fill := func(choices []choice, target map[importer.FigmaReference]string) error {
		for _, choice := range choices {
			ref := importer.FigmaReference{Collection: choice.Collection, Name: choice.Name}
			if _, exists := target[ref]; exists {
				return fmt.Errorf("duplicate choice for collection %q name %q", choice.Collection, choice.Name)
			}
			// An explicit empty mode key means base. An absent or null
			// value cannot carry that intent, and must not become base.
			if choice.Value == nil {
				return fmt.Errorf("choice for collection %q name %q: value must be an explicit JSON string", choice.Collection, choice.Name)
			}
			target[ref] = *choice.Value
		}
		return nil
	}
	if err := fill(document.Names, result.Names); err != nil {
		return fail("invalid name mapping", err)
	}
	if err := fill(document.Tiers, result.Tiers); err != nil {
		return fail("invalid tier mapping", err)
	}
	modes := map[importer.FigmaReference]string{}
	if err := fill(document.Modes, modes); err != nil {
		return fail("invalid mode mapping", err)
	}
	for ref, value := range modes {
		result.Modes[ref] = config.ModeKey(value)
	}
	return result, nil
}

// The CLI report exposes source text for review, rather than encoding byte maps
// as base64 or including every unchanged input source in the output.
func figmaPreviewReport(plan *mcp.FigmaImportPlan) any {
	sources := map[string]string{}
	for name, data := range plan.Edit.Sources {
		sources[name] = string(data)
	}
	return struct {
		PlanVersion        string
		FileKey            string
		Sources            map[string]string
		Outputs            []string
		Mappings           []importer.FigmaValueMapping
		Findings           []importer.FigmaMetadataFinding
		AdditionalFindings int
		Proof              *importer.FigmaValueProof
		StyleProof         *importer.FigmaStyleProof `json:",omitempty"`
		Lint               json.RawMessage
	}{plan.PlanVersion, plan.FileKey, sources, slices.Sorted(maps.Keys(plan.Edit.Outputs)), plan.Mappings, plan.Findings, plan.AdditionalFindings, plan.Proof, plan.StyleProof, plan.Edit.Lint}
}
