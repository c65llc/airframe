// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package lint

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/diag"
)

const compBoard = `<style>
.chip { background: var(--chip-bg); padding: 4px }
.nav-button { height: 32px }
.toolbar { background: var(--accent) }
.card { box-shadow: 0 1px 2px black }
.hero { font-size: 40px }
</style>
<div class="toolbar"></div><div class="toolbar"></div>
<span class="chip"></span><span class="chip"></span>
<a class="nav-button"></a><a class="nav-button"></a>
<div class="card"></div>
<div class="card"></div>
<h1 class="hero"></h1><h1 class="hero"></h1>
`

func TestCompPatternUnmodelled(t *testing.T) {
	cfg := consumerConfig + "comps: [design/**/*.html, design/*.png]\n"
	res := lintLoaded(t, componentFS(cfg, map[string]string{
		"chip":      "",
		"site-nav":  "noun: Primary nav button\n",
		"unrelated": "noun: Something else\n",
	}, map[string]string{
		"design/board.html":     compBoard,
		"design/home/also.html": "<p>no patterns</p>",
		"design/hero.png":       "png",
	}))
	got := byRule(res.Diagnostics, "comp-pattern-unmodelled")
	require.Len(t, got, 2, messages(got))
	assert.Equal(t, diag.Warn, got[0].Severity)
	assert.Equal(t, "design/board.html", got[0].File)
	assert.Equal(t, 8, got[0].Line, "the toolbar's first use")
	assert.Equal(t, "the comp repeats .toolbar (a toolbar, 2 uses) but no component models a toolbar; add one in components/, with the properties airframe extract design/board.html measures", got[0].Message)
	assert.Equal(t, 11, got[1].Line)
	assert.Contains(t, got[1].Message, ".card (a card, 2 uses)")

	tl := tallyOf(res, "comp-pattern-unmodelled")
	assert.Equal(t, 2, tl.Files, "the two boards; the image is not read")
	assert.Equal(t, 5, tl.Items, "card, chip, hero, nav-button, toolbar")
	assert.Empty(t, tl.NotApplicable)
}

func TestCompPatternUnmodelledNotApplicable(t *testing.T) {
	res := lintLoaded(t, componentFS(consumerConfig, nil, nil))
	assert.Equal(t, "no comps in airframe.yaml", tallyOf(res, "comp-pattern-unmodelled").NotApplicable)

	res = lintLoaded(t, componentFS(consumerConfig+"comps: [design/*]\n", nil, map[string]string{"design/a.png": "x", "design/b.jpg": "x"}))
	assert.Equal(t, "the comps globs match no HTML board (2 other files, which extract cannot read)",
		tallyOf(res, "comp-pattern-unmodelled").NotApplicable)
}
