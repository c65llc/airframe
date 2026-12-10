// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const widgetScreens = `widgets:
  price-card:
    title: Price card
    layout:
      - region: card
        kind: section
        style: {surface: surface, border: accent}
        children:
          - {region: price, kind: text, style: {text: accent-ink}}
          - {region: badge, widget: plain}
  plain:
    title: Plain
    layout:
      - {region: box, kind: section}
`

// widgetProject is testdata/minimal with a Starboard project beside it
// whose screens.yaml is screens.
func widgetProject(t *testing.T, screens string) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.CopyFS(dir, os.DirFS("../../testdata/minimal")))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "starboard.yaml"), []byte("version: 1\ncontent: flows\n"), 0o644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "flows"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "flows/screens.yaml"), []byte(screens), 0o644))
	return dir
}

const widgetFile = "design-system/widgets/price-card.tokens.json"

func TestWidgetDeclare(t *testing.T) {
	dir := widgetProject(t, widgetScreens)
	code, stdout, stderr := run("--root", dir, "widget", "declare", "price-card", "--dry-run")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, stdout, "would declare widget price-card: 3 tokens in "+widgetFile+"\n"+
		"  price-card-card-border -> accent\n  price-card-card-surface -> surface\n  price-card-price-text -> accent-ink\n")
	assert.Contains(t, stdout, `"widget": "price-card"`)
	assert.NoFileExists(t, filepath.Join(dir, widgetFile), "a dry run writes nothing")

	code, stdout, stderr = run("--root", dir, "widget", "declare", "price-card")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, stdout, "declared widget price-card: 3 tokens")
	assert.Contains(t, stdout, "run airframe build")
	src := readFile(t, dir, widgetFile)
	assert.Contains(t, src, `"$value": "{accent-ink}"`)
	assert.Contains(t, src, `"tier": "semantic"`)
	_, stdout, _ = run("--root", dir, "show", "price-card-price-text")
	assert.Contains(t, stdout, "tier: semantic")
}

func TestWidgetDeclareAgain(t *testing.T) {
	dir := widgetProject(t, widgetScreens)
	require.Equal(t, ExitOK, func() int { c, _, _ := run("--root", dir, "widget", "declare", "price-card"); return c }())
	// A hand edit to a declared token stays, and a pick of the widget's own
	// token keeps the value that token has.
	edited := strings.Replace(readFile(t, dir, widgetFile), "The surface of region card in widget price-card.", "Tuned by hand.", 1)
	require.NoError(t, os.WriteFile(filepath.Join(dir, widgetFile), []byte(edited), 0o644))
	screens := strings.Replace(widgetScreens, "surface: surface,", "surface: price-card-card-surface,", 1)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "flows/screens.yaml"), []byte(screens), 0o644))
	code, stdout, stderr := run("--root", dir, "widget", "declare", "price-card")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, stdout, "  price-card-card-surface -> surface\n")
	assert.Contains(t, readFile(t, dir, widgetFile), "Tuned by hand.")
}

func TestWidgetDeclareKeepsAliasesWhole(t *testing.T) {
	dir := widgetProject(t, widgetScreens)
	require.Equal(t, ExitOK, func() int { c, _, _ := run("--root", dir, "widget", "declare", "price-card"); return c }())
	// Another token aliases a widget token; dropping that pick would leave it dangling.
	require.NoError(t, os.WriteFile(filepath.Join(dir, "design-system/tokens/extra.tokens.json"),
		[]byte(`{"promo": {"$type": "color", "$value": "{price-card-price-text}", "$extensions": {"com.c65llc.airframe": {"tier": "semantic"}}}}`), 0o644))
	before := readFile(t, dir, widgetFile)
	screens := strings.Replace(widgetScreens, ", style: {text: accent-ink}", "", 1)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "flows/screens.yaml"), []byte(screens), 0o644))
	code, stdout, stderr := run("--root", dir, "widget", "declare", "price-card")
	assert.Equal(t, ExitFindings, code, stdout)
	assert.Contains(t, stderr, "price-card-price-text")
	assert.Equal(t, before, readFile(t, dir, widgetFile), "nothing is written")
}

func TestWidgetDeclareFromElsewhere(t *testing.T) {
	dir := widgetProject(t, widgetScreens)
	sb := filepath.Join(dir, "sb")
	require.NoError(t, os.MkdirAll(filepath.Join(sb, "docs/flows"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(sb, "starboard.yaml"), []byte("version: 1\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(sb, "docs/flows/screens.yaml"), []byte(
		"widgets:\n  tag:\n    layout:\n      - region: list\n        kind: list\n        item: {kind: card, style: {surface: surface}}\n"), 0o644))
	code, stdout, stderr := run("--root", dir, "widget", "declare", "tag", "--from-starboard", sb)
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, stdout, "  tag-list-item-surface -> surface\n", "a list's item takes <list>-item")
}

func TestWidgetDeclareRefusals(t *testing.T) {
	dir := widgetProject(t, widgetScreens)
	cases := []struct {
		name    string
		screens string
		args    []string
		code    int
		want    string
	}{
		{"no subcommand", widgetScreens, nil, ExitUsage, "missing subcommand; use declare"},
		{"bad subcommand", widgetScreens, []string{"link"}, ExitUsage, "unknown subcommand link; use declare"},
		{"no id", widgetScreens, []string{"declare"}, ExitUsage, "widget declare takes one widget ID"},
		{"unknown widget", widgetScreens, []string{"declare", "nope"}, ExitFindings, "no widget nope; the Starboard project defines price-card, plain"},
		{"no widgets", "screens: {}\n", []string{"declare", "x"}, ExitFindings, "defines no widgets"},
		{"unknown token", strings.Replace(widgetScreens, "accent-ink", "no-such", 1), []string{"declare", "price-card"}, ExitFindings,
			"the widget picks tokens the design system does not have: no-such (region price's text)"},
		{"own token undeclared", strings.Replace(widgetScreens, "accent-ink", "price-card-price-text", 1), []string{"declare", "price-card"}, ExitFindings,
			"price-card-price-text (region price's text): it is this widget's own token, but " + widgetFile + " does not declare it"},
		{"name clash", strings.Replace(widgetScreens, "          - {region: badge, widget: plain}\n",
			"          - {region: rows, kind: list, item: {kind: card, style: {surface: surface}}}\n          - {region: rows-item, kind: text, style: {surface: surface}}\n", 1),
			[]string{"declare", "price-card"}, ExitFindings,
			"two of the widget's picks would mint the same token: price-card-rows-item-surface; rename one of the regions named rows-item"},
		{"no starboard", widgetScreens, []string{"declare", "price-card", "--from-starboard", "nowhere"}, ExitFindings, "no Starboard project"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.NoError(t, os.WriteFile(filepath.Join(dir, "flows/screens.yaml"), []byte(tc.screens), 0o644))
			code, _, stderr := run(append([]string{"--root", dir, "widget"}, tc.args...)...)
			assert.Equal(t, tc.code, code)
			assert.Contains(t, stderr, tc.want)
			assert.NoFileExists(t, filepath.Join(dir, widgetFile))
		})
	}
}

// A widget with no style picks is declared by its file's root marker
// alone, which the JSON contract lists, so Starboard can link it.
func TestWidgetDeclareNoPicks(t *testing.T) {
	dir := widgetProject(t, widgetScreens)
	code, stdout, stderr := run("--root", dir, "widget", "declare", "plain")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, stdout, "declared widget plain: 0 tokens in design-system/widgets/plain.tokens.json\n")
	assert.JSONEq(t, `{"$extensions": {"com.c65llc.airframe": {"widget": "plain"}}}`, readFile(t, dir, "design-system/widgets/plain.tokens.json"))
	code, _, stderr = run("--root", dir, "build")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, readFile(t, dir, "design-system/generated/json/tokens.json"), "\"widgets\": [\n    \"plain\"\n  ]")
}

// A pick of a base component's token mints a component token of that
// component, listed in an app file over the base's; a widget named like
// a component says so.
func TestWidgetDeclareComponentPick(t *testing.T) {
	base := map[string]string{
		"airframe.yaml": "version: 1\n",
		"design-system/a.tokens.json": `{
  "ink": {"$type": "color", "$value": {"colorSpace": "oklch", "components": [0.2, 0, 0]}, "$extensions": {"com.c65llc.airframe": {"tier": "semantic"}}},
  "button-bg": {"$type": "color", "$value": "{ink}", "$extensions": {"com.c65llc.airframe": {"tier": "component", "component": "button"}}},
  "sidebar-bg": {"$type": "color", "$value": "{ink}", "$extensions": {"com.c65llc.airframe": {"tier": "component", "component": "sidebar"}}}
}`,
		"design-system/components/button.yaml":  "id: button\nruling: \"@ruling:button\"\ntokens: [button-bg]\nshared: true\n",
		"design-system/components/sidebar.yaml": "id: sidebar\nruling: \"@ruling:sidebar\"\ntokens: [sidebar-bg]\nowners: [src/**]\n",
	}
	useBase(t, base)
	dir := t.TempDir()
	writeApp(t, dir, map[string]string{
		"airframe.yaml":                 "version: 1\nextends:\n  name: reef-ui\n  repo: https://example.com/reef-ui.git\n  commit: 254d15f0123456789abcdef0123456789abcdef0\nplatforms:\n  json: {emit: [json]}\n",
		"design-system/app.tokens.json": `{"brand": {"$type": "color", "$value": "{ink}", "$extensions": {"com.c65llc.airframe": {"tier": "semantic"}}}}`,
		"starboard.yaml":                "version: 1\ncontent: flows\n",
		"flows/screens.yaml":            "widgets:\n  button:\n    layout:\n      - {region: face, kind: section, style: {surface: button-bg, text: brand}}\n  side:\n    layout:\n      - {region: list, kind: section, style: {surface: sidebar-bg}}\n",
	})
	code, stdout, stderr := run("--root", dir, "widget", "declare", "button")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, stderr, "note: widget button has the id of component button of base reef-ui")
	assert.Contains(t, stdout, "  button-face-surface -> button-bg (component button)\n  button-face-text -> brand\n")
	assert.Contains(t, stdout, "listed its tokens in design-system/components/button.yaml\n")
	assert.Equal(t, "id: button\ntokens: [button-face-surface]\n", readFile(t, dir, "design-system/components/button.yaml"))
	src := readFile(t, dir, "design-system/widgets/button.tokens.json")
	assert.Contains(t, src, `"tier": "component"`)
	assert.Contains(t, src, `"component": "button"`)
	code, stdout, stderr = run("--root", dir, "build")
	require.Equal(t, ExitOK, code, stdout+stderr)
	_, stdout, stderr = run("--root", dir, "lint", "--strict")
	assert.NotContains(t, stdout+stderr, "error tier-violation")
	assert.NotContains(t, stdout+stderr, "error schema-invalid")

	// A base component that is not shared needs the app's owners first.
	code, _, stderr = run("--root", dir, "widget", "declare", "side")
	assert.Equal(t, ExitFindings, code)
	assert.Contains(t, stderr, "the widget picks a component's tokens of base component sidebar, which is not shared: add design-system/components/sidebar.yaml with its owners in this project, then declare again")
}
