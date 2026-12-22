// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package wasmbridge

import (
	"encoding/json"
	"fmt"
	"github.com/c65llc/airframe/internal/mcp"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/report"
	"github.com/c65llc/airframe/internal/scaffold"
	"github.com/c65llc/airframe/internal/specimen"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// readFiles is the project at dir, from the repository root, as the files
// map every bridge function takes.
func readFiles(t *testing.T, dir string) map[string]string {
	t.Helper()
	root := filepath.Join("..", "..", filepath.FromSlash(dir))
	files := map[string]string{}
	require.NoError(t, filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = string(b)
		return nil
	}))
	return files
}

// consumers is testdata/consumers as files.
func consumers(t *testing.T) map[string]string { return readFiles(t, "testdata/consumers") }

// call runs Call with args marshalled and returns the decoded envelope.
func call(t *testing.T, fn string, args any) (ok bool, value json.RawMessage, msg string) {
	t.Helper()
	in, err := json.Marshal(args)
	require.NoError(t, err)
	var out struct {
		OK    bool            `json:"ok"`
		Value json.RawMessage `json:"value"`
		Error string          `json:"error"`
	}
	require.NoError(t, json.Unmarshal([]byte(Call(fn, string(in))), &out))
	return out.OK, out.Value, out.Error
}

// mustCall is call for a call that must succeed, decoding its value into v.
func mustCall(t *testing.T, fn string, args, v any) json.RawMessage {
	t.Helper()
	ok, value, msg := call(t, fn, args)
	require.True(t, ok, "%s: %s", fn, msg)
	if v != nil {
		require.NoError(t, json.Unmarshal(value, v))
	}
	return value
}

func TestNamesAreTheBridge(t *testing.T) {
	assert.Equal(t, []string{"lint", "format", "build", "show", "find", "usages", "canRead", "matrix", "contrastRules", "contrastRuleSet", "components", "diff", "specimen", "tokenSet", "componentSet", "axisSet", "scope", "values", "refs", "complete", "literals", "gamut", "triggers", "agentTools", "agentCall", "exportFigma", "exportSpecimen", "declareWidget", "retireTreatment", "importCSS", "extract", "init", "rename"}, Names)
	for _, n := range Names {
		assert.Contains(t, funcs, n)
	}
	assert.Len(t, funcs, len(Names))
}

func TestAgentFunctionsMatchTheMCPPackage(t *testing.T) {
	f := consumers(t)
	value := mustCall(t, "agentTools", map[string]any{}, nil)
	want, err := json.Marshal(mcp.AgentTools())
	require.NoError(t, err)
	assert.JSONEq(t, string(want), string(value))

	args := json.RawMessage(`{"query":"accent"}`)
	res, err := mcp.AgentCall(f, "airframe_find", args)
	require.NoError(t, err)
	want, err = json.Marshal(res)
	require.NoError(t, err)
	value = mustCall(t, "agentCall", map[string]any{"files": f, "name": "airframe_find", "args": args}, nil)
	assert.JSONEq(t, sansAudit(t, string(want)), sansAudit(t, string(value)))

	ok, _, msg := call(t, "agentCall", map[string]any{"files": f, "name": "airframe_diff"})
	assert.False(t, ok)
	assert.Contains(t, msg, "unknown tool")
	ok, _, msg = call(t, "agentCall", map[string]any{"files": map[string]string{"../x": ""}, "name": "airframe_find"})
	assert.False(t, ok)
	assert.Contains(t, msg, "not a path from the project root")
}

func TestLint(t *testing.T) {
	var r struct {
		Version  int              `json:"version"`
		Errors   []map[string]any `json:"errors"`
		Warnings []map[string]any `json:"warnings"`
	}
	mustCall(t, "lint", map[string]any{"files": consumers(t)}, &r)
	assert.Equal(t, 1, r.Version)
	assert.NotNil(t, r.Errors)

	// A project with no airframe.yaml lints to its load error, as the CLI.
	mustCall(t, "lint", map[string]any{"files": map[string]string{}}, &r)
	require.Len(t, r.Errors, 1)
	assert.Equal(t, "config-missing", r.Errors[0]["rule"])
}

func TestLintStrict(t *testing.T) {
	f := consumers(t)
	plain := mustCall(t, "lint", map[string]any{"files": f}, nil)
	strict := mustCall(t, "lint", map[string]any{"files": f, "strict": true}, nil)
	assert.NotEmpty(t, plain)
	assert.NotEmpty(t, strict)
}

func TestFormat(t *testing.T) {
	f := consumers(t)
	type result struct {
		Files map[string]string `json:"files"`
	}
	var r result
	mustCall(t, "format", map[string]any{"files": f}, &r)
	for name, data := range r.Files {
		f[name] = data
	}
	r = result{}
	mustCall(t, "format", map[string]any{"files": f}, &r)
	assert.Empty(t, r.Files, "formatted files are left out")
	assert.NotNil(t, r.Files)

	name := "design-system/components/button.yaml"
	f[name] = "id:   button\ntokens: [button-bg, button-ink]\n"
	r = result{}
	mustCall(t, "format", map[string]any{"files": f}, &r)
	assert.Equal(t, map[string]string{name: "id: button\ntokens: [button-bg, button-ink]\n"}, r.Files)

	// A file that does not parse is reported, and the rest still formatted.
	f[name] = "id: [\n"
	var bad struct {
		Errors map[string]string `json:"errors"`
	}
	mustCall(t, "format", map[string]any{"files": f}, &bad)
	assert.Contains(t, bad.Errors, name)
}

func TestBuild(t *testing.T) {
	type result struct {
		Files       map[string]string `json:"files"`
		Diagnostics struct {
			Errors []any `json:"errors"`
		} `json:"diagnostics"`
	}
	f := consumers(t)
	var r result
	mustCall(t, "build", map[string]any{"files": f}, &r)
	assert.Contains(t, r.Files, "android/generated/DesignTokens.kt")
	assert.Empty(t, r.Diagnostics.Errors)

	// An output that is up to date is left out.
	for name, data := range r.Files {
		f[name] = data
	}
	r = result{}
	mustCall(t, "build", map[string]any{"files": f}, &r)
	assert.Empty(t, r.Files)

	// A project that does not load builds nothing and says why.
	r = result{}
	mustCall(t, "build", map[string]any{"files": map[string]string{"airframe.yaml": "version: 2\n"}}, &r)
	assert.Empty(t, r.Files)
	assert.NotEmpty(t, r.Diagnostics.Errors)
}

