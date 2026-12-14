// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"maps"
	"reflect"
	"slices"

	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

// snapshotFigmaMetadata excludes values (checked separately) and formatting
// lines. Empty advisory maps are equivalent; explicit empty scopes are not nil.
func snapshotFigmaMetadata(token *tokens.Token) tokens.Token {
	copy := *token
	copy.Default = nil
	copy.Modes = nil
	copy.Line = 0
	copy.Path = slices.Clone(token.Path)
	copy.Names = maps.Clone(token.Names)
	if len(copy.Names) == 0 {
		copy.Names = nil
	}
	copy.Exempt = maps.Clone(token.Exempt)
	if len(copy.Exempt) == 0 {
		copy.Exempt = nil
	}
	copy.Emit = slices.Clone(token.Emit)
	if len(copy.Emit) == 0 {
		copy.Emit = nil
	}
	copy.FigmaScopes = slices.Clone(token.FigmaScopes)
	return copy
}

// CheckFigmaMetadata compares every token's known canonical metadata with the
// immutable expectations sealed by PlanFigmaMetadata. Values are checked by
// CheckFigmaValues, and unknown source extensions by the shared editor contract.
// Missing/extra tokens or changed metadata return a source-located FigmaError.
// This reads no files and grants no write authorization. For example, call it
// after applying the combined metadata Edits and loading the complete proposal.
func CheckFigmaMetadata(after *project.Project, draft *FigmaMetadataDraft) error {
	if after == nil || after.Tokens == nil || draft == nil || draft.expected == nil {
		return &FigmaError{Problem: "metadata proof needs a loaded proposal and planned metadata; plan the complete import before retrying"}
	}
	if len(after.Tokens.Tokens) != len(draft.expected) {
		return &FigmaError{Problem: "metadata proof found missing or extra tokens; apply only the planned import"}
	}
	for _, name := range slices.Sorted(maps.Keys(draft.expected)) {
		wanted := draft.expected[name]
		actual := after.Tokens.Tokens[name]
		if actual == nil || !reflect.DeepEqual(wanted, snapshotFigmaMetadata(actual)) {
			return &FigmaError{File: wanted.File, Token: name, Problem: "canonical metadata differs from the planned import; review its description, scopes, tier and ownership before retrying"}
		}
	}
	return nil
}
