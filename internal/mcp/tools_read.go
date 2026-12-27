// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/find"
	"github.com/c65llc/airframe/internal/lint"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/report"
	"github.com/c65llc/airframe/internal/specimen"
	"github.com/c65llc/airframe/internal/tokendiff"
	"github.com/c65llc/airframe/internal/tokens"
)

// The read tools return what the matching command prints with --json,
// byte for byte, built by the same code (internal/report, find, lint,
// tokendiff, specimen): an agent and a person see one answer.

// fileProperty is the argument naming a consumer file.
var fileProperty = str("A consumer file, as a path from the project root such as web/src/button/Button.tsx: never absolute, never with .. or a backslash.")

// readTools are the read tools, in the order tools/list gives them.
var readTools = []tool{
	{
		name: "airframe_find", title: "Find tokens",
		description: "Rank the tokens that match a free-text query by their names, descriptions and components, as airframe find --json does: an array of {name, tier, type, value, description, score, why}, best first, empty when nothing matches. Use it to find the role token before styling anything. With file, keep only the tokens that file may read, each with why.",
		input: object([]string{"query"}, map[string]any{
			"query":   str("What the token is for, in words, such as \"muted text on cards\"."),
			"file":    fileProperty,
			"type":    str("Keep only tokens of this DTCG type, such as color or dimension."),
			"limit":   integer("Return at most this many hits. Default: 10."),
			"retired": boolean("Include retired tokens. Default: false."),
		}),
		run: findTool,
	},
	{
		name: "airframe_show", title: "Show a token or a component",
		description: "One token as airframe show --json prints it (name, tier, component, type, description, and each value per mode key with its alias chain), or, for a component, its noun, description, rulings, tokens, variants, owners, implementations, hosts and consumer files. A name that is both is the token unless component is true. The result adds recordVersion, the version of the record's source, to pass back as baseVersion when editing it.",
		input: object([]string{"name"}, map[string]any{
			"name":          str("A token name, with - or the DTCG path's . (accent-bg or accent.bg), or a component ID."),
			"component":     boolean("Show the component of that name, even when a token has it too."),
			"includeInputs": boolean("Include version-1 actual read inputs from the same owned load. Refuses unavailable, changed or incomplete sources without fetching. Default: false."),
		}),
		run: showTool,
	},
	{
		name: "airframe_usages", title: "List a token's usages",
		description: "Every consumer read of a token, direct or through a wrapper (platform, file, line, col, the text read, and for a component token whether the file is one of its owners), and the tokens whose values alias it, as airframe usages --json prints them.",
		input: object([]string{"token"}, map[string]any{
			"token":      str("The token name, such as accent-bg."),
			"platform":   str("List only the reads in this configured platform, such as web."),
			"transitive": boolean("Include downstream tokens, dependency chains and their consumer reads in each effective mode context."),
			"context":    str("With transitive, restrict axes with an axis:value mode key, such as appearance:dark."),
		}),
		run: usagesTool,
	},
	{
		name: "airframe_can_read", title: "Check a token read",
		description: "Whether a consumer file may read a token under the project's tier and owner rules, and why: {\"allowed\": true|false, \"why\": \"…\"}. Check before adding a read; lint reports a read that is not allowed.",
		input: object([]string{"file", "token"}, map[string]any{
			"file":  fileProperty,
			"token": str("The token name, such as button-bg."),
		}),
		run: canReadTool,
	},
	{
		name: "airframe_lint", title: "Lint the project",
		description: "Check the project as airframe lint --json does and return its report: {\"version\":1,\"errors\":[…],\"warnings\":[…]}, each finding with rule, severity, file, line, message and docs. A project that does not load reports why. Act on the rule, not the wording; airframe_rules lists the rules.",
		input:       object(nil, map[string]any{}),
		run:         lintTool,
	},
	{
		name: "airframe_diff", title: "Diff the tokens between git refs",
		description: "How the tokens changed from git ref base to ref head, or to the working tree when head is left out, as airframe diff --format json prints it: {version, from, to, added, removed, renamed, changed}. It reads git's objects and checks nothing out. A ref that starts with - is refused.",
		input: object([]string{"base"}, map[string]any{
			"base": str("The git ref to compare from, such as main, v1.2.0 or HEAD~1."),
			"head": str("The git ref to compare to. Default: the working tree."),
		}),
		run: diffTool,
	},
	{
		name: "airframe_specimen", title: "Draw a specimen sheet",
		description: "One of the colour, type and spacing sheets airframe specimen writes, as SVG text, the same bytes. A project whose platforms fan out (one output per value of a mode axis) draws one set per value: pass variant, that value.",
		input: object([]string{"sheet"}, map[string]any{
			"sheet":   enum("The sheet to draw.", "colors", "type", "spacing"),
			"variant": str("The fan-out value whose sheet to draw, as in the file name colors-<variant>.svg. Leave it out for a project that does not fan out."),
		}),
		run: specimenTool,
	},
	{
		name: "airframe_contrast", title: "Check the contrast pairs",
		description: "The contrast matrix as airframe contrast --json prints it: an array of {invariant, fg, bg, context, ratio, ratioText, min, pass}, one cell per contrast invariant in invariants.yaml and context over its forEach axes (context \"\" when it has none), in file order; empty when none is declared. When the invariant's bg is a stack of translucent layers, bg is the top layer, stack lists every layer bottom first and composite is the #rrggbb they composite to in sRGB; a cell whose bottom layer is translucent has ratio 0 and a problem saying so. A cell that does not pass is a contrast-below finding in airframe_lint.",
		input:       object(nil, map[string]any{}),
		run:         contrastTool,
	},
	{
		name: "airframe_rules", title: "List lint rules",
		description: "Every rule ID as airframe rules --json lists it: {\"version\":1,\"rules\":[…]}, each with its kind (check, load or build), default severity, summary and documentation page.",
		input:       object(nil, map[string]any{}),
		run:         rulesTool,
	},
}

