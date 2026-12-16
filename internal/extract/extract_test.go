// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package extract

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const board = `<!doctype html>
<html>
<head>
<style>
  .chip { padding: 4px 10px; border-radius: var(--radius-pill); background: var(--surface-2); cursor: pointer; }
  .chip:hover { background: red; }
  .row > .chip { color: var(--ink) }
  button.nav-button { height: 32px; font-weight: 600 }
  @media (width < 600px) { .chip { padding: 2px } }
  .title { font-size: 20px }
  .layout { display: grid }
  .card { box-shadow: 0 1px 2px var(--shade, black) }
</style>
<script>const s = "<div class='chip'>"; if (a < b) {}</script>
</head>
<body>
<!-- <span class="chip">commented out</span> -->
<div class="row layout">
  <span class="chip">One</span> <span class=chip>Two</span>
  <span class='chip selected'>Three</span>
  <button class="nav-button" disabled>A</button><button class="nav-button">B</button>
  <h1 class="title">Only once</h1>
  <div class="card"></div><div class="card"></div>
  <div class="layout"></div>
  <p>1 < 2</p>
</div>
</body>
</html>
`

func tokens(name string) (string, bool) {
	return name, name == "radius-pill" || name == "surface-2" || name == "ink"
}

func TestBoard(t *testing.T) {
	got, problems := Board([]byte(board), tokens)
	assert.Empty(t, problems)
	require.Len(t, got, 3, "%+v", got)

	card, chip, nav := got[0], got[1], got[2]
	assert.Equal(t, Pattern{Class: "card", Kind: "card", Uses: 2, Line: 23, Props: []Prop{
		{Name: "box-shadow", Value: "0 1px 2px var(--shade, black)", Unknown: []string{"shade"}},
	}}, card)

	assert.Equal(t, "chip", chip.Kind)
	assert.Equal(t, 3, chip.Uses)
	assert.Equal(t, 19, chip.Line)
	assert.Equal(t, []Prop{
		{Name: "background", Value: "var(--surface-2)", Tokens: []string{"surface-2"}},
		{Name: "border-radius", Value: "var(--radius-pill)", Tokens: []string{"radius-pill"}},
		{Name: "color", Value: "var(--ink)", Tokens: []string{"ink"}},
		{Name: "padding", Value: "4px 10px"},
	}, chip.Props, "hover and media rules are left out; cursor is not visual")
	assert.True(t, chip.Props[3].Hardcoded())
	assert.False(t, chip.Props[0].Hardcoded())

	assert.Equal(t, "nav-button", nav.Class)
	assert.Equal(t, "button", nav.Kind, "the last kind word wins")
	assert.Equal(t, 2, nav.Uses)
}

func TestBoardProblems(t *testing.T) {
	got, problems := Board([]byte("<style>\n.chip { color: red\n</style><i class=chip></i><i class=chip></i>"), tokens)
	assert.Equal(t, []string{"line 2: unclosed '{'"}, problems)
	assert.Empty(t, got)
}

func TestBoardReportsUnsupportedAtRules(t *testing.T) {
	got, problems := Board([]byte("<style>\n@layer components {.chip {color:red}}\n</style><i class=\"chip\"></i><i class=\"chip\"></i>"), tokens)
	assert.Equal(t, []string{"line 2: the at-rule @layer is not supported, so the rules inside it are not read"}, problems)
	assert.Empty(t, got)
}

func TestBoardDecodesClassReferences(t *testing.T) {
	got, problems := Board([]byte(`<style>.chip{color:red}</style><i class="chip&#32;selected"></i><i class="chip&Tab;on"></i><i class="chip&nbsp;x"></i>`), tokens)
	assert.Empty(t, problems)
	require.Len(t, got, 1)
	assert.Equal(t, "chip", got[0].Class)
	assert.Equal(t, 2, got[0].Uses, "a decoded no-break space is not a separator")
}

func TestBoardTolerance(t *testing.T) {
	for name, src := range map[string]string{
		"unclosed comment":   "<!-- x",
		"unclosed end tag":   "</div",
		"unclosed tag":       "<div class=a",
		"unclosed attribute": `<div class="a`,
		"dangling equals":    "<div class= ",
		"style never closed": "<style>.a{color:red}",
		"bare key":           "<div hidden>",
		"space then end":     "<div ",
		"self-closing":       "<br/><img src=a.png />",
		"text then end":      "<div class",
		"spaced equals":      `<div class = "a">`,
	} {
		t.Run(name, func(t *testing.T) {
			got, _ := Board([]byte(src), tokens)
			assert.Empty(t, got)
		})
	}
}