func TestShow(t *testing.T) {
	var tok map[string]any
	mustCall(t, "show", map[string]any{"files": consumers(t), "name": "surface"}, &tok)
	assert.Equal(t, "surface", tok["name"])
	assert.NotEmpty(t, tok["recordVersion"])

	var c map[string]any
	mustCall(t, "show", map[string]any{"files": consumers(t), "name": "button", "component": true}, &c)
	assert.Equal(t, "button", c["id"])

	ok, _, msg := call(t, "show", map[string]any{"files": consumers(t), "name": "nope"})
	assert.False(t, ok)
	assert.Contains(t, msg, `show: unknown token or component "nope"`)
}

func TestFind(t *testing.T) {
	var hits []map[string]any
	mustCall(t, "find", map[string]any{"files": consumers(t), "query": "surface"}, &hits)
	require.NotEmpty(t, hits)
	assert.Equal(t, "surface", hits[0]["name"])

	// file is a path from the project root.
	mustCall(t, "find", map[string]any{"files": consumers(t), "query": "button", "file": "web/src/page.tsx"}, &hits)
	for _, h := range hits {
		assert.NotEqual(t, "button-bg", h["name"], "page.tsx is not a button owner")
	}
	ok, _, msg := call(t, "find", map[string]any{"files": consumers(t), "query": "x", "file": "/abs"})
	assert.False(t, ok)
	assert.Contains(t, msg, "is absolute")
}

func TestUsages(t *testing.T) {
	var u map[string]any
	mustCall(t, "usages", map[string]any{"files": consumers(t), "token": "button-bg"}, &u)
	assert.NotEmpty(t, u)
}

func TestCanRead(t *testing.T) {
	var r struct {
		Allowed bool   `json:"allowed"`
		Why     string `json:"why"`
	}
	mustCall(t, "canRead", map[string]any{"files": consumers(t), "file": "web/src/page.tsx", "token": "button-bg"}, &r)
	assert.False(t, r.Allowed)
	assert.NotEmpty(t, r.Why)
	mustCall(t, "canRead", map[string]any{"files": consumers(t), "file": "web/src/button/Button.tsx", "token": "button-bg"}, &r)
	assert.True(t, r.Allowed)
}

func TestMatrix(t *testing.T) {
	var cells []struct {
		Invariant, FG, BG, Context string
		Ratio, Min                 float64
		RatioText                  string
		Pass                       bool
	}
	mustCall(t, "matrix", map[string]any{"files": readFiles(t, "testdata/minimal")}, &cells)
	require.Len(t, cells, 2, "ink-on-surface over appearance: light and dark")
	assert.Equal(t, "ink-on-surface", cells[0].Invariant)
	assert.Equal(t, "ink", cells[0].FG)
	assert.Equal(t, "surface", cells[0].BG)
	assert.Equal(t, "appearance:light", cells[0].Context)
	assert.Equal(t, "appearance:dark", cells[1].Context)
	assert.Equal(t, 4.5, cells[0].Min)
	assert.Greater(t, cells[0].Ratio, 4.5)
	assert.True(t, cells[0].Pass)

	// A failing pair fails in the matrix as lint fails it.
	f := readFiles(t, "internal/selftest/fixtures/flag/contrast-below")
	mustCall(t, "matrix", map[string]any{"files": f}, &cells)
	require.NotEmpty(t, cells)
	failing := 0
	var lint struct {
		Errors []struct{ Rule, Message string }
	}
	mustCall(t, "lint", map[string]any{"files": f}, &lint)
	for _, c := range cells {
		if !c.Pass {
			failing++
			assert.Less(t, c.Ratio, c.Min)
			// The text is the very string lint's finding writes.
			found := false
			for _, d := range lint.Errors {
				if d.Rule == "contrast-below" && strings.Contains(d.Message, " is "+c.RatioText) {
					found = true
				}
			}
			assert.True(t, found, "a contrast-below finding says %s", c.RatioText)
		}
	}
	assert.Positive(t, failing)
	assert.Regexp(t, `^\d+\.\d\d:1$`, cells[0].RatioText)

	// No invariants: an empty matrix, not null.
	value := mustCall(t, "matrix", map[string]any{"files": consumers(t)}, nil)
	assert.JSONEq(t, `[]`, string(value))
}

func TestValues(t *testing.T) {
	var r struct {
		Axes []struct {
			Name string `json:"name"`
		} `json:"axes"`
		Sheets []string `json:"sheets"`
		Tokens []struct {
			Name     string `json:"name"`
			Varies   []string
			Values   []struct{ Value, Hex, Error string }
			Readable *struct {
				Allowed bool
				Why     string
			}
		} `json:"tokens"`
	}
	contexts := []map[string]string{{"appearance": "light"}, {"appearance": "dark"}}
	mustCall(t, "values", map[string]any{"files": consumers(t), "contexts": contexts, "file": "web/src/page.tsx"}, &r)
	require.Len(t, r.Axes, 2)
	assert.Equal(t, []string{""}, r.Sheets)
	require.NotEmpty(t, r.Tokens)
	for _, tok := range r.Tokens {
		require.Len(t, tok.Values, 2, tok.Name)
		require.NotNil(t, tok.Readable, tok.Name)
	}

	// No file: no readable; no contexts: no values.
	r.Tokens = nil
	mustCall(t, "values", map[string]any{"files": consumers(t)}, &r)
	assert.Nil(t, r.Tokens[0].Readable)
	assert.Empty(t, r.Tokens[0].Values)

	ok, _, msg := call(t, "values", map[string]any{"files": consumers(t), "contexts": []map[string]string{{"appearance": "sepia"}}})
	assert.False(t, ok)
	assert.Equal(t, `values: unknown value "sepia" for axis appearance`, msg)
	ok, _, msg = call(t, "values", map[string]any{"files": consumers(t), "file": "/abs.tsx"})
	assert.False(t, ok)
	assert.Contains(t, msg, "is absolute")
}

