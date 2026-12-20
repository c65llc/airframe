// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"encoding/json"
	"io/fs"
	"maps"
	"path"
	"slices"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

// FigmaValueOptions supplies explicit mapping choices. Identities must contain
// variable IDs from one selected Figma file only. Names/Tiers identify native
// variables; Modes identifies native modes; Types uses canonical token names.
// Empty maps use the documented identity, WEB, name and type inference rules.
type FigmaValueOptions struct {
	Identities map[string]string
	Names      map[FigmaReference]string
	Modes      map[FigmaReference]config.ModeKey
	Tiers      map[FigmaReference]string
	Types      map[string]FigmaTypeChoice
}

// FigmaValueEdit is a source-editor request, not a writable file. Existing tokens
// retain their file/path; new declarations use flat names in File. Set contains
// canonical JSON values for $value, modes.<key> and essential new-token facts.
type FigmaValueEdit struct {
	Name, File string
	Create     bool
	Set        map[string]json.RawMessage
}

// FigmaValueMapping records how one native variable/mode became a token context.
// Inference flags and Match are review evidence, not proof of remote identity.
type FigmaValueMapping struct {
	File, Collection, Variable, VariableID, Token, Type, Tier, Match string
	Context                                                          config.ModeKey
	IsTypeInferred, IsUnitInferred, IsTierInferred                   bool
}

// FigmaValueDraft contains ordered edits and mapping evidence. It writes nothing
// and is not an equivalence proof. Metadata, identity-lock and final project
// validation must compose with it before a caller offers any import writes.
type FigmaValueDraft struct {
	Edits        []FigmaValueEdit
	Mappings     []FigmaValueMapping
	inputVersion string
	records      []figmaProjectedRecord
	defaults     map[string]*tokens.Value
	modeEdits    map[string]map[config.ModeKey]*tokens.Value
}

// PlanFigmaValues reads native collection files/folders from fsys, using loaded p
// and the selected Figma platform's projection policy. Inputs are fsys-relative.
// It preserves unchanged authored definitions and returns a bounded value draft.
// Errors are source-located FigmaErrors with original causes and no partial draft.
// Neither fsys, p nor options is mutated. It performs no network calls or writes.
//
// For example, pass os.DirFS("export") and input "." to plan an unzipped export,
// then send Edits to the shared token batch editor before independent proof.
func PlanFigmaValues(fsys fs.FS, p *project.Project, platform config.Platform, options FigmaValueOptions, inputs ...string) (*FigmaValueDraft, error) {
	if fsys == nil {
		return nil, &FigmaError{Problem: "value planning needs an export filesystem; select its collection folder"}
	}
	baseline, err := projectFigmaValues(p, platform)
	if err != nil {
		return nil, err
	}
	document, err := readFigma(fsys, inputs...)
	if err != nil {
		return nil, err
	}
	mapping, err := mapFigma(p.Config, p.Tokens, document, figmaMappingOptions{Identities: options.Identities, Names: options.Names, Modes: options.Modes, Tiers: options.Tiers})
	if err != nil {
		return nil, err
	}
	normalized, err := normalizeFigmaMapping(p.Tokens, mapping, figmaNormalizationOptions{Types: options.Types, RemBase: baseline.remBase})
	if err != nil {
		return nil, err
	}
	cells, err := partitionFigmaContexts(p, baseline, normalized, figmaNormalizationOptions{Types: options.Types, RemBase: baseline.remBase})
	if err != nil {
		return nil, err
	}
	records, err := reconcileFigmaProjection(baseline, cells)
	if err != nil {
		return nil, err
	}
	result := &FigmaValueDraft{Edits: []FigmaValueEdit{}, Mappings: []FigmaValueMapping{}, inputVersion: figmaInputVersion(document), records: records, defaults: map[string]*tokens.Value{}, modeEdits: map[string]map[config.ModeKey]*tokens.Value{}}
	for _, record := range normalized {
		result.Mappings = append(result.Mappings, FigmaValueMapping{File: record.File, Collection: record.Collection, Variable: record.Source.Name, VariableID: record.Source.Metadata.VariableID, Token: record.Token, Type: record.Type, Tier: record.Tier, Match: record.Match, Context: record.Context, IsTypeInferred: record.IsTypeInferred, IsUnitInferred: record.IsUnitInferred, IsTierInferred: record.TierInferred})
	}
	groups := map[string][]figmaProjectedRecord{}
	var order []string
	for _, record := range records {
		if _, exists := groups[record.Token]; !exists {
			order = append(order, record.Token)
		}
		groups[record.Token] = append(groups[record.Token], record)
	}
	for _, name := range order {
		group := groups[name]
		source := group[0]
		fail := func(problem string, cause error) (*FigmaValueDraft, error) {
			return nil, &FigmaError{File: source.File, Token: source.Source.Name, Problem: problem, Cause: cause}
		}
		old := p.Tokens.Tokens[name]
		values, err := planFigmaValues(p.Config, old, group)
		if err != nil {
			return nil, err
		}
		if len(values.Modes) > 0 {
			result.modeEdits[name] = maps.Clone(values.Modes)
		}
		edit := FigmaValueEdit{Name: name, Create: old == nil, Set: map[string]json.RawMessage{}}
		add := func(key string, value *tokens.Value) error {
			data, err := figmaAuthoredJSON(value)
			if err == nil {
				edit.Set[key] = data
			}
			return err
		}
		if values.HasDefault {
			result.defaults[name] = values.Default
			if err := add("$value", values.Default); err != nil {
				return fail("cannot encode the proposed base value; correct its definition", err)
			}
		}
		for _, key := range slices.Sorted(maps.Keys(values.Modes)) {
			if err := add("modes."+string(key), values.Modes[key]); err != nil {
				return fail("cannot encode the proposed mode value; correct its definition", err)
			}
		}
		if edit.Create {
			edit.File = path.Join(p.Config.Content, "tokens", "figma.tokens.json")
			// Types and tiers have already been validated by mapping/normalization.
			edit.Set["$type"], _ = marshal(source.Type)
			edit.Set["tier"], _ = marshal(source.Tier)
		}
		if len(edit.Set) > 0 {
			result.Edits = append(result.Edits, edit)
		}
		if len(result.Edits) > 4096 {
			return fail("value draft exceeds 4096 edited tokens; split the selected import", nil)
		}
	}
	return result, nil
}

// Guards can move an authored recipe into another context. Keep its
// arithmetic, not just the alias edge or resolved literal.
func figmaAuthoredJSON(value *tokens.Value) (json.RawMessage, error) {
	if value.Calculate != nil {
		return marshal(map[string]string{"from": value.Calculate.From, "expression": value.Calculate.Expression()})
	}
	if value.Derive != nil {
		return marshal(emit.DerivedDTCG(value.Derive, value.Alias))
	}
	encoded, err := encode(value)
	return json.RawMessage(encoded), err
}
