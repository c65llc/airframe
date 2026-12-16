// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Package treatment plans retiring a treatment: a new entry in the
// project's retired.yaml, with the spellings consumer code must no longer
// use, and the uses lint's retired-used will then report. It writes
// nothing; `airframe retire --treatment` and the app write its file.
package treatment

import (
	"bytes"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/consumer"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/format"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/rename"
	"github.com/c65llc/airframe/internal/retired"
)

// Spelling is a pattern (RE2) consumer files of Adapter must no longer use.
type Spelling struct {
	Adapter string `json:"adapter"`
	Pattern string `json:"pattern"`
}

// Request is a treatment to retire: its kebab-case ID, the spellings
// that use it, and optionally the ruling that retired it and the marker
// that exempts a use.
type Request struct {
	ID        string     `json:"id"`
	Spellings []Spelling `json:"spellings"`
	Ruling    string     `json:"ruling,omitempty"`
	Marker    string     `json:"marker,omitempty"`
}

// Use is a spelling of the treatment that retired-used will report.
type Use struct {
	Platform string `json:"platform"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Col      int    `json:"col"`
	Raw      string `json:"raw"`
}

// Plan is a planned retirement: File (retired.yaml under the content
// root) and its new bytes in Files, and the uses lint will then report.
type Plan struct {
	File  string
	Files map[string][]byte
	Uses  []Use
}

// Refusal is a retirement the planner will not make. Msg says why, or is
// empty when the project would no longer load and Diagnostics says why.
type Refusal struct {
	Msg         string
	Diagnostics []diag.Diagnostic
}

func (r *Refusal) Error() string { return r.Msg }

func refuse(format string, a ...any) error { return &Refusal{Msg: fmt.Sprintf(format, a...)} }

// ParseSpelling reads ADAPTER=RE2, as --spelling spells it, checking the
// adapter and the pattern; a bad one is a *Refusal.
func ParseSpelling(s string) (Spelling, error) {
	adapter, re, ok := strings.Cut(s, "=")
	if !ok || re == "" {
		return Spelling{}, refuse("spelling %q is not ADAPTER=RE2", s)
	}
	sp := Spelling{Adapter: adapter, Pattern: re}
	if err := check(sp, s); err != nil {
		return Spelling{}, err
	}
	return sp, nil
}

// check refuses a spelling with an unknown adapter or a pattern that is
// not RE2; as names it in the message.
func check(sp Spelling, as string) error {
	if !slices.Contains(config.AdapterNames, sp.Adapter) {
		return refuse("unknown adapter %q in spelling %q; the adapters are %s", sp.Adapter, as, strings.Join(config.AdapterNames, ", "))
	}
	if _, err := regexp.Compile(sp.Pattern); err != nil {
		return refuse("spelling %q is not a valid RE2 pattern: %v", sp.Pattern, err)
	}
	return nil
}

// Retire plans retiring r in p, which must load cleanly: the treatment is
// appended to retired.yaml, keeping what is there, with its spellings
// grouped by adapter in the order first given. A failed precondition is a
// *Refusal; any other error is I/O or a file that does not parse.
func Retire(p *project.Project, r Request) (*Plan, error) {
	if len(r.Spellings) == 0 {
		return nil, refuse("treatment %s needs at least one spelling", r.ID)
	}
	var adapters []string
	spellings := map[string][]string{}
	for _, sp := range r.Spellings {
		if err := check(sp, sp.Adapter+"="+sp.Pattern); err != nil {
			return nil, err
		}
		if _, seen := spellings[sp.Adapter]; !seen {
			adapters = append(adapters, sp.Adapter)
		}
		spellings[sp.Adapter] = append(spellings[sp.Adapter], sp.Pattern)
	}
	file := path.Join(p.Config.Content, retired.File)
	for _, t := range p.Retired {
		if t.ID == r.ID {
			return nil, refuse("treatment %s is already retired (%s:%d)", r.ID, t.File, t.Line)
		}
	}
	// Append the entry to the file's list, keeping what is there.
	var doc yaml.Node
	if src, ok := p.Sources[file]; ok {
		if err := yaml.Unmarshal(src, &doc); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
	}
	if doc.Kind == 0 {
		doc = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.SequenceNode, Tag: "!!seq"}}}
	}
	seq := doc.Content[0]
	if seq.Kind != yaml.SequenceNode {
		return nil, refuse("%s is not a list of treatments", file)
	}
	entry := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	add := func(k string, v *yaml.Node) { entry.Content = append(entry.Content, scalar(k), v) }
	add("id", scalar(r.ID))
	if r.Ruling != "" {
		add("ruling", scalar(r.Ruling))
	}
	if r.Marker != "" {
		add("marker", scalar(r.Marker))
	}
	sp := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	for _, a := range adapters {
		list := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		for _, re := range spellings[a] {
			list.Content = append(list.Content, scalar(re))
		}
		sp.Content = append(sp.Content, scalar(a), list)
	}
	add("spellings", sp)
	seq.Content = append(seq.Content, entry)
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	out, err := format.YAML(buf.Bytes())
	if err != nil {
		return nil, err
	}
	files := map[string][]byte{file: out}
	np, nds, err := p.Reload(rename.Overlay(p.FS, files))
	if err != nil {
		return nil, err
	}
	if np == nil || slices.ContainsFunc(nds, func(d diag.Diagnostic) bool { return d.Severity == diag.Error }) {
		return nil, &Refusal{Diagnostics: nds}
	}
	if !slices.ContainsFunc(np.Retired, func(t retired.Treatment) bool { return t.ID == r.ID }) {
		return nil, errors.New(file + ": the new treatment did not load")
	}
	res, err := consumer.Scan(np)
	if err != nil {
		return nil, fmt.Errorf("scan consumers: %w", err)
	}
	pl := &Plan{File: file, Files: files, Uses: []Use{}}
	for _, pr := range res.Problems {
		if pr.Kind == consumer.RetiredSpelling && pr.Treatment == r.ID {
			pl.Uses = append(pl.Uses, Use{pr.Platform, pr.File, pr.Line, pr.Col, pr.Raw})
		}
	}
	return pl, nil
}

func scalar(v string) *yaml.Node { return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v} }
