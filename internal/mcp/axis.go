// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"bytes"
	"encoding/json"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/format"
	"github.com/c65llc/airframe/internal/project"
	"go.yaml.in/yaml/v3"
	"io/fs"
	"reflect"
)

// AxisSetArgs replaces one complete mode-axis definition; null removes it.
type AxisSetArgs struct {
	Name  string          `json:"name"`
	Value json.RawMessage `json:"value"`
}

// PlanAxisSet preserves unrelated YAML/comments and uses the standard transaction
// planner to refuse edits leaving token keys, emitters or selectors invalid.
func PlanAxisSet(fsys fs.FS, a AxisSetArgs) (*Plan, error) {
	if a.Name == "" {
		return nil, failf("axis name is required; choose the mode axis to create or edit")
	}
	p, _, err := loadIn(fsys, "")
	if err != nil {
		return nil, err
	}
	var value map[string]any
	if len(a.Value) == 0 {
		return nil, failf("value is required: an axis object or null")
	}
	if string(a.Value) != "null" {
		if err = json.Unmarshal(a.Value, &value); err != nil || value == nil {
			return nil, failf("axis value must be an object or null")
		}
	}
	data, err := fs.ReadFile(fsys, config.File)
	if err != nil {
		return nil, err
	}
	var doc yaml.Node
	if err = yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	root := doc.Content[0]
	i := pair(root, "modes")
	if i < 0 {
		if err = setYAML(root, "modes", map[string]any{}); err != nil {
			return nil, err
		}
		i = pair(root, "modes")
	}
	modes := root.Content[i+1]
	if modes.Kind != yaml.MappingNode {
		return nil, failf("modes must be a mapping; fix airframe.yaml and retry")
	}
	var v any
	if value != nil {
		v = value
	}
	var old *yaml.Node
	if i := pair(modes, a.Name); i >= 0 {
		old = modes.Content[i+1]
	}
	if err = setYAML(modes, a.Name, v); err != nil {
		return nil, err
	}
	if i := pair(modes, a.Name); i >= 0 && old != nil {
		modes.Content[i+1] = asWritten(old, modes.Content[i+1])
	}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err = enc.Encode(&doc); err != nil {
		return nil, err
	}
	_ = enc.Close()
	canonical, err := format.YAML(buf.Bytes())
	if err != nil {
		return nil, err
	}
	return (prepared{p: p, changed: map[string][]byte{config.File: canonical}, versionOf: func(np *project.Project) string { return fileVersion(np, config.File, true) }}).planned(fsys)
}

// asWritten is next, spelled as old spells what the two share: its key
// order, its quotes and its comments. The edit's diff then shows the
// change, not a definition written over in another style.
func asWritten(old, next *yaml.Node) *yaml.Node {
	if sameYAML(old, next) {
		return old
	}
	if old.Kind != next.Kind || old.Kind == yaml.ScalarNode {
		return next
	}
	out := *old
	out.Content = nil
	if old.Kind == yaml.SequenceNode {
		for _, item := range next.Content {
			kept := item
			for _, was := range old.Content {
				if sameYAML(was, item) {
					kept = was
					break
				}
			}
			out.Content = append(out.Content, kept)
		}
		return &out
	}
	for i := 0; i+1 < len(old.Content); i += 2 {
		if j := pair(next, old.Content[i].Value); j >= 0 {
			out.Content = append(out.Content, old.Content[i], asWritten(old.Content[i+1], next.Content[j+1]))
		}
	}
	for j := 0; j+1 < len(next.Content); j += 2 {
		if pair(old, next.Content[j].Value) < 0 {
			out.Content = append(out.Content, next.Content[j], next.Content[j+1])
		}
	}
	return &out
}

// sameYAML reports whether a and b hold the same value, however each is
// written.
func sameYAML(a, b *yaml.Node) bool {
	var x, y any
	return a.Decode(&x) == nil && b.Decode(&y) == nil && reflect.DeepEqual(x, y)
}
