// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"maps"
	"slices"
	"strings"
)

// PlanFigmaObservedIdentities plans fileKey's lock bytes from a mapped value
// draft's private native records. Consistent mode observations are deduplicated;
// contradictory IDs/keys return a source-located FigmaError and no bytes. Publish
// keys are learned only for targets included with local IDs in the same export.
// Neither data nor draft is mutated. The caller must establish the export/file
// pairing; native exports cannot prove their file key. For example, call this
// after value/metadata proof and compose the result with a conflict-checked write.
// This function performs no filesystem/network calls and grants no write access.
func PlanFigmaObservedIdentities(data []byte, fileKey string, draft *FigmaValueDraft) ([]byte, error) {
	fail := func(record figmaProjectedRecord, problem string, cause error) error {
		return &FigmaError{File: record.File, Token: record.Source.Name, Problem: problem, Cause: cause, NextStep: "verify the native export and selected Figma file, then preview again"}
	}
	if _, err := ReadFigmaIdentities(data, fileKey); err != nil {
		return nil, err
	}
	if draft == nil || len(draft.records) == 0 {
		return nil, fail(figmaProjectedRecord{}, "identity observations need a mapped native value draft", nil)
	}
	updates := map[string]FigmaVariableIdentity{}
	included := map[FigmaReference]string{}
	add := func(record figmaProjectedRecord, token, id, key string) error {
		previous := updates[token]
		if previous.ID != "" && id != "" && previous.ID != id || previous.Key != "" && key != "" && previous.Key != key {
			return fail(record, "native modes or aliases report contradictory identities for token "+token, nil)
		}
		previous.Token = token
		if id != "" {
			previous.ID = id
		}
		if key != "" {
			previous.Key = key
		}
		updates[token] = previous
		return nil
	}
	for _, record := range draft.records {
		id := record.Source.Metadata.VariableID
		if id == "" {
			continue
		}
		key, err := observedFigmaPublishKey(id)
		if err != nil {
			return nil, fail(record, "invalid observed variable identity", err)
		}
		if key != "" {
			return nil, fail(record, "a published alias placeholder cannot establish a selected-file local variable ID", nil)
		}
		if err := add(record, record.Token, id, ""); err != nil {
			return nil, err
		}
		included[FigmaReference{Collection: record.Collection, Name: record.Source.Name}] = record.Token
	}
	for _, record := range draft.records {
		alias := record.Source.Metadata.AliasData
		if alias == nil {
			continue
		}
		target, exists := included[FigmaReference{Collection: alias.Collection, Name: alias.Name}]
		if !exists || target != record.Alias {
			continue
		}
		key, err := observedFigmaPublishKey(alias.VariableID)
		if err != nil {
			return nil, fail(record, "invalid observed target publish key", err)
		}
		if key != "" {
			if err := add(record, target, "", key); err != nil {
				return nil, err
			}
		}
	}
	ordered := make([]FigmaVariableIdentity, 0, len(updates))
	for _, name := range slices.Sorted(maps.Keys(updates)) {
		ordered = append(ordered, updates[name])
	}
	return PlanFigmaIdentities(data, fileKey, ordered)
}

func observedFigmaPublishKey(id string) (string, error) {
	key, hasPrefix := strings.CutPrefix(id, "VariableID:")
	key, hasSuffix := strings.CutSuffix(key, "/-1:-1")
	if !hasPrefix || !hasSuffix {
		return "", nil
	}
	if !isFigmaKey(key) {
		return "", &FigmaError{Problem: "publish key must contain letters, digits, underscore or dash and be at most255 bytes", NextStep: "verify the native alias identity and export it again"}
	}
	return key, nil
}
