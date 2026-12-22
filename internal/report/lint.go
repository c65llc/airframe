// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package report

import (
	"slices"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/lint"
	"github.com/c65llc/airframe/internal/project"
)

// Lint is lint's result for a project as project.Load left it: the rules'
// findings, or for a project that did not load (p nil) its load
// diagnostics alone. res.Err is set when an I/O failure left the findings
// incomplete.
func Lint(p *project.Project, ds []diag.Diagnostic, opts lint.Options) lint.Result {
	if p == nil {
		return LoadOnly(ds)
	}
	res := lint.Run(p, ds, opts)
	nameSubjects(p, res.Diagnostics)
	return res
}

// nameSubjects sets each finding's Component or Token: the component whose
// file it is in, or the token whose declaration or mode value its path names
// in a token file. Any other finding keeps both empty.
func nameSubjects(p *project.Project, ds []diag.Diagnostic) {
	components := map[string]string{}
	for id, c := range p.Components {
		components[c.File] = id
	}
	tokenFiles := map[string]bool{}
	if p.Tokens != nil {
		for _, t := range p.Tokens.Tokens {
			tokenFiles[t.File] = true
			// A mode's values may live in a file of their own (a theme), which declares no token.
			_, values := t.Values()
			for _, v := range values {
				tokenFiles[p.Tokens.FileOf(v)] = true
			}
		}
	}
	for i := range ds {
		d := &ds[i]
		if id, ok := components[d.File]; ok {
			d.Component = id
			continue
		}
		if tokenFiles[d.File] && d.Path != "" {
			if t := LookupToken(p.Tokens, d.Path); t != nil {
				d.Token = t.Name
			}
		}
	}
}

// LoadOnly is the lint result of a project that did not load: its load
// diagnostics, every one an error, and no tallies since no rule ran.
func LoadOnly(ds []diag.Diagnostic) lint.Result {
	res := lint.Result{Diagnostics: slices.Clone(ds), Exemptions: []lint.Exemption{}}
	for i := range res.Diagnostics {
		res.Diagnostics[i].Docs = diag.DocsURL(res.Diagnostics[i].Rule)
		res.Errors++
	}
	diag.Sort(res.Diagnostics)
	return res
}
