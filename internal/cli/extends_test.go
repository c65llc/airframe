// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/extends"
	"github.com/c65llc/airframe/internal/gittest"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/schema"
)

// baseA is the base at its first commit: three semantic tokens, page-inset
// overridable.
const baseA = `{
  "ink-navigation-muted": {"$type": "color", "$value": {"colorSpace": "oklch", "components": [0.5, 0.02, 250]}, "$extensions": {"com.c65llc.airframe": {"tier": "semantic"}}},
  "status-waiting-ink": {"$type": "color", "$value": {"colorSpace": "oklch", "components": [0.6, 0.1, 80]}, "$extensions": {"com.c65llc.airframe": {"tier": "semantic"}}},
  "page-inset": {"$type": "dimension", "$value": {"value": 24, "unit": "px"}, "$extensions": {"com.c65llc.airframe": {"tier": "semantic", "overridable": true}}}
}
`

// baseB renames ink-navigation-muted to ink-nav-muted, removes
// status-waiting-ink, stops page-inset being overridable and adds chart-1.
const baseB = `{
  "ink-nav-muted": {"$type": "color", "$value": {"colorSpace": "oklch", "components": [0.5, 0.02, 250]}, "$extensions": {"com.c65llc.airframe": {"tier": "semantic"}}},
  "page-inset": {"$type": "dimension", "$value": {"value": 24, "unit": "px"}, "$extensions": {"com.c65llc.airframe": {"tier": "semantic"}}},
  "chart-1": {"$type": "color", "$value": {"colorSpace": "oklch", "components": [0.7, 0.15, 30]}, "$extensions": {"com.c65llc.airframe": {"tier": "semantic"}}}
}
`

// appConfig is the app's airframe.yaml; REPO and PIN are filled in.
const appConfig = `# The app's design system, on top of reef-ui.
version: 1
extends:
  name: reef-ui
  repo: REPO
  commit: PIN  # the base commit this app is built against
  overrides:
    - token: page-inset
      reason: The narrow layout needs a smaller inset.
platforms:
  web:
    emit: [css]
    consumers: ["web/src/**/*.tsx"]
`

const appTokens = `{
  "page-inset": {"$value": {"value": 16, "unit": "px"}},
  "chart-1": {"$type": "color", "$value": {"colorSpace": "oklch", "components": [0.4, 0.1, 140]}, "$extensions": {"com.c65llc.airframe": {"tier": "semantic"}}}
}
`

// badge reads status-waiting-ink on line 14.
var badge = strings.Repeat("// badge\n", 13) + "export const Badge = () => <span style={{ color: \"var(--status-waiting-ink)\" }} />;\n"

const nav = `export const Nav = () => (
  <nav style={{ color: "var(--ink-navigation-muted)", padding: "var(--page-inset)", borderColor: "var(--chart-1)" }} />
);
`

// extendsFixture is a base repository served over file:// with commits A
// and B (B on main, A tagged v1), and an app pinned to A that reads all
// three of A's tokens and its own chart-1. The cache is empty and the
// CLI loads bases through git.
type extendsFixture struct {
	base       *gittest.Repo
	url, a, b  string
	dir, cache string
}

func newExtendsFixture(t *testing.T) extendsFixture {
	t.Helper()
	return newExtendsFixtureAt(t, "")
}

// siteTokens is the project at the root of a repo whose base is in a
// subfolder: the repo's own website tokens, which an app extending the
// subfolder must not see.
const siteTokens = `{
  "site-ink": {"$type": "color", "$value": {"colorSpace": "oklch", "components": [0.3, 0.02, 250]}, "$extensions": {"com.c65llc.airframe": {"tier": "semantic"}}}
}
`

