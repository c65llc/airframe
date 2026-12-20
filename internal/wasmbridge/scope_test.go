// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package wasmbridge

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// hostSelect reads a folder, all, as the PWA's hosts do (web/app's
// selectFiles): airframe.yaml, then what scope says to walk, look for and
// read, asking again until nothing new comes. It returns what it read and
// which paths it read in full.
func hostSelect(t *testing.T, all map[string]string) (map[string]string, []string) {
	t.Helper()
	files := map[string]string{"airframe.yaml": all["airframe.yaml"]}
	listed := map[string]bool{}
	full := map[string]bool{"airframe.yaml": true}
	walked := map[string]bool{}
	var s Scope
	for range 8 {
		view := map[string]string{}
		for p := range listed {
			view[p] = ""
		}
		maps.Copy(view, files)
		var r Scope
		mustCall(t, "scope", map[string]any{"files": view}, &r)
		s = r
		changed := false
		for _, d := range s.Walk {
			if walked[d] {
				continue
			}
			walked[d] = true
			for p := range all {
				if (d == "." || strings.HasPrefix(p, d+"/")) && !strings.HasPrefix(p, "node_modules/") && !listed[p] {
					listed[p], changed = true, true
				}
			}
		}
		for _, p := range s.Named {
			if _, ok := all[p]; ok && !listed[p] {
				listed[p], changed = true, true
			}
		}
		for _, p := range s.Read {
			if !full[p] && listed[p] {
				full[p], files[p], changed = true, all[p], true
			}
		}
		if !changed {
			break
		}
	}
	for _, p := range s.Present {
		if !full[p] {
			files[p] = ""
		}
	}
	return files, slices.Sorted(maps.Keys(full))
}

// project is testdata/consumers with a Gantry project, a ruled component,
// and files no part of the project reaches.
func scopeProject(t *testing.T) map[string]string {
	t.Helper()
	all := consumers(t)
	for p, text := range readFiles(t, "testdata/gantry-project") {
		if p != "airframe.yaml" {
			all[p] = text
		}
	}
	all["design-system/components/button.yaml"] = "id: button\nruling: \"@ruling:tab-strip\"\ntokens: [button-bg, button-ink]\n" +
		"owners: [web/src/button/**]\nimplementations: {web: web/src/button/Button.tsx, apple: \"n/a: not yet\"}\n"
	all["node_modules/pkg/index.css"] = ".x { color: var(--surface); }\n"
	all["notes/todo.txt"] = "unrelated\n"
	all["web/README.md"] = "not a consumer\n"
	return all
}

func TestScopeReadsWhatLintNeeds(t *testing.T) {
	all := scopeProject(t)
	files, full := hostSelect(t, all)

	// Lint of what the host read equals lint of the whole folder.
	want := mustCall(t, "lint", map[string]any{"files": withoutNodeModules(all)}, nil)
	got := mustCall(t, "lint", map[string]any{"files": files}, nil)
	assert.JSONEq(t, string(want), string(got))
	var c struct {
		Components []json.RawMessage `json:"components"`
	}
	mustCall(t, "components", map[string]any{"files": files}, &c)
	require.Len(t, c.Components, 1)
	assert.Contains(t, string(c.Components[0]), `"status":"ruled"`, "the ruling resolves against the Gantry project")

	assert.Contains(t, full, "gantry.yaml")
	assert.Contains(t, full, "docs/design/rulings/tab-strip.md")
	assert.Contains(t, full, "web/src/app.css")
	assert.Contains(t, full, "web/src/generated/tokens.css")
	assert.Contains(t, full, "android/src/button/Button.kt")
	assert.NotContains(t, full, "notes/todo.txt")
	assert.NotContains(t, full, "web/README.md")
	assert.NotContains(t, files, "node_modules/pkg/index.css")
}