func TestKindOf(t *testing.T) {
	for class, want := range map[string]string{
		"chip": "chip", "filter_pill": "pill", "btn-primary": "button", "nav-item": "nav",
		"Toolbar": "toolbar", "nav-button": "button", "hero": "", "": "",
	} {
		assert.Equal(t, want, KindOf(class), class)
	}
}

func TestSubject(t *testing.T) {
	for sel, want := range map[string]string{
		".chip": "chip", "button.chip": "chip", ".row > .chip": "chip", ".a .b": "b",
		".chip:hover": "", "[data-x]": "", "div": "", ".chip::before": "",
	} {
		got, ok := subject(sel)
		assert.Equal(t, want, got, sel)
		assert.Equal(t, want != "", ok, sel)
	}
}

func TestKindsIn(t *testing.T) {
	assert.Equal(t, map[string]bool{"tab": true, "chip": true}, KindsIn([]string{"tab-bar", "Filter chip", "hero", ""}))
}

func TestBoardOffsetsAndDuplicateClasses(t *testing.T) {
	// İ lowercases to three bytes; the style block after it must still be read whole.
	src := "<p>İİİİ</p><STYLE>.chip { color: red; padding: 4px; }</STYLE>" +
		`<span class="chip chip">a</span><span class="chip">b</span>`
	got, _ := Board([]byte(src), tokens)
	if assert.Len(t, got, 1) {
		assert.Equal(t, "chip", got[0].Class)
		assert.Equal(t, 2, got[0].Uses, "a class named twice on one element is one use")
		assert.Len(t, got[0].Props, 2)
	}
	once, _ := Board([]byte(`<style>.chip{color:red}</style><span class="chip chip">a</span>`), tokens)
	assert.Empty(t, once, "one element is not a repeated pattern")
}

func TestBoardSkipsTextOnlyElements(t *testing.T) {
	src := `<title><span class="chip"></span></title><style>.chip{color:red}</style>` +
		`<textarea class="field"><span class="chip"></span><span class="chip"></span></TEXTAREA><span class="chip">a</span>`
	got, _ := Board([]byte(src), tokens)
	assert.Empty(t, got, "the spans inside <title> and <textarea> are text, so .chip is used once")
}

func TestMeasureReadsVarOutsideStrings(t *testing.T) {
	isToken := func(n string) (string, bool) { return n, n == "accent" }
	p := measure("font-family", `"var(--accent)", 'it\'s var(--accent)', sans-serif`, isToken)
	assert.Empty(t, p.Tokens)
	assert.True(t, p.Hardcoded())
	p = measure("color", "VAR( --accent)", isToken)
	assert.Equal(t, []string{"accent"}, p.Tokens)
	p = measure("color", `var(--Accent)`, isToken)
	assert.Equal(t, []string{"Accent"}, p.Unknown, "custom property names keep their case")
}

func TestBoardNeedsAWholeEndTag(t *testing.T) {
	src := `<style>.chip{color:red}</style><script>"</scripture><span class='chip'></span><span class='chip'></span>"</script >` +
		`<span class="chip">a</span>`
	got, _ := Board([]byte(src), tokens)
	assert.Empty(t, got, "</scripture> does not end the script, so its spans are text")
	got, _ = Board([]byte(`<style>.chip{color:red}</styles></style><span class="chip">a</span><span class="chip">b</span>`), tokens)
	if assert.Len(t, got, 1) {
		assert.Equal(t, 2, got[0].Uses)
	}
}

func TestBoardReadsLinkedSheets(t *testing.T) {
	src := []byte(`<link rel="preload stylesheet" href="/_astro/site.css?v=2">
<link rel=stylesheet href="print.css" media="print">
<link rel="icon" href="x.ico">
<link rel=stylesheet href="print.css" disabled>
<link rel="alternate stylesheet" href="print.css" title="Print">
<style>.chip { color: var(--ink) }</style>
<i class="chip"></i><i class="chip"></i>`)
	fsys := fstest.MapFS{
		"dist/_astro/site.css": {Data: []byte(".chip { padding: 4px; color: red }\n.bad {")},
		"dist/print.css":       {Data: []byte(".chip { padding: 0 }")},
	}
	got, problems := BoardWithSheets(src, tokens, LocalSheets(fsys, "dist/index.html"))
	assert.Equal(t, []string{"/_astro/site.css?v=2 line 2: unclosed '{'"}, problems)
	require.Len(t, got, 1)
	assert.Equal(t, []Prop{
		{Name: "color", Value: "var(--ink)", Tokens: []string{"ink"}},
		{Name: "padding", Value: "4px"},
	}, got[0].Props, "the later <style> wins; print, disabled and alternate sheets are not read")

	_, problems = Board(src, tokens)
	assert.Equal(t, []string{"line 1: the stylesheet /_astro/site.css?v=2 is not read"}, problems)
}