// newExtendsFixtureAt is newExtendsFixture with the base in directory sub
// of its repository ("" for the root), the app's extends.path naming it,
// and, for a subfolder, a project of the repo's own at the root.
func newExtendsFixtureAt(t *testing.T, sub string) extendsFixture {
	t.Helper()
	at := func(name string) string {
		if sub == "" {
			return name
		}
		return sub + "/" + name
	}
	r := gittest.New(t)
	r.Write(map[string]string{at("airframe.yaml"): "version: 1\n", at("design-system/tokens/base.tokens.json"): baseA})
	if sub != "" {
		r.Write(map[string]string{"airframe.yaml": "version: 1\ncontent: website\n", "website/site.tokens.json": siteTokens})
	}
	a := r.Commit("A")
	r.Git("tag", "v1")
	r.Write(map[string]string{at("design-system/tokens/base.tokens.json"): baseB})
	b := r.Commit("B")

	cache := t.TempDir()
	t.Setenv("AIRFRAME_CACHE", cache)
	t.Setenv("AIRFRAME_OFFLINE", "")
	t.Setenv("AIRFRAME_EXTENDS_DIR", "")
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	old := project.DefaultBase
	project.DefaultBase = extends.Source{}
	t.Cleanup(func() { project.DefaultBase = old })

	url := "file://" + filepath.ToSlash(r.Dir)
	if !strings.HasPrefix(filepath.ToSlash(r.Dir), "/") {
		url = "file:///" + filepath.ToSlash(r.Dir)
	}
	dir := t.TempDir()
	cfg := strings.NewReplacer("REPO", url, "PIN", a).Replace(appConfig)
	if sub != "" {
		cfg = strings.Replace(cfg, "  overrides:\n", "  path: "+sub+"\n  overrides:\n", 1)
	}
	files := map[string]string{
		"airframe.yaml":                        cfg,
		"design-system/tokens/app.tokens.json": appTokens,
		"web/src/Badge.tsx":                    badge,
		"web/src/Nav.tsx":                      nav,
	}
	for name, data := range files {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600))
	}
	return extendsFixture{base: r, url: url, a: a, b: b, dir: dir, cache: cache}
}

// mask replaces the fixture's commits and URL with placeholders.
func (f extendsFixture) mask(s string) string {
	return strings.NewReplacer(f.a, "<A>", f.b, "<B>", f.a[:12], "<a>", f.b[:12], "<b>", f.url, "<url>").Replace(s)
}

func (f extendsFixture) config(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(f.dir, "airframe.yaml"))
	require.NoError(t, err)
	return string(b)
}

func TestExtendsStatus(t *testing.T) {
	f := newExtendsFixture(t)
	code, out, stderr := run("--root", f.dir, "extends", "status")
	require.Equal(t, ExitOK, code, stderr)
	cacheDir, err := extends.CacheDir(f.url)
	require.NoError(t, err)
	assert.Contains(t, out, "name: reef-ui\n")
	assert.Contains(t, out, "repo: "+f.url+"\n")
	assert.Contains(t, out, "commit: "+f.a+"\n")
	assert.Contains(t, out, "cache: "+cacheDir+"\n")
	assert.Contains(t, out, "cached: no\n")
	assert.Contains(t, out, "local: none\n")

	code, out, stderr = run("--root", f.dir, "extends", "fetch")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, out, f.a)

	code, out, stderr = run("--root", f.dir, "extends", "status")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, out, "cached: yes\n")

	t.Setenv("AIRFRAME_EXTENDS_DIR", f.base.Dir)
	_, out, _ = run("--root", f.dir, "extends", "status")
	assert.Contains(t, out, "local: "+f.base.Dir)
}

func TestExtendsFetchOffline(t *testing.T) {
	f := newExtendsFixture(t)
	t.Setenv("AIRFRAME_OFFLINE", "1")
	code, out, stderr := run("--root", f.dir, "extends", "fetch")
	assert.Equal(t, ExitFindings, code)
	assert.Empty(t, out)
	assert.Contains(t, stderr, "extends-unavailable")
	assert.Contains(t, stderr, "AIRFRAME_OFFLINE=1")

	// Once fetched, the commit is served offline.
	t.Setenv("AIRFRAME_OFFLINE", "")
	code, _, stderr = run("--root", f.dir, "extends", "fetch")
	require.Equal(t, ExitOK, code, stderr)
	t.Setenv("AIRFRAME_OFFLINE", "1")
	code, _, stderr = run("--root", f.dir, "extends", "fetch")
	assert.Equal(t, ExitOK, code, stderr)
}

