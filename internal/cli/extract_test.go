// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/c65llc/airframe/internal/lint"
	"github.com/stretchr/testify/require"
)

const extractBoard = `<style>
.chip { padding: 4px 10px; background: var(--accent); color: var(--gone) }
.toolbar { height: 48px }
.hero { font-size: 40px }
.card { box-shadow: 0 1px 2px black
</style>
<span class="chip"></span><span class="chip"></span>
<div class="toolbar"></div><div class="toolbar"></div>
<h1 class="hero"></h1><h1 class="hero"></h1>
`

// extractProject is the comp-pattern-unmodelled self-test fixture with
// a component that models toolbars and the board above.
func extractProject(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	src := filepath.Join("..", "selftest", "fixtures", "flag", "comp-pattern-unmodelled")
	for _, name := range []string{"airframe.yaml", "design-system/a.tokens.json"} {
		data, err := os.ReadFile(filepath.Join(src, filepath.FromSlash(name)))
		require.NoError(t, err)
		writeTestFile(t, dir, name, string(data))
	}
	writeTestFile(t, dir, "design/board.html", extractBoard)
	writeTestFile(t, dir, "design/hero.png", "png")
	writeTestFile(t, dir, "design-system/components/top-bar.yaml", "id: top-bar\nnoun: App toolbar\ntokens: []\nshared: true\n")
	return dir
}

func writeTestFile(t *testing.T, dir, name, body string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(name))
	require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o750))
	require.NoError(t, os.WriteFile(p, []byte(body), 0o600))
}

func TestExtractText(t *testing.T) {
	dir := extractProject(t)
	code, out, errOut := run("--root", dir, "extract", filepath.Join(dir, "design", "board.html"))
	assert.Equal(t, ExitOK, code, errOut)
	assert.Equal(t, "airframe extract: design/board.html: line 5: unclosed '{'\n", errOut)
	assert.Equal(t, `.chip: chip, 2 uses from line 7; no component models a chip
  background  var(--accent)  token accent
  color       var(--gone)    not a token: --gone
  padding     4px 10px       hardcoded

.hero: 2 uses from line 9
  font-size   40px           hardcoded

.toolbar: toolbar, 2 uses from line 8; a component models toolbars
  height      48px           hardcoded
`, out)
}

func TestExtractJSON(t *testing.T) {
	dir := extractProject(t)
	code, out, _ := run("--root", dir, "extract", "--json", filepath.Join(dir, "design", "board.html"))
	require.Equal(t, ExitOK, code)
	var rep lint.ExtractReport
	require.NoError(t, json.Unmarshal([]byte(out), &rep), out)
	assert.Equal(t, "design/board.html", rep.Board)
	require.Len(t, rep.Patterns, 3)
	assert.False(t, rep.Patterns[0].Modelled)
	assert.True(t, rep.Patterns[2].Modelled)
	assert.Equal(t, []string{"line 5: unclosed '{'"}, rep.Problems)
}

func TestExtractNothingRepeated(t *testing.T) {
	dir := extractProject(t)
	writeTestFile(t, dir, "design/empty.html", "<p>hi</p>")
	code, out, _ := run("--root", dir, "extract", filepath.Join(dir, "design", "empty.html"))
	assert.Equal(t, ExitOK, code)
	assert.Equal(t, "design/empty.html repeats no styled class\n", out)
	code, out, _ = run("--root", dir, "extract", "--json", filepath.Join(dir, "design", "empty.html"))
	assert.Equal(t, ExitOK, code)
	assert.JSONEq(t, `{"board": "design/empty.html", "patterns": [], "problems": []}`, out)
}

func TestExtractErrors(t *testing.T) {
	dir := extractProject(t)
	for name, tc := range map[string]struct {
		args []string
		code int
		msg  string
	}{
		"no board":   {nil, ExitUsage, "extract takes one board"},
		"two boards": {[]string{"a.html", "b.html"}, ExitUsage, "extract takes one board"},
		"an image":   {[]string{filepath.Join(dir, "design", "hero.png")}, ExitUsage, "extract reads HTML boards"},
		"outside":    {[]string{filepath.Join(t.TempDir(), "x.html")}, ExitUsage, "is outside the project root"},
		"missing":    {[]string{filepath.Join(dir, "design", "gone.html")}, ExitUsage, "gone.html"},
		"no project": {nil, ExitFindings, "airframe.yaml"},
	} {
		t.Run(name, func(t *testing.T) {
			args := append([]string{"--root", dir, "extract"}, tc.args...)
			if name == "no project" {
				args = []string{"--root", t.TempDir(), "extract", filepath.Join(dir, "design", "board.html")}
			}
			code, _, errOut := run(args...)
			assert.Equal(t, tc.code, code, errOut)
			assert.Contains(t, errOut, tc.msg)
		})
	}
}

// With a css prefix, a board reads the tokens by their prefixed custom
// properties, and extract names the tokens behind them; an unprefixed
// name is not one of them.
func TestExtractPrefixedTokens(t *testing.T) {
	dir := extractProject(t)
	writeTestFile(t, dir, "airframe.yaml", "version: 1\ncontent: design-system\ncomps: [design/*.html]\nplatforms:\n  web: {emit: css, options: {prefix: site}}\n")
	writeTestFile(t, dir, "design/board.html", `<style>.chip { background: var(--site-accent); color: var(--accent) }</style>
<span class="chip"></span><span class="chip"></span>
`)
	code, out, errOut := run("--root", dir, "extract", filepath.Join(dir, "design", "board.html"))
	assert.Equal(t, ExitOK, code, errOut)
	assert.Contains(t, out, "var(--site-accent)  token accent\n")
	assert.Contains(t, out, "var(--accent)       not a token: --accent\n")
}
