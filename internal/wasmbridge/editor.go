// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package wasmbridge

import (
	"cmp"
	"slices"
	"strings"
	"unicode/utf16"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/consumer"
	"github.com/c65llc/airframe/internal/css"
	"github.com/c65llc/airframe/internal/cssvalue"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/lint"
	"github.com/c65llc/airframe/internal/mcp"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/report"
	"github.com/c65llc/airframe/internal/tokendiff"
	"github.com/c65llc/airframe/internal/tokens"
)

// The editor's three questions about one consumer file, for the VS Code
// extension: where its references are (refs), which tokens it may write
// and how (complete), and which tokens a literal in it means (literals).
// Each answers from the same code lint does: the consumer scanner,
// lint.CanRead and the cssvalue.Equal that fallback-literal compares with.

// Ref is one token reference in a file, as consumer.Scan finds it. Line
// is 1-based; Col and EndCol are 1-based UTF-16 columns, the unit an
// editor counts in, with EndCol just past Raw. Token is "" for a
// reference that resolves to none; Via is "direct" or "wrapper:<root>".
type Ref struct {
	Line     int    `json:"line"`
	Col      int    `json:"col"`
	EndCol   int    `json:"endCol"`
	Raw      string `json:"raw"`
	Token    string `json:"token"`
	Via      string `json:"via"`
	Platform string `json:"platform"`
}

// refs is every reference consumer.Scan finds in file, in order, read by
// consumer.ScanFile, which finds the same in that file and reads no other
// for its references. A file
// two platforms scan is listed once, for the first platform in config
// order; a file no platform scans has none.
func refs(f Files, file string) ([]Ref, error) {
	p, _, err := f.load()
	if err != nil {
		return nil, err
	}
	res, err := consumer.ScanFile(p, file)
	if err != nil {
		return nil, err
	}
	order := map[string]int{}
	for i, pl := range p.Config.Platforms {
		order[pl.Name] = i
	}
	lines := strings.Split(f[file], "\n")
	out := []Ref{}
	for _, r := range res.Refs {
		if r.File != file {
			continue
		}
		line := ""
		if r.Line-1 < len(lines) {
			line = lines[r.Line-1]
		}
		col := utf16Col(line, r.Col)
		out = append(out, Ref{
			Line: r.Line, Col: col, EndCol: col + len(utf16.Encode([]rune(r.Raw))),
			Raw: r.Raw, Token: r.Token, Via: r.Via, Platform: r.Platform,
		})
	}
	slices.SortStableFunc(out, func(a, b Ref) int {
		return cmp.Or(cmp.Compare(a.Line, b.Line), cmp.Compare(a.Col, b.Col), cmp.Compare(order[a.Platform], order[b.Platform]))
	})
	return slices.CompactFunc(out, func(a, b Ref) bool { return a.Line == b.Line && a.Col == b.Col && a.Raw == b.Raw }), nil
}

// utf16Col is byte column col (1-based) of line as a UTF-16 column.
func utf16Col(line string, col int) int {
	end := min(max(col-1, 0), len(line))
	return len(utf16.Encode([]rune(line[:end]))) + 1
}

// Completion is one token a file may read, written as it reads it:
// Spelling is the whole reference, and Stems the text that opens it, any
// of which a completion may follow. Via is "direct", or "wrapper:<root>"
// for a read through a wrapper root. Value and Hex are its base value,
// as values gives them.
type Completion struct {
	Token       string   `json:"token"`
	Spelling    string   `json:"spelling"`
	Stems       []string `json:"stems"`
	Via         string   `json:"via"`
	Tier        string   `json:"tier"`
	Type        string   `json:"type"`
	Description string   `json:"description"`
	Value       string   `json:"value"`
	Hex         string   `json:"hex,omitempty"`
}

// spelling is how the consumer file file writes references on its
// platform: its adapter and the platform's base names in that adapter's
// format, by token, with the XAML resources read with ThemeResource.
type spelling struct {
	p       *project.Project
	pl      config.Platform
	adapter string
	names   map[string]string // token → base name
	themed  map[string]bool
}

// spellingFor is file's spelling, or false when no platform scans it.
func spellingFor(p *project.Project, file string) (*spelling, bool, error) {
	pl, ok := consumer.PlatformOf(p, file)
	if !ok {
		return nil, false, nil
	}
	s := &spelling{p: p, pl: pl, adapter: consumer.AdapterOf(pl, file), names: map[string]string{}}
	if s.adapter == "" {
		return s, true, nil
	}
	format := consumer.Format(pl, file)
	vs, err := emit.ReferenceVariants(p, pl, format)
	if err != nil {
		return nil, false, err
	}
	for v, name := range emit.VariantNames(vs) {
		if v.Token != "" && v.Key == "" {
			s.names[v.Token] = name
		}
	}
	if s.adapter == "xaml" {
		if s.themed, err = emit.XAMLThemed(p, pl); err != nil {
			return nil, false, err
		}
	}
	return s, true, nil
}