func TestExtendsDiffText(t *testing.T) {
	f := newExtendsFixture(t)
	code, stdout, stderr := run("--root", f.dir, "extends", "diff")
	require.Equal(t, ExitOK, code, stderr)
	got := f.mask(stdout)
	golden := filepath.Join(testdata, "extends_diff.text.golden")
	if *update {
		require.NoError(t, os.WriteFile(golden, []byte(got), 0o644))
	}
	want, err := os.ReadFile(golden)
	require.NoError(t, err)
	assert.Equal(t, string(want), got)
	assert.Contains(t, got, "web/src/Badge.tsx:14")
	assert.Contains(t, got, "renamed?")
	assert.Contains(t, got, "no longer allowed")
	assert.Contains(t, got, "chart-1")

	// --to names the same commit by branch or full SHA, or a positional
	// <to> (with an explicit <from>) does.
	for _, args := range [][]string{{"--to", "main"}, {"--to", f.b}, {"main"}, {f.a, "main"}} {
		code, out, stderr := run(append([]string{"--root", f.dir, "extends", "diff"}, args...)...)
		require.Equal(t, ExitOK, code, "%v: %s", args, stderr)
		assert.Contains(t, f.mask(out), "app impact:", args)
		assert.Contains(t, f.mask(out), "web/src/Badge.tsx:14", args)
	}

	// Markdown carries the same impact.
	code, out, stderr := run("--root", f.dir, "extends", "diff", "--format", "md")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, out, "### App impact")
	assert.Contains(t, out, "`web/src/Badge.tsx:14`")
	assert.Contains(t, out, "`chart-1`")

	// The pin against itself: nothing changes.
	code, out, stderr = run("--root", f.dir, "extends", "diff", "--to", "v1")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, out, "no token changes")
	assert.Contains(t, out, "app impact: none")
}

func TestExtendsDiffJSONValidates(t *testing.T) {
	f := newExtendsFixture(t)
	code, stdout, stderr := run("--root", f.dir, "extends", "diff", "--format", "json")
	require.Equal(t, ExitOK, code, stderr)
	var doc map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &doc))
	assert.Empty(t, schema.Validate("extends-diff", doc), "the output validates against airframe schema extends-diff")
	assert.Equal(t, map[string]any{"ref": "HEAD", "commit": f.b}, doc["to"])
	assert.Equal(t, map[string]any{"ref": "pin", "commit": f.a}, doc["from"])
	assert.Equal(t, []any{"chart-1"}, doc["collisions"])
	readers := doc["readers"].(map[string]any)
	assert.Equal(t, []any{"web/src/Badge.tsx:14"}, readers["status-waiting-ink"])
	assert.Equal(t, []any{"web/src/Nav.tsx:2"}, readers["ink-navigation-muted"])

	doc["collisions"] = []any{1}
	assert.NotEmpty(t, schema.Validate("extends-diff", doc), "the schema is not vacuous")

	code, out, _ := run("schema", "extends-diff")
	assert.Equal(t, ExitOK, code)
	assert.Contains(t, out, "airframe extends diff --format json")
}

func TestExtendsDiffExitCode(t *testing.T) {
	f := newExtendsFixture(t)
	code, _, stderr := run("--root", f.dir, "extends", "diff", "--exit-code")
	assert.Equal(t, ExitFindings, code, stderr)
	code, _, stderr = run("--root", f.dir, "extends", "diff", "--exit-code", "--to", "v1")
	assert.Equal(t, ExitOK, code, stderr)
}

func TestExtendsDiffRefusals(t *testing.T) {
	f := newExtendsFixture(t)
	code, _, stderr := run("--root", f.dir, "extends", "diff", "--to", "nope")
	assert.Equal(t, ExitUsage, code)
	assert.Contains(t, stderr, `no ref "nope"`)

	// main is both a branch and a tag at another commit.
	f.base.Git("tag", "main", f.a)
	code, _, stderr = run("--root", f.dir, "extends", "diff", "--to", "main")
	assert.Equal(t, ExitUsage, code)
	assert.Contains(t, stderr, "ambiguous")
	code, _, stderr = run("--root", f.dir, "extends", "diff", "--to", "refs/heads/main")
	assert.Equal(t, ExitOK, code, stderr)

	code, _, stderr = run("--root", f.dir, "extends", "diff", "--format", "yaml")
	assert.Equal(t, ExitUsage, code)
	assert.Contains(t, stderr, "unknown format yaml")

	code, _, stderr = run("--root", f.dir, "extends", "diff", "--to", "main", "main")
	assert.Equal(t, ExitUsage, code)
	assert.Contains(t, stderr, "--to")

	code, _, stderr = run("--root", f.dir, "extends", "frobnicate")
	assert.Equal(t, ExitUsage, code)
	assert.Contains(t, stderr, "fetch, status, vendor, diff or update")

	t.Setenv("AIRFRAME_EXTENDS_DIR", f.base.Dir)
	for _, sub := range []string{"diff", "update"} {
		code, _, stderr = run("--root", f.dir, "extends", sub)
		assert.Equal(t, ExitUsage, code, sub)
		assert.Contains(t, stderr, "AIRFRAME_EXTENDS_DIR", sub)
		assert.Contains(t, stderr, "pin is not in use", sub)
	}
	assert.Contains(t, f.config(t), f.a)
}

