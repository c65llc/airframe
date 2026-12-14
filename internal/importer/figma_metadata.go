// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"bytes"
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

// FigmaMetadataFinding identifies native metadata the canonical policy cannot
// preserve automatically. Problem includes the setting or manual next step.
type FigmaMetadataFinding struct{ File, Variable, Token, Field, Problem string }

// FigmaMetadataDraft combines original value requests with supported metadata
// requests. Findings is capped at100; AdditionalFindings counts the remainder.
// It is not a writable plan: canonical validation and final proof must follow.
type FigmaMetadataDraft struct {
	Edits              []FigmaValueEdit
	Findings           []FigmaMetadataFinding
	AdditionalFindings int
	expected           map[string]tokens.Token
}
type figmaMetadataFacts struct {
	description string
	scopes      []string
	syntax      map[string]string
	hidden      bool
}

func readFigmaMetadataFacts(record figmaProjectedRecord) figmaMetadataFacts {
	scopes := slices.Clone(record.Source.Metadata.Scopes)
	for index, scope := range scopes {
		if scope == "STROKE" {
			scopes[index] = "STROKE_COLOR"
		}
		if scope == "FONT_STYLE" && record.Type != "fontFamily" {
			scopes[index] = "FONT_WEIGHT"
		}
	}
	slices.Sort(scopes)
	return figmaMetadataFacts{record.Source.Description, scopes, record.Source.Metadata.CodeSyntax, record.Source.Metadata.HiddenFromPublishing}
}
func sameFigmaMetadataFacts(a, b figmaMetadataFacts) bool {
	return a.description == b.description && (a.scopes == nil) == (b.scopes == nil) && slices.Equal(a.scopes, b.scopes) && maps.Equal(a.syntax, b.syntax) && a.hidden == b.hidden
}

