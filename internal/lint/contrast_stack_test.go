// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package lint

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/diag"
)

// lcha is an oklch colour literal with an alpha.
func lcha(l, c, h, a float64) string {
	return fmt.Sprintf(`{ "colorSpace": "oklch", "components": [%g, %g, %g], "alpha": %g }`, l, c, h, a)
}

// stackTokens is a selected row over a sidebar, as native chrome draws
// it: an opaque sidebar, a translucent grey selection over it, translucent
// text on top, each with a dark value of its own; and a veil that is
// translucent with nothing under it.
var stackTokens = `{
  "sidebar": { "$type": "color", "$value": ` + lch(0.97, 0, 0) + `,
    ` + ext(`"modes": { "appearance:dark": `+lch(0.3, 0, 0)+` }`) + ` },
  "selection": { "$type": "color", "$value": ` + lcha(0, 0, 0, 0.5) + `,
    ` + ext(`"modes": { "appearance:dark": `+lcha(1, 0, 0, 0.2)+` }`) + ` },
  "label": { "$type": "color", "$value": ` + lcha(0, 0, 0, 0.88) + `,
    ` + ext(`"modes": { "appearance:dark": `+lcha(1, 0, 0, 0.88)+` }`) + ` },
  "opaque-top": { "$type": "color", "$value": ` + lch(0.97, 0, 0) + ` },
  "veil": { "$type": "color", "$value": ` + lcha(0, 0, 0, 0.05) + `,
    ` + ext(`"modes": { "appearance:dark": `+lch(0.3, 0, 0)+` }`) + ` }
}`

func TestContrastStack(t *testing.T) {
	inv := func(min string) string {
		return "- { id: row, kind: contrast, fg: label, bg: [sidebar, selection], min: " + min + ", forEach: [appearance] }\n"
	}
	ds, tally := ruleFindings(t, loadInv(t, stackTokens, inv("7")), "contrast-below")
	// Light: half black over the sidebar (#f5f5f5) composites, in
	// gamma-encoded sRGB, to #7a7a7a, and 88% black text on that is 4.51:1.
	// Dark: 20% white over #3a3a3a is #585858, 88% white text on it 6.00:1.
	// (Checked by hand with the WCAG 2 formulas.)
	assert.Equal(t, []string{
		"row: label on selection over sidebar is 4.51:1 at appearance:light, composited to #7a7a7a (min 7)",
		"row: label on selection over sidebar is 6.00:1 at appearance:dark, composited to #585858 (min 7)",
	}, messages(ds))
	assert.Equal(t, "label", ds[0].Path, "filed at the fg, as a pair is")
	assert.Equal(t, diag.Tally{Files: 2, Items: 2, Noun: "checks"}, tally)

	ds, _ = ruleFindings(t, loadInv(t, stackTokens, inv("3.5")), "contrast-below")
	assert.Empty(t, ds)

	// On the sidebar alone the same text passes: the selection is what
	// brings it down.
	ds, _ = ruleFindings(t, loadInv(t, stackTokens, "- { id: flat, kind: contrast, fg: label, bg: sidebar, min: 7, forEach: [appearance] }\n"), "contrast-below")
	assert.Empty(t, ds)
}

func TestContrastStackOpaqueLayerCovers(t *testing.T) {
	// An opaque layer hides what is under it: the stack measures as that
	// layer alone.
	p := loadInv(t, stackTokens, `- { id: covered, kind: contrast, fg: label, bg: [sidebar, selection, opaque-top], min: 1, forEach: [appearance] }
- { id: alone, kind: contrast, fg: label, bg: opaque-top, min: 1, forEach: [appearance] }
`)
	cells := Matrix(p)
	require.Len(t, cells, 4)
	assert.InDelta(t, cells[2].Ratio, cells[0].Ratio, 1e-12)
	assert.InDelta(t, cells[3].Ratio, cells[1].Ratio, 1e-12)
}

func TestContrastTranslucentBottom(t *testing.T) {
	ds, tally := ruleFindings(t, loadInv(t, stackTokens, `- { id: lone, kind: contrast, fg: label, bg: veil, min: 3, forEach: [appearance] }
- { id: stacked, kind: contrast, fg: label, bg: [selection, sidebar], min: 3, forEach: [appearance] }
`), "contrast-below")
	assert.Equal(t, []string{
		"lone: label on veil: veil is translucent (alpha 0.05) with nothing under it at appearance:light, so there is no opaque background to measure on; list the surface under it first, as in bg: [<surface>, veil] (min 3)",
		"stacked: label on sidebar over selection: the bottom layer selection is translucent (alpha 0.5) at appearance:light, so the stack has no opaque background to measure on; the first bg layer must be opaque (min 3)",
		"stacked: label on sidebar over selection: the bottom layer selection is translucent (alpha 0.2) at appearance:dark, so the stack has no opaque background to measure on; the first bg layer must be opaque (min 3)",
	}, messages(ds), "veil is opaque in dark, and measured there")
	assert.Equal(t, 4, tally.Items)
}

func TestContrastStackSchemaInvalid(t *testing.T) {
	ds, tally := ruleFindings(t, loadInv(t, stackTokens, "- { id: c, kind: contrast, fg: label, bg: [sidebar, nope], min: 3 }\n"), "contrast-below")
	require.Len(t, ds, 1)
	assert.Equal(t, "schema-invalid", ds[0].Rule)
	assert.Equal(t, `invariant "c": bg names unknown token "nope"`, ds[0].Message)
	assert.Zero(t, tally.Items)
}

func TestMatrixStack(t *testing.T) {
	p := loadInv(t, stackTokens, `- { id: row, kind: contrast, fg: label, bg: [sidebar, selection], min: 7, forEach: [appearance] }
- { id: lone, kind: contrast, fg: label, bg: veil, min: 3, forEach: [appearance] }
`)
	cells := Matrix(p)
	require.Len(t, cells, 4)
	row := cells[0]
	assert.Equal(t, "selection", row.BG, "the layer the text sits on")
	assert.Equal(t, []string{"sidebar", "selection"}, row.Stack, "bottom first, as written")
	assert.Equal(t, "#7a7a7a", row.Composite)
	assert.Equal(t, "selection over sidebar", row.OnText())
	assert.Equal(t, "4.51:1", row.RatioText)
	assert.False(t, row.Pass)
	assert.Empty(t, row.Problem)

	lone := cells[2]
	assert.Equal(t, ContrastCell{Invariant: "lone", FG: "label", BG: "veil", Context: "appearance:light", Min: 3,
		Problem: "veil is translucent (alpha 0.05) with nothing under it"}, lone)
	assert.Equal(t, "veil", lone.OnText())
	assert.Empty(t, cells[3].Problem, "veil is opaque in dark")
	assert.Empty(t, cells[3].Composite, "a single bg has no composite")
	assert.True(t, cells[3].Pass)

	// Every failing cell with a ratio is a finding that starts as the
	// matrix names it, and every cell with a problem is a finding too.
	ds, _ := ruleFindings(t, p, "contrast-below")
	var want []string
	for _, c := range cells {
		switch {
		case c.Problem != "":
			want = append(want, fmt.Sprintf("%s: %s on %s: %s", c.Invariant, c.FG, c.OnText(), c.Problem))
		case !c.Pass:
			want = append(want, fmt.Sprintf("%s: %s on %s is %s", c.Invariant, c.FG, c.OnText(), c.RatioText))
		}
	}
	require.Len(t, ds, len(want))
	for i, m := range messages(ds) {
		assert.Contains(t, m, want[i])
	}
}
