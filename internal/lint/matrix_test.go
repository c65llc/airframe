// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package lint

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The matrix reads contrast-below's own evaluation: each context over the
// forEach axes is a cell, keyed by those axes alone, and its ratio is the
// one a finding prints.
func TestMatrix(t *testing.T) {
	tokens := `{
  "accent-ink": { "$type": "color", "$value": ` + lch(0.52, 0.12, 75) + `,
    ` + ext(`"modes": { "app:tasks": `+lch(0.25, 0.05, 75)+` }`) + ` },
  "accent-soft": { "$type": "color", "$value": ` + lch(0.96, 0.03, 75) + ` },
  "plain": { "$type": "dimension", "$value": { "value": 1, "unit": "px" } }
}`
	invs := `- { id: sel, kind: contrast, fg: accent-ink, bg: accent-soft, min: 7, forEach: [accentGroup, appearance] }
- { id: flat, kind: contrast, fg: accent-ink, bg: accent-soft, min: 3 }
- { id: broken, kind: contrast, fg: plain, bg: accent-soft, min: 3 }
- { id: other, kind: min-dimension, match: "*", min: 1 }
`
	p := loadInv(t, tokens, invs)
	cells := Matrix(p)
	require.Len(t, cells, 5, "2 apps x 2 appearances, then flat once; broken has none")
	var keys []string
	for _, c := range cells[:4] {
		keys = append(keys, c.Context)
		assert.Equal(t, "sel", c.Invariant)
		assert.Equal(t, "accent-ink", c.FG)
		assert.Equal(t, "accent-soft", c.BG)
		assert.Equal(t, 7.0, c.Min)
	}
	assert.Equal(t, []string{"app:slides+appearance:light", "app:tasks+appearance:light", "app:slides+appearance:dark", "app:tasks+appearance:dark"}, keys, "Contexts order: the config's axes, appearance first")
	assert.Equal(t, "4.99", fmt.Sprintf("%.2f", cells[0].Ratio))
	assert.False(t, cells[0].Pass)
	assert.True(t, cells[1].Pass, "the tasks ink is dark enough")
	assert.Equal(t, ContrastCell{Invariant: "flat", FG: "accent-ink", BG: "accent-soft", Context: "", Ratio: cells[0].Ratio, RatioText: "4.99:1", Min: 3, Pass: true}, cells[4])

	// Every failing cell is a contrast-below finding with the same ratio.
	ds, _ := ruleFindings(t, p, "contrast-below")
	for _, c := range cells {
		if c.Pass {
			continue
		}
		want := fmt.Sprintf("%s: %s on %s is %s", c.Invariant, c.FG, c.BG, c.RatioText)
		assert.Equal(t, fmt.Sprintf("%.2f:1", c.Ratio), c.RatioText)
		assert.Condition(t, func() bool {
			for _, m := range messages(ds) {
				if len(m) >= len(want) && m[:len(want)] == want {
					return true
				}
			}
			return false
		}, want)
	}
}

func TestMatrixOfNothing(t *testing.T) {
	assert.Equal(t, []ContrastCell{}, Matrix(nil))
}