// A component may answer to a ruling of the Gantry base gantry.yaml
// extends: the host reads the vendored base's config and records too, so
// the PWA resolves it as the CLI does.
func TestScopeReadsTheVendoredGantryBase(t *testing.T) {
	all := scopeProject(t)
	all["gantry.yaml"] = "version: 1\nextends: {name: site-design}\ncontent: docs/design\n"
	all[".gantry/base/site-design/gantry.yaml"] = "version: 1\nbase: true\ncontent: records\n"
	all[".gantry/base/site-design/records/rulings/site-button.md"] = "---\nid: site-button\nstatus: ruled\n---\n"
	all[".gantry/base/site-design/records/notes.txt"] = "not a ruling\n"
	all["design-system/components/button.yaml"] = strings.Replace(all["design-system/components/button.yaml"], "@ruling:tab-strip", "@ruling:site-button", 1)
	files, full := hostSelect(t, all)

	want := mustCall(t, "lint", map[string]any{"files": withoutNodeModules(all)}, nil)
	got := mustCall(t, "lint", map[string]any{"files": files}, nil)
	assert.JSONEq(t, string(want), string(got))
	assert.NotContains(t, string(got), "component-unruled")
	assert.Contains(t, full, ".gantry/base/site-design/gantry.yaml")
	assert.Contains(t, full, ".gantry/base/site-design/records/rulings/site-button.md")
	assert.NotContains(t, full, ".gantry/base/site-design/records/notes.txt")
}

func withoutNodeModules(all map[string]string) map[string]string {
	out := map[string]string{}
	for p, t := range all {
		if !strings.HasPrefix(p, "node_modules/") {
			out[p] = t
		}
	}
	return out
}

func TestScopeNamesOutputsAndImplementations(t *testing.T) {
	all := scopeProject(t)
	files, _ := hostSelect(t, all)
	var s Scope
	mustCall(t, "scope", map[string]any{"files": files}, &s)
	assert.Contains(t, s.Outputs, "web/src/generated/tokens.css")
	assert.Contains(t, s.Outputs, "android/generated/DesignTokens.kt")
	assert.Contains(t, s.Named, "android/generated/DesignTokens.kt", "an output not yet built is looked for")
	assert.Contains(t, s.Walk, "apple/Generated/Assets.xcassets/Tokens", "the colorset catalog, for stale colorsets")
	assert.Contains(t, s.Named, "web/src/button/Button.tsx")
	assert.NotContains(t, s.Named, "n/a: not yet")
}

func TestScopeBeforeTheConfigLoads(t *testing.T) {
	var s Scope
	mustCall(t, "scope", map[string]any{"files": map[string]string{}}, &s)
	assert.Equal(t, Scope{Walk: []string{}, Named: []string{}, Read: []string{}, Present: []string{}, Outputs: []string{}}, s)
	mustCall(t, "scope", map[string]any{"files": map[string]string{"airframe.yaml": "version: 2\n", "x": ""}}, &s)
	assert.Equal(t, []string{"airframe.yaml"}, s.Read)
	assert.Empty(t, s.Walk)
}

// scope never names a directory outside the root, even for a config that
// does not load because a consumers glob climbs out of it.
func TestScopeGivesTheContentRootAsTheConfigIsParsed(t *testing.T) {
	for config, want := range map[string]string{
		"version: 1\n":                               "design-system",
		"version: 1\n\"content\": ds\n":              "ds",
		"{version: 1, content: ds}\n":                "ds",
		"version: 1\ncontent: >-\n  ds\n":            "ds",
		"version: 1\ncontent: ./a//b/../c/ # here\n": "a/c",
		"version: 1\ncontent: a/..\n":                ".",
		"version: 1\ncontent: [\n":                   "",
	} {
		var s Scope
		mustCall(t, "scope", map[string]any{"files": map[string]string{"airframe.yaml": config}}, &s)
		assert.Equal(t, want, s.Content, config)
	}
}

func TestScopeNeverWalksOutOfTheRoot(t *testing.T) {
	cfg := "version: 1\ncontent: ds\nplatforms:\n  web:\n    emit: [css]\n    consumers: ['../../../**/*.css', '/abs/**/*.css', 'web/**/*.css']\n"
	var got Scope
	mustCall(t, "scope", map[string]any{"files": map[string]string{"airframe.yaml": cfg}}, &got)
	for _, d := range got.Walk {
		assert.False(t, d == ".." || strings.HasPrefix(d, "../") || strings.HasPrefix(d, "/"), "walk %q", d)
	}
	// Load refuses that config, so scope names nothing to walk; its own
	// check is the second line, for a base that got past Load.
	assert.Empty(t, got.Walk)
	for dir, want := range map[string]bool{
		".": true, "web/src": true, "a/../web": true,
		"..": false, "../..": false, "../../..": false, "a/../../x": false, "/etc": false, `a\b`: false, "C:/x": false,
	} {
		assert.Equal(t, want, underRoot(dir), dir)
	}
}

