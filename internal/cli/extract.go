// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/extract"
	"github.com/c65llc/airframe/internal/lint"
)

// extractReport is extract --json.
type extractReport struct {
	Board    string           `json:"board"`
	Patterns []extractPattern `json:"patterns"`
	Problems []string         `json:"problems"`
}

type extractPattern struct {
	extract.Pattern
	Modelled bool `json:"modelled"`
}

// runExtract lists the patterns an HTML board repeats.
func runExtract(inv *invocation) int {
	if len(inv.args) != 1 {
		return inv.usageError("extract takes one board")
	}
	if ext := strings.ToLower(path.Ext(inv.args[0])); ext != ".html" && ext != ".htm" {
		return inv.usageError("extract reads HTML boards (.html, .htm); export the comp as HTML, or compare an image comp by eye")
	}
	dir, p, ds, err := inv.load()
	if err != nil {
		return inv.fail(err)
	}
	if p == nil {
		diag.WriteText(inv.stderr, ds, nil)
		return ExitFindings
	}
	rel, err := rootRelative(dir, inv.args[0])
	if err != nil {
		return inv.fail(fmt.Errorf("the board %s is outside the project root %s", inv.args[0], dir))
	}
	src, err := fs.ReadFile(p.FS, rel)
	if err != nil {
		return inv.fail(err)
	}
	patterns, problems := extract.BoardWithSheets(src, func(name string) bool { return p.Tokens != nil && p.Tokens.Tokens[name] != nil }, extract.LocalSheets(p.FS, rel))
	modelled := lint.ModelledKinds(p)
	rep := extractReport{Board: rel, Patterns: []extractPattern{}, Problems: problems}
	if rep.Problems == nil {
		rep.Problems = []string{}
	}
	for _, pt := range patterns {
		rep.Patterns = append(rep.Patterns, extractPattern{pt, pt.Kind != "" && modelled[pt.Kind]})
	}
	for _, pr := range problems {
		_, _ = fmt.Fprintf(inv.stderr, "airframe extract: %s: %s\n", rel, pr)
	}
	if *inv.bools["json"] {
		enc := json.NewEncoder(inv.stdout)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		_ = enc.Encode(rep) // a write error is Main's to report
		return ExitOK
	}
	if len(rep.Patterns) == 0 {
		_, _ = fmt.Fprintf(inv.stdout, "%s repeats no styled class\n", rel)
		return ExitOK
	}
	nameW, valueW := 0, 0
	for _, pt := range rep.Patterns {
		for _, pr := range pt.Props {
			nameW, valueW = max(nameW, len(pr.Name)), max(valueW, len(pr.Value))
		}
	}
	var b strings.Builder
	for i, pt := range rep.Patterns {
		if i > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, ".%s: %s\n", pt.Class, describe(pt))
		for _, pr := range pt.Props {
			fmt.Fprintf(&b, "  %-*s  %-*s  %s\n", nameW, pr.Name, valueW, pr.Value, reads(pr))
		}
	}
	_, _ = fmt.Fprint(inv.stdout, b.String())
	return ExitOK
}

// describe is a pattern's header: its kind, uses, line and whether a
// component models it.
func describe(pt extractPattern) string {
	s := fmt.Sprintf("%d uses from line %d", pt.Uses, pt.Line)
	switch {
	case pt.Kind == "":
		return s
	case pt.Modelled:
		return fmt.Sprintf("%s, %s; a component models %ss", pt.Kind, s, pt.Kind)
	default:
		return fmt.Sprintf("%s, %s; no component models a %s", pt.Kind, s, pt.Kind)
	}
}

// reads says what a property's value reads.
func reads(pr extract.Prop) string {
	var parts []string
	if len(pr.Tokens) > 0 {
		parts = append(parts, "token "+strings.Join(pr.Tokens, ", "))
	}
	if len(pr.Unknown) > 0 {
		parts = append(parts, "not a token: --"+strings.Join(pr.Unknown, ", --"))
	}
	if len(parts) == 0 {
		return "hardcoded"
	}
	return strings.Join(parts, "; ")
}
