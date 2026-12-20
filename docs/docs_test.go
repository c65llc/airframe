// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package docs

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/importer"
	"github.com/c65llc/airframe/internal/lint"
)

// page is what a rule ID's docs page must declare in its front matter.
// retired is the release that stopped reporting the ID, or empty.
type page struct{ severity, since, retired string }

// retiredRules are IDs no release reports any more. IDs are addresses, so
// each keeps its page, whose front matter says when it was retired.
var retiredRules = map[string]page{
	"emit-unsupported": {severity: "warn", since: "v0.1.0", retired: "v0.5.0"},
}

// laterRules are the lint IDs added after v0.1.0, by the release that
// added them.
var laterRules = map[string]string{
	"emit-axis-fixed": "v0.3.0",
	// The consumer rules.
	"fallback-literal": "v0.6.0", "primitive-read-by-consumer": "v0.6.0", "reference-undeclared": "v0.6.0",
	"token-owner-violation": "v0.6.0", "wrapper-unmapped": "v0.6.0",
	// The component and retired-treatment rules.
	"component-incomplete": "v0.7.0", "component-unruled": "v0.7.0", "retired-used": "v0.7.0",
	// The extends rules.
	"extends-invalid": "v0.16.0", "extends-local": "v0.16.0", "extends-mode-mismatch": "v0.16.0",
	"extends-tier-mismatch": "v0.16.0", "extends-unavailable": "v0.16.0", "extends-unsupported": "v0.16.0",
	"override-not-allowed": "v0.16.0", "override-undeclared": "v0.16.0", "override-unknown": "v0.16.0",
	"override-unused": "v0.16.0", "override-without-reason": "v0.16.0", "token-base-collision": "v0.16.0",
	// The comp rule.
	"comp-pattern-unmodelled": "v0.17.0",
	// The dogfood fixes.
	"token-duplicate": "v0.17.0", "chroma-above": "v0.17.0",
	// sRGB and hex colour input.
	"color-hex-mismatch": "v0.21.0",
	// Vendored bases, for the apps with no git.
	"extends-vendor-stale": "v0.21.0",
	// The composite types: a border a native format has no type for.
	"emit-type-unsupported": "v0.23.0",
	// The motion tokens (#183).
	"spring-fallback-drift": "v0.27.0", "duration-above": "v0.27.0", "motion-reduced-missing": "v0.27.0",
	"motion-literal": "v0.27.0",
	"figma-drift":    "v0.28.0", "transition-unknown": "v0.28.0",
	"tokens-studio-unreconciled": "v0.28.0",
}

// pages is every documented ID: the lint rules at their default severity,
// since v0.1.0 unless laterRules says otherwise, and the import findings at
// the severity an import reports them, since v0.2.0.
func pages() map[string]page {
	out := map[string]page{}
	for _, id := range lint.AllIDs() {
		since := "v0.1.0"
		if v, ok := laterRules[id]; ok {
			since = v
		}
		out[id] = page{severity: string(lint.DefaultSeverity(id)), since: since}
	}
	for _, id := range importer.IDs() {
		out[id] = page{severity: string(importer.Severity(id)), since: "v0.2.0"}
	}
	maps.Copy(out, retiredRules)
	return out
}

// documented is every ID that has a page, sorted: every live lint ID and
// import finding, and every retired ID.
func documented() []string {
	ids := slices.Concat(lint.AllIDs(), importer.IDs(), slices.Collect(maps.Keys(retiredRules)))
	slices.Sort(ids)
	return ids
}

// TestRetiredRules: a retired ID is no longer reported, so it is not in
// lint.AllIDs, and its page says in prose that it is retired.
func TestRetiredRules(t *testing.T) {
	for id, want := range retiredRules {
		assert.NotContains(t, lint.AllIDs(), id, "%s is retired, so nothing may report it", id)
		assert.NotContains(t, importer.IDs(), id)
		page, ok := Rule(id)
		require.True(t, ok, "docs/rules/%s.md stays: IDs are addresses", id)
		assert.Contains(t, page, "Retired in "+want.retired, id)
	}
}

