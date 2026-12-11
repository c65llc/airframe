// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/lint"
)

var contrastCommand = Command{
	Name:    "contrast",
	Summary: "Print the contrast matrix: each contrast invariant's fg over bg (a stack of layers composited, when bg lists several) in every context it applies to, with the ratio, the minimum and pass or fail; exit 1 when a pair fails.",
	Flags:   []Flag{{Name: "json", Summary: "print the cells as a JSON array"}},
}

// runContrast prints lint.Matrix, the evaluation contrast-below runs. It
// exits 1 when a cell fails, as lint would, so a script can gate on it.
func runContrast(inv *invocation) int {
	if !inv.noArgs() {
		return ExitUsage
	}
	_, p, ds, err := inv.load()
	if err != nil {
		return inv.fail(err)
	}
	if p == nil {
		diag.WriteText(inv.stderr, ds, nil)
		return ExitFindings
	}
	cells := lint.Matrix(p)
	failing := 0
	for _, c := range cells {
		if !c.Pass {
			failing++
		}
	}
	if *inv.bools["json"] {
		enc := json.NewEncoder(inv.stdout)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		_ = enc.Encode(cells) // a write error is Main's to report
	} else {
		writeContrast(inv.stdout, cells, failing)
	}
	if failing > 0 {
		return ExitFindings
	}
	return ExitOK
}

// writeContrast writes the matrix as a table grouped by invariant: one
// heading per invariant naming its pair (a stacked background from the
// top layer down) and minimum, then a row per context. A stacked pair's row
// ends with the background its layers composite to; a row with no ratio
// says why instead.
func writeContrast(w io.Writer, cells []lint.ContrastCell, failing int) {
	if len(cells) == 0 {
		_, _ = io.WriteString(w, "no contrast pairs: invariants.yaml declares no contrast invariant that resolves\n")
		return
	}
	var b strings.Builder
	tw := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	prev := ""
	for _, c := range cells {
		if c.Invariant != prev {
			if prev != "" {
				_ = tw.Flush()
				b.WriteString("\n")
			}
			prev = c.Invariant
			fmt.Fprintf(&b, "%s: %s on %s (min %s)\n", c.Invariant, c.FG, c.OnText(), minText(c.Min))
		}
		ctx, verdict := c.Context, "pass"
		if ctx == "" {
			ctx = "(every context)"
		}
		if !c.Pass {
			verdict = "FAIL"
		}
		switch {
		case c.Problem != "":
			fmt.Fprintf(tw, "  %s\t%s\t%s\n", ctx, verdict, c.Problem)
		case c.Composite != "":
			fmt.Fprintf(tw, "  %s\t%s\t%s\ton %s\n", ctx, c.RatioText, verdict, c.Composite)
		default:
			fmt.Fprintf(tw, "  %s\t%s\t%s\n", ctx, c.RatioText, verdict)
		}
	}
	_ = tw.Flush()
	fmt.Fprintf(&b, "\n%d %s, %d failing\n", len(cells), plural(len(cells), "cell", "cells"), failing)
	_, _ = io.WriteString(w, b.String())
}

// minText writes a minimum ratio as invariants.yaml would: 4.5, 3.
func minText(v float64) string { return strings.TrimSuffix(fmt.Sprintf("%g", v), ".0") + ":1" }

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