func TestBaseMedia(t *testing.T) {
	for _, m := range []string{"", " ", "all", "Screen", "only screen", "print, screen", "screen , print"} {
		assert.True(t, baseMedia(m), m)
	}
	for _, m := range []string{"print", "screen and (min-width: 600px)", "only print", "(prefers-color-scheme: dark)"} {
		assert.False(t, baseMedia(m), m)
	}
}

func TestLocalSheets(t *testing.T) {
	fsys := fstest.MapFS{"site/a.css": {Data: []byte("x")}, "a.css": {Data: []byte("root")}, "site/theme light.css": {Data: []byte("t")}}
	load := LocalSheets(fsys, "site/board.html")
	b, err := load("a.css#top")
	require.NoError(t, err)
	assert.Equal(t, "x", string(b))
	b, err = load("theme%20light.css")
	require.NoError(t, err)
	assert.Equal(t, "t", string(b))
	for _, href := range []string{"%2e%2e/%2e%2e/a.css", "bad%zz.css", "https://cdn.example/a.css", "//cdn.example/a.css", "data:text/css,x", "../../a.css"} {
		_, err := load(href)
		assert.Error(t, err, href)
	}
	_, err = load("missing.css")
	assert.Error(t, err)
	got, problems := BoardWithSheets([]byte(`<link rel=stylesheet href="https://cdn.example/a.css">`), tokens, load)
	assert.Empty(t, got)
	assert.Equal(t, []string{"line 1: the stylesheet https://cdn.example/a.css is not read: only a file in the project is read"}, problems)
}

func TestBoardSkipsDescriptorAtRules(t *testing.T) {
	got, problems := Board([]byte("<style>\n@font-face { font-family: X }\n@-webkit-keyframes spin { to { color: red } }\n@supports (x) { .chip { color: red } }\n.chip { color: blue }\n</style><i class=chip></i><i class=chip></i>"), tokens)
	assert.Equal(t, []string{"line 4: the at-rule @supports is not supported, so the rules inside it are not read"}, problems)
	require.Len(t, got, 1)
}

func TestLocalSheetsFollowsNoSymlink(t *testing.T) {
	dir := t.TempDir()
	out := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(out, "x.css"), []byte(".a{color:red}"), 0o644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "site"), 0o755))
	require.NoError(t, os.Symlink(filepath.Join(out, "x.css"), filepath.Join(dir, "site", "x.css")))
	require.NoError(t, os.Symlink(out, filepath.Join(dir, "site", "assets")))
	load := LocalSheets(os.DirFS(dir), "site/board.html")
	_, err := load("x.css")
	assert.ErrorContains(t, err, "site/x.css is a symlink; not followed")
	_, err = load("assets/x.css")
	assert.ErrorContains(t, err, "site/assets is a symlink; not followed")
}

func TestLinkedSheetsShouldListTheSheetsExtractWouldLoadInOrder(t *testing.T) {
	src := []byte(`<link rel="stylesheet" href="a.css"><style>.x{}</style>
<link rel="stylesheet alternate" href="alt.css"><link rel="stylesheet" href="print.css" media="print">
<link rel="stylesheet" href="/b.css?v=1">`)
	assert.Equal(t, []string{"a.css", "/b.css?v=1"}, LinkedSheets(src))
	assert.Empty(t, LinkedSheets([]byte(`<style>.x{}</style>`)))
}

func TestSheetPathShouldResolveFromTheBoardsFolder(t *testing.T) {
	for href, want := range map[string]string{"a.css": "design/a.css", "/b.css?v=1": "design/b.css", "../c%20d.css#x": "c d.css"} {
		got, err := SheetPath("design/board.html", href)
		assert.NoError(t, err, href)
		assert.Equal(t, want, got, href)
	}
	for href, want := range map[string]string{"https://x/a.css": "only a file in the project", "../../a.css": "outside the project", "%zz.css": "not a valid URL path"} {
		_, err := SheetPath("design/board.html", href)
		assert.ErrorContains(t, err, want, href)
	}
}