func TestExtendsUpdateRewritesPinOnly(t *testing.T) {
	f := newExtendsFixture(t)
	before := f.config(t)
	code, out, stderr := run("--root", f.dir, "extends", "update")
	require.Equal(t, ExitOK, code, stderr)
	after := f.config(t)

	bl, al := strings.Split(before, "\n"), strings.Split(after, "\n")
	require.Len(t, al, len(bl))
	var changed []string
	for i := range bl {
		if bl[i] != al[i] {
			changed = append(changed, bl[i]+" => "+al[i])
		}
	}
	assert.Equal(t, []string{
		"  commit: " + f.a + "  # the base commit this app is built against => " +
			"  commit: " + f.b + "  # the base commit this app is built against",
	}, changed)

	got := f.mask(out)
	assert.Contains(t, got, "app impact:")
	assert.Contains(t, got, "airframe.yaml: extends.commit <A> → <B>\n")
	assert.Contains(t, got, "\nairframe rename --base ink-navigation-muted ink-nav-muted\n")
	assert.Equal(t, 1, strings.Count(got, "airframe rename --base "))

	// Up to date now: nothing to do, nothing written.
	code, out, stderr = run("--root", f.dir, "extends", "update")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, f.mask(out), "already at <B>")
	assert.Equal(t, after, f.config(t))
}

func TestExtendsUpdateDryRun(t *testing.T) {
	f := newExtendsFixture(t)
	before := f.config(t)
	code, out, stderr := run("--root", f.dir, "extends", "update", "--dry-run", "--to", "main")
	require.Equal(t, ExitOK, code, stderr)
	assert.Equal(t, before, f.config(t))
	got := f.mask(out)
	assert.Contains(t, got, "app impact:")
	assert.Contains(t, got, "would set extends.commit <A> → <B>")
	assert.Contains(t, got, "airframe rename --base ink-navigation-muted ink-nav-muted\n")
}

// localBase writes the base at commit A as a working tree to point
// AIRFRAME_EXTENDS_DIR at.
func localBase(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "design-system", "tokens"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "airframe.yaml"), []byte("version: 1\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "design-system", "tokens", "base.tokens.json"), []byte(baseA), 0o600))
	return dir
}

// TestLoadWarningsEveryCommand: every command but lint, which reports it
// in its output, warns once on stderr that the base is read from
// AIRFRAME_EXTENDS_DIR; stdout and the exit status are as without it.
func TestLoadWarningsEveryCommand(t *testing.T) {
	f := newExtendsFixture(t)
	code, _, stderr := run("--root", f.dir, "build")
	require.Equal(t, ExitOK, code, stderr)
	wantFind, wantShow := map[bool]string{}, map[bool]string{}
	for _, local := range []bool{false, true} {
		if local {
			t.Setenv("AIRFRAME_EXTENDS_DIR", localBase(t))
		}
		code, out, stderr := run("--root", f.dir, "find", "inset")
		require.Equal(t, ExitOK, code, stderr)
		wantFind[local] = out
		assert.Equal(t, map[bool]int{false: 0, true: 1}[local], strings.Count(stderr, "extends-local"), "find: %s", stderr)
		code, out, stderr = run("--root", f.dir, "show", "page-inset")
		require.Equal(t, ExitOK, code, stderr)
		wantShow[local] = out
		assert.Equal(t, map[bool]int{false: 0, true: 1}[local], strings.Count(stderr, "extends-local"), "show: %s", stderr)
	}
	assert.Equal(t, wantFind[false], wantFind[true], "find's stdout is unchanged")
	assert.Equal(t, wantShow[false], wantShow[true], "show's stdout is unchanged")

	code, out, stderr := run("--root", f.dir, "build")
	require.Equal(t, ExitOK, code, stderr)
	assert.Equal(t, 1, strings.Count(stderr, "extends-local"), stderr)
	assert.Contains(t, stderr, "AIRFRAME_EXTENDS_DIR")
	assert.NotContains(t, out, "extends-local")

	// lint reports it in its output, not again on stderr.
	_, out, stderr = run("--root", f.dir, "lint")
	assert.Contains(t, out, "extends-local")
	assert.NotContains(t, stderr, "extends-local")

	// A load that fails prints it once, with the errors.
	require.NoError(t, os.WriteFile(filepath.Join(f.dir, "design-system/tokens/app.tokens.json"), []byte("{"), 0o600))
	code, _, stderr = run("--root", f.dir, "build")
	assert.Equal(t, ExitFindings, code)
	assert.Equal(t, 1, strings.Count(stderr, "extends-local"), stderr)
}