// TestValuesSetIsTheTokenAsTokenSetTakesIt sets each token's set, its
// fields as values reports them, back onto it: no token's value changes in
// any context, and the token reads back with the same set. (A literal may
// be respelled in its canonical DTCG form, 44 as {"value": 44, "unit":
// "px"}; the app's form sends only the fields the user changes.)
// xaml-default holds Thickness and CornerRadius tokens, so xaml is in it.
func TestValuesSetIsTheTokenAsTokenSetTakesIt(t *testing.T) {
	type token struct {
		Name   string                     `json:"name"`
		File   string                     `json:"file"`
		Set    map[string]json.RawMessage `json:"set"`
		Values []json.RawMessage          `json:"values"`
	}
	for _, dir := range []string{"testdata/consumers", "testdata/apple", "testdata/minimal", "testdata/xaml-default"} {
		files := readFiles(t, dir)
		var axes struct {
			Axes []struct {
				Name   string   `json:"name"`
				Values []string `json:"values"`
			} `json:"axes"`
		}
		mustCall(t, "values", map[string]any{"files": files}, &axes)
		contexts := []map[string]string{{}}
		for _, a := range axes.Axes {
			for _, v := range a.Values {
				contexts = append(contexts, map[string]string{a.Name: v})
			}
		}
		read := func(f map[string]string) map[string]token {
			var v struct {
				Tokens []token `json:"tokens"`
			}
			mustCall(t, "values", map[string]any{"files": f, "contexts": contexts}, &v)
			out := map[string]token{}
			for _, tok := range v.Tokens {
				out[tok.Name] = tok
			}
			return out
		}
		before := read(files)
		require.NotEmpty(t, before, dir)
		if dir == "testdata/xaml-default" {
			assert.JSONEq(t, `"thickness"`, string(before["inset"].Set["xaml"]))
		}
		for name, tok := range before {
			assert.Contains(t, files, tok.File, "%s %s: file is the token's base file", dir, name)
			assert.Contains(t, tok.Set, "$value", name)
			var r struct {
				Files   map[string]string `json:"files"`
				Refused string            `json:"refused"`
			}
			mustCall(t, "tokenSet", map[string]any{"files": files, "name": name, "set": tok.Set}, &r)
			require.Empty(t, r.Refused, "%s %s", dir, name)
			edited := maps.Clone(files)
			maps.Copy(edited, r.Files)
			after := read(edited)
			for other, a := range after {
				assert.Equal(t, before[other].Values, a.Values, "%s: setting %s back changes %s", dir, name, other)
			}
			assert.Equal(t, tok.Set, after[name].Set, "%s %s reads back with the same set", dir, name)
		}
	}
}

// TestEditDiffsAndLintDelta: an edit's result carries the core's unified
// diff of each file it writes, and how lint's findings change.
func TestEditDiffsAndLintDelta(t *testing.T) {
	files := consumers(t)
	var r struct {
		Files     map[string]string `json:"files"`
		Generated map[string]string `json:"generated"`
		Diffs     map[string]string `json:"diffs"`
		LintDelta struct {
			Added   []map[string]any `json:"added"`
			Removed []map[string]any `json:"removed"`
		} `json:"lintDelta"`
	}
	mustCall(t, "tokenSet", map[string]any{"files": files, "name": "accent", "set": map[string]any{"$value": "{gray.900}"}}, &r)
	require.NotEmpty(t, r.Files)
	for name := range r.Files {
		assert.Contains(t, r.Diffs[name], "--- a/"+name+"\n+++ b/"+name+"\n", name)
		assert.Contains(t, r.Diffs[name], `+    "$value": "{gray.900}"`, name)
	}
	for name := range r.Generated {
		assert.Contains(t, r.Diffs, name, "outputs have diffs too")
	}
	assert.NotNil(t, r.LintDelta.Added)
	assert.NotNil(t, r.LintDelta.Removed)

	// Giving button a noun fixes nothing lint reports, but a change to
	// its file is diffed; a lint error it resolves is in removed.
	mustCall(t, "componentSet", map[string]any{"files": files, "id": "button", "set": map[string]any{"noun": "Button"}}, &r)
	assert.NotEmpty(t, r.Diffs["design-system/components/button.yaml"])
	mustCall(t, "tokenSet", map[string]any{"files": files, "name": "accent", "set": map[string]any{"$value": "{nope.x}"}}, &r)
	assert.NotEmpty(t, r.LintDelta.Added, "an alias to nothing adds findings")

	// A new file diffs from /dev/null.
	mustCall(t, "componentSet", map[string]any{"files": files, "id": "chip", "set": map[string]any{"noun": "Chip"}, "create": true}, &r)
	assert.Contains(t, r.Diffs["design-system/components/chip.yaml"], "--- /dev/null\n")
}

func TestComponents(t *testing.T) {
	var r struct {
		Platforms  []string         `json:"platforms"`
		Components []map[string]any `json:"components"`
	}
	mustCall(t, "components", map[string]any{"files": consumers(t)}, &r)
	assert.Equal(t, []string{"web", "apple", "android", "windows"}, r.Platforms, "the configured platforms, in config order")
	require.Len(t, r.Components, 1)
	assert.Equal(t, "button", r.Components[0]["id"])
	assert.Contains(t, r.Components[0], "ruling")
	assert.Contains(t, r.Components[0], "consumers")
}

func TestDiff(t *testing.T) {
	base := consumers(t)
	head := consumers(t)
	name := "design-system/tokens/semantic.tokens.json"
	head[name] = strings.Replace(head[name], `"{blue.500}"`, `"{gray.900}"`, 1)
	var r struct {
		Version int              `json:"version"`
		Changed []map[string]any `json:"changed"`
		Added   []any            `json:"added"`
	}
	mustCall(t, "diff", map[string]any{"base": base, "head": head}, &r)
	assert.Equal(t, 1, r.Version)
	require.NotEmpty(t, r.Changed)
	assert.Equal(t, "accent", r.Changed[0]["name"])
	assert.NotNil(t, r.Added)

	// A side with no airframe.yaml is an empty token set.
	mustCall(t, "diff", map[string]any{"base": map[string]string{}, "head": head}, &r)
	assert.NotEmpty(t, r.Added)

	ok, _, msg := call(t, "diff", map[string]any{"base": map[string]string{}, "head": map[string]string{}})
	assert.False(t, ok)
	assert.Contains(t, msg, "neither side has airframe.yaml")

	broken := consumers(t)
	broken[name] = "{"
	ok, _, msg = call(t, "diff", map[string]any{"base": broken, "head": head})
	assert.False(t, ok)
	assert.Contains(t, msg, "diff: the base project does not load")
}

