// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"fmt"
	"io/fs"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/readinputs"
)

const maximumShowInputsResultBytes = 8 << 20

// ShowReadContext identifies the exact requested lookup, including token precedence.
type ShowReadContext struct {
	// Name retains the request spelling, including dotted token aliases.
	Name string `json:"name"`
	// Component retains the explicit component-only lookup flag.
	Component bool `json:"component"`
}

// ShowReadInputs binds versioned actual observations to the requested lookup.
// A configured pin identifies intent; local provider bytes are not certified as that pin.
type ShowReadInputs struct {
	// Context is the lookup that produced the record and its observations.
	Context ShowReadContext `json:"context"`
	// ReadInputs contains the owned load's version and qualified source roles.
	project.ReadInputs
}

func showWithInputs(fsys fs.FS, directory string, arguments ShowArgs) (Shown, error) {
	var shown Shown
	inputs, err := project.ReadWith(fsys, project.DefaultBase, directory, func(p *project.Project, _ []diag.Diagnostic) error {
		var err error
		shown, err = describeShown(p, arguments)
		return err
	})
	if err != nil {
		return Shown{}, &showInputsError{cause: err}
	}
	shown.ReadInputs = &ShowReadInputs{Context: ShowReadContext{Name: arguments.Name, Component: arguments.Component}, ReadInputs: inputs}
	if _, err := qualifiedShowResult(shown); err != nil {
		return Shown{}, &showInputsError{cause: err}
	}
	return shown, nil
}

func qualifiedShowResult(shown Shown) (toolResult, error) {
	data, err := shown.MarshalJSON()
	if err != nil {
		return toolResult{}, err
	}
	result := fencedJSON(data)
	if err := qualifyShowResultSize(result); err != nil {
		return toolResult{}, err
	}
	return result, nil
}

func qualifyShowResultSize(result toolResult) error {
	// Count both fenced text and structured data after escaping. The existing
	// indented encoder is conservative relative to compact protocol output.
	if len(encodeJSON(result)) > maximumShowInputsResultBytes {
		return &readinputs.Error{Path: ".", Reason: "qualified show result exceeds the 8 MiB encoded response limit"}
	}
	return nil
}

type showInputsError struct{ cause error }

func (e *showInputsError) Error() string {
	return fmt.Sprintf("could not qualify show inputs: %v; run airframe lint, fix the named inputs and retry", e.cause)
}
func (e *showInputsError) Unwrap() error { return e.cause }

func (e *showInputsError) result() toolResult {
	payload := struct {
		Cause       string            `json:"cause"`
		Diagnostics []diag.Diagnostic `json:"diagnostics"`
	}{Cause: e.cause.Error(), Diagnostics: showInputDiagnostics(e.cause)}
	result := fencedJSON(encodeJSON(payload))
	result.IsError = true
	result.Content = append([]content{{Type: "text", Text: "could not qualify show inputs; run airframe_lint, fix the named inputs and retry"}}, result.Content...)
	if qualifyShowResultSize(result) != nil {
		return toolResult{IsError: true, Content: []content{{Type: "text", Text: "could not qualify show inputs: diagnostic details exceed the 8 MiB response limit; run airframe lint locally, fix the named inputs and retry"}}}
	}
	return result
}

func showInputDiagnostics(err error) []diag.Diagnostic {
	switch cause := err.(type) {
	case *project.InputDiagnosticsError:
		return append([]diag.Diagnostic{}, cause.Diagnostics...)
	case interface{ Unwrap() []error }:
		result := []diag.Diagnostic{}
		for _, child := range cause.Unwrap() {
			result = append(result, showInputDiagnostics(child)...)
		}
		return result
	case interface{ Unwrap() error }:
		return showInputDiagnostics(cause.Unwrap())
	default:
		return []diag.Diagnostic{}
	}
}