// TestExtendsRelativeRepo: repo: given as a relative path is the app
// root's, whatever directory airframe runs from.
func TestExtendsRelativeRepo(t *testing.T) {
	f := newExtendsFixture(t)
	rel, err := filepath.Rel(f.dir, f.base.Dir)
	require.NoError(t, err)
	rel = filepath.ToSlash(rel)
	cfg := strings.Replace(f.config(t), f.url, rel, 1)
	require.NoError(t, os.WriteFile(filepath.Join(f.dir, "airframe.yaml"), []byte(cfg), 0o600))
	sub := filepath.Join(t.TempDir(), "elsewhere", "deeper")
	require.NoError(t, os.MkdirAll(sub, 0o755))
	t.Chdir(sub)

	code, out, stderr := run("--root", f.dir, "build")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, out, "wrote airframe.lock.json")
	code, out, stderr = run("--root", f.dir, "extends", "status")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, out, "cached: yes\n")
	code, out, stderr = run("--root", f.dir, "extends", "diff", "--to", "main")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, out, "web/src/Badge.tsx:14")
}

// TestRenameBaseRelativeRepo: rename --base reloads the project with its
// root, so a base given as a relative path still resolves, wherever the
// command runs from.
func TestRenameBaseRelativeRepo(t *testing.T) {
	f := newExtendsFixture(t)
	rel, err := filepath.Rel(f.dir, f.base.Dir)
	require.NoError(t, err)
	cfg := strings.Replace(f.config(t), f.url, filepath.ToSlash(rel), 1)
	require.NoError(t, os.WriteFile(filepath.Join(f.dir, "airframe.yaml"), []byte(cfg), 0o600))
	sub := filepath.Join(t.TempDir(), "elsewhere")
	require.NoError(t, os.MkdirAll(sub, 0o755))
	t.Chdir(sub)

	// A plain rename of an app token reloads to check its plan.
	code, out, stderr := run("--root", f.dir, "rename", "--dry-run", "--path", "chart-one", "chart-1", "chart-one")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, out, "chart-one")

	// After the pin moves, rename --base reloads too. The fixture's new pin
	// adds base tokens the app collides with, so the rename is refused, but
	// for those collisions, never because the base could not be found.
	code, _, stderr = run("--root", f.dir, "extends", "update", "--to", "main")
	require.Equal(t, ExitOK, code, stderr)
	code, _, stderr = run("--root", f.dir, "rename", "--base", "ink-navigation-muted", "ink-nav-muted")
	assert.Equal(t, ExitFindings, code)
	assert.NotContains(t, stderr, "extends-unavailable")
	assert.Contains(t, stderr, "token-base-collision")
}