func TestSpecimen(t *testing.T) {
	var svg string
	mustCall(t, "specimen", map[string]any{"files": consumers(t), "sheet": "colors"}, &svg)
	assert.True(t, strings.HasPrefix(svg, "<svg"), svg[:min(40, len(svg))])

	ok, _, msg := call(t, "specimen", map[string]any{"files": consumers(t), "sheet": "nope"})
	assert.False(t, ok)
	assert.Contains(t, msg, `invalid sheet "nope"`)
}

func TestTokenSet(t *testing.T) {
	f := consumers(t)
	var r struct {
		Files     map[string]string `json:"files"`
		Generated map[string]string `json:"generated"`
		Lint      struct {
			Version int `json:"version"`
		} `json:"lint"`
		Refused *string `json:"refused"`
	}
	mustCall(t, "tokenSet", map[string]any{"files": f, "name": "accent", "set": map[string]any{"$description": "The accent."}}, &r)
	name := "design-system/tokens/semantic.tokens.json"
	require.Contains(t, r.Files, name)
	assert.Contains(t, r.Files[name], `"$description": "The accent."`)
	assert.Contains(t, r.Generated, "web/src/generated/tokens.css")
	assert.Equal(t, 1, r.Lint.Version)
	assert.Nil(t, r.Refused)
	assert.Equal(t, consumers(t), f, "the files map is not changed")

	// An edit that would not load is refused, with the lint report.
	r.Files, r.Generated, r.Refused = nil, nil, nil
	mustCall(t, "tokenSet", map[string]any{"files": f, "name": "accent", "set": map[string]any{"$value": "{nope}"}}, &r)
	require.NotNil(t, r.Refused)
	assert.Contains(t, *r.Refused, "refused")
	assert.Empty(t, r.Generated)

	// baseVersion is the app's to check: the bridge refuses it.
	ok, _, msg := call(t, "tokenSet", map[string]any{"files": f, "name": "accent", "set": map[string]any{"$description": "x"}, "baseVersion": "abc"})
	assert.False(t, ok)
	assert.Contains(t, msg, `unknown field "baseVersion"`)
}

func TestComponentSet(t *testing.T) {
	var r struct {
		Files     map[string]string `json:"files"`
		Generated map[string]string `json:"generated"`
	}
	mustCall(t, "componentSet", map[string]any{"files": consumers(t), "id": "button", "set": map[string]any{"noun": "Button"}}, &r)
	name := "design-system/components/button.yaml"
	require.Contains(t, r.Files, name)
	assert.Contains(t, r.Files[name], "noun: Button")
	assert.NotNil(t, r.Generated)

	ok, _, msg := call(t, "componentSet", map[string]any{"files": consumers(t), "id": "nope", "set": map[string]any{"noun": "N"}})
	assert.False(t, ok)
	assert.Contains(t, msg, `componentSet: unknown component "nope"`)
}

func TestNoConfigIsAnError(t *testing.T) {
	for _, fn := range []string{"format", "show", "find", "usages", "canRead", "matrix", "contrastRules", "contrastRuleSet", "components", "specimen", "tokenSet", "componentSet"} {
		ok, _, msg := call(t, fn, map[string]any{"files": map[string]string{}})
		assert.False(t, ok, fn)
		assert.Contains(t, msg, fn+": no airframe.yaml", fn)
	}
}

// A project that does not load gets the core's neutral message, which
// names no MCP tool, from every function that needs one.
func TestConfigThatDoesNotLoadIsAnError(t *testing.T) {
	bad := map[string]string{"airframe.yaml": "version: 2\n"}
	for fn, args := range map[string]map[string]any{
		"format":       {},
		"matrix":       {},
		"components":   {},
		"show":         {"name": "surface"},
		"find":         {"query": "surface"},
		"usages":       {"token": "surface"},
		"canRead":      {"file": "web/src/page.tsx", "token": "surface"},
		"specimen":     {"sheet": "colors"},
		"tokenSet":     {"name": "surface", "set": map[string]any{"$description": "x"}},
		"componentSet": {"id": "button", "set": map[string]any{"noun": "B"}},
	} {
		args["files"] = bad
		ok, _, msg := call(t, fn, args)
		assert.False(t, ok, fn)
		assert.Equal(t, fn+": the project does not load; run lint for details", msg)
		assert.NotContains(t, msg, "airframe_")
	}

	// Other refusals speak neutrally too.
	ok, _, msg := call(t, "show", map[string]any{"files": consumers(t), "name": "nope"})
	assert.False(t, ok)
	assert.Equal(t, `show: unknown token or component "nope"; find finds tokens`, msg)
}

func TestBuildWarnsOfAStaleColorset(t *testing.T) {
	f := consumers(t)
	catalog := "apple/Generated/Assets.xcassets/Tokens/"
	f[catalog+"Contents.json"] = `{"info": {"author": "airframe", "version": 1}}`
	f[catalog+"Gone.colorset/Contents.json"] = "{}\n"
	var r struct {
		Diagnostics struct {
			Warnings []struct{ Rule, File string } `json:"warnings"`
		} `json:"diagnostics"`
	}
	mustCall(t, "build", map[string]any{"files": f}, &r)
	require.Len(t, r.Diagnostics.Warnings, 1)
	assert.Equal(t, "emitted-stale", r.Diagnostics.Warnings[0].Rule)
	assert.Equal(t, catalog+"Gone.colorset", r.Diagnostics.Warnings[0].File)
}

func TestBadPathIsRefused(t *testing.T) {
	ok, _, msg := call(t, "show", map[string]any{"files": map[string]string{"a//b": ""}, "name": "x"})
	assert.False(t, ok)
	assert.Contains(t, msg, `show: files: "a//b" is not a path from the project root`)
	ok, _, msg = call(t, "lint", map[string]any{"files": map[string]string{"../x": ""}})
	assert.False(t, ok)
	assert.Contains(t, msg, `lint: files: "../x" is not a path from the project root`)
	ok, _, msg = call(t, "diff", map[string]any{"base": map[string]string{"/x": ""}, "head": map[string]string{}})
	assert.False(t, ok)
	assert.Contains(t, msg, `diff: base: "/x" is not a path from the project root`)
}