// direct is how the file writes a direct reference to token, or "" when
// its platform emits no name for it.
func (s *spelling) direct(token string) (string, []string) {
	name, ok := s.names[token]
	if !ok {
		return "", nil
	}
	return consumer.Spelling(s.p.Config, s.adapter, name, s.themed[name])
}

// complete is every token file may read (lint.CanRead), retired ones
// aside, as its adapter spells it, in token order; then every read through
// the platform's wrapper roots of a token it may read. A file no platform
// scans has none.
func complete(f Files, file string) ([]Completion, error) {
	p, _, err := f.load()
	if err != nil {
		return nil, err
	}
	out := []Completion{}
	s, ok, err := spellingFor(p, file)
	if err != nil || !ok || p.Tokens == nil {
		return out, err
	}
	readable := func(name string) (*tokens.Token, bool) {
		t := p.Tokens.Tokens[name]
		if t == nil || t.Retired {
			return nil, false
		}
		allowed, _ := lint.CanRead(p, file, t)
		return t, allowed
	}
	item := func(t *tokens.Token, spelling string, stems []string, via string) Completion {
		v := tokendiff.Resolve(p.Tokens, t.Name, config.Context{})
		return Completion{
			Token: t.Name, Spelling: spelling, Stems: stems, Via: via,
			Tier: t.Tier, Type: t.Type, Description: t.Description, Value: v.Value, Hex: v.Hex,
		}
	}
	for _, name := range p.Tokens.Order {
		t, ok := readable(name)
		if !ok {
			continue
		}
		if sp, stems := s.direct(name); sp != "" {
			out = append(out, item(t, sp, stems, consumer.Direct))
		}
	}
	members, err := consumer.WrapperMembers(p, s.pl)
	if err != nil {
		return nil, err
	}
	for _, m := range members {
		if t, ok := readable(m.Token); ok {
			out = append(out, item(t, consumer.WrapperStem(m.Root)+m.Member, []string{consumer.WrapperStem(m.Root)}, "wrapper:"+m.Root))
		}
	}
	return out, nil
}

// Triggers is where references open, for an editor's completion: each
// adapter's opener (consumer.Openers), and a read through a wrapper root's,
// which opens the same way in a file of any type. It is the same for every
// project, so an editor can ask before it has read one.
type Triggers struct {
	Adapters []consumer.Opener `json:"adapters"`
	Wrapper  WrapperOpens      `json:"wrapper"`
}

// WrapperOpens is where a read through a wrapper root opens, after the
// root, and the characters that trigger completion there.
type WrapperOpens struct {
	Opens    []string `json:"opens"`
	Triggers []string `json:"triggers"`
}

func triggers() Triggers {
	w := consumer.WrapperOpener()
	return Triggers{Adapters: consumer.Openers(), Wrapper: WrapperOpens{Opens: w.Opens, Triggers: w.Triggers}}
}

// Literal is a token whose base value equals a literal, with the
// reference that would replace it in the file, and whether the file may
// read it (lint.CanRead).
type Literal struct {
	Token    string         `json:"token"`
	Spelling string         `json:"spelling"`
	Tier     string         `json:"tier"`
	Value    string         `json:"value"`
	Hex      string         `json:"hex,omitempty"`
	Readable report.CanRead `json:"readable"`
}

// literals is every token, retired ones aside, whose base value (no mode
// set) equals text read as a CSS value, by the cssvalue.Equal that
// fallback-literal compares a fallback with, and that file's adapter can
// spell. Those file may read come first; each group keeps token order. A
// file no platform scans, or text that is blank, has none.
func literals(f Files, file, text string) ([]Literal, error) {
	p, _, err := f.load()
	if err != nil {
		return nil, err
	}
	out := []Literal{}
	text = strings.TrimSpace(text)
	s, ok, err := spellingFor(p, file)
	if err != nil || !ok || p.Tokens == nil || text == "" {
		return out, err
	}
	for _, name := range p.Tokens.Order {
		t := p.Tokens.Tokens[name]
		if t.Retired {
			continue
		}
		sp, _ := s.direct(name)
		if sp == "" {
			continue
		}
		v, err := p.Tokens.Resolve(name, config.Context{})
		if err != nil {
			continue
		}
		val := emit.CSSValue(v)
		if val == "" || !cssvalue.Equal("--"+name, css.Computed{Value: text}, css.Computed{Value: val}) {
			continue
		}
		allowed, why := lint.CanRead(p, file, t)
		shown := tokendiff.Resolve(p.Tokens, name, config.Context{})
		out = append(out, Literal{
			Token: name, Spelling: sp, Tier: t.Tier, Value: shown.Value, Hex: shown.Hex,
			Readable: report.CanRead{Allowed: allowed, Why: why},
		})
	}
	slices.SortStableFunc(out, func(a, b Literal) int {
		switch {
		case a.Readable.Allowed == b.Readable.Allowed:
			return 0
		case a.Readable.Allowed:
			return -1
		}
		return 1
	})
	return out, nil
}

// fileArg is the file argument of refs, complete and literals, checked as
// values checks its own.
func fileArg(file string) (string, error) { return mcp.ProjectFile("file", file) }
