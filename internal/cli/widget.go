// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/format"
	"github.com/c65llc/airframe/internal/widget"
)

// widgetCommand is widget's entry in Commands.
var widgetCommand = Command{
	Name:  "widget",
	Args:  "declare <id>",
	Short: "declare <id> [--from-starboard DIR] [--dry-run]",
	Summary: "Declare a Starboard widget as tokens: one semantic token per style pick of its regions, " +
		"<id>-<region>-<role>, aliasing the token picked and marked with the widget, written to <content>/widgets/<id>.tokens.json.",
	Flags: []Flag{
		{Name: "from-starboard", Arg: "DIR", Summary: "the Starboard project to read the widget from (default: the Airframe project's root)"},
		{Name: "dry-run", Summary: "print the token file and write nothing"},
	},
}

func init() { handlers["widget"] = runWidget }

func runWidget(inv *invocation) int {
	if len(inv.args) == 0 || inv.args[0] != "declare" {
		problem := "missing subcommand"
		if len(inv.args) > 0 {
			problem = "unknown subcommand " + inv.args[0]
		}
		return inv.usageError("%s; use declare", problem)
	}
	if len(inv.args) != 2 {
		return inv.usageError("widget declare takes one widget ID")
	}
	id := inv.args[1]
	refuse := func(format string, a ...any) int {
		_, _ = fmt.Fprintf(inv.stderr, "airframe widget declare: "+format+"\n", a...)
		return ExitFindings
	}
	dir, p, code := inv.loadForRetire()
	if p == nil {
		return code
	}
	from := inv.value("from-starboard")
	if from == "" {
		from = dir
	} else if !filepath.IsAbs(from) {
		wd, err := os.Getwd()
		if err != nil {
			return inv.fail(err)
		}
		from = filepath.Join(wd, from)
	}
	widgets, err := widget.ReadStarboard(os.DirFS(from))
	if err != nil {
		return refuse("%v", err)
	}
	var w *widget.Widget
	var ids []string
	for _, c := range widgets {
		ids = append(ids, c.ID)
		if c.ID == id {
			w = c
		}
	}
	switch {
	case w == nil && len(ids) == 0:
		return refuse("the Starboard project at %s defines no widgets", from)
	case w == nil:
		return refuse("no widget %s; the Starboard project defines %s", id, strings.Join(ids, ", "))
	case len(w.Styles) == 0:
		return refuse("widget %s has no style picks to declare: give its regions a style first", id)
	}
	data, minted, err := widget.Declare(p, w)
	if errors.Is(err, widget.ErrUnknownTokens) || errors.Is(err, widget.ErrNameClash) {
		return refuse("%v", err)
	}
	if err != nil {
		return inv.fail(err)
	}
	out, err := format.Tokens(data)
	if err != nil {
		return inv.fail(err)
	}
	file := widget.File(p, id)
	files := map[string][]byte{file: out}
	np, nds, err := reloadWith(p, files)
	if err != nil {
		return inv.fail(err)
	}
	if np != nil && np.Tokens != nil {
		// Load parses; aliases are checked apart. A token the new file
		// drops may still be aliased, and picks can alias each other.
		nds = append(nds, np.Tokens.Check()...)
	}
	if np == nil || hasErrors(nds) {
		diag.WriteText(inv.stderr, nds, nil)
		return ExitFindings
	}
	if c := inv.refuseLinks(dir, files); c != ExitOK {
		return c
	}
	dry := *inv.bools["dry-run"]
	verb := "declared"
	if dry {
		verb = "would declare"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s widget %s: %d tokens in %s\n", verb, id, len(minted), file)
	for _, m := range minted {
		fmt.Fprintf(&b, "  %s -> %s\n", m.Name, m.Target)
	}
	if dry {
		b.Write(out)
	} else {
		if c := writeAll(inv, dir, files); c != ExitOK {
			return c
		}
		b.WriteString("run airframe build to regenerate the outputs, then point the widget's styles at these tokens in Starboard\n")
	}
	_, _ = io.WriteString(inv.stdout, b.String())
	return ExitOK
}