// TestHookUncachedBaseEveryProjectFile: while the base is not cached, an
// edit to any project file (a token file, a consumer, airframe.yaml) is
// reported as an unavailable base with the command that fixes it, never
// passed silently and never as a fmt problem. Other files still pass.
func TestHookUncachedBaseEveryProjectFile(t *testing.T) {
	f := newExtendsFixture(t)
	for _, rel := range []string{"design-system/tokens/app.tokens.json", "web/src/Badge.tsx", "airframe.yaml"} {
		code, out, errOut := runIn(editInput(filepath.Join(f.dir, rel)), "--root", f.dir, "hook", "claude-code")
		assert.Equal(t, ExitUsage, code, rel)
		assert.Empty(t, out, rel)
		assert.Contains(t, errOut, "extends-unavailable", rel)
		assert.Contains(t, errOut, "airframe extends fetch", rel)
		assert.NotContains(t, errOut, "fmt reported", rel)
	}
	require.NoError(t, os.WriteFile(filepath.Join(f.dir, "notes.txt"), []byte("x"), 0o600))
	code, out, errOut := runIn(editInput(filepath.Join(f.dir, "notes.txt")), "--root", f.dir, "hook", "claude-code")
	assert.Equal(t, ExitOK, code)
	assert.Empty(t, out)
	assert.Empty(t, errOut)
	assert.False(t, extends.Cached(f.url, f.a), "the hook fetched nothing")
}

// TestHookLoadsOffline: the editor hook never fetches a base; one the
// cache lacks is reported unavailable.
func TestHookLoadsOffline(t *testing.T) {
	f := newExtendsFixture(t)
	code, out, errOut := runIn(editInput(filepath.Join(f.dir, "airframe.yaml")), "--root", f.dir, "hook", "claude-code")
	assert.Equal(t, ExitUsage, code)
	assert.Empty(t, out)
	assert.Contains(t, errOut, "extends-unavailable")
	assert.Contains(t, errOut, "airframe extends fetch")
	assert.False(t, extends.Cached(f.url, f.a), "the hook fetched nothing")

	// Once cached, the hook loads the base.
	code, _, errOut = run("--root", f.dir, "extends", "fetch")
	require.Equal(t, ExitOK, code, errOut)
	_, _, errOut = runIn(editInput(filepath.Join(f.dir, "airframe.yaml")), "--root", f.dir, "hook", "claude-code")
	assert.NotContains(t, errOut, "extends-unavailable")
}

// TestExtendsBaseInSubfolder: a base in a subfolder of its repository
// (extends.path), beside a project of the repo's own at the root, is
// fetched at the pin and read from that folder: build writes a lock that
// records the path, lint is clean, status shows the path, diff and update
// compare the folder at two commits, AIRFRAME_EXTENDS_DIR names the
// repo's working tree with the path applied under it, and a path the
// repo lacks is extends-invalid naming it.
func TestExtendsBaseInSubfolder(t *testing.T) {
	f := newExtendsFixtureAt(t, "app-design")
	code, out, stderr := run("--root", f.dir, "build")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, out, "wrote airframe.lock.json")
	lock, err := os.ReadFile(filepath.Join(f.dir, "airframe.lock.json"))
	require.NoError(t, err)
	assert.Contains(t, string(lock), "\"commit\": \""+f.a+"\",\n    \"path\": \"app-design\",\n    \"digest\": \"sha256:")
	assert.Contains(t, string(lock), `"name": "status-waiting-ink"`)
	assert.NotContains(t, string(lock), "site-ink", "the repo's root project is not the base")
	var doc any
	require.NoError(t, json.Unmarshal(lock, &doc))
	assert.Empty(t, schema.Validate("lock", doc), "the lock validates against airframe schema lock")

	// The fixture's app has findings of its own (formatting, literals);
	// none is about the base, and every base token it reads is found.
	_, out, stderr = run("--root", f.dir, "lint")
	assert.NotContains(t, out+stderr, "extends-", out+stderr)
	assert.NotContains(t, out+stderr, "error reference-undeclared", out+stderr)
	code, out, stderr = run("--root", f.dir, "build", "--check")
	assert.Equal(t, ExitOK, code, out+stderr)

	code, out, stderr = run("--root", f.dir, "extends", "status")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, out, "commit: "+f.a+"\npath: app-design\ncache: ")

	code, out, stderr = run("--root", f.dir, "extends", "diff", "--to", "main")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, out, "web/src/Badge.tsx:14")
	assert.Contains(t, f.mask(out), "ink-navigation-muted → ink-nav-muted")
	code, out, stderr = run("--root", f.dir, "extends", "diff", "--format", "json")
	require.Equal(t, ExitOK, code, stderr)
	require.NoError(t, json.Unmarshal([]byte(out), &doc))
	assert.Equal(t, "app-design", doc.(map[string]any)["path"])
	assert.Empty(t, schema.Validate("extends-diff", doc))
	code, out, stderr = run("--root", f.dir, "extends", "update", "--dry-run")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, f.mask(out), "would set extends.commit <A> → <B>")

	// AIRFRAME_EXTENDS_DIR names the repo's working tree, as for a base
	// at the root; the path is applied under it.
	// The working tree holds commit B, so the base's page-inset is no
	// longer overridable.
	t.Setenv("AIRFRAME_EXTENDS_DIR", f.base.Dir)
	_, out, _ = run("--root", f.dir, "lint")
	assert.Contains(t, out, `extends-local: base "reef-ui" (path app-design) is read from the working tree at `)
	assert.Contains(t, out, `base "reef-ui" does not mark it overridable (extends/reef-ui/design-system/tokens/base.tokens.json:3)`)
	assert.NotContains(t, out, "extends-invalid")
	_, out, _ = run("--root", f.dir, "extends", "status")
	assert.Contains(t, out, "the base repo's working tree, read at app-design/ in place of the pin")
	t.Setenv("AIRFRAME_EXTENDS_DIR", "")

	// A path the repo does not have.
	cfg := strings.Replace(f.config(t), "path: app-design", "path: app-desing", 1)
	require.NoError(t, os.WriteFile(filepath.Join(f.dir, "airframe.yaml"), []byte(cfg), 0o600))
	code, out, stderr = run("--root", f.dir, "lint")
	assert.Equal(t, ExitFindings, code)
	assert.Contains(t, f.mask(out+stderr), `extends-invalid: base "reef-ui" (path app-desing): no directory app-desing in <url> at commit <A>`)

	// A path that is not clean is refused before anything is fetched.
	cfg = strings.Replace(cfg, "path: app-desing", "path: ../app-design", 1)
	require.NoError(t, os.WriteFile(filepath.Join(f.dir, "airframe.yaml"), []byte(cfg), 0o600))
	code, out, stderr = run("--root", f.dir, "lint")
	assert.Equal(t, ExitFindings, code)
	assert.Contains(t, out+stderr, "extends-invalid")
	assert.Contains(t, out+stderr, `extends.path "../app-design" must be a clean slash path inside the base's repo`)
}