func TestBadInputIsAnErrorEnvelope(t *testing.T) {
	for name, tc := range map[string]struct{ fn, arg, want string }{
		"unknown function": {"explode", `{}`, `unknown function "explode"`},
		"not JSON":         {"lint", `{`, "lint: invalid arguments"},
		"empty":            {"lint", ``, "lint: invalid arguments"},
		"unknown field":    {"lint", `{"files":{},"strikt":true}`, `unknown field "strikt"`},
		"trailing data":    {"matrix", `{"files":{}} {}`, "matrix: invalid arguments"},
		"trailing brace":   {"matrix", `{"files":{}}}`, "matrix: invalid arguments"},
		"trailing bracket": {"matrix", `{"files":{}} ]`, "matrix: invalid arguments"},
		"wrong type":       {"show", `{"files":{},"name":3}`, "show: invalid arguments"},
	} {
		t.Run(name, func(t *testing.T) {
			var out map[string]any
			require.NoError(t, json.Unmarshal([]byte(Call(tc.fn, tc.arg)), &out))
			assert.Equal(t, false, out["ok"])
			assert.Contains(t, out["error"], tc.want)
		})
	}
}

// Every function refuses an argument it does not take.
func TestEveryFunctionRefusesUnknownFields(t *testing.T) {
	for _, fn := range Names {
		ok, _, msg := call(t, fn, map[string]any{"bogus": 1})
		assert.False(t, ok, fn)
		assert.Contains(t, msg, fn+`: invalid arguments: json: unknown field "bogus"`)
	}
}

func TestPanicIsAnErrorEnvelope(t *testing.T) {
	saved := funcs["matrix"]
	t.Cleanup(func() { funcs["matrix"] = saved })
	funcs["matrix"] = func([]byte) (any, error) { panic("boom") }

	ok, _, msg := call(t, "matrix", map[string]any{"files": map[string]string{}})
	assert.False(t, ok)
	assert.Equal(t, "matrix: internal error: boom", msg)
}

func TestUnencodableValueIsAnErrorEnvelope(t *testing.T) {
	saved := funcs["matrix"]
	t.Cleanup(func() { funcs["matrix"] = saved })
	funcs["matrix"] = func([]byte) (any, error) { return func() {}, nil }

	ok, _, msg := call(t, "matrix", map[string]any{})
	assert.False(t, ok)
	assert.Contains(t, msg, "matrix: encoding the result")
}

// sansAudit is an agentCall result as JSON without its audit line, which
// names a random session and a duration, so two calls never match on it.
func sansAudit(t *testing.T, raw string) string {
	t.Helper()
	var v map[string]any
	require.NoError(t, json.Unmarshal([]byte(raw), &v))
	assert.Contains(t, v["audit"], "class=read", "each call is audit-logged")
	delete(v, "audit")
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return string(b)
}

// TestExportFigma: exportFigma gives the whole figma folder, at the
// default out when no platform emits figma, and at that platform's out
// when one does, even when build has already written it.
func TestExportFigma(t *testing.T) {
	type result struct {
		Dir         string            `json:"dir"`
		Configured  bool              `json:"configured"`
		Files       map[string]string `json:"files"`
		Diagnostics struct {
			Errors []any `json:"errors"`
		} `json:"diagnostics"`
	}
	f := consumers(t)
	var r result
	mustCall(t, "exportFigma", map[string]any{"files": f}, &r)
	assert.False(t, r.Configured)
	assert.Equal(t, "design-system/generated/figma", r.Dir)
	assert.Contains(t, r.Files, "design-system/generated/figma/IMPORT.md")
	for name := range r.Files {
		assert.True(t, strings.HasPrefix(name, r.Dir+"/"), name)
	}
	assert.Empty(t, r.Diagnostics.Errors)

	f["airframe.yaml"] = strings.Replace(f["airframe.yaml"], "platforms:\n", "platforms:\n  design: {emit: [figma], out: design/figma/}\n", 1)
	r = result{}
	mustCall(t, "exportFigma", map[string]any{"files": f}, &r)
	assert.True(t, r.Configured)
	assert.Equal(t, "design/figma", r.Dir)
	require.Contains(t, r.Files, "design/figma/IMPORT.md")
	for name, data := range r.Files {
		f[name] = data
	}
	r = result{}
	mustCall(t, "exportFigma", map[string]any{"files": f}, &r)
	assert.Contains(t, r.Files, "design/figma/IMPORT.md", "an export is whole, even when nothing changed")

	r = result{}
	mustCall(t, "exportFigma", map[string]any{"files": map[string]string{"airframe.yaml": "version: 2\n"}}, &r)
	assert.Empty(t, r.Files)
	assert.NotEmpty(t, r.Diagnostics.Errors)
}

// TestExportSpecimen: exportSpecimen gives every sheet the CLI's specimen
// writes, with the same bytes, under <content>/generated/specimen/, and
// nothing for a project that does not load.
func TestExportSpecimen(t *testing.T) {
	type result struct {
		Dir         string            `json:"dir"`
		Files       map[string]string `json:"files"`
		Diagnostics struct {
			Errors []any `json:"errors"`
		} `json:"diagnostics"`
	}
	f := consumers(t)
	var r result
	mustCall(t, "exportSpecimen", map[string]any{"files": f}, &r)
	assert.Equal(t, "design-system/generated/specimen", r.Dir)
	assert.Empty(t, r.Diagnostics.Errors)

	m := project.MemFS(f)
	p, _, err := project.LoadWith(m, baseSource, "")
	require.NoError(t, err)
	sheets, err := specimen.Render(p)
	require.NoError(t, err)
	require.NotEmpty(t, sheets)
	want := map[string]string{}
	for name, data := range sheets {
		want["design-system/generated/specimen/"+name] = string(data)
	}
	assert.Equal(t, want, r.Files)

	r = result{}
	mustCall(t, "exportSpecimen", map[string]any{"files": map[string]string{"airframe.yaml": "version: 2\n"}}, &r)
	assert.Empty(t, r.Files)
	assert.NotEmpty(t, r.Diagnostics.Errors)

	ok, _, msg := call(t, "exportSpecimen", map[string]any{"files": map[string]string{"../x": ""}})
	assert.False(t, ok)
	assert.Contains(t, msg, "not a path from the project root")
}

