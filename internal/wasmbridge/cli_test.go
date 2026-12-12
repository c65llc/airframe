// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package wasmbridge

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/cli"
	"github.com/c65llc/airframe/internal/gittest"
	"github.com/c65llc/airframe/internal/lint"
)

// writeProject writes files under a new temporary directory and returns it.
func writeProject(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, data := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(data), 0o644))
	}
	return dir
}

// runCLI runs airframe --root dir with args and returns what it printed on
// stdout. Exit code 1 is accepted: lint exits 1 on findings.
func runCLI(t *testing.T, dir string, args ...string) string {
	t.Helper()
	var out, errOut bytes.Buffer
	code := cli.Main(append([]string{"--root", dir}, args...), strings.NewReader(""), &out, &errOut)
	require.Less(t, code, 2, "airframe %v: %s", args, errOut.String())
	return out.String()
}

// withoutKeys is the JSON object doc with keys removed.
func withoutKeys(t *testing.T, doc json.RawMessage, keys ...string) string {
	t.Helper()
	var m map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(doc, &m))
	for _, k := range keys {
		delete(m, k)
	}
	b, err := json.Marshal(m)
	require.NoError(t, err)
	return string(b)
}

// TestBridgeMatchesCLI runs each bridge function on testdata/consumers,
// read as a files map, and compares its JSON with what the CLI prints with
// --json for the same project on disk: the PWA must show exactly the CLI's
// results.
func TestBridgeMatchesCLI(t *testing.T) {
	files := consumers(t)
	dir := writeProject(t, files)

	t.Run("lint", func(t *testing.T) {
		for _, strict := range []bool{false, true} {
			args := []string{"lint", "--json"}
			if strict {
				args = append(args, "--strict")
			}
			got := mustCall(t, "lint", map[string]any{"files": files, "strict": strict}, nil)
			assert.JSONEq(t, runCLI(t, dir, args...), string(got))
		}
	})

	t.Run("show", func(t *testing.T) {
		for _, name := range []string{"surface", "accent", "gap", "button-bg", "gray-50"} {
			got := mustCall(t, "show", map[string]any{"files": files, "name": name}, nil)
			assert.JSONEq(t, runCLI(t, dir, "show", "--json", name), withoutKeys(t, got, "recordVersion"), name)
		}
		got := mustCall(t, "show", map[string]any{"files": files, "name": "button", "component": true}, nil)
		assert.JSONEq(t, runCLI(t, dir, "show", "--json", "--component", "button"), withoutKeys(t, got, "recordVersion"))
	})

	t.Run("values", func(t *testing.T) {
		// Each of show --json's values, by mode key, is values' for the
		// context that key names: the same resolution, the same spelling.
		var all struct {
			Tokens []struct {
				Name string `json:"name"`
			} `json:"tokens"`
		}
		mustCall(t, "values", map[string]any{"files": files}, &all)
		require.NotEmpty(t, all.Tokens)
		checked := 0
		for _, tok := range all.Tokens {
			var shown struct {
				Values []struct{ Key, Resolved string }
			}
			require.NoError(t, json.Unmarshal([]byte(runCLI(t, dir, "show", "--json", tok.Name)), &shown))
			var contexts []map[string]string
			for _, v := range shown.Values {
				ctx := map[string]string{}
				if v.Key != "default" {
					for _, pair := range strings.Split(v.Key, "+") {
						axis, val, _ := strings.Cut(pair, ":")
						ctx[axis] = val
					}
				}
				contexts = append(contexts, ctx)
			}
			var got struct {
				Tokens []struct {
					Name   string
					Values []struct{ Value string }
				}
			}
			mustCall(t, "values", map[string]any{"files": files, "contexts": contexts}, &got)
			for _, g := range got.Tokens {
				if g.Name != tok.Name {
					continue
				}
				for i, v := range shown.Values {
					assert.Equal(t, v.Resolved, g.Values[i].Value, "%s %s", tok.Name, v.Key)
					checked++
				}
			}
		}
		assert.Greater(t, checked, len(all.Tokens), "some tokens have mode keys")

		// readable is canRead's answer for each token.
		var r struct {
			Tokens []struct {
				Name     string
				Readable struct {
					Allowed bool
					Why     string
				}
			}
		}
		mustCall(t, "values", map[string]any{"files": files, "file": "web/src/page.tsx"}, &r)
		for _, tok := range r.Tokens {
			var cr struct {
				Allowed bool
				Why     string
			}
			mustCall(t, "canRead", map[string]any{"files": files, "file": "web/src/page.tsx", "token": tok.Name}, &cr)
			assert.Equal(t, cr, tok.Readable, tok.Name)
		}
	})

	t.Run("components", func(t *testing.T) {
		var got struct {
			Components []json.RawMessage `json:"components"`
		}
		mustCall(t, "components", map[string]any{"files": files}, &got)
		require.Len(t, got.Components, 1)
		assert.JSONEq(t, runCLI(t, dir, "show", "--json", "--component", "button"), string(got.Components[0]))
	})

	t.Run("find", func(t *testing.T) {
		for _, tc := range []struct {
			args map[string]any
			cli  []string
		}{
			{map[string]any{"query": "surface"}, []string{"surface"}},
			{map[string]any{"query": "button background", "limit": 3}, []string{"--limit=3", "button background"}},
			{map[string]any{"query": "color", "type": "color"}, []string{"--type=color", "color"}},
			{map[string]any{"query": "button", "file": "web/src/page.tsx"}, []string{"--file=" + filepath.Join(dir, "web", "src", "page.tsx"), "button"}},
			{map[string]any{"query": "button", "file": "web/src/button/Button.tsx"}, []string{"--file=" + filepath.Join(dir, "web", "src", "button", "Button.tsx"), "button"}},
		} {
			args := maps.Clone(tc.args)
			args["files"] = files
			got := mustCall(t, "find", args, nil)
			want := runCLI(t, dir, append([]string{"find", "--json"}, tc.cli...)...)
			assert.JSONEq(t, want, string(got), "%v", tc.cli)
		}
	})

	t.Run("usages", func(t *testing.T) {
		for _, tc := range []struct{ token, platform string }{{"button-bg", ""}, {"surface", ""}, {"gap", "web"}, {"button-ink", "apple"}} {
			args := map[string]any{"files": files, "token": tc.token}
			cliArgs := []string{"usages", "--json"}
			if tc.platform != "" {
				args["platform"] = tc.platform
				cliArgs = append(cliArgs, "--platform="+tc.platform)
			}
			got := mustCall(t, "usages", args, nil)
			assert.JSONEq(t, runCLI(t, dir, append(cliArgs, tc.token)...), string(got), tc.token)
		}
	})

	t.Run("transitive usages", func(t *testing.T) {
		args := map[string]any{"files": files, "token": "gray-900", "transitive": true, "context": "appearance:dark", "platform": "web"}
		got := mustCall(t, "usages", args, nil)
		want := runCLI(t, dir, "usages", "gray-900", "--transitive", "--context=appearance:dark", "--platform=web", "--json")
		assert.JSONEq(t, want, string(got))
	})

	t.Run("canRead", func(t *testing.T) {
		// The CLI's answer is find --file's: a token it may not read is
		// dropped there, and one it may is listed with the same why.
		for _, tc := range []struct{ file, token string }{
			{"web/src/button/Button.tsx", "button-bg"},
			{"web/src/page.tsx", "surface"},
		} {
			var r struct {
				Allowed bool   `json:"allowed"`
				Why     string `json:"why"`
			}
			mustCall(t, "canRead", map[string]any{"files": files, "file": tc.file, "token": tc.token}, &r)
			require.True(t, r.Allowed, tc.file)
			var hits []struct{ Name, Why string }
			require.NoError(t, json.Unmarshal([]byte(runCLI(t, dir, "find", "--json", "--limit=100",
				"--file="+filepath.Join(dir, filepath.FromSlash(tc.file)), tc.token)), &hits))
			found := false
			for _, h := range hits {
				if h.Name == tc.token {
					found = true
					assert.Contains(t, h.Why, r.Why)
				}
			}
			assert.True(t, found, "%s may read %s", tc.file, tc.token)
		}
	})

	t.Run("specimen", func(t *testing.T) {
		out := t.TempDir()
		require.NoError(t, os.CopyFS(out, os.DirFS(dir)))
		runCLI(t, out, "specimen", "--out=sheets")
		for _, sheet := range []string{"colors", "type", "spacing"} {
			want, err := os.ReadFile(filepath.Join(out, "sheets", sheet+".svg"))
			require.NoError(t, err)
			var got string
			mustCall(t, "specimen", map[string]any{"files": files, "sheet": sheet}, &got)
			assert.Equal(t, string(want), got, sheet)
		}
	})

	t.Run("build", func(t *testing.T) {
		out := t.TempDir()
		require.NoError(t, os.CopyFS(out, os.DirFS(dir)))
		printed := runCLI(t, out, "build")
		var r struct {
			Files map[string]string `json:"files"`
		}
		mustCall(t, "build", map[string]any{"files": files}, &r)
		var wrote []string
		for _, line := range strings.Split(strings.TrimSpace(printed), "\n") {
			if name, ok := strings.CutPrefix(line, "wrote "); ok {
				wrote = append(wrote, name)
			}
		}
		require.NotEmpty(t, wrote)
		assert.ElementsMatch(t, wrote, keys(r.Files))
		for _, name := range wrote {
			disk, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(name)))
			require.NoError(t, err)
			assert.Equal(t, string(disk), r.Files[name], name)
		}
	})

	t.Run("format", func(t *testing.T) {
		messy := maps.Clone(files)
		name := "design-system/tokens/semantic.tokens.json"
		messy[name] = regexp.MustCompile(`\s+`).ReplaceAllString(messy[name], " ")
		out := writeProject(t, messy)
		listed := strings.Fields(runCLI(t, out, "fmt"))
		require.Contains(t, listed, name)
		var r struct {
			Files map[string]string `json:"files"`
		}
		mustCall(t, "format", map[string]any{"files": messy}, &r)
		assert.ElementsMatch(t, listed, keys(r.Files))
		for _, n := range listed {
			disk, err := os.ReadFile(filepath.Join(out, filepath.FromSlash(n)))
			require.NoError(t, err)
			assert.Equal(t, string(disk), r.Files[n], n)
		}
	})

	t.Run("diff", func(t *testing.T) {
		repo := gittest.New(t)
		repo.Write(files)
		before := repo.Commit("before")
		head := maps.Clone(files)
		name := "design-system/tokens/semantic.tokens.json"
		head[name] = strings.Replace(head[name], `"{blue.500}"`, `"{gray.900}"`, 1)
		head[name] = strings.Replace(head[name], `"hairline"`, `"rule"`, 1)
		repo.Write(map[string]string{name: head[name]})
		after := repo.Commit("after")

		want := runCLI(t, repo.Dir, "diff", "--format=json", before, after)
		got := mustCall(t, "diff", map[string]any{"base": files, "head": head}, nil)
		// The sides differ by design: the CLI's are git refs, the bridge's
		// two files maps. Everything they found must not.
		assert.JSONEq(t, withoutKeys(t, json.RawMessage(want), "from", "to"), withoutKeys(t, got, "from", "to"))
		var r struct{ Changed, Renamed, Added, Removed []any }
		require.NoError(t, json.Unmarshal(got, &r))
		assert.NotEmpty(t, r.Changed)
		assert.NotEmpty(t, append(r.Renamed, append(r.Added, r.Removed...)...), fmt.Sprint(r))
	})

	t.Run("matrix", func(t *testing.T) {
		// Every contrast-below finding is a failing cell with its ratio.
		for _, fixture := range []string{"testdata/minimal", "internal/selftest/fixtures/flag/contrast-below"} {
			f := readFiles(t, fixture)
			var report struct {
				Errors []struct{ Rule, Message string } `json:"errors"`
			}
			require.NoError(t, json.Unmarshal([]byte(runCLI(t, writeProject(t, f), "lint", "--json")), &report))
			var cells []lint.ContrastCell
			mustCall(t, "matrix", map[string]any{"files": f}, &cells)
			findings := 0
			for _, e := range report.Errors {
				if e.Rule != "contrast-below" {
					continue
				}
				findings++
				matched := false
				for _, c := range cells {
					if !c.Pass && strings.HasPrefix(e.Message, fmt.Sprintf("%s: %s on %s is %.2f:1", c.Invariant, c.FG, c.OnText(), c.Ratio)) {
						matched = true
					}
				}
				assert.True(t, matched, e.Message)
			}
			failing := 0
			for _, c := range cells {
				if !c.Pass {
					failing++
				}
			}
			assert.Equal(t, findings > 0, failing > 0, fixture)
		}
	})
}

func keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

// TestDemoProject keeps testdata/demo, the app's "Explore the example",
// what a newcomer should see: lint finds only the contrast pair it fails on
// purpose (ink-faint on surface, in each appearance), build --check finds
// every output current, and its component is ruled, with one platform
// implemented and one n/a.
func TestDemoProject(t *testing.T) {
	files := readFiles(t, "testdata/demo")
	dir := writeProject(t, files)

	var report struct {
		Errors   []struct{ Rule, Message string }
		Warnings []struct{ Rule, Message string }
	}
	require.NoError(t, json.Unmarshal([]byte(runCLI(t, dir, "lint", "--json")), &report))
	assert.Empty(t, report.Warnings)
	require.Len(t, report.Errors, 2, "the one failing pair, in light and dark")
	for _, d := range report.Errors {
		assert.Equal(t, "contrast-below", d.Rule)
		assert.True(t, strings.HasPrefix(d.Message, "faint-on-surface: ink-faint on surface is "), d.Message)
	}

	var out, errOut bytes.Buffer
	code := cli.Main([]string{"--root", dir, "build", "--check"}, strings.NewReader(""), &out, &errOut)
	assert.Equal(t, 0, code, "build --check: %s%s", out.String(), errOut.String())

	var cs struct {
		Components []struct {
			ID              string
			Ruling          struct{ Status string }
			Implementations map[string]string
		}
	}
	mustCall(t, "components", map[string]any{"files": files}, &cs)
	require.Len(t, cs.Components, 1)
	assert.Equal(t, "ruled", cs.Components[0].Ruling.Status)
	assert.Equal(t, "web/src/button/Button.tsx", cs.Components[0].Implementations["web"])
	assert.True(t, strings.HasPrefix(cs.Components[0].Implementations["apple"], "n/a: "))

	var cells []struct{ Pass bool }
	mustCall(t, "matrix", map[string]any{"files": files}, &cells)
	passing := 0
	for _, c := range cells {
		if c.Pass {
			passing++
		}
	}
	assert.Equal(t, 2, passing, "ink on surface passes in light and dark")
	assert.Len(t, cells, 4)
}
