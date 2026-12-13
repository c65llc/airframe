// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"fmt"
	"io/fs"

	"github.com/c65llc/airframe/internal/format"
	"github.com/c65llc/airframe/internal/ojson"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/report"
)

type tokenBatchState struct {
	p     *project.Project
	docs  map[string]*ojson.Node
	modes map[string]string
}

func newTokenBatchState(p *project.Project) *tokenBatchState {
	state := &tokenBatchState{p: p, docs: map[string]*ojson.Node{}, modes: map[string]string{}}
	for _, file := range p.TokenFiles {
		state.modes[file] = rootMode(p.Config, p.Sources[file])
	}
	return state
}
func formattedTokenDocuments(docs map[string]*ojson.Node) (map[string][]byte, error) {
	changed := map[string][]byte{}
	for file, doc := range docs {
		data, err := format.Tokens(ojson.Marshal(doc, "  "))
		if err != nil {
			return nil, fmt.Errorf("%w: %w", failf("the edited token file cannot be written in canonical form; check the values you set"), err)
		}
		changed[file] = data
	}
	return changed, nil
}

// PlanTokenBatch computes up to 4096 token edits together, without writing.
// It shares ordered source documents, then loads, builds and lints the complete
// proposed project, so an alias may precede its target in edits. Duplicate token
// names and invalid edits return an error with no partial plan. A final project
// failure returns Plan.Refused with no generated outputs. RecordVersion is empty:
// callers must enforce their whole-project conflict check before offering writes.
//
// For example, pass a semantic alias creation followed by its primitive creation
// as []TokenSetArgs; both can use the same destination token file.
func PlanTokenBatch(fsys fs.FS, edits []TokenSetArgs) (*Plan, error) {
	if len(edits) == 0 || len(edits) > 4096 {
		return nil, failf("a token batch needs 1 to 4096 edits; split or correct the selected import")
	}
	p, _, err := loadIn(fsys, "")
	if err != nil {
		return nil, err
	}
	state := newTokenBatchState(p)
	seen := map[string]bool{}
	var checks []func(*project.Project) string
	for _, edit := range edits {
		name := edit.Name
		if token := report.LookupToken(p.Tokens, name); token != nil {
			name = token.Name
		}
		if seen[name] {
			return nil, failf("token %s occurs more than once; combine its changes before previewing the batch", name)
		}
		seen[name] = true
		prepared, err := prepareTokenSetWith(fsys, "", edit, "", state)
		if err != nil {
			return nil, err
		}
		checks = append(checks, prepared.check)
	}
	changed, err := formattedTokenDocuments(state.docs)
	if err != nil {
		return nil, err
	}
	check := func(proposed *project.Project) string {
		if findings := proposed.Tokens.Check(); hasErrors(findings) {
			return "refused: the batch would leave an invalid token graph (" + ruleList(findings) + "); correct its aliases or mode mappings, then preview again; nothing was written"
		}
		for _, check := range checks {
			if problem := check(proposed); problem != "" {
				return problem
			}
		}
		return ""
	}
	return plan(fsys, "", p, changed, check, func(*project.Project) string { return "" }, true)
}