// TestDeclareWidget: declareWidget asks for the Starboard files it lacks,
// lists the widgets, and plans a declaration as `airframe widget declare`
// does, refusing what the CLI refuses.
func TestDeclareWidget(t *testing.T) {
	files := readFiles(t, "testdata/minimal")
	type result struct {
		Needs   []string `json:"needs"`
		Widgets []struct {
			ID    string `json:"id"`
			Title string `json:"title"`
		} `json:"widgets"`
		File   string            `json:"file"`
		Files  map[string]string `json:"files"`
		Minted []struct {
			Name, Target, Component string
		} `json:"minted"`
		Refused bool `json:"refused"`
	}
	var r result
	mustCall(t, "declareWidget", map[string]any{"files": files, "starboard": map[string]string{}}, &r)
	assert.Equal(t, []string{"starboard.yaml"}, r.Needs)
	starboard := map[string]string{"starboard.yaml": "version: 1\ncontent: flows\n"}
	r = result{}
	mustCall(t, "declareWidget", map[string]any{"files": files, "starboard": starboard}, &r)
	assert.Equal(t, []string{"flows/screens.yaml"}, r.Needs)

	starboard["flows/screens.yaml"] = "widgets:\n  price-card:\n    title: Price card\n    layout:\n      - region: card\n        kind: section\n" +
		"        style: {surface: surface, border: accent}\n  plain:\n    layout: [{region: box, kind: section}]\n"
	r = result{}
	mustCall(t, "declareWidget", map[string]any{"files": files, "starboard": starboard}, &r)
	assert.Empty(t, r.Needs)
	require.Len(t, r.Widgets, 2)
	assert.Equal(t, "price-card", r.Widgets[0].ID)
	assert.Equal(t, "Price card", r.Widgets[0].Title)
	assert.Empty(t, r.Files)

	r = result{}
	mustCall(t, "declareWidget", map[string]any{"files": files, "starboard": starboard, "id": "price-card"}, &r)
	assert.Equal(t, "design-system/widgets/price-card.tokens.json", r.File)
	assert.Contains(t, r.Files, r.File)
	assert.False(t, r.Refused)
	require.Len(t, r.Minted, 2)
	assert.Equal(t, "price-card-card-border", r.Minted[0].Name)
	assert.Equal(t, "accent", r.Minted[0].Target)

	for name, tc := range map[string]struct {
		files, starboard map[string]string
		id, want         string
	}{
		"unknown widget": {files, starboard, "nope", "no widget nope; the Starboard project defines price-card, plain"},
		"no widgets":     {files, map[string]string{"starboard.yaml": "version: 1\n", "docs/flows/screens.yaml": "screens: {}\n"}, "x", "defines no widgets"},
		"bad screens":    {files, map[string]string{"starboard.yaml": "version: 1\n", "docs/flows/screens.yaml": "widgets: ["}, "", "docs/flows/screens.yaml"},
		"bad starboard":  {files, map[string]string{"../x": ""}, "", "not a path from the project root"},
		"bad files":      {map[string]string{"../x": ""}, starboard, "plain", "not a path from the project root"},
		"project errors": {map[string]string{"airframe.yaml": "version: 2\n"}, starboard, "plain", "the project has errors"},
		"unknown picks":  {files, map[string]string{"starboard.yaml": "version: 1\n", "docs/flows/screens.yaml": "widgets:\n  w:\n    layout: [{region: a, kind: text, style: {text: no-such-token}}]\n"}, "w", "tokens the design system does not have"},
	} {
		t.Run(name, func(t *testing.T) {
			ok, _, msg := call(t, "declareWidget", map[string]any{"files": tc.files, "starboard": tc.starboard, "id": tc.id})
			assert.False(t, ok)
			assert.Contains(t, msg, tc.want)
		})
	}
}

func TestUsageCountsMatchConsumerReferences(t *testing.T) {
	files := readFiles(t, "testdata/consumers")
	var values report.ValuesReport
	mustCall(t, "values", map[string]any{"files": files, "usageCounts": true}, &values)
	require.NotNil(t, values.UsageCounts)
	got := *values.UsageCounts
	for _, token := range []string{"surface", "ink", "accent", "button-bg"} {
		var want report.Usages
		mustCall(t, "usages", map[string]any{"files": files, "token": token}, &want)
		assert.Equal(t, len(want.References), got[token], token)
	}
	assert.Positive(t, got["surface"], "the fixture must contain actual consumer reads")
	assert.NotContains(t, got, "", "unresolved references are not token reads")
}

func TestMatrixCanSuggestPassingLightness(t *testing.T) {
	files := readFiles(t, "internal/selftest/fixtures/flag/contrast-below")
	type repair struct {
		Lightness, Chroma, Hue, Alpha, Ratio float64
		RatioText, ModeKey                   string
	}
	var cells []struct {
		FG, Context string
		Pass        bool
		Min         float64
		Repair      *repair
	}
	mustCall(t, "matrix", map[string]any{"files": files}, &cells)
	for _, cell := range cells {
		assert.Nil(t, cell.Repair, "ordinary contrast calls do not compute repairs")
	}
	cells = nil
	mustCall(t, "matrix", map[string]any{"files": files, "repairs": true}, &cells)
	for _, cell := range cells {
		if cell.Pass {
			assert.Nil(t, cell.Repair)
			continue
		}
		require.NotNil(t, cell.Repair)
		assert.GreaterOrEqual(t, cell.Repair.Ratio, cell.Min)
		assert.NotEmpty(t, cell.Repair.RatioText)
		set := "$value"
		if cell.Repair.ModeKey != "" {
			set = "modes." + cell.Repair.ModeKey
		}
		var edit struct {
			Files   map[string]string
			Refused string
		}
		value := map[string]any{
			"colorSpace": "oklch",
			"components": []float64{cell.Repair.Lightness, cell.Repair.Chroma, cell.Repair.Hue},
			"alpha":      cell.Repair.Alpha,
		}
		mustCall(t, "tokenSet", map[string]any{"files": files, "name": cell.FG, "set": map[string]any{set: value}}, &edit)
		require.Empty(t, edit.Refused)
		require.NotEmpty(t, edit.Files)
		draft := maps.Clone(files)
		maps.Copy(draft, edit.Files)
		var after []struct {
			FG, Context string
			Pass        bool
		}
		mustCall(t, "matrix", map[string]any{"files": draft}, &after)
		assert.Contains(t, after, struct {
			FG, Context string
			Pass        bool
		}{cell.FG, cell.Context, true})
		return
	}
	t.Fatal("the fixture has no failing contrast check")
}