// lookup finds the token name, refusing one there is none of. The message
// suggests no near name: a name is project content, and errors are not
// fenced.
func lookup(p *project.Project, name string) (*tokens.Token, error) {
	t := report.LookupToken(p.Tokens, name)
	if t == nil {
		return nil, voiced(fmt.Sprintf("unknown token %q; find finds tokens", name), fmt.Sprintf("unknown token %q; airframe_find finds tokens", name))
	}
	return t, nil
}

// FindArgs are airframe_find's arguments.
type FindArgs struct {
	Query   string  `json:"query"`
	File    *string `json:"file"`
	Type    string  `json:"type"`
	Limit   *int    `json:"limit"`
	Retired bool    `json:"retired"`
}

// Find is airframe_find on the project in fsys: find --json's hits, [] for
// none.
func Find(fsys fs.FS, a FindArgs) ([]find.Hit, error) {
	return findIn(fsys, "", a)
}

// findIn is Find with the app's absolute directory, "" when unknown.
func findIn(fsys fs.FS, dir string, a FindArgs) ([]find.Hit, error) {
	switch {
	case strings.TrimSpace(a.Query) == "":
		return nil, failf("query is required: what the token is for, in words")
	case len(find.Words(a.Query)) == 0:
		return nil, failf("the query %q has no words to search for", a.Query)
	case a.Limit != nil && *a.Limit < 1:
		return nil, failf("limit must be a positive number, not %d", *a.Limit)
	}
	opts := find.Options{Type: a.Type, Retired: a.Retired}
	if a.Limit != nil {
		opts.Limit = *a.Limit
	}
	if a.File != nil {
		file, err := projectFile("file", *a.File)
		if err != nil {
			return nil, err
		}
		opts.File = file
	}
	p, _, err := loadIn(fsys, dir)
	if err != nil {
		return nil, err
	}
	hits := find.Rank(p, a.Query, opts)
	if hits == nil {
		hits = []find.Hit{} // find --json prints [] for none
	}
	return hits, nil
}

func findTool(s *server, raw json.RawMessage) (toolResult, error) {
	var a FindArgs
	if err := decodeArgs(raw, &a); err != nil {
		return toolResult{}, err
	}
	dir, err := s.absDir()
	if err != nil {
		return toolResult{}, err
	}
	hits, err := findIn(s.fsys, dir, a)
	if err != nil {
		return toolResult{}, forMCP(err)
	}
	// The fenced text is find --json's array; structuredContent, which MCP
	// makes an object, holds it as hits.
	r := fencedJSON(encodeJSON(hits))
	r.Structured = encodeJSON(struct {
		Hits []find.Hit `json:"hits"`
	}{hits})
	return r, nil
}

