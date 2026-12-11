// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/project"
)

// guideExtendsCaption is the line above a block that names its file:
// "**`path`**" is a file of the app, "**Base: `path`**" a file of the base
// and "**Written: `path`**" a file airframe build writes, which the block
// quotes.
var guideExtendsCaption = regexp.MustCompile("^\\*\\*(Base: |Written: )?`([A-Za-z0-9_./-]+)`\\*\\*$")

// extendsGuide is docs/guides/extends.md taken apart.
type extendsGuide struct {
	text               string
	app, base, written map[string]string
	commands           []guideCommand // "$ airframe …" text blocks, in order
	findings           []string       // text blocks with no command: lint findings and messages
	pin                string
}

func readExtendsGuide(t *testing.T) extendsGuide {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "guides", "extends.md"))
	require.NoError(t, err)
	g := extendsGuide{text: string(b), app: map[string]string{}, base: map[string]string{}, written: map[string]string{}}
	for _, m := range guideFence.FindAllStringSubmatchIndex(g.text, -1) {
		lang, body := g.text[m[2]:m[3]], g.text[m[4]:m[5]]
		before := strings.Split(strings.TrimRight(g.text[:m[0]], "\n"), "\n")
		if cm := guideExtendsCaption.FindStringSubmatch(before[len(before)-1]); cm != nil {
			files := map[string]map[string]string{"": g.app, "Base: ": g.base, "Written: ": g.written}[cm[1]]
			_, dup := files[cm[2]]
			require.False(t, dup, "the guide writes %s twice", cm[2])
			files[cm[2]] = body
			continue
		}
		if lang != "text" {
			continue // console blocks need git; sh and yaml snippets are not project files
		}
		first, rest, _ := strings.Cut(body, "\n")
		if args, ok := strings.CutPrefix(first, "$ airframe "); ok {
			g.commands = append(g.commands, guideCommand{args, rest})
		} else {
			g.findings = append(g.findings, strings.TrimRight(body, "\n"))
		}
	}
	g.pin = regexp.MustCompile(`commit: ([0-9a-f]{40})`).FindStringSubmatch(g.app["airframe.yaml"])[1]
	return g
}

// writeApp writes files under dir.
func writeApp(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(body), 0o644))
	}
}

// useBase serves base from memory for the test, as a stand-in for git.
func useBase(t *testing.T, base map[string]string) {
	t.Helper()
	old := project.DefaultBase
	project.DefaultBase = memBase{project.MemFS(base)}
	t.Cleanup(func() { project.DefaultBase = old })
}

