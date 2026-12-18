// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/format"
	"github.com/c65llc/airframe/internal/invariants"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/schema"
	"go.yaml.in/yaml/v3"
)

// ContrastRule is one contrast policy, including its source and editable fields.
// Set preserves scalar/list representations; inherited records are read-only.
type ContrastRule struct {
	ID            string                     `json:"id"`
	File          string                     `json:"file"`
	Inherited     bool                       `json:"inherited"`
	RecordVersion string                     `json:"recordVersion"`
	Set           map[string]json.RawMessage `json:"set"`
}

// ContrastRuleSetArgs plans one local policy change. Create requires a new ID;
// Remove cannot be combined with Create or Set. BaseVersion guards a stale read.
type ContrastRuleSetArgs struct {
	ID          string                     `json:"id"`
	Set         map[string]json.RawMessage `json:"set"`
	Create      bool                       `json:"create"`
	Remove      bool                       `json:"remove"`
	BaseVersion string                     `json:"baseVersion,omitempty"`
}

func contrastDocument(data []byte) (*yaml.Node, error) {
	doc, bad := schema.DecodeYAML(data)
	if bad != nil {
		return nil, failf("%s; fix the policy file and retry", bad.Message)
	}
	if doc.Kind == 0 {
		// The YAML decoder returns no node for comments-only input. Keep the
		// file-level notes on the new sequence instead of losing them on create.
		doc = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.SequenceNode, Tag: "!!seq", HeadComment: strings.TrimSpace(string(data))}}}
	}
	if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.SequenceNode {
		return nil, failf("invariants must be a list; fix the policy file and retry")
	}
	return &doc, nil
}

func contrastNode(doc *yaml.Node, id string) (*yaml.Node, int, error) {
	var found *yaml.Node
	index := -1
	for i, node := range doc.Content[0].Content {
		if node.Kind != yaml.MappingNode {
			return nil, -1, failf("each invariant must be a mapping; fix the policy file and retry")
		}
		k := pair(node, "id")
		if k >= 0 && node.Content[k+1].Value == id {
			if found != nil {
				return nil, -1, failf("invariant %q occurs more than once; fix duplicate IDs and retry", id)
			}
			found, index = node, i
		}
	}
	return found, index, nil
}

func contrastNodeVersion(node *yaml.Node) (string, error) {
	data, err := yaml.Marshal(node)
	if err != nil {
		return "", err
	}
	canonical, err := format.YAML(data)
	if err != nil {
		return "", err
	}
	return hash(canonical), nil
}

// ContrastRules reads every effective contrast rule without writing files.
// It returns source/record errors with their causes; rules without matrix cells
// remain available to the author. Example: rules, err := ContrastRules(files).
func ContrastRules(fsys fs.FS) ([]ContrastRule, error) {
	p, diagnostics, err := loadIn(fsys, "")
	if err != nil {
		return nil, err
	}
	for _, finding := range diagnostics {
		if finding.Severity == diag.Error && path.Base(finding.File) == invariants.File {
			return nil, failf("read contrast rules in %s: %s; fix the policy file and retry", finding.File, finding.Message)
		}
	}
	result := []ContrastRule{}
	for _, inv := range p.Invariants {
		if inv.Kind != "contrast" {
			continue
		}
		doc, err := contrastDocument(p.Sources[inv.File])
		if err != nil {
			return nil, fmt.Errorf("read contrast rules in %s: %w", inv.File, err)
		}
		node, _, err := contrastNode(doc, inv.ID)
		if err != nil {
			return nil, err
		}
		if node == nil {
			return nil, failf("invariant %q is missing from its source; reload the project and retry", inv.ID)
		}
		version, err := contrastNodeVersion(node)
		if err != nil {
			return nil, err
		}
		fields := map[string]json.RawMessage{}
		for i := 0; i+1 < len(node.Content); i += 2 {
			key := node.Content[i].Value
			if key == "id" || key == "kind" {
				continue
			}
			var value any
			if err := node.Content[i+1].Decode(&value); err != nil {
				return nil, err
			}
			data, err := json.Marshal(value)
			if err != nil {
				return nil, err
			}
			fields[key] = data
		}
		result = append(result, ContrastRule{ID: inv.ID, File: inv.File, Inherited: inv.File != path.Join(p.Config.Content, invariants.File), RecordVersion: version, Set: fields})
	}
	return result, nil
}