// TestExtendsUpdatePath: when the base's repository moves it to another
// folder, update --path moves the pin there with the commit, with the
// same report and validation: without --path the app does not load at
// the new commit and nothing is written; a path airframe.yaml would refuse
// exits 2 before anything is compared; --path . moves it back to the
// root, removing the key.
func TestExtendsUpdatePath(t *testing.T) {
	f := newExtendsFixture(t)
	f.base.Git("mv", "design-system", "ui-design-system")
	f.base.Git("mv", "airframe.yaml", "ui-airframe.yaml")
	require.NoError(t, os.MkdirAll(filepath.Join(f.base.Dir, "ui"), 0o755))
	f.base.Git("mv", "ui-design-system", "ui/design-system")
	f.base.Git("mv", "ui-airframe.yaml", "ui/airframe.yaml")
	c := f.base.Commit("C: the base moves to ui/")
	before := f.config(t)

	code, _, stderr := run("--root", f.dir, "extends", "update", "--to", c)
	assert.Equal(t, ExitFindings, code, stderr)
	assert.Contains(t, stderr, "the project does not load with the base at "+c)
	assert.Equal(t, before, f.config(t), "nothing written")

	code, _, stderr = run("--root", f.dir, "extends", "update", "--to", c, "--path", "../ui")
	assert.Equal(t, ExitUsage, code)
	assert.Contains(t, stderr, `--path ../ui: extends.path "../ui" must be a clean slash path inside the base's repo`)
	assert.Equal(t, before, f.config(t))

	code, out, stderr := run("--root", f.dir, "extends", "update", "--to", c, "--path", "ui", "--dry-run")
	require.Equal(t, ExitOK, code, stderr)
	got := f.mask(out)
	assert.Contains(t, got, "in . → reef-ui@")
	assert.Contains(t, got, " in ui")
	assert.Contains(t, got, "app impact:")
	assert.Contains(t, got, "would set extends.commit <A> → "+c+" and extends.path . → ui in airframe.yaml")
	assert.Equal(t, before, f.config(t))

	code, out, stderr = run("--root", f.dir, "extends", "diff", "--to", c, "--path", "ui", "--format", "json")
	require.Equal(t, ExitOK, code, stderr)
	var doc map[string]any
	require.NoError(t, json.Unmarshal([]byte(out), &doc))
	assert.Empty(t, schema.Validate("extends-diff", doc))
	assert.Equal(t, ".", doc["from"].(map[string]any)["path"])
	assert.Equal(t, "ui", doc["to"].(map[string]any)["path"])

	code, out, stderr = run("--root", f.dir, "extends", "update", "--to", c, "--path", "ui")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, f.mask(out), "airframe.yaml: extends.commit <A> → "+c+", extends.path . → ui\n")
	assert.Equal(t, strings.Replace(before, "  commit: "+f.a+"  # the base commit this app is built against\n",
		"  commit: "+c+"  # the base commit this app is built against\n  path: ui\n", 1), f.config(t))
	code, out, stderr = run("--root", f.dir, "extends", "status")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, out, "commit: "+c+"\npath: ui\n")

	// Already there.
	code, out, stderr = run("--root", f.dir, "extends", "update", "--to", c, "--path", "ui")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, out, "nothing to update")

	// And back to the root at B, which has the base there.
	code, out, stderr = run("--root", f.dir, "extends", "update", "--to", f.b, "--path", ".")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, f.mask(out), "extends.path ui → .")
	assert.Equal(t, strings.Replace(before, f.a, f.b, 1), f.config(t))
}