// TestGuideExtends: the extends guide's base and app, with the base served
// from memory, build to the files the guide quotes, print what it quotes
// for find, usages and rename --base (the base renamed ink to text), lint
// to the findings it quotes for each mistake it describes, and the lock and
// the CSS are what build wrote. The commands that need git and a network
// (extends fetch, status, diff and update) are the console blocks, and
// extends_test.go runs them against a local repository.
func TestGuideExtends(t *testing.T) {
	g := readExtendsGuide(t)
	for _, want := range []string{"airframe.yaml", "design-system/app.tokens.json", "web/src/Card.tsx"} {
		require.Contains(t, g.app, want)
	}
	for _, want := range []string{"airframe.yaml", "design-system/primitive.tokens.json", "design-system/semantic.tokens.json", "design-system/invariants.yaml"} {
		require.Contains(t, g.base, want)
	}
	require.Len(t, g.written, 2)

	// outputs of lint over the app with edit applied, base v1.
	lintWith := func(edit func(app map[string]string)) string {
		t.Helper()
		app := map[string]string{}
		for k, v := range g.app {
			app[k] = v
		}
		edit(app)
		dir := t.TempDir()
		writeApp(t, dir, app)
		_, stdout, stderr := run("--root", dir, "lint")
		return stdout + stderr
	}
	useBase(t, g.base)

	// The mistakes the guide quotes.
	var outputs []string
	outputs = append(outputs, lintWith(func(app map[string]string) { // restating a locked token
		app["design-system/app.tokens.json"] = strings.Replace(app["design-system/app.tokens.json"], "{\n",
			"{\n  \"ink\": {\"$type\": \"color\", \"$value\": \"{gray.50}\", \"$extensions\": {\"com.c65llc.airframe\": {\"tier\": \"semantic\"}}},\n", 1)
	}))
	outputs = append(outputs, lintWith(func(app map[string]string) { // an override that was not declared
		cfg := app["airframe.yaml"]
		start := strings.Index(cfg, "  overrides:")
		end := strings.Index(cfg, "modes:")
		app["airframe.yaml"] = cfg[:start] + cfg[end:]
	}))
	contrast := func(rules string) string { // an override that breaks the base's invariant
		return lintWith(func(app map[string]string) {
			app["airframe.yaml"] = strings.Replace(app["airframe.yaml"], "  overrides:\n", "  overrides:\n    - token: surface\n      reason: A dark canvas.\n", 1) + rules
			app["design-system/app.tokens.json"] = strings.Replace(app["design-system/app.tokens.json"], "{\n", "{\n  \"surface\": {\"$value\": \"{gray.900}\"},\n", 1)
		})
	}
	outputs = append(outputs, contrast(""))
	outputs = append(outputs, lintWith(func(app map[string]string) { // a path the base's repo does not have
		app["airframe.yaml"] = strings.Replace(app["airframe.yaml"], "  overrides:\n", "  path: app-desing\n  overrides:\n", 1)
	}))
	assert.Contains(t, contrast("lint: {rules: {contrast-below: off}}\n"), "error contrast-below", "lint.rules cannot turn a base invariant off")
	assert.Contains(t, contrast("lint: {rules: {contrast-below: warn}}\n"), "error contrast-below", "or lower it")

	require.NotEmpty(t, g.findings)
	findingBlocks := 0
	for _, f := range g.findings {
		if !guideFindingLine.MatchString(f) || strings.Contains(f, "reference-undeclared") {
			continue // that one is checked where the base renames the token
		}
		findingBlocks++
		assert.True(t, slicesContainsLine(outputs, f), "lint prints the finding the guide quotes: %s", f)
	}
	assert.Equal(t, 4, findingBlocks, "the guide quotes one finding for each mistake")

	// The app builds and lints clean; every command prints what is quoted.
	dir := t.TempDir()
	writeApp(t, dir, g.app)
	t.Chdir(dir)
	renamed := false
	ran := 0
	for _, c := range g.commands {
		if strings.HasPrefix(c.args, "rename --base") && !renamed {
			// The base renames ink to text and the app is behind.
			code, strict, _ := run("lint", "--strict")
			assert.Equal(t, ExitOK, code, strict)
			v2 := map[string]string{}
			for k, v := range g.base {
				v2[k] = strings.NewReplacer(`"ink":`, `"text":`, "fg: ink,", "fg: text,").Replace(v)
			}
			useBase(t, v2)
			_, out, errw := run("lint")
			assert.Contains(t, g.findings, strings.TrimRight(lineWith(out+errw, "reference-undeclared"), "\n"), "lint finds the read of the renamed token")
			renamed = true
		}
		code, stdout, stderr := run(strings.Fields(c.args)...)
		require.Equal(t, ExitOK, code, "airframe %s: %s", c.args, stderr)
		assert.Equal(t, c.want, stdout, "the guide quotes airframe %s's output exactly", c.args)
		ran++
		if c.args == "build" {
			for name, want := range g.written {
				got, err := os.ReadFile(name)
				require.NoError(t, err)
				assert.Equal(t, want, string(got), "the guide quotes %s as build writes it", name)
			}
			code, stdout, stderr = run("build", "--check")
			assert.Equal(t, ExitOK, code, stdout+stderr)
			code, stdout, stderr = run("lint", "--strict")
			assert.Equal(t, ExitOK, code, stdout+stderr)
		}
	}
	assert.Equal(t, 5, ran, "build, find, usages and the two rename --base runs")
	assert.True(t, renamed)

	// A locked token is refused, with the message the guide quotes.
	useBase(t, g.base)
	dir2 := t.TempDir()
	writeApp(t, dir2, g.app)
	code, _, stderr := run("--root", dir2, "rename", "ink", "text")
	assert.Equal(t, ExitFindings, code)
	assert.Contains(t, g.findings, strings.TrimRight(strings.TrimPrefix(stderr, ""), "\n"), "the guide quotes the rename refusal")

	// Base in a subfolder: the guide's base moved under app-design/ of a
	// repo whose root holds a project of its own, and the app naming the
	// folder with path, builds and lints as before; the lock records the
	// path, and the root project's tokens are not merged in.
	sub := map[string]string{
		"airframe.yaml":            "version: 1\ncontent: website\n",
		"website/site.tokens.json": `{"site-ink": {"$type": "color", "$value": "#000000", "$extensions": {"com.c65llc.airframe": {"tier": "semantic"}}}}`,
	}
	for k, v := range g.base {
		sub["app-design/"+k] = v
	}
	useBase(t, sub)
	dir3 := t.TempDir()
	app := map[string]string{}
	for k, v := range g.app {
		app[k] = v
	}
	app["airframe.yaml"] = strings.Replace(app["airframe.yaml"], "  overrides:\n", "  path: app-design\n  overrides:\n", 1)
	require.Contains(t, g.text, "  commit: "+g.pin+"\n  path: app-design\n", "the guide shows path where the test puts it")
	writeApp(t, dir3, app)
	code, stdout, stderr := run("--root", dir3, "build")
	require.Equal(t, ExitOK, code, stdout+stderr)
	code, stdout, stderr = run("--root", dir3, "lint", "--strict")
	assert.Equal(t, ExitOK, code, stdout+stderr)
	lock, err := os.ReadFile(filepath.Join(dir3, "airframe.lock.json"))
	require.NoError(t, err)
	assert.Equal(t, strings.Replace(g.written["airframe.lock.json"], `"commit": "`+g.pin+`"`, `"commit": "`+g.pin+`",`+"\n    \"path\": \"app-design\"", 1), string(lock),
		"the lock is the guide's, with path after commit")
	css, err := os.ReadFile(filepath.Join(dir3, "web/src/generated/tokens.css"))
	require.NoError(t, err)
	assert.Equal(t, g.written["web/src/generated/tokens.css"], string(css), "the outputs are as for a base at the root")

	// The pin the guide writes is the one its console blocks print.
	assert.Contains(t, g.text, "extends.commit "+g.pin+" →")

	// Vendoring the guide's base prints what the guide quotes (a console
	// block, as it needs git), and the copy loads with no git.
	useBase(t, g.base)
	dir4 := t.TempDir()
	writeApp(t, dir4, g.app)
	code, stdout, stderr = run("--root", dir4, "extends", "vendor")
	require.Equal(t, ExitOK, code, stderr)
	assert.Contains(t, g.text, "```console\n$ airframe extends vendor\n"+stdout+"```\n", "the guide quotes extends vendor's output")
	assert.Contains(t, stdout, lockDigest(t, dir4))
	vp, vds, err := project.LoadWith(os.DirFS(dir4), project.Vendored{}, "")
	require.NoError(t, err)
	require.NotNil(t, vp, "%v", vds)
	assert.Empty(t, vds)
}

// slicesContainsLine reports whether any output holds line as one of its lines.
func slicesContainsLine(outputs []string, line string) bool {
	for _, o := range outputs {
		for _, l := range strings.Split(o, "\n") {
			if l == line {
				return true
			}
		}
	}
	return false
}

// lineWith is the first line of s that holds word.
func lineWith(s, word string) string {
	for _, l := range strings.Split(s, "\n") {
		if strings.Contains(l, word) {
			return l
		}
	}
	return ""
}