func TestContrastRepairFindsTheTargetInTheMeasuredContext(t *testing.T) {
	files := readFiles(t, "testdata/demo")
	const path = "design-system/tokens/semantic.tokens.json"
	var tokenDocument map[string]map[string]any
	require.NoError(t, json.Unmarshal([]byte(files[path]), &tokenDocument))
	tokenDocument["faint-source"] = tokenDocument["ink-faint"]
	tokenDocument["ink-faint"] = map[string]any{
		"$type": "color", "$value": "{faint-source}",
		"$extensions": map[string]any{"com.c65llc.airframe": map[string]any{"tier": "semantic"}},
	}
	encoded, err := json.Marshal(tokenDocument)
	require.NoError(t, err)
	files[path] = string(encoded)
	var cells []struct {
		Context string
		Pass    bool
		Repair  *struct {
			AliasChain []string
			Target     string
		}
	}
	mustCall(t, "matrix", map[string]any{"files": files, "repairs": true}, &cells)
	require.Len(t, cells, 4)
	cell := cells[3]
	assert.Equal(t, "appearance:dark", cell.Context)
	require.NotNil(t, cell.Repair)
	assert.Equal(t, []string{"ink-faint", "faint-source", "gray-600"}, cell.Repair.AliasChain)
	assert.Equal(t, "gray-600", cell.Repair.Target)
}

func TestContrastRepairNamesATokenToAliasAndEveryTokenRead(t *testing.T) {
	files := readFiles(t, "testdata/demo")
	type answer struct {
		FG, BG, Context string
		Pass            bool
		Min             float64
		Reads           []string
		Repair          *struct {
			ModeKey string
			Alias   *struct{ Token, Path string }
		}
	}
	var cells []answer
	mustCall(t, "matrix", map[string]any{"files": files}, &cells)
	assert.Nil(t, cells[0].Reads, "ordinary contrast calls do not say what they read")
	mustCall(t, "matrix", map[string]any{"files": files, "repairs": true}, &cells)
	fixed := false
	for _, cell := range cells {
		require.Contains(t, cell.Reads, cell.FG)
		require.Contains(t, cell.Reads, cell.BG)
		assert.Greater(t, len(cell.Reads), 2, "the primitives the pair aliases are read too")
		if cell.Pass || cell.FG != "ink-faint" {
			continue
		}
		require.NotNil(t, cell.Repair.Alias)
		set := "$value"
		if cell.Repair.ModeKey != "" {
			set = "modes." + cell.Repair.ModeKey
		}
		var edit struct {
			Files     map[string]string
			LintDelta struct {
				Added []struct{ Rule string }
			}
		}
		mustCall(t, "tokenSet", map[string]any{"files": files, "name": cell.FG, "set": map[string]any{set: "{" + cell.Repair.Alias.Path + "}"}}, &edit)
		assert.Empty(t, edit.LintDelta.Added, "an alias to a primitive breaks no rule of its own")
		draft := maps.Clone(files)
		maps.Copy(draft, edit.Files)
		var after []answer
		mustCall(t, "matrix", map[string]any{"files": draft}, &after)
		for _, now := range after {
			if now.FG == cell.FG && now.BG == cell.BG && now.Context == cell.Context {
				assert.True(t, now.Pass)
				fixed = true
			}
		}
	}
	assert.True(t, fixed, "the fixture has a failing check on ink-faint")
}

func TestContrastRepairNamesAnAliasWhenNoLightnessPasses(t *testing.T) {
	colour := func(value, alpha float64, tier string) string {
		return fmt.Sprintf(`{"$type":"color","$value":{"colorSpace":"srgb","components":[%g,%g,%g],"alpha":%g},"$extensions":{"com.c65llc.airframe":{"tier":"%s"}}}`, value, value, value, alpha, tier)
	}
	files := map[string]string{
		"airframe.yaml":      "version: 1\ncontent: ds\nplatforms:\n  web: {emit: [css], out: {css: tokens.css}}\n",
		"ds/invariants.yaml": "- {id: reads, kind: contrast, fg: ink, bg: white, min: 4.5}\n",
		"ds/tokens/colors.tokens.json": `{"white":` + colour(1, 1, "primitive") + `,"clear":` + colour(0, 0, "primitive") + `,"black":` + colour(0, 1, "primitive") +
			`,"ink":{"$type":"color","$value":"{clear}","$extensions":{"com.c65llc.airframe":{"tier":"semantic"}}}}`,
	}
	var cells []struct {
		Repair *struct {
			Lightness, Alpha float64
			Alias            *struct{ Token string }
		}
	}
	mustCall(t, "matrix", map[string]any{"files": files, "repairs": true}, &cells)
	require.Len(t, cells, 1)
	require.NotNil(t, cells[0].Repair)
	require.NotNil(t, cells[0].Repair.Alias)
	assert.Equal(t, "black", cells[0].Repair.Alias.Token)
	assert.InDelta(t, 0, cells[0].Repair.Lightness, 1e-9, "the repair is the alias's own colour")
	assert.InDelta(t, 1, cells[0].Repair.Alpha, 1e-9)

	files["ds/tokens/colors.tokens.json"] = `{"white":` + colour(1, 1, "primitive") + `,"ink":` + colour(0, 0, "primitive") + `}`
	cells = nil
	mustCall(t, "matrix", map[string]any{"files": files, "repairs": true}, &cells)
	require.Len(t, cells, 1)
	assert.Nil(t, cells[0].Repair, "a primitive aliases nothing")
}