// TestInitBaseProfile: init --profile base writes a base that lints clean
// with no consumers, and an app that extends it (overriding the one
// overridable token) loads, builds and lints clean over it.
func TestInitBaseProfile(t *testing.T) {
	r := gittest.New(t)
	code, out, stderr := run("--root", r.Dir, "init", "--profile", "base")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, out, "README.md\n")
	assert.Contains(t, out, "design-system/invariants.yaml\n")
	assert.Contains(t, out, "wrote dist/tokens.css")
	cfg, err := os.ReadFile(filepath.Join(r.Dir, "airframe.yaml"))
	require.NoError(t, err)
	assert.NotContains(t, string(cfg), "consumers:", "a base's readers are its apps")
	readme, err := os.ReadFile(filepath.Join(r.Dir, "README.md"))
	require.NoError(t, err)
	assert.Contains(t, string(readme), "extends:\n  name: my-base")
	code, out, stderr = run("--root", r.Dir, "lint", "--strict")
	require.Equal(t, ExitOK, code, out+stderr)
	assert.Contains(t, out, "reference-undeclared  n/a (no platform declares consumers)")
	pin := r.Commit("the base")

	t.Setenv("AIRFRAME_CACHE", t.TempDir())
	t.Setenv("AIRFRAME_OFFLINE", "")
	t.Setenv("AIRFRAME_EXTENDS_DIR", "")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	old := project.DefaultBase
	project.DefaultBase = extends.Source{}
	t.Cleanup(func() { project.DefaultBase = old })
	url := "file://" + filepath.ToSlash(r.Dir)
	if !strings.HasPrefix(filepath.ToSlash(r.Dir), "/") {
		url = "file:///" + filepath.ToSlash(r.Dir)
	}
	app := t.TempDir()
	files := map[string]string{
		"airframe.yaml": "version: 1\nextends:\n  name: my-base\n  repo: " + url + "\n  commit: " + pin +
			"\n  overrides:\n    - token: accent\n      reason: The app's brand accent.\nplatforms:\n  web:\n    emit: [css]\n    out: {css: web/src/tokens.css}\n    consumers: [\"web/src/**/*.tsx\"]\n",
		"design-system/app.tokens.json": "{\n  \"accent\": {\n    \"$value\": \"{amber.300}\"\n  }\n}\n",
		"web/src/App.tsx":               "export const App = () => <main style={{ color: \"var(--ink)\", background: \"var(--surface)\" }} />;\n",
	}
	for name, data := range files {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(app, name)), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(app, name), []byte(data), 0o600))
	}
	code, out, stderr = run("--root", app, "build")
	require.Equal(t, ExitOK, code, out+stderr)
	code, out, stderr = run("--root", app, "lint")
	require.Equal(t, ExitOK, code, out+stderr)
	assert.NotContains(t, out, "error ")
}