func TestEveryRuleHasDocs(t *testing.T) {
	want := pages()
	for _, id := range documented() {
		t.Run(id, func(t *testing.T) {
			page, ok := Rule(id)
			require.True(t, ok, "docs/rules/%s.md", id)
			lines := strings.Split(strings.TrimSuffix(page, "\n"), "\n")
			assert.True(t, strings.HasSuffix(page, "\n") && !strings.HasSuffix(page, "\n\n"), "one final newline")
			assert.NotContains(t, page, "\r")
			assert.GreaterOrEqual(t, len(lines), 15, "short, not empty")
			assert.LessOrEqual(t, len(lines), 40, "short")

			head := []string{"---", "severity: " + want[id].severity, "since: " + want[id].since}
			if want[id].retired != "" {
				head = append(head, "retired: "+want[id].retired)
			}
			head = append(head, "---", "", "# "+id, "")
			require.Greater(t, len(lines), len(head)+1)
			assert.Equal(t, head, lines[:len(head)])
			summary := lines[len(head)]
			assert.NotEmpty(t, summary, "a one-line summary under the H1")
			assert.False(t, strings.HasPrefix(summary, "#") || strings.HasPrefix(summary, "**"), summary)
			assert.Empty(t, lines[len(head)+1], "the summary is one line")

			assert.Contains(t, lines, "## Why")
			assert.Contains(t, lines, "## Fix")
			assert.Contains(t, lines, "## Example", "an example heading, so the site TOC lists it")
			assert.Contains(t, page, "\n```", "an example")
		})
	}
}

func TestNoOrphanPages(t *testing.T) {
	names, err := fs.Glob(rules, "rules/*")
	require.NoError(t, err)
	var ids []string
	for _, n := range names {
		ids = append(ids, strings.TrimSuffix(path.Base(n), ".md"))
	}
	assert.Equal(t, documented(), ids, "one page per rule ID and import finding, no others")
	assert.Len(t, slices.Compact(documented()), len(documented()), "no import ID is also a lint ID")
}

func TestRuleUnknown(t *testing.T) {
	_, ok := Rule("no-such-rule")
	assert.False(t, ok)
	_, ok = Rule("../embed")
	assert.False(t, ok)
}

