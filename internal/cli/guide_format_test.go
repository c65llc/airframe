// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/schema"
)

// guideFormatCaption is the line above a block of the project format
// guide that names its file: "**`path`**" is a file of the project,
// "**Written: `path`**" a file airframe build writes, quoted whole, and
// "**From `path`**" an excerpt of either.
var guideFormatCaption = regexp.MustCompile("^\\*\\*(Written: |From )?`([A-Za-z0-9_./-]+)`\\*\\*$")

// formatGuide is docs/guides/project-format.md taken apart. Every block
// is one of these, so every example in it is checked.
type formatGuide struct {
	text     string
	files    map[string]string // the project
	written  map[string]string // build's outputs, quoted whole
	excerpts []guideExcerpt
	commands []guideCommand // "$ airframe …" text blocks
	layout   string         // the text block that opens with airframe.yaml
}

// guideExcerpt is a "From" block: text that must appear in file.
type guideExcerpt struct{ file, text string }

func readFormatGuide(t *testing.T) formatGuide {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "guides", "project-format.md"))
	require.NoError(t, err)
	g := formatGuide{text: string(b), files: map[string]string{}, written: map[string]string{}}
	for _, m := range guideFence.FindAllStringSubmatchIndex(g.text, -1) {
		lang, body := g.text[m[2]:m[3]], g.text[m[4]:m[5]]
		before := strings.Split(strings.TrimRight(g.text[:m[0]], "\n"), "\n")
		if cm := guideFormatCaption.FindStringSubmatch(before[len(before)-1]); cm != nil {
			switch cm[1] {
			case "From ":
				g.excerpts = append(g.excerpts, guideExcerpt{cm[2], body})
			default:
				files := map[string]map[string]string{"": g.files, "Written: ": g.written}[cm[1]]
				_, dup := files[cm[2]]
				require.False(t, dup, "the guide writes %s twice", cm[2])
				files[cm[2]] = body
			}
			continue
		}
		require.Equal(t, "text", lang, "a %s block with no caption naming its file is not checked: %q", lang, before[len(before)-1])
		first, rest, _ := strings.Cut(body, "\n")
		switch args, ok := strings.CutPrefix(first, "$ airframe "); {
		case ok:
			g.commands = append(g.commands, guideCommand{args, rest})
		case first == "airframe.yaml":
			require.Empty(t, g.layout, "one layout")
			g.layout = body
		default:
			t.Fatalf("a text block that is neither a command nor the layout is not checked: %q", first)
		}
	}
	return g
}

// layoutPaths are the paths the layout block lists: a line ending in /
// is a folder, and lines indented under it are in it.
func layoutPaths(t *testing.T, layout string) (files, dirs []string) {
	t.Helper()
	var stack []string
	for _, line := range strings.Split(strings.TrimRight(layout, "\n"), "\n") {
		name := strings.TrimLeft(line, " ")
		depth := (len(line) - len(name)) / 2
		require.LessOrEqual(t, depth, len(stack), "%q is indented under no folder", line)
		stack = stack[:depth]
		full := strings.Join(append(slices.Clone(stack), name), "")
		if strings.HasSuffix(name, "/") {
			dirs = append(dirs, strings.TrimSuffix(full, "/"))
			stack = append(stack, name)
		} else {
			files = append(files, full)
		}
	}
	return files, dirs
}