// PlanContrastRuleSet previews one policy edit through the normal transaction.
// It never mutates fsys. Invalid input/ownership returns an error; invalid final
// policy returns a refused plan with diagnostics and no generated outputs.
// A valid failing contrast check stays a lint finding, not a refused edit.
// Example: plan, err := PlanContrastRuleSet(files, request).
func PlanContrastRuleSet(fsys fs.FS, a ContrastRuleSetArgs) (*Plan, error) {
	if a.ID == "" {
		return nil, failf("id is required; name the contrast rule to create or edit")
	}
	if a.Remove && (a.Create || len(a.Set) > 0) {
		return nil, failf("remove cannot include create or set; choose one operation and preview again")
	}
	if !a.Remove && len(a.Set) == 0 {
		return nil, failf("set is empty; choose the contrast fields to change")
	}
	if a.Create && a.BaseVersion != "" {
		return nil, failf("a new rule has no baseVersion; remove it and preview the new rule again")
	}
	p, _, err := loadIn(fsys, "")
	if err != nil {
		return nil, err
	}
	file := path.Join(p.Config.Content, invariants.File)
	for _, inv := range p.Invariants {
		if inv.ID == a.ID && inv.File != file {
			return nil, failf("invariant %q is inherited; edit its base project instead", a.ID)
		}
	}
	data, err := fs.ReadFile(fsys, file)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("read %s: %w", file, err)
	}
	doc, err := contrastDocument(data)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", file, err)
	}
	node, index, err := contrastNode(doc, a.ID)
	if err != nil {
		return nil, err
	}
	switch {
	case a.Create && node != nil:
		return nil, failf("invariant %q already exists; edit it or choose a new ID", a.ID)
	case !a.Create && node == nil:
		return nil, failf("invariant %q does not exist; reload the project or create a new rule", a.ID)
	}
	if node != nil {
		kind := pair(node, "kind")
		if kind < 0 || node.Content[kind+1].Value != "contrast" {
			return nil, failf("invariant %q is not a contrast rule; leave its policy unchanged", a.ID)
		}
		version, err := contrastNodeVersion(node)
		if err != nil {
			return nil, err
		}
		if err := checkBase(a.BaseVersion, version, "contrast rule"); err != nil {
			return nil, err
		}
	} else {
		node = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		if err := setYAML(node, "id", a.ID); err != nil {
			return nil, err
		}
		if err := setYAML(node, "kind", "contrast"); err != nil {
			return nil, err
		}
		doc.Content[0].Content = append(doc.Content[0].Content, node)
	}
	targetID := a.ID
	if raw, exists := a.Set["id"]; exists {
		if a.Create {
			return nil, failf("id identifies a new rule; leave it out of set when creating")
		}
		if err := json.Unmarshal(raw, &targetID); err != nil {
			return nil, fmt.Errorf("decode contrast ID: %w; enter a nonempty string and preview again", err)
		}
		if targetID == "" {
			return nil, failf("contrast ID must be nonempty; enter a name and preview again")
		}
		if targetID != a.ID {
			for _, inv := range p.Invariants {
				if inv.ID == targetID {
					return nil, failf("invariant %q already exists; choose a unique ID and preview again", targetID)
				}
			}
			other, _, err := contrastNode(doc, targetID)
			if err != nil {
				return nil, err
			}
			if other != nil {
				return nil, failf("invariant %q already exists; choose a unique ID and preview again", targetID)
			}
		}
	}
	if a.Remove {
		// YAML attaches file-leading notes to the first record on reopen.
		// Keep those notes at the file boundary when that record is removed.
		if index == 0 && node.HeadComment != "" {
			doc.Content[0].HeadComment = strings.TrimSpace(doc.Content[0].HeadComment + "\n" + node.HeadComment)
		}
		doc.Content[0].Content = slices.Delete(doc.Content[0].Content, index, index+1)
	} else {
		for _, key := range slices.Sorted(maps.Keys(a.Set)) {
			if !slices.Contains([]string{"id", "fg", "bg", "min", "forEach"}, key) {
				return nil, failf("unsupported contrast field %q; edit id, fg, bg, min or forEach", key)
			}
			var value any
			if err := json.Unmarshal(a.Set[key], &value); err != nil {
				return nil, fmt.Errorf("decode contrast field %s: %w", key, err)
			}
			if err := setYAML(node, key, value); err != nil {
				return nil, err
			}
		}
	}
	data, err = yaml.Marshal(doc)
	if err != nil {
		return nil, err
	}
	canonical, err := format.YAML(data)
	if err != nil {
		return nil, err
	}
	versionOf := func(_ *project.Project) string { return "" }
	pl, err := plan(fsys, "", p, map[string][]byte{file: canonical}, nil, versionOf, true)
	if err != nil || pl.Refused != "" {
		return pl, err
	}
	var report struct {
		Errors []diag.Diagnostic `json:"errors"`
	}
	if err := json.Unmarshal(pl.Lint, &report); err != nil {
		return nil, fmt.Errorf("decode contrast validation: %w", err)
	}
	for _, finding := range report.Errors {
		if finding.Rule == "schema-invalid" && finding.File == file && finding.Path == targetID {
			pl.Refused = fmt.Sprintf("refused: %s; correct the contrast fields and preview again", finding.Message)
			pl.Outputs = map[string][]byte{}
			pl.RecordVersion = ""
			break
		}
	}
	if pl.Refused == "" && !a.Remove {
		nextDoc, err := contrastDocument(canonical)
		if err != nil {
			return nil, err
		}
		next, _, err := contrastNode(nextDoc, targetID)
		if err != nil {
			return nil, err
		}
		if next == nil {
			return nil, failf("the planned rule is missing; reload the project and preview again")
		}
		pl.RecordVersion, err = contrastNodeVersion(next)
		if err != nil {
			return nil, err
		}
	}
	return pl, nil
}