// TestReadmeMatchesRelease guards the README against drifting from what
// the release does: it carries the install line, the quick start and the
// Action usage, describes every emitter as built (XAML since v0.5.0),
// the consumer rules as built since v0.6.0 and components and retired
// treatments as built since v0.7.0, find, usages and diff as built
// since v0.8.0, rename, retire and specimen as built since v0.9.0, skills
// and MCP as built since v0.10.0, the web app as new in v0.11.0, links
// its Docs to the website, the VS Code extension as built since v0.12.0 and
// the desktop app as built since v0.13.0 and extends as built since v0.16.0,
// and plans no emitter, no reference command and no surface of plan 8.
func TestReadmeMatchesRelease(t *testing.T) {
	b, err := os.ReadFile("../README.md")
	require.NoError(t, err)
	readme := string(b)
	for _, want := range []string{
		"go install github.com/c65llc/airframe/cmd/airframe@latest",
		"git checkout --detach <full commit SHA>", "go build -mod=readonly -o <destination>/airframe ./cmd/airframe",
		"airframe init", "airframe lint", "airframe build", "airframe fmt",
		"uses: c65llc/airframe@v0", "version: vX.Y.Z",
		"**Planned (not released yet)**",
	} {
		assert.Contains(t, readme, want)
	}
	// No version is written as the current one: the release badge and the
	// releases page say which is latest, so the README cannot go stale.
	assert.NotRegexp(t, `v\d+\.\d+\.\d+ is the current release|version: v\d+\.\d+\.\d+|@v\d+\.\d+\.\d+`, readme)
	assert.Contains(t, readme, "https://uijig.com/", "the README links the UI Jig hub")
	_, planned, ok := strings.Cut(readme, "**Planned (not released yet)**")
	require.True(t, ok)
	built, _, _ := strings.Cut(readme, "**Planned (not released yet)**")
	planned, _, ok = strings.Cut(planned, "\n## ")
	require.True(t, ok, "the planned list ends at the next section")
	for _, emitter := range []string{"Swift", "Kotlin", "XAML"} {
		assert.Contains(t, built, emitter, "a built emitter is described before the planned list")
		assert.NotContains(t, planned, emitter, "a built emitter is not planned")
	}
	assert.Contains(t, built, "**Emits XAML/WinUI** (since v0.5.0)", "XAML is built and released")
	assert.Contains(t, built, "(docs/guides/windows.md)")
	for _, word := range []string{"emitter", "emit-unsupported", "C#"} {
		assert.NotContains(t, planned, word, "every emitter is built; the planned list names none")
	}
	// The consumer rules are built since v0.6.0, with their guide;
	// components' own rules, retired treatments and the reference surface
	// stay planned.
	assert.Contains(t, built, "**Lints consumers** (since v0.6.0)")
	assert.Contains(t, built, "(docs/guides/consumers.md)")
	for _, rule := range []string{"reference-undeclared", "primitive-read-by-consumer", "token-owner-violation", "fallback-literal", "wrapper-unmapped"} {
		assert.Contains(t, built, rule, "a built consumer rule is described before the planned list")
		assert.NotContains(t, planned, rule, "a built consumer rule is not planned")
	}
	assert.NotContains(t, planned, "Consumer rules", "the consumer rules are built")
	// Components and retired treatments are built since v0.7.0,
	// with their guide and show's component mode; the reference commands
	// and the surfaces stay planned.
	assert.Contains(t, built, "**Inventories components** (since v0.7.0)")
	assert.Contains(t, built, "**Retires treatments** (since v0.7.0)")
	assert.Contains(t, built, "(docs/guides/components.md)")
	assert.Contains(t, built, "airframe show <component>")
	assert.Contains(t, built, "(docs/guides/components.md#upgrading-from-v060)", "the upgrade note is linked")
	for _, rule := range []string{"component-unruled", "component-incomplete", "retired-used"} {
		assert.Contains(t, built, rule, "a built component rule is described before the planned list")
		assert.NotContains(t, planned, rule, "a built component rule is not planned")
	}
	assert.NotContains(t, planned, "Components and retired treatments", "components and retired treatments are built")
	// find, usages and diff are built since v0.8.0, with their
	// guide; rename, retire, specimen and the surfaces stay planned.
	assert.Contains(t, built, "**Finds, lists usages of and diffs tokens** (since v0.8.0)")
	assert.Contains(t, built, "(docs/guides/reference.md)")
	for _, cmd := range []string{"`airframe find <words>`", "`airframe usages <token>`", "`airframe diff <ref-a> [<ref-b>]`", "--file", "job summary"} {
		assert.Contains(t, built, cmd, "a built reference command is described before the planned list")
	}
	for _, cmd := range []string{"`find`", "`usages`", "`diff`", "find,", "usages,", "diff,"} {
		assert.NotContains(t, planned, cmd, "a built reference command is not planned")
	}
	// rename, retire and specimen are built since v0.9.0, with
	// the same guide; the surfaces stay planned.
	assert.Contains(t, built, "**Renames, retires and draws tokens** (since v0.9.0)")
	for _, cmd := range []string{"`airframe rename <old> <new>`", "`airframe retire <token>`", "`--treatment`", "`airframe specimen`", "codemod", "--dry-run", "--allow-manual"} {
		assert.Contains(t, built, cmd, "a built writing command is described before the planned list")
	}
	for _, cmd := range []string{"`rename`", "`retire`", "`specimen`", "rename,", "retire,", "specimen,", "codemod"} {
		assert.NotContains(t, planned, cmd, "a built writing command is not planned")
	}
	// Skills and MCP are built since v0.10.0, with their guide;
	// the other surfaces stay planned.
	assert.Contains(t, built, "**Works with coding agents** (since v0.10.0)")
	assert.Contains(t, built, "(docs/guides/agents.md)")
	for _, want := range []string{"`airframe skills install`", "`airframe skills hooks`", "`airframe skills mcp`", "`airframe mcp`", "`--read-only`", ".airframe/pending/"} {
		assert.Contains(t, built, want, "the agent surfaces are described before the planned list")
	}
	for _, word := range []string{"skills", "MCP"} {
		assert.NotContains(t, planned, word, "skills and MCP are built, not planned")
	}
	// The web app is new in v0.11.0, with its guide, and the website
	// hosts it at /app/, which is built, not planned.
	assert.Contains(t, built, "**Runs in the browser** (new in v0.11.0)")
	assert.Contains(t, built, "(docs/guides/app.md)")
	assert.Contains(t, built, "`https://airframe.uijig.com/app/`")
	assert.NotContains(t, built, "not hosted yet")
	assert.NotContains(t, planned, "PWA", "the web app is built, not planned")
	// The VS Code extension is built since v0.12.0, with its guide; the
	// desktop app is built since v0.13.0, with its guide, and
	// nothing of plan 8 stays planned.
	assert.Contains(t, built, "**Works in VS Code** (since v0.12.0)")
	assert.Contains(t, built, "(docs/guides/vscode.md)")
	assert.NotContains(t, planned, "VS Code", "the extension is built, not planned")
	assert.Contains(t, built, "**Runs on the desktop** (since v0.13.0)")
	assert.Contains(t, built, "(docs/guides/desktop.md)")
	for _, word := range []string{"Tauri", "desktop"} {
		assert.NotContains(t, planned, word, "the desktop app is built, not planned")
	}
	// extends is new in v0.16.0, with its guide.
	assert.Contains(t, built, "**Extends a pinned base project** (since v0.16.0)")
	assert.Contains(t, built, "(docs/guides/extends.md)")
	assert.NotContains(t, planned, "extends", "extends is built, not planned")
	for _, word := range []string{"airframe.uijig.com", "website"} {
		assert.NotContains(t, planned, word, "the website is built, not planned")
	}
	// The Docs section links the website's pages, one per kind of doc.
	_, docs, ok := strings.Cut(readme, "\n## Docs\n")
	require.True(t, ok, "the README has a Docs section")
	docs, _, _ = strings.Cut(docs, "\n## ")
	for _, page := range []string{"start/", "guides/apple/", "guides/app/", "guides/vscode/", "guides/desktop/", "rules/", "spec/", "schemas/", "app/"} {
		assert.Contains(t, docs, "](https://airframe.uijig.com/"+page+")", "the Docs section links the site's %s", page)
	}
	assert.NotContains(t, docs, "](docs/guides/", "the Docs section links the site, not the Markdown")
}

