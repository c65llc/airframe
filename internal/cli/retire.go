// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/consumer"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/format"
	"github.com/c65llc/airframe/internal/ojson"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/rename"
	"github.com/c65llc/airframe/internal/report"
	"github.com/c65llc/airframe/internal/tokens"
	"github.com/c65llc/airframe/internal/treatment"
)

// retireCommand is the retire command; Commands lists it.
var retireCommand = Command{
	Name:    "retire",
	Args:    "[<token>]",
	Short:   "[--dry-run] [<token>] [--treatment ID --spelling A=RE…]",
	Summary: "Mark a token retired and list what lint will then report; or, with --treatment, record a retired treatment and its spellings in retired.yaml.",
	Flags: []Flag{
		{Name: "dry-run", Summary: "print what would change and write nothing"},
		{Name: "treatment", Arg: "ID", Summary: "retire the treatment ID (kebab-case) instead of a token"},
		{Name: "spelling", Arg: "ADAPTER=RE2", Repeat: true, Summary: "with --treatment: a spelling to forbid in ADAPTER's consumer files (css, swift, kotlin, xaml, cs)"},
		{Name: "ruling", Arg: "@ruling:x", Summary: "with --treatment: the ruling that retired it"},
		{Name: "marker", Arg: "M", Summary: "with --treatment: the marker that exempts a use, as <marker>: <reason>"},
	},
}

// reloadWith loads the project as it would be with files replaced.
func reloadWith(p *project.Project, files map[string][]byte) (*project.Project, []diag.Diagnostic, error) {
	return p.Reload(rename.Overlay(p.FS, files))
}

func runRetire(inv *invocation) int {
	treatment := inv.value("treatment")
	extra := len(*inv.lists["spelling"]) > 0 || inv.value("ruling") != "" || inv.value("marker") != ""
	if treatment == "" {
		if len(inv.args) != 1 {
			return inv.usageError("retire takes one token name, or --treatment")
		}
		if extra {
			return inv.usageError("--spelling, --ruling and --marker need --treatment")
		}
		return retireToken(inv, inv.args[0])
	}
	if len(inv.args) != 0 {
		return inv.usageError("retire takes a token name or --treatment, not both")
	}
	if len(*inv.lists["spelling"]) == 0 {
		return inv.usageError("--treatment needs at least one --spelling ADAPTER=RE2")
	}
	return retireTreatment(inv, treatment)
}

// loadForRetire loads the project and refuses (exit 1) one that has errors.
func (inv *invocation) loadForRetire() (string, *project.Project, int) {
	dir, p, ds, err := inv.load()
	if err != nil {
		return "", nil, inv.fail(err)
	}
	if p == nil || hasErrors(ds) {
		diag.WriteText(inv.stderr, ds, nil)
		return "", nil, ExitFindings
	}
	return dir, p, ExitOK
}

// write writes files through os.Root at dir, in name order.
func writeAll(inv *invocation, dir string, files map[string][]byte) int {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return inv.fail(err)
	}
	defer func() { _ = root.Close() }()
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		if err := writeFile(root, n, files[n]); err != nil {
			return inv.fail(err)
		}
	}
	return ExitOK
}

// tokenNode finds t's node in the token file tree root.
func tokenNode(root *ojson.Node, t *tokens.Token) *ojson.Node {
	n := root
	for _, seg := range t.Path {
		if n == nil || n.Kind != ojson.Object {
			return nil
		}
		n = n.Fields[seg]
	}
	if n == nil || n.Kind != ojson.Object {
		return nil
	}
	return n
}

