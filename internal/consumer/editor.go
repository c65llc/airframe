// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package consumer

import (
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/project"
)

// What an editor asks of one consumer file: which platform scans it, which
// adapter reads it, and how that adapter spells a reference, so completion
// and a quick fix write exactly what Scan will read back.

// PlatformOf is the platform that scans f as a consumer file: the first, in
// config order, one of whose consumers globs matches it, unless it is a
// generated output or under the content root, which Scan never reads.
func PlatformOf(p *project.Project, f string) (config.Platform, bool) {
	s := &scanner{p: p}
	if s.excluded(f) {
		return config.Platform{}, false
	}
	for _, pl := range p.Config.Platforms {
		if slices.ContainsFunc(pl.Consumers, func(g string) bool { ok, _ := doublestar.Match(g, f); return ok }) {
			return pl, true
		}
	}
	return config.Platform{}, false
}

// AdapterOf is the name of the adapter that reads consumer file f on pl
// (css, swift, kotlin, xaml or cs), or "" when none does there.
func AdapterOf(pl config.Platform, f string) string {
	if a, _ := adapterFor(pl, f); a != nil {
		return a.name
	}
	return ""
}

// Spelling is how a file read by adapter writes a direct reference to an
// emitted name of the adapter's format (--accent, ink, DesignAccent), and
// the stems: the text that opens such a reference, which an editor
// completes after. themed matters to xaml only: a resource in the theme
// dictionaries is read with ThemeResource, any other with StaticResource;
// either stem opens one.
func Spelling(cfg *config.Config, adapter, name string, themed bool) (spelling string, stems []string) {
	switch adapter {
	case "css":
		return "var(" + name + ")", []string{"var(--"}
	case "swift", "kotlin":
		typ := typePartOf(cfg, adapter)
		return typ + "." + name, []string{typ + "."}
	case "xaml":
		kind := "StaticResource"
		if themed {
			kind = "ThemeResource"
		}
		return "{" + kind + " " + name + "}", []string{"{ThemeResource ", "{StaticResource "}
	case "cs":
		return `Resources["` + name + `"]`, []string{`Resources["`}
	}
	return "", nil
}

// typePartOf is the naming template's type part for swift or kotlin, as
// the adapters match it (DesignTokens.{camel} gives DesignTokens).
func typePartOf(cfg *config.Config, format string) string {
	t := cfg.NamingFor(format)
	if i := strings.LastIndex(t, "."); i >= 0 {
		return t[:i]
	}
	return t
}

// WrapperMember is one member a wrapper root reads that stands for a
// token: root.member.
type WrapperMember struct {
	Root, Member, Token string
}

// WrapperMembers are the members pl's wrapper roots read as tokens, as
// Scan resolves them: each map entry naming a token, and for a generated
// wrapper each base name the platform emits (native formats first, then
// css as --<member>; the first format to hold a member wins). A pattern's
// members cannot be listed, so none are. They come in config order, then
// by member.
func WrapperMembers(p *project.Project, pl config.Platform) ([]WrapperMember, error) {
	var out []WrapperMember
	for _, w := range pl.Wrappers {
		if !w.Generated {
			for _, m := range slices.Sorted(maps.Keys(w.Map)) {
				if _, ok := p.Tokens.Tokens[w.Map[m]]; ok {
					out = append(out, WrapperMember{Root: w.Root, Member: m, Token: w.Map[m]})
				}
			}
			continue
		}
		seen := map[string]bool{}
		var ms []WrapperMember
		for _, format := range append(slices.Clone(nativeFormats), "css") {
			if !slices.Contains(pl.Emit, format) {
				continue
			}
			vs, err := emit.ReferenceVariants(p, pl, format)
			if err != nil {
				return nil, err
			}
			for name, v := range vs {
				member := strings.TrimPrefix(name, "--")
				if format == "css" && member == name {
					continue
				}
				if seen[member] {
					continue
				}
				seen[member] = true
				if v.Token == "" || v.Key != "" || !identRE.MatchString(member) {
					continue
				}
				ms = append(ms, WrapperMember{Root: w.Root, Member: member, Token: v.Token})
			}
		}
		slices.SortFunc(ms, func(a, b WrapperMember) int { return strings.Compare(a.Member, b.Member) })
		out = append(out, ms...)
	}
	return out, nil
}

// identRE is a whole identifier, as a wrapper root's member is matched.
var identRE = regexp.MustCompile(`^` + identRune + `$`)
