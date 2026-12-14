// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package lint

import (
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/extract"
	"github.com/c65llc/airframe/internal/project"
)

// compFiles are the HTML boards airframe.yaml's comps globs match, sorted
// and each once, and how many other files they matched (images, which
// extract cannot read).
func compFiles(p *project.Project) (boards []string, skipped int) {
	seen := map[string]bool{}
	for _, g := range p.Config.Comps {
		// config.Load rejects a bad pattern, the only error Glob returns
		// without WithFailOnIOErrors.
		matches, _ := doublestar.Glob(p.FS, g, doublestar.WithFilesOnly())
		for _, m := range matches {
			if seen[m] {
				continue
			}
			seen[m] = true
			switch strings.ToLower(path.Ext(m)) {
			case ".html", ".htm":
				boards = append(boards, m)
			default:
				skipped++
			}
		}
	}
	slices.Sort(boards)
	return boards, skipped
}

// ModelledKinds are the component kinds p's components name in their ID or
// noun: a component tab-bar models tabs, one whose noun is "Filter chip"
// models chips.
func ModelledKinds(p *project.Project) map[string]bool {
	var names []string
	for _, comp := range p.Components {
		names = append(names, comp.ID, comp.Noun)
	}
	return extract.KindsIn(names)
}

// CSSTokenOf resolves a custom property name (without "--") to the token
// the CSS emitter names that way: the token's name behind the first css
// platform's prefix, or the name itself when no css platform has one.
func CSSTokenOf(p *project.Project) extract.TokenOf {
	prefix := p.Config.WebCSSPrefix()
	return func(property string) (string, bool) {
		name, ok := property, true
		if prefix != "" {
			name, ok = strings.CutPrefix(property, prefix+"-")
		}
		if !ok || p.Tokens == nil || p.Tokens.Tokens[name] == nil {
			return "", false
		}
		return name, true
	}
}

func ruleCompPatternUnmodelled(p *project.Project, c *Context) ([]diag.Diagnostic, diag.Tally) {
	const id = "comp-pattern-unmodelled"
	tally := diag.Tally{Noun: "patterns"}
	if len(p.Config.Comps) == 0 {
		tally.NotApplicable = "no comps in airframe.yaml"
		return nil, tally
	}
	boards, skipped := compFiles(p)
	if len(boards) == 0 {
		tally.NotApplicable = fmt.Sprintf("the comps globs match no HTML board (%d other files, which extract cannot read)", skipped)
		return nil, tally
	}
	modelled := ModelledKinds(p)
	var out []diag.Diagnostic
	for _, f := range boards {
		src, err := fs.ReadFile(p.FS, f)
		if err != nil {
			c.fail(err)
			continue
		}
		tally.Files++
		patterns, _ := extract.BoardWithSheets(src, CSSTokenOf(p), extract.LocalSheets(p.FS, f))
		for _, pt := range patterns {
			tally.Items++
			if pt.Kind == "" || modelled[pt.Kind] {
				continue
			}
			out = append(out, diag.Diagnostic{
				Rule: id, File: f, Line: pt.Line, Docs: diag.DocsURL(id),
				Message: fmt.Sprintf("the comp repeats .%s (a %s, %d uses) but no component models a %s; add one in components/, with the properties airframe extract %s measures",
					pt.Class, pt.Kind, pt.Uses, pt.Kind, f),
			})
		}
	}
	return out, tally
}