// A board the comps globs name, outside the content directory and every
// consumers glob, is read, so the host's lint finds its patterns too.
func TestScopeReadsTheComps(t *testing.T) {
	all := scopeProject(t)
	all["airframe.yaml"] += "comps: [docs/boards/*.html]\n"
	all["docs/boards/home.html"] = `<style>.pill { color: red; padding: 4px; }</style><span class="pill">a</span><span class="pill">b</span>`
	all["docs/boards/notes.txt"] = "not a board\n"
	files, full := hostSelect(t, all)
	assert.Contains(t, full, "docs/boards/home.html")
	assert.NotContains(t, full, "docs/boards/notes.txt")
	want := mustCall(t, "lint", map[string]any{"files": withoutNodeModules(all)}, nil)
	got := mustCall(t, "lint", map[string]any{"files": files}, nil)
	assert.JSONEq(t, string(want), string(got))
	assert.Contains(t, string(got), "comp-pattern-unmodelled")
}

// A stylesheet a comps board links, outside every glob, is read once the
// board is, so the host's extract sees the whole board as the CLI does.
func TestScopeReadsTheSheetsACompsBoardLinks(t *testing.T) {
	all := scopeProject(t)
	all["airframe.yaml"] += "comps: [docs/boards/*.html]\n"
	all["docs/boards/home.html"] = `<link rel="stylesheet" href="../assets/board.css?v=2"><link rel="stylesheet" href="https://cdn.test/x.css"><link rel="stylesheet" href="gone.css">` +
		`<span class="pill">a</span><span class="pill">b</span>`
	all["docs/assets/board.css"] = ".pill { color: red; padding: 4px; }"
	all["docs/assets/other.css"] = ".unused {}"
	files, full := hostSelect(t, all)
	assert.Contains(t, full, "docs/assets/board.css")
	assert.NotContains(t, full, "docs/assets/other.css")
	assert.NotContains(t, full, "docs/boards/gone.css")
	var r struct {
		Report struct {
			Patterns []struct {
				Class string `json:"class"`
			} `json:"patterns"`
			Problems []string `json:"problems"`
		} `json:"report"`
	}
	mustCall(t, "extract", map[string]any{"files": files, "board": "docs/boards/home.html"}, &r)
	require.Len(t, r.Report.Patterns, 1)
	assert.Equal(t, "pill", r.Report.Patterns[0].Class)
	assert.Len(t, r.Report.Problems, 2, "the remote sheet and the missing one, as the CLI reports them")
}

// A board linking a stylesheet by a backslash path names nothing the desktop
// host would refuse to watch: extract reports the sheet it cannot read, and
// the project still opens.
func TestScopeLeavesOutASheetPathTheHostWouldRefuse(t *testing.T) {
	all := scopeProject(t)
	all["airframe.yaml"] += "comps: [docs/boards/*.html]\n"
	all["docs/boards/home.html"] = `<link rel="stylesheet" href="assets\board.css"><link rel="stylesheet" href="assets%5Cother.css">` +
		`<span class="pill">a</span><span class="pill">b</span>`
	var s Scope
	mustCall(t, "scope", map[string]any{"files": all}, &s)
	for _, name := range append(append([]string{}, s.Named...), s.Read...) {
		assert.True(t, fsValid(name), "scope names %q, which the desktop host refuses", name)
	}
}

func TestScopeReadsConfiguredFigmaSnapshot(t *testing.T) {
	const mode = `{"gap":{"$type":"number","$value":6},"$extensions":{"com.figma.modeName":"Value"}}`
	for _, snapshot := range []string{"snapshot", "snapshot/Primitives/Value.tokens.json"} {
		all := map[string]string{
			"airframe.yaml":                         "version: 1\ncontent: ds\nfigma:\n  snapshot: " + snapshot + "\n",
			"ds/gap.tokens.json":                    `{"gap":{"$type":"number","$value":4,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`,
			"snapshot/Primitives/Value.tokens.json": mode,
			"snapshot/notes.md":                     "not a mode", "other/file.json": "{}",
		}
		files, full := hostSelect(t, all)
		assert.Contains(t, full, "snapshot/Primitives/Value.tokens.json")
		assert.NotContains(t, full, "snapshot/notes.md")
		assert.NotContains(t, full, "other/file.json")
		want := mustCall(t, "lint", map[string]any{"files": all}, nil)
		got := mustCall(t, "lint", map[string]any{"files": files}, nil)
		assert.JSONEq(t, string(want), string(got))
		assert.Contains(t, string(got), "figma-drift")
		assert.Contains(t, string(got), "Figma's resolved value differs")
	}
}