// PlanFigmaMetadata compares native global metadata with the real exporter
// policy for a values-only proposal, retaining all value edits. Descriptions,
// scopes and explicitly selected tier changes use the shared token editor.
// Generated description suffixes are stripped only with existing-token export
// provenance; new descriptions stay verbatim. Other syntax/visibility choices
// become source-located findings. Cross-mode conflicts return no partial draft.
// No inputs, files or locks are changed. For example, apply the value draft in
// memory, pass that loaded proposal here, then apply Edits to the original FS
// and run final canonical load/build/lint and value/metadata proof before writes.
func PlanFigmaMetadata(before, proposed *project.Project, platform config.Platform, values *FigmaValueDraft) (*FigmaMetadataDraft, error) {
	fail := func(record figmaProjectedRecord, problem string, cause error) (*FigmaMetadataDraft, error) {
		return nil, &FigmaError{File: record.File, Token: record.Source.Name, Problem: problem, Cause: cause}
	}
	if before == nil || proposed == nil || before.Config == nil || proposed.Config == nil || before.Tokens == nil || proposed.Tokens == nil || values == nil || len(values.records) == 0 {
		return fail(figmaProjectedRecord{}, "metadata planning needs loaded original/value-only projects and a native value draft", nil)
	}
	if !reflect.DeepEqual(before.Config, proposed.Config) {
		return fail(figmaProjectedRecord{}, "value proposal changed configuration; apply only the value draft before planning metadata", nil)
	}
	rows := map[string]figmaProjectedRecord{}
	facts := map[string]figmaMetadataFacts{}
	for _, record := range values.records {
		next := readFigmaMetadataFacts(record)
		if previous, exists := facts[record.Token]; exists && !sameFigmaMetadataFacts(previous, next) {
			return fail(record, "variable metadata differs across modes; export one consistent snapshot and retry", nil)
		}
		rows[record.Token], facts[record.Token] = record, next
	}
	for name, original := range before.Tokens.Tokens {
		next := proposed.Tokens.Tokens[name]
		if next == nil || !reflect.DeepEqual(snapshotFigmaMetadata(original), snapshotFigmaMetadata(next)) {
			return nil, &FigmaError{File: original.File, Token: name, Problem: "value-only proposal changed canonical metadata; apply only the value draft before continuing"}
		}
	}
	baseline, err := projectFigmaValues(proposed, platform)
	if err != nil {
		return nil, err
	}
	oldPolicy := map[string]figmaMetadataFacts{}
	for _, record := range baseline.records {
		oldPolicy[record.Token] = readFigmaMetadataFacts(figmaProjectedRecord{figmaNormalizedRecord: record})
	}
	policy := *proposed
	policyTokens := *proposed.Tokens
	policyTokens.Tokens = maps.Clone(proposed.Tokens.Tokens)
	policy.Tokens = &policyTokens
	hasTierChanges := false
	for name, record := range rows {
		token := proposed.Tokens.Tokens[name]
		if token == nil || token.Type != record.Type {
			return fail(record, "value proposal is missing the selected token/type; apply the complete value draft first", nil)
		}
		if token.Tier != record.Tier {
			copy := *token
			copy.Tier = record.Tier
			policyTokens.Tokens[name] = &copy
			hasTierChanges = true
		}
	}
	expected := oldPolicy
	if hasTierChanges {
		projection, err := projectFigmaValues(&policy, platform)
		if err != nil {
			return nil, err
		}
		expected = map[string]figmaMetadataFacts{}
		for _, record := range projection.records {
			expected[record.Token] = readFigmaMetadataFacts(figmaProjectedRecord{figmaNormalizedRecord: record})
		}
	}
	// Apply direct scope changes before testing inherited scopes. An alias
	// matching the old projection can still need an override after its target
	// changes. Retain direct requests even when this projection now matches.
	scopeRequests := map[string]bool{}
	for name, source := range facts {
		generated, exists := expected[name]
		if exists && source.scopes != nil && (!slices.Equal(source.scopes, generated.scopes) || (source.scopes == nil) != (generated.scopes == nil)) {
			copy := *policyTokens.Tokens[name]
			copy.FigmaScopes = slices.Clone(source.scopes)
			policyTokens.Tokens[name] = &copy
			scopeRequests[name] = true
		}
	}
	if len(scopeRequests) > 0 {
		projection, err := projectFigmaValues(&policy, platform)
		if err != nil {
			return nil, err
		}
		for _, record := range projection.records {
			generated := expected[record.Token]
			generated.scopes = readFigmaMetadataFacts(figmaProjectedRecord{figmaNormalizedRecord: record}).scopes
			expected[record.Token] = generated
		}
	}
	result := &FigmaMetadataDraft{Edits: []FigmaValueEdit{}, Findings: []FigmaMetadataFinding{}, expected: map[string]tokens.Token{}}
	for name, token := range proposed.Tokens.Tokens {
		original := before.Tokens.Tokens[name]
		if original == nil {
			original = token
		}
		result.expected[name] = snapshotFigmaMetadata(original)
	}

	editIndex := map[string]int{}
	for _, edit := range values.Edits {
		clone := edit
		clone.Set = map[string]json.RawMessage{}
		for key, raw := range edit.Set {
			clone.Set[key] = bytes.Clone(raw)
		}
		editIndex[edit.Name] = len(result.Edits)
		result.Edits = append(result.Edits, clone)
	}
	addFinding := func(record figmaProjectedRecord, field, problem string) {
		if len(result.Findings) < 100 {
			result.Findings = append(result.Findings, FigmaMetadataFinding{record.File, record.Source.Name, record.Token, field, problem})
		} else {
			result.AdditionalFindings++
		}
	}
	for _, name := range slices.Sorted(maps.Keys(rows)) {
		record, source := rows[name], facts[name]
		generated, exists := expected[name]
		if !exists {
			return fail(record, "selected token is absent from Figma export policy; check platform filters before importing", nil)
		}
		token := proposed.Tokens.Tokens[name]
		set := map[string]json.RawMessage{}
		add := func(key string, value any) error {
			raw, err := json.Marshal(value)
			if err == nil {
				set[key] = raw
			}
			return err
		}
		description := source.description
		if before.Tokens.Tokens[name] != nil {
			if previous, exists := oldPolicy[name]; exists {
				description = stripFigmaDescriptionFacts(description, token.Description, previous.description)
			}
		}
		wanted := result.expected[name]
		wanted.Description = description
		wanted.Tier = record.Tier
		if description != token.Description {
			var value any = description
			if description == "" {
				value = nil
			}
			if err := add("$description", value); err != nil {
				return fail(record, "cannot encode description; correct its text and retry", err)
			}
		}
		if source.scopes != nil {
			if scopeRequests[name] || !slices.Equal(source.scopes, generated.scopes) || (source.scopes == nil) != (generated.scopes == nil) {
				wanted.FigmaScopes = slices.Clone(source.scopes)

				if err := add("figma.scopes", source.scopes); err != nil {
					return fail(record, "cannot encode scopes; correct their names and retry", err)
				}
			}
		} else if before.Tokens.Tokens[name] != nil && before.Tokens.Tokens[name].FigmaScopes != nil {
			addFinding(record, "scopes", "The native export omitted scopes; the existing override is retained. Keep it or remove figma.scopes explicitly.")
		}
		if token.Tier != record.Tier {
			if err := add("tier", record.Tier); err != nil {
				return fail(record, "cannot encode the selected tier; correct its mapping and retry", err)
			}
		}
		result.expected[name] = wanted
		for language, value := range source.syntax {
			if generated.syntax[language] != value {
				addFinding(record, "codeSyntax", "Native code syntax differs from platform-generated syntax. Keep it in Figma or change the canonical platform naming before export.")
				break
			}
		}
		if source.hidden != generated.hidden {
			problem := "Canonical export publishes this tier; per-variable visibility is not stored. Keep that visibility in Figma or choose another export workflow."
			if record.Tier == "primitive" {
				problem = "Native visibility differs from primitive publishing policy. Review the Figma platform's options.publishPrimitives before export."
			}
			addFinding(record, "hiddenFromPublishing", problem)
		}
		if len(set) > 0 {
			index, exists := editIndex[name]
			if !exists {
				index = len(result.Edits)
				editIndex[name] = index
				result.Edits = append(result.Edits, FigmaValueEdit{Name: name, Set: map[string]json.RawMessage{}})
			}
			maps.Copy(result.Edits[index].Set, set)
		}
		if len(result.Edits) > 4096 {
			return fail(record, "metadata exceeds4096 edited tokens; split the selected variables", nil)
		}
	}
	return result, nil
}

func stripFigmaDescriptionFacts(incoming, authored, exported string) string {
	if incoming == exported {
		return authored
	}
	suffix := strings.TrimPrefix(exported, authored)
	if authored != "" {
		suffix = strings.TrimPrefix(suffix, "\n\n")
	}
	if suffix == "" {
		return incoming
	}
	if incoming == suffix {
		return ""
	}
	return strings.TrimSuffix(incoming, "\n\n"+suffix)
}
