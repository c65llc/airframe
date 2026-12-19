// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/emit"
)

// buildReport records the same actions and diagnostics the text build
// prints; it never reconstructs structured data by parsing progress text.
type buildReport struct {
	Projections *[]emit.FigmaProjection `json:"projections,omitempty"`
	Version     int                     `json:"version"`
	Check       bool                    `json:"check"`
	ExitCode    int                     `json:"exitCode"`
	Written     []string                `json:"written"`
	Removed     []string                `json:"removed"`
	Stale       []string                `json:"stale"`
	Errors      []diag.Diagnostic       `json:"errors"`
	Warnings    []diag.Diagnostic       `json:"warnings"`
	Failures    []string                `json:"failures"`
}

type buildOutput struct {
	inv         *invocation
	isJSON      bool
	report      buildReport
	diagnostics []diag.Diagnostic
}

func newBuildOutput(inv *invocation, check bool) *buildOutput {
	// init and extends also call build, without defining a json flag.
	isJSON := inv.isJSONBuild()
	return &buildOutput{inv: inv, isJSON: isJSON, report: buildReport{
		Version: 1, Check: check, Written: []string{}, Removed: []string{}, Stale: []string{},
		Errors: []diag.Diagnostic{}, Warnings: []diag.Diagnostic{}, Failures: []string{},
	}}
}
func (output *buildOutput) findings(diagnostics []diag.Diagnostic) {
	output.diagnostics = append(output.diagnostics, diagnostics...)
	if !output.isJSON {
		diag.WriteText(output.inv.stderr, diagnostics, nil)
	}
}
func (output *buildOutput) written(path string) {
	output.report.Written = append(output.report.Written, path)
	if !output.isJSON {
		_, _ = fmt.Fprintln(output.inv.stdout, "wrote", path)
	}
}
func (output *buildOutput) removed(path string) {
	output.report.Removed = append(output.report.Removed, path)
	if !output.isJSON {
		_, _ = fmt.Fprintln(output.inv.stdout, "removed", path)
	}
}
func (output *buildOutput) stale(path string) {
	output.report.Stale = append(output.report.Stale, path)
	if !output.isJSON {
		_, _ = fmt.Fprintln(output.inv.stdout, path)
	}
}
func (output *buildOutput) failure(message string) {
	output.report.Failures = append(output.report.Failures, message)
	if !output.isJSON {
		_, _ = fmt.Fprintf(output.inv.stderr, "airframe %s: %s\n", output.inv.cmd.Name, message)
	}
}
func (output *buildOutput) fail(err error) int {
	if !output.isJSON {
		return output.inv.fail(err)
	}
	output.failure(fmt.Sprintf("could not build: %v; check project files and output permissions, then retry", err))
	return ExitUsage
}
func (output *buildOutput) finish(code int) int {
	if !output.isJSON {
		return code
	}
	output.report.ExitCode = code
	slices.Sort(output.report.Written)
	slices.Sort(output.report.Removed)
	slices.Sort(output.report.Stale)
	diag.Sort(output.diagnostics)
	for _, finding := range output.diagnostics {
		switch finding.Severity {
		case diag.Error:
			output.report.Errors = append(output.report.Errors, finding)
		case diag.Warn:
			output.report.Warnings = append(output.report.Warnings, finding)
		}
	}
	encoder := json.NewEncoder(output.inv.stdout)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(output.report); err != nil {
		return output.inv.fail(fmt.Errorf("write build JSON report: %w; check the output stream, then retry", err))
	}
	return code
}

// isJSONBuild keeps load warnings in the build report while other
// commands retain their existing warning and output contracts.
func (inv *invocation) isJSONBuild() bool {
	return (inv.cmd.Name == "build" || inv.cmd.Name == "export figma" || inv.cmd.Name == "figma connect") && inv.bools["json"] != nil && *inv.bools["json"]
}

// figmaProjections keeps expected native conversions separate from lint warnings.
func (output *buildOutput) figmaProjections(projections []emit.FigmaProjection) error {
	output.report.Projections = &projections
	if output.isJSON {
		return nil
	}
	for _, projection := range projections {
		location := projection.Collection
		if projection.Mode != "" {
			location += "/" + projection.Mode
		}
		if location == "" {
			location = "not exported"
		}
		_, _ = fmt.Fprintf(output.inv.stderr, "%s: %s [%s; %s]: %s\n", projection.File, projection.Token, location, projection.Reason, projection.Message)
		if projection.Value != nil {
			value, err := json.Marshal(projection.Value)
			if err != nil {
				return fmt.Errorf("encode native projection for %s: %w", projection.Token, err)
			}
			_, _ = fmt.Fprintf(output.inv.stderr, "  native value: %s\n", value)
		}
	}
	return nil
}
