// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package report

import (
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/consumer"
	"github.com/c65llc/airframe/internal/lint"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

// UsageRef is one consumer read of a token. A read of a component-tier
// token carries exactly one of Owner and Shared: Shared (true) when the
// component is shared, so any file may read it; otherwise Owner, whether
// the file may read it as one of the component's owners (lint.CanRead).
type UsageRef struct {
	Platform string `json:"platform"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Col      int    `json:"col"`
	Raw      string `json:"raw"`
	Via      string `json:"via"`
	Owner    *bool  `json:"owner,omitempty"`
	Shared   bool   `json:"shared,omitempty"`
}

// UsageAlias is a token whose value (Key: "default" or a mode key) aliases
// the token directly.
type UsageAlias struct {
	Name string `json:"name"`
	Key  string `json:"key"`
	// Part is the composite part that aliases the token (fontSize), or
	// "" when the whole value does.
	Part string `json:"part,omitempty"`
	File string `json:"file"`
	Line int    `json:"line"`
}

// Usages is everything usages reports about one token.
type Usages struct {
	Name       string         `json:"name"`
	Tier       string         `json:"tier"`
	Component  string         `json:"component"`
	References []UsageRef     `json:"references"`
	AliasedBy  []UsageAlias   `json:"aliasedBy"`
	Layer      string         `json:"layer,omitempty"`
	Impact     *[]UsageImpact `json:"impact,omitempty"`
}

// DescribeUsages gathers the reads and direct aliases of t. platform, when
// not empty, keeps only that platform's consumer reads. The error is the
// consumer scan's I/O failure.
func DescribeUsages(p *project.Project, t *tokens.Token, platform string) (Usages, error) {
	u := Usages{Name: t.Name, Tier: t.Tier, Component: t.Component, Layer: p.LayerName(t), References: []UsageRef{}, AliasedBy: []UsageAlias{}}
	res, err := consumer.Scan(p)
	if err != nil {
		return u, err
	}
	for _, r := range res.Refs {
		if r.Token != t.Name || (platform != "" && r.Platform != platform) {
			continue
		}
		u.References = append(u.References, usageReference(p, t, r))
	}
	for _, name := range p.Tokens.Order {
		o := p.Tokens.Tokens[name]
		keys, vals := o.Values()
		for i, v := range vals {
			for _, r := range v.Refs() {
				if r.Target() != t.Name {
					continue
				}
				key := "default"
				if keys[i] != "" {
					key = string(keys[i])
				}
				u.AliasedBy = append(u.AliasedBy, UsageAlias{Name: o.Name, Key: key, Part: r.Part, File: p.Tokens.FileOf(v), Line: r.V.Line})
			}
		}
	}
	slices.SortFunc(u.AliasedBy, func(a, b UsageAlias) int {
		return strings.Compare(a.Name+"\x00"+a.Key+"\x00"+a.Part, b.Name+"\x00"+b.Key+"\x00"+b.Part)
	})
	return u, nil
}

// UsageCounts counts direct consumer reads with one project scan.
func UsageCounts(p *project.Project) (map[string]int, error) {
	res, err := consumer.Scan(p)
	if err != nil {
		return nil, err
	}
	counts := map[string]int{}
	for _, r := range res.Refs {
		if p.Tokens != nil && p.Tokens.Tokens[r.Token] != nil {
			counts[r.Token]++
		}
	}
	return counts, nil
}

func usageReference(p *project.Project, t *tokens.Token, r consumer.Reference) UsageRef {
	u := UsageRef{Platform: r.Platform, File: r.File, Line: r.Line, Col: r.Col, Raw: r.Raw, Via: r.Via}
	if t == nil || t.Tier != "component" {
		return u
	}
	if comp := p.Components[t.Component]; comp != nil && comp.Shared {
		u.Shared = true
	} else {
		ok, _ := lint.CanRead(p, r.File, t)
		u.Owner = &ok
	}
	return u
}