func TestScopeRetainsPreviousFigmaCollectionFilesWhenACombinedModeIsReset(t *testing.T) {
	const tokenFile = "ds/outline.tokens.json"
	const oldModeFile = "native/figma/Tokens/Value.tokens.json"
	all := map[string]string{
		"airframe.yaml": "version: 1\ncontent: ds\nmodes:\n  appearance: {values: [light, dark], base: light, web: {attr: data-theme}}\n  density: {values: [standard, compact], base: standard, web: {attr: data-density}}\nplatforms:\n  design: {emit: [figma], out: native/figma}\n",
		tokenFile:       `{"step":{"$type":"dimension","$value":{"value":8,"unit":"px"},"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}},"outline-gap":{"$type":"dimension","$value":"{step}","$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}}}`,
	}
	var built struct {
		Files map[string]string `json:"files"`
	}
	mustCall(t, "build", map[string]any{"files": all}, &built)
	require.Contains(t, built.Files, oldModeFile)
	maps.Copy(all, built.Files)
	var edit struct {
		Files     map[string]string `json:"files"`
		Generated map[string]string `json:"generated"`
		Refused   string            `json:"refused"`
	}
	const modeKey = "modes.appearance:dark+density:compact"
	mustCall(t, "tokenSet", map[string]any{"files": all, "name": "outline-gap", "set": map[string]any{modeKey: map[string]any{"value": 16, "unit": "px"}}}, &edit)
	require.Empty(t, edit.Refused)
	require.Contains(t, edit.Generated, "native/figma/Appearance × Density/dark + compact.tokens.json")
	maps.Copy(all, edit.Files)
	maps.Copy(all, edit.Generated)
	all["native/figma/unrelated.md"] = "not generated"
	all["native/figma/archive/nested/file.tokens.json"] = "not a generated collection file"
	all["unrelated/Tokens/Value.tokens.json"] = "not in the configured folder"
	files, full := hostSelect(t, all)
	assert.Contains(t, full, oldModeFile, "the desktop must stamp this previously emitted file before a reset regenerates it")
	assert.Equal(t, all[oldModeFile], files[oldModeFile])
	assert.NotContains(t, full, "native/figma/unrelated.md")
	assert.NotContains(t, full, "native/figma/archive/nested/file.tokens.json")
	assert.NotContains(t, full, "unrelated/Tokens/Value.tokens.json")
	var scopeResult Scope
	mustCall(t, "scope", map[string]any{"files": files}, &scopeResult)
	assert.Contains(t, scopeResult.Outputs, oldModeFile, "restored output uses the generated-file size budget")
	edit.Files, edit.Generated = nil, nil
	mustCall(t, "tokenSet", map[string]any{"files": files, "name": "outline-gap", "set": map[string]any{modeKey: nil}}, &edit)
	require.Empty(t, edit.Refused)
	assert.NotContains(t, edit.Generated, oldModeFile, "the restored output is already byte-identical on disk")
}

func TestScopeReadsExternalStudioReceiptAndNewDesignerSet(t *testing.T) {
	all := map[string]string{
		"airframe.yaml":                    "version: 1\nplatforms:\n  studio: {emit: [tokens-studio], out: exports/studio/}\n",
		"design-system/tokens.tokens.json": `{"gap":{"$type":"dimension","$value":{"value":4,"unit":"px"},"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`,
		"notes/unrelated.json":             `{"ignore":true}`,
	}
	var built struct {
		Files map[string]string `json:"files"`
	}
	mustCall(t, "build", map[string]any{"files": all}, &built)
	maps.Copy(all, built.Files)
	all["exports/studio/new.json"] = `{"fresh":{"$type":"number","$value":3}}`
	files, full := hostSelect(t, all)
	require.Contains(t, full, "airframe.lock.json")
	require.Contains(t, full, "exports/studio/new.json")
	require.Contains(t, full, "exports/studio/primitive.json")
	require.NotContains(t, full, "notes/unrelated.json")
	want := mustCall(t, "lint", map[string]any{"files": all}, nil)
	got := mustCall(t, "lint", map[string]any{"files": files}, nil)
	require.JSONEq(t, string(want), string(got))
	require.Contains(t, string(got), "tokens-studio-unreconciled")
}