// The VS Code guide documents every setting and command the extension
// contributes, with each setting's default and each command's title, and
// names none it does not: package.json is the source, and the guide
// follows it.
func TestVSCodeGuideMatchesPackage(t *testing.T) {
	b, err := os.ReadFile("../web/vscode/package.json")
	require.NoError(t, err)
	var pkg struct {
		Engines     struct{ VSCode string } `json:"engines"`
		Contributes struct {
			Configuration struct {
				Properties map[string]struct {
					Default any `json:"default"`
				} `json:"properties"`
			} `json:"configuration"`
			Commands []struct {
				Command  string `json:"command"`
				Title    string `json:"title"`
				Category string `json:"category"`
			} `json:"commands"`
		} `json:"contributes"`
	}
	require.NoError(t, json.Unmarshal(b, &pkg))
	g, err := os.ReadFile("guides/vscode.md")
	require.NoError(t, err)
	guide := string(g)

	ids := map[string]bool{}
	require.NotEmpty(t, pkg.Contributes.Configuration.Properties)
	for name, prop := range pkg.Contributes.Configuration.Properties {
		ids[name] = true
		assert.Contains(t, guide, fmt.Sprintf("| `%s` | `%v` |", name, prop.Default), "the guide's settings table gives %s and its default", name)
	}
	require.NotEmpty(t, pkg.Contributes.Commands)
	for _, c := range pkg.Contributes.Commands {
		ids[c.Command] = true
		assert.Contains(t, guide, fmt.Sprintf("| %s: %s | `%s` |", c.Category, c.Title, c.Command), "the guide's commands table gives %s", c.Command)
	}
	for _, m := range regexp.MustCompile("`(airframe\\.[A-Za-z.]+)`").FindAllStringSubmatch(guide, -1) {
		if m[1] == "airframe.yaml" {
			continue
		}
		assert.True(t, ids[m[1]], "the guide names %s, which package.json does not contribute", m[1])
	}
	assert.Equal(t, "^1.105.0", pkg.Engines.VSCode)
	assert.Contains(t, guide, "VS Code 1.105 or newer")
}