// TestGuideProjectFormat: the project format guide's project formats,
// builds and lints clean with --strict; the outputs it quotes are what
// build writes, its excerpts are taken from the files it names, and every
// "$ airframe …" block prints what it quotes. Its layout lists exactly the
// files it writes and the outputs build writes, and build writes no lock
// for a project with no extends, as it says. And it names every key the
// schemas allow in airframe.yaml, a platform, a token's extension and a
// component file, every token type and every invariant kind, so a key
// added to a schema needs a line here.
func TestGuideProjectFormat(t *testing.T) {
	g := readFormatGuide(t)
	for _, want := range []string{"airframe.yaml", "design-system/tokens/primitive.tokens.json",
		"design-system/tokens/semantic.tokens.json", "design-system/tokens/component.tokens.json",
		"design-system/themes/dark.tokens.json", "design-system/components/button.yaml",
		"design-system/invariants.yaml", "design-system/retired.yaml"} {
		require.Contains(t, g.files, want)
	}
	require.Contains(t, g.written, "web/src/generated/tokens.css")
	require.NotEmpty(t, g.excerpts)
	require.NotEmpty(t, g.commands)
	require.NotEmpty(t, g.layout)

	dir := t.TempDir()
	writeApp(t, dir, g.files)
	for _, args := range [][]string{{"fmt"}, {"build"}, {"lint", "--strict"}, {"build", "--check"}} {
		code, stdout, stderr := run(append([]string{"--root", dir}, args...)...)
		require.Equal(t, ExitOK, code, "airframe %s: %s%s", strings.Join(args, " "), stdout, stderr)
	}
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		require.NoError(t, err, name)
		return string(b)
	}
	for name, want := range g.written {
		assert.Equal(t, want, read(name), "the guide quotes %s as build writes it", name)
	}
	for _, e := range g.excerpts {
		text, ok := g.files[e.file]
		if !ok {
			text = read(e.file)
		}
		assert.Contains(t, text, e.text, "the guide's excerpt of %s is in it", e.file)
	}
	for _, c := range g.commands {
		code, stdout, stderr := run(append([]string{"--root", dir}, strings.Fields(c.args)...)...)
		require.Equal(t, ExitOK, code, "airframe %s: %s", c.args, stderr)
		assert.Equal(t, c.want, stdout, "the guide quotes airframe %s's output exactly", c.args)
	}

	// The layout is the project after build.
	files, dirs := layoutPaths(t, g.layout)
	for _, d := range dirs {
		info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(d)))
		require.NoError(t, err, "the layout lists %s/", d)
		assert.True(t, info.IsDir(), d)
	}
	var built []string
	for _, f := range files {
		read(f)
		if _, ok := g.files[f]; !ok {
			built = append(built, f)
		}
	}
	for name := range g.files {
		assert.Contains(t, files, name, "the layout lists %s", name)
	}
	for name := range g.written {
		assert.Contains(t, built, name, "the layout lists the output %s", name)
	}
	assert.NotContains(t, read("ios/Shared/Generated/DesignTokens.swift"), "textFont", "text-font's emit keeps it out of Swift, as the guide says")
	_, err := os.Stat(filepath.Join(dir, "airframe.lock.json"))
	assert.ErrorIs(t, err, os.ErrNotExist, "a project with no extends gets no lock")

	// Every key, type and kind the schemas allow is named.
	keys := func(kind string, path ...string) []string {
		t.Helper()
		src, ok := schema.Source(kind)
		require.True(t, ok, kind)
		var node any
		require.NoError(t, json.Unmarshal(src, &node))
		for _, p := range path {
			m, ok := node.(map[string]any)
			require.True(t, ok, "%s: %v", kind, path)
			node = m[p]
		}
		switch n := node.(type) {
		case map[string]any:
			var out []string
			for k := range n {
				out = append(out, k)
			}
			return out
		case []any:
			var out []string
			for _, v := range n {
				out = append(out, v.(string))
			}
			return out
		}
		t.Fatalf("%s: %v is neither an object nor a list", kind, path)
		return nil
	}
	named := slices.Concat(
		keys("config", "properties"),
		keys("config", "properties", "platforms", "additionalProperties", "properties"),
		keys("tokens", "$defs", "airframe", "properties"),
		keys("tokens", "$defs", "type", "enum"),
		keys("component", "properties"),
		keys("invariants", "items", "properties", "kind", "enum"),
		keys("retired", "items", "properties", "spellings", "properties"),
	)
	for _, k := range named {
		assert.Contains(t, g.text, "`"+k+"`", "the guide names %s", k)
	}
	assert.NotContains(t, strings.SplitN(g.text, "\n", 2)[0], "Starboard", "guide titles are in every page's nav")
}