// TestRetireTreatment: retireTreatment plans airframe retire --treatment:
// retired.yaml with the entry added and the uses retired-used will report;
// refusals are values.
func TestRetireTreatment(t *testing.T) {
	f := consumers(t)
	var r RetireTreatmentResult
	mustCall(t, "retireTreatment", map[string]any{"files": f, "id": "hairline-shadow", "ruling": "@ruling:x",
		"spellings": []map[string]string{{"adapter": "css", "pattern": `0 0 0 1px`}}}, &r)
	assert.Nil(t, r.Refused)
	assert.Equal(t, "design-system/retired.yaml", r.File)
	assert.Contains(t, r.Files[r.File], "- id: hairline-shadow\n  ruling: '@ruling:x'\n")
	require.NotEmpty(t, r.Uses)
	assert.Equal(t, "web/src/app.css", r.Uses[0].File)

	r = RetireTreatmentResult{}
	mustCall(t, "retireTreatment", map[string]any{"files": f, "id": "t", "spellings": []map[string]string{{"adapter": "go", "pattern": "x"}}}, &r)
	require.NotNil(t, r.Refused)
	assert.Contains(t, *r.Refused, `unknown adapter "go"`)
	assert.Empty(t, r.Files)

	r = RetireTreatmentResult{}
	mustCall(t, "retireTreatment", map[string]any{"files": f, "id": "Bad_ID", "spellings": []map[string]string{{"adapter": "css", "pattern": "x"}}}, &r)
	require.NotNil(t, r.Refused)
	assert.Empty(t, *r.Refused)
	assert.Contains(t, string(r.Diagnostics), "retired.yaml")

	broken := maps.Clone(f)
	broken["airframe.yaml"] = "version: 2\n"
	r = RetireTreatmentResult{}
	mustCall(t, "retireTreatment", map[string]any{"files": broken, "id": "t", "spellings": []map[string]string{{"adapter": "css", "pattern": "x"}}}, &r)
	require.NotNil(t, r.Refused)
	assert.Equal(t, "the project does not load cleanly; fix it first", *r.Refused)

	ok, _, msg := call(t, "retireTreatment", map[string]any{"files": map[string]string{"../x": ""}, "id": "t"})
	assert.False(t, ok)
	assert.Contains(t, msg, "not a path from the project root")
	ok, _, _ = call(t, "retireTreatment", map[string]any{"files": f, "bogus": 1})
	assert.False(t, ok)
}

// TestRename: rename plans airframe rename over the files sent and gives
// every file it would write (sources, consumer edits, rebuilt outputs);
// refusals and manual items are values.
func TestRename(t *testing.T) {
	f := consumers(t)
	var r RenameResult
	mustCall(t, "rename", map[string]any{"files": f, "old": "gap", "new": "spacing"}, &r)
	assert.Empty(t, r.Refused)
	assert.Equal(t, "gap", r.OldPath)
	assert.Equal(t, "spacing", r.NewPath)
	assert.Contains(t, r.Files["design-system/tokens/semantic.tokens.json"], `"spacing"`)
	assert.Contains(t, r.Files["web/src/generated/tokens.css"], "--spacing:")
	assert.NotContains(t, r.Files["web/src/generated/tokens.css"], "--gap:")
	assert.Contains(t, r.Files["airframe.yaml"], "space4: spacing")
	assert.NotEmpty(t, r.Edits)
	assert.Empty(t, r.Manual)
	for name, text := range r.Files {
		assert.NotEqual(t, f[name], text, "%s is listed only when it changes", name)
	}

	// The renamed files, sent back, lint clean and build to themselves.
	after := maps.Clone(f)
	maps.Copy(after, r.Files)
	var b struct {
		Files map[string]string `json:"files"`
	}
	mustCall(t, "build", map[string]any{"files": after}, &b)
	assert.Empty(t, b.Files)

	r = RenameResult{}
	mustCall(t, "rename", map[string]any{"files": f, "old": "space-2", "new": "space-two"}, &r)
	assert.Empty(t, r.Refused)
	require.NotEmpty(t, r.Manual)
	assert.Contains(t, r.Manual[0].Message, "space-2")

	r = RenameResult{}
	mustCall(t, "rename", map[string]any{"files": f, "old": "button-bg", "new": "bg-button"}, &r)
	require.NotEmpty(t, r.Moves)
	assert.True(t, r.Moves[0].Reordered)

	for old, msg := range map[string]string{"gpa": "there is no token gpa", "hairline": "token hairline already exists"} {
		r = RenameResult{}
		newName := "spacing"
		if old == "hairline" {
			old, newName = "gap", "hairline"
		}
		mustCall(t, "rename", map[string]any{"files": f, "old": old, "new": newName}, &r)
		assert.Contains(t, r.Refused, msg)
		assert.Empty(t, r.Files)
	}

	r = RenameResult{}
	broken := maps.Clone(f)
	broken["airframe.yaml"] = "version: 2\n"
	mustCall(t, "rename", map[string]any{"files": broken, "old": "gap", "new": "spacing"}, &r)
	assert.Equal(t, "rename: the project does not load cleanly; fix it first", r.Refused)
	assert.Contains(t, string(r.Diagnostics), "error")

	ok, _, msg := call(t, "rename", map[string]any{"files": map[string]string{"../x": ""}, "old": "a", "new": "b"})
	assert.False(t, ok)
	assert.Contains(t, msg, "not a path from the project root")
	ok, _, _ = call(t, "rename", map[string]any{"files": f, "bogus": 1})
	assert.False(t, ok)
}

// TestRenameStaleColorsets: a colorset the rename leaves stale is listed to
// delete when it holds only what airframe wrote, and as kept when it holds
// anything else, as the CLI removes or keeps it.
func TestRenameStaleColorsets(t *testing.T) {
	f := consumers(t)
	var b struct {
		Files map[string]string `json:"files"`
	}
	mustCall(t, "build", map[string]any{"files": f}, &b)
	built := maps.Clone(f)
	maps.Copy(built, b.Files)
	const dir = "apple/Generated/Assets.xcassets/Tokens/Accent.colorset"
	require.Contains(t, built, dir+"/Contents.json")

	var r RenameResult
	mustCall(t, "rename", map[string]any{"files": built, "old": "accent", "new": "brand"}, &r)
	require.Empty(t, r.Refused)
	assert.Equal(t, []string{dir}, r.Stale)
	assert.Empty(t, r.Kept)

	built[dir+"/notes.txt"] = "mine\n"
	r = RenameResult{}
	mustCall(t, "rename", map[string]any{"files": built, "old": "accent", "new": "brand"}, &r)
	assert.Empty(t, r.Stale)
	assert.Equal(t, []KeptColorset{{Dir: dir, Foreign: []string{"notes.txt"}}}, r.Kept)
}

// TestInit: init gives scaffold.Init's files as text; an unknown profile
// is an error.
func TestInit(t *testing.T) {
	var got map[string]string
	mustCall(t, "init", map[string]any{"profile": "base"}, &got)
	want, err := scaffold.Init("base")
	require.NoError(t, err)
	assert.Equal(t, stringsOf(want), got)
	got = nil
	mustCall(t, "init", map[string]any{}, &got)
	assert.Contains(t, got, "design-system/generated/css/tokens.css")
	ok, _, msg := call(t, "init", map[string]any{"profile": "nope"})
	assert.False(t, ok)
	assert.Contains(t, msg, "unknown profile nope")
	ok, _, _ = call(t, "init", map[string]any{"bogus": 1})
	assert.False(t, ok)
}