// The desktop guide names exactly the files a release attaches, as
// scripts/check-desktop-bundles.sh checks them and .goreleaser.yaml globs
// them, says what Recent keeps as recents.rs keeps it, and lists every git
// command the app runs, as git.rs runs them.
func TestDesktopGuideMatchesTheApp(t *testing.T) {
	read := func(name string) string {
		b, err := os.ReadFile(name)
		require.NoError(t, err)
		return string(b)
	}
	guide := read("guides/desktop.md")
	check := read("../scripts/check-desktop-bundles.sh")
	goreleaser := read("../.goreleaser.yaml")
	for _, name := range []string{"Airframe_${version}_aarch64.dmg", "Airframe_${version}_x64-setup.exe", "Airframe_${version}_amd64.AppImage"} {
		assert.Contains(t, check, name)
		assert.Contains(t, guide, "`"+strings.ReplaceAll(name, "${version}", "<version>")+"`", "the guide's install table names %s", name)
	}
	assert.Contains(t, goreleaser, "web/desktop/bundles/Airframe_*")
	assert.Contains(t, goreleaser, "web/desktop/bundles/airframe-desktop.sha256")
	assert.Contains(t, guide, "`airframe-desktop.sha256`")
	assert.Contains(t, guide, "sha256sum -c --ignore-missing airframe-desktop.sha256")

	recents := read("../web/desktop/src-tauri/src/recents.rs")
	assert.Contains(t, recents, "pub const MAX_RECENTS: usize = 10;")
	assert.Contains(t, guide, "the last ten projects")

	git, _, _ := strings.Cut(read("../web/desktop/src-tauri/src/git.rs"), "#[cfg(test)]")
	ran := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?:&|vec!)\[\s*"([a-z][a-z-]+)"`).FindAllStringSubmatch(git, -1) {
		ran[m[1]] = true
	}
	delete(ran, "git")     // the binary's own name, found on PATH
	delete(ran, "version") // `git version`, read for --end-of-options: no repository command
	require.NotEmpty(t, ran)
	for cmd := range ran {
		assert.Contains(t, guide, "`"+cmd+"`", "the guide lists git %s, which the app runs", cmd)
	}
	assert.Contains(t, guide, "**The macOS app is signed and notarised.**")
}

// The release leaves the tree clean for GoReleaser, which refuses a dirty
// one (ErrDirty): the bundles and their SHA-256 that the release job
// downloads into web/desktop/bundles/ are ignored, and the job checks the
// tree is clean, naming what is not, before GoReleaser runs.
func TestReleaseLeavesTheTreeClean(t *testing.T) {
	ignore, err := os.ReadFile("../.gitignore")
	require.NoError(t, err)
	assert.Contains(t, string(ignore), "\n/web/desktop/bundles/\n")
	b, err := os.ReadFile("../.github/workflows/release.yml")
	require.NoError(t, err)
	release := string(b)
	check := strings.Index(release, `test -z "$(git status --porcelain)"`)
	goreleaser := strings.Index(release, "- name: GoReleaser")
	require.Positive(t, check, "the release job checks the tree is clean")
	require.Positive(t, goreleaser)
	assert.Less(t, check, goreleaser, "the check runs before GoReleaser")
	assert.Contains(t, release[:goreleaser], "git status --porcelain >&2", "the check names the dirty paths")
}
