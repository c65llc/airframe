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
	"regexp"
)

// AxisSetArgs replaces one complete mode-axis definition; null removes it.
type AxisSetArgs struct {
	Name  string          `json:"name"`
	Value json.RawMessage `json:"value"`
}

// PlanAxisSet preserves unrelated YAML/comments and uses the standard transaction
// planner to refuse edits leaving token keys, emitters or selectors invalid.
func PlanAxisSet(fsys fs.FS, a AxisSetArgs) (*Plan, error) {
	if !regexp.MustCompile(`^[a-z][a-z0-9-]*$`).MatchString(a.Name) {
		return nil, failf("invalid axis name; use lowercase words joined by hyphens")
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
	if err = setYAML(modes, a.Name, v); err != nil {
		return nil, err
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