func retireToken(inv *invocation, name string) int {
	dir, p, code := inv.loadForRetire()
	if p == nil {
		return code
	}
	t, suggestion := lookupToken(p.Tokens, name)
	if t == nil {
		msg := "unknown token " + name
		if suggestion != "" {
			msg += "; did you mean " + suggestion + "?"
		}
		_, _ = fmt.Fprintf(inv.stderr, "airframe retire: %s\n", msg)
		return ExitFindings
	}
	if t.Layer == tokens.LayerBase {
		_, _ = fmt.Fprintf(inv.stderr, "airframe retire: %s belongs to %s; retire it there\n", t.Name, p.Base.Name)
		return ExitFindings
	}
	if t.Retired {
		_, _ = fmt.Fprintf(inv.stderr, "airframe retire: %s is already retired\n", t.Name)
		return ExitFindings
	}
	u, err := report.DescribeUsages(p, t, "")
	if err != nil {
		return inv.fail(fmt.Errorf("scan consumers: %w", err))
	}
	root, err := ojson.Parse(bytes.TrimPrefix(p.Sources[t.File], []byte{0xEF, 0xBB, 0xBF}))
	if err != nil {
		return inv.fail(fmt.Errorf("%s: %w", t.File, err))
	}
	node := tokenNode(root, t)
	if node == nil {
		return inv.fail(fmt.Errorf("%s: cannot find token %s at %s", t.File, t.Name, strings.Join(t.Path, ".")))
	}
	ext := node.Fields["$extensions"]
	if ext == nil {
		ext = &ojson.Node{Kind: ojson.Object, Fields: map[string]*ojson.Node{}}
		node.Keys = append(node.Keys, "$extensions")
		node.Fields["$extensions"] = ext
	}
	af := ext.Fields[tokens.Namespace]
	if af == nil {
		af = &ojson.Node{Kind: ojson.Object, Fields: map[string]*ojson.Node{}}
		ext.Keys = append(ext.Keys, tokens.Namespace)
		ext.Fields[tokens.Namespace] = af
	}
	if _, has := af.Fields["retired"]; !has {
		af.Keys = append(af.Keys, "retired")
	}
	af.Fields["retired"] = &ojson.Node{Kind: ojson.Bool, Bool: true}
	out, err := format.Tokens(ojson.Marshal(root, "  "))
	if err != nil {
		return inv.fail(err)
	}
	files := map[string][]byte{t.File: out}
	np, nds, err := reloadWith(p, files)
	if err != nil {
		return inv.fail(err)
	}
	if np == nil || hasErrors(nds) {
		diag.WriteText(inv.stderr, nds, nil)
		return ExitFindings
	}
	if nt := np.Tokens.Tokens[t.Name]; nt == nil || !nt.Retired {
		return inv.fail(fmt.Errorf("%s: retired did not take effect", t.File))
	}
	if c := inv.refuseLinks(dir, files); c != ExitOK {
		return c
	}
	verb := "retired"
	if *inv.bools["dry-run"] {
		verb = "would retire"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s in %s\n", verb, t.Name, t.File)
	writeRetireConsequences(&b, u)
	if !*inv.bools["dry-run"] {
		if c := writeAll(inv, dir, files); c != ExitOK {
			return c
		}
	}
	_, _ = io.WriteString(inv.stdout, b.String())
	return ExitOK
}

// writeRetireConsequences lists what retired-used reports once the token
// is retired: the reads, and the tokens that alias it.
func writeRetireConsequences(b *strings.Builder, u report.Usages) {
	if len(u.References) == 0 && len(u.AliasedBy) == 0 {
		b.WriteString("no reads or aliases: lint will report nothing\n")
		return
	}
	b.WriteString("retired-used will report:\n")
	for _, r := range u.References {
		fmt.Fprintf(b, "  %s  %s:%d:%d  %s", r.Platform, r.File, r.Line, r.Col, r.Raw)
		if r.Via != consumer.Direct {
			fmt.Fprintf(b, "  (via %s)", r.Via)
		}
		b.WriteString("\n")
	}
	if len(u.AliasedBy) > 0 {
		b.WriteString("aliased by:\n")
	}
	for _, a := range u.AliasedBy {
		key := a.Key
		if a.Part != "" {
			key += " " + a.Part
		}
		fmt.Fprintf(b, "  %s  %s  %s:%d\n", a.Name, key, a.File, a.Line)
	}
}

func retireTreatment(inv *invocation, id string) int {
	refuse := func(err error) int {
		var r *treatment.Refusal
		if !errors.As(err, &r) {
			return inv.fail(err)
		}
		if r.Msg != "" {
			_, _ = fmt.Fprintf(inv.stderr, "airframe retire: %s\n", r.Msg)
		}
		diag.WriteText(inv.stderr, r.Diagnostics, nil)
		return ExitFindings
	}
	req := treatment.Request{ID: id, Ruling: inv.value("ruling"), Marker: inv.value("marker")}
	for _, s := range *inv.lists["spelling"] {
		sp, err := treatment.ParseSpelling(s)
		if err != nil {
			return refuse(err)
		}
		req.Spellings = append(req.Spellings, sp)
	}
	dir, p, code := inv.loadForRetire()
	if p == nil {
		return code
	}
	pl, err := treatment.Retire(p, req)
	if err != nil {
		return refuse(err)
	}
	if c := inv.refuseLinks(dir, pl.Files); c != ExitOK {
		return c
	}
	verb := "retired"
	if *inv.bools["dry-run"] {
		verb = "would retire"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s treatment %s in %s\n", verb, id, pl.File)
	for i, u := range pl.Uses {
		if i == 0 {
			b.WriteString("retired-used will report:\n")
		}
		fmt.Fprintf(&b, "  %s  %s:%d:%d  %s\n", u.Platform, u.File, u.Line, u.Col, u.Raw)
	}
	if len(pl.Uses) == 0 {
		b.WriteString("no consumer code spells it: lint will report nothing\n")
	}
	if !*inv.bools["dry-run"] {
		if c := writeAll(inv, dir, pl.Files); c != ExitOK {
			return c
		}
	}
	_, _ = io.WriteString(inv.stdout, b.String())
	return ExitOK
}