// ShowArgs are airframe_show's arguments.
type ShowArgs struct {
	// IncludeInputs adds qualified actual reads; omitted/false preserves legacy output.
	IncludeInputs bool   `json:"includeInputs,omitempty"`
	Name          string `json:"name"`
	Component     bool   `json:"component"`
}

// Shown is airframe_show's result: show --json's token or component
// (exactly one is set), with the record's version after its keys.
type Shown struct {
	Token         *report.Token
	Component     *report.Component
	RecordVersion string
	// ReadInputs is present only after an opted-in owned load validates completely.
	ReadInputs *ShowReadInputs
}

// MarshalJSON writes the shown record's keys, then recordVersion. It does
// not escape HTML, so an encoder that does not either (encodeJSON) writes
// the record's text as it is.
func (s Shown) MarshalJSON() ([]byte, error) {
	var v any
	if s.Token != nil {
		v = struct {
			report.Token
			RecordVersion string          `json:"recordVersion"`
			ReadInputs    *ShowReadInputs `json:"readInputs,omitempty"`
		}{*s.Token, s.RecordVersion, s.ReadInputs}
	} else {
		v = struct {
			report.Component
			RecordVersion string          `json:"recordVersion"`
			ReadInputs    *ShowReadInputs `json:"readInputs,omitempty"`
		}{*s.Component, s.RecordVersion, s.ReadInputs}
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(b.Bytes(), []byte("\n")), nil
}

// Show is airframe_show on the project in fsys.
func Show(fsys fs.FS, a ShowArgs) (Shown, error) {
	return showIn(fsys, "", a)
}

// showIn is Show with the app's absolute directory, "" when unknown.
func showIn(fsys fs.FS, dir string, a ShowArgs) (Shown, error) {
	if a.Name == "" {
		return Shown{}, failf("name is required: a token name or a component ID")
	}
	if a.IncludeInputs {
		return showWithInputs(fsys, dir, a)
	}
	p, _, err := loadIn(fsys, dir)
	if err != nil {
		return Shown{}, err
	}
	return describeShown(p, a)
}

// describeShown is shared so ordinary and qualified reads produce the same record.
func describeShown(p *project.Project, a ShowArgs) (Shown, error) {
	c := p.Components[a.Name]
	var t *tokens.Token
	if !a.Component {
		t = report.LookupToken(p.Tokens, a.Name)
	}
	switch {
	case t != nil:
		shown := report.DescribeToken(p.Tokens, t)
		shown.Layer = p.LayerName(t)
		return Shown{Token: &shown, RecordVersion: tokenVersion(p, t)}, nil
	case c != nil:
		shown, err := report.DescribeComponent(p, c)
		if err != nil {
			return Shown{}, err
		}
		return Shown{Component: &shown, RecordVersion: componentVersion(p, c)}, nil
	case a.Component:
		return Shown{}, failf("unknown component %q; components are the files in <content>/components", a.Name)
	}
	return Shown{}, voiced(fmt.Sprintf("unknown token or component %q; find finds tokens", a.Name),
		fmt.Sprintf("unknown token or component %q; airframe_find finds tokens", a.Name))
}

func showTool(s *server, raw json.RawMessage) (toolResult, error) {
	var a ShowArgs
	if err := decodeArgs(raw, &a); err != nil {
		return toolResult{}, err
	}
	dir, err := s.absDir()
	if err != nil {
		return toolResult{}, err
	}
	shown, err := showIn(s.fsys, dir, a)
	if err != nil {
		if a.IncludeInputs {
			return toolResult{}, err
		}
		return toolResult{}, forMCP(err)
	}
	if a.IncludeInputs {
		result, err := qualifiedShowResult(shown)
		if err != nil {
			return toolResult{}, &showInputsError{cause: err}
		}
		return result, nil
	}
	return fencedJSON(encodeJSON(shown)), nil
}

// UsagesArgs are airframe_usages's arguments.
type UsagesArgs struct {
	Token      string `json:"token"`
	Platform   string `json:"platform"`
	Transitive bool   `json:"transitive"`
	Context    string `json:"context"`
}

// Usages is airframe_usages on the project in fsys.
func Usages(fsys fs.FS, a UsagesArgs) (report.Usages, error) {
	return usagesIn(fsys, "", a)
}

// usagesIn is Usages with the app's absolute directory, "" when unknown.
func usagesIn(fsys fs.FS, dir string, a UsagesArgs) (report.Usages, error) {
	if a.Context != "" && !a.Transitive {
		return report.Usages{}, failf("context requires transitive: enable transitive to restrict the impact report")
	}
	if a.Token == "" {
		return report.Usages{}, failf("token is required: the token name, such as accent-bg")
	}
	p, _, err := loadIn(fsys, dir)
	if err != nil {
		return report.Usages{}, err
	}
	t, err := lookup(p, a.Token)
	if err != nil {
		return report.Usages{}, err
	}
	if a.Platform != "" && !slices.ContainsFunc(p.Config.Platforms, func(pl config.Platform) bool { return pl.Name == a.Platform }) {
		return report.Usages{}, failf("unknown platform %q; airframe.yaml names the platforms", a.Platform)
	}
	u, err := report.DescribeUsages(p, t, a.Platform)
	if err != nil || !a.Transitive {
		return u, err
	}
	impact, err := report.DescribeImpact(p, t, a.Platform, a.Context)
	if err != nil {
		return report.Usages{}, err
	}
	u.Impact = &impact
	return u, nil
}

func usagesTool(s *server, raw json.RawMessage) (toolResult, error) {
	var a UsagesArgs
	if err := decodeArgs(raw, &a); err != nil {
		return toolResult{}, err
	}
	dir, err := s.absDir()
	if err != nil {
		return toolResult{}, err
	}
	u, err := usagesIn(s.fsys, dir, a)
	if err != nil {
		return toolResult{}, forMCP(err)
	}
	return fencedJSON(encodeJSON(u)), nil
}

// CanReadArgs are airframe_can_read's arguments.
type CanReadArgs struct {
	File  string `json:"file"`
	Token string `json:"token"`
}

// CanReadResult is airframe_can_read's result.
type CanReadResult struct {
	Allowed bool   `json:"allowed"`
	Why     string `json:"why"`
}

// CanRead is airframe_can_read on the project in fsys.
func CanRead(fsys fs.FS, a CanReadArgs) (CanReadResult, error) {
	return canReadIn(fsys, "", a)
}

// canReadIn is CanRead with the app's absolute directory, "" when unknown.
func canReadIn(fsys fs.FS, dir string, a CanReadArgs) (CanReadResult, error) {
	file, err := projectFile("file", a.File)
	if err != nil {
		return CanReadResult{}, err
	}
	if a.Token == "" {
		return CanReadResult{}, failf("token is required: the token name, such as button-bg")
	}
	p, _, err := loadIn(fsys, dir)
	if err != nil {
		return CanReadResult{}, err
	}
	t, err := lookup(p, a.Token)
	if err != nil {
		return CanReadResult{}, err
	}
	allowed, why := lint.CanRead(p, file, t)
	return CanReadResult{allowed, why}, nil
}

func canReadTool(s *server, raw json.RawMessage) (toolResult, error) {
	var a CanReadArgs
	if err := decodeArgs(raw, &a); err != nil {
		return toolResult{}, err
	}
	dir, err := s.absDir()
	if err != nil {
		return toolResult{}, err
	}
	r, err := canReadIn(s.fsys, dir, a)
	if err != nil {
		return toolResult{}, forMCP(err)
	}
	return fencedJSON(encodeJSON(r)), nil
}

func lintTool(s *server, raw json.RawMessage) (toolResult, error) {
	if err := decodeArgs(raw, &struct{}{}); err != nil {
		return toolResult{}, err
	}
	// As lint --json: a project that did not load reports why.
	dir, err := s.absDir()
	if err != nil {
		return toolResult{}, err
	}
	p, ds, err := project.LoadWith(s.fsys, project.DefaultBase, dir)
	if err != nil {
		return toolResult{}, err
	}
	res := report.Lint(p, ds, lint.Options{})
	if res.Err != nil { // an I/O failure: the findings are incomplete
		return toolResult{}, res.Err
	}
	var b bytes.Buffer
	_ = diag.WriteJSON(&b, res.Diagnostics) // a bytes.Buffer never fails a write
	return fencedJSON(b.Bytes()), nil
}

func diffTool(s *server, raw json.RawMessage) (toolResult, error) {
	var a struct {
		Base string  `json:"base"`
		Head *string `json:"head"`
	}
	if err := decodeArgs(raw, &a); err != nil {
		return toolResult{}, err
	}
	if a.Base == "" {
		return toolResult{}, failf("base is required: the git ref to compare from, such as main")
	}
	refs := []string{a.Base}
	if a.Head != nil {
		refs = append(refs, *a.Head) // an empty head is refused by the ref checks, as the CLI refuses it
	}
	if s.opts.Git == nil {
		return toolResult{}, failf("airframe_diff is not available in this server: it was started without git")
	}
	c, err := s.opts.Git.Diff(s.dir, s.fsys, refs)
	if err != nil {
		return toolResult{}, err
	}
	var b bytes.Buffer
	_ = tokendiff.WriteJSON(&b, c.Diff, c.From, c.To) // a bytes.Buffer never fails a write
	return fencedJSON(b.Bytes()), nil
}

// sheets are the specimen sheets, as their files begin.
var sheets = []string{"colors", "type", "spacing"}

// SpecimenArgs are airframe_specimen's arguments.
type SpecimenArgs struct {
	Sheet   string `json:"sheet"`
	Variant string `json:"variant"`
}

// Specimen is airframe_specimen on the project in fsys: the sheet's SVG.
func Specimen(fsys fs.FS, a SpecimenArgs) (string, error) {
	return specimenIn(fsys, "", a)
}

// specimenIn is Specimen with the app's absolute directory, "" when unknown.
func specimenIn(fsys fs.FS, dir string, a SpecimenArgs) (string, error) {
	if !slices.Contains(sheets, a.Sheet) {
		return "", failf("invalid sheet %q; use colors, type or spacing", a.Sheet)
	}
	p, ds, err := loadIn(fsys, dir)
	if err != nil {
		return "", err
	}
	// As the CLI: drawing a partly read project would leave tokens out.
	if hasErrors(ds) {
		return "", voiced("the project has load errors, so no sheet was drawn; run lint for details",
			"the project has load errors, so no sheet was drawn; airframe_lint reports them: fix them, then retry")
	}
	drawn, err := specimen.Render(p)
	if err != nil {
		return "", err
	}
	name := a.Sheet + ".svg"
	if a.Variant != "" {
		name = a.Sheet + "-" + a.Variant + ".svg"
	}
	if svg, ok := drawn[name]; ok {
		return string(svg), nil
	}
	_, flat := drawn[a.Sheet+".svg"]
	switch {
	case a.Variant == "":
		return "", failf("this project draws one %s sheet per fan-out value: pass variant, such as the value in a file name airframe specimen writes", a.Sheet)
	case flat:
		return "", failf("no %s sheet for variant %q; this project does not fan out, so leave variant out", a.Sheet, a.Variant)
	}
	return "", failf("no %s sheet for variant %q; pass a fan-out value of this project", a.Sheet, a.Variant)
}

func specimenTool(s *server, raw json.RawMessage) (toolResult, error) {
	var a SpecimenArgs
	if err := decodeArgs(raw, &a); err != nil {
		return toolResult{}, err
	}
	dir, err := s.absDir()
	if err != nil {
		return toolResult{}, err
	}
	svg, err := specimenIn(s.fsys, dir, a)
	if err != nil {
		return toolResult{}, forMCP(err)
	}
	return fencedSVG(svg), nil
}

func contrastTool(s *server, raw json.RawMessage) (toolResult, error) {
	if err := decodeArgs(raw, &struct{}{}); err != nil {
		return toolResult{}, err
	}
	dir, err := s.absDir()
	if err != nil {
		return toolResult{}, err
	}
	p, _, err := loadIn(s.fsys, dir)
	if err != nil {
		return toolResult{}, forMCP(err)
	}
	cells := lint.Matrix(p)
	// The fenced text is contrast --json's array; structuredContent, which
	// MCP makes an object, holds it as cells.
	r := fencedJSON(encodeJSON(cells))
	r.Structured = encodeJSON(struct {
		Cells []lint.ContrastCell `json:"cells"`
	}{cells})
	return r, nil
}

func rulesTool(_ *server, raw json.RawMessage) (toolResult, error) {
	if err := decodeArgs(raw, &struct{}{}); err != nil {
		return toolResult{}, err
	}
	return fencedJSON(encodeJSON(report.Rules())), nil
}
