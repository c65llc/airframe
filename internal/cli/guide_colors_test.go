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

// colorsGuide is docs/guides/colors.md taken apart: the project it
// writes, the outputs it quotes (a block whose first line is a comment
// naming a file under generated/), and its "$ airframe …" blocks.
type colorsGuide struct {
	text     string
	files    map[string]string
	written  map[string]string
	commands []guideCommand
}

func readColorsGuide(t *testing.T) colorsGuide {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "guides", "colors.md"))
	require.NoError(t, err)
	g := colorsGuide{text: string(b), files: map[string]string{}, written: map[string]string{}}
	for _, m := range guideFence.FindAllStringSubmatchIndex(g.text, -1) {
		lang, body := g.text[m[2]:m[3]], g.text[m[4]:m[5]]
		first, rest, _ := strings.Cut(body, "\n")
		name, files := "", g.files
		switch {
		case lang == "text":
			if args, ok := strings.CutPrefix(first, "$ airframe "); ok {
				g.commands = append(g.commands, guideCommand{args, rest})
			}
			continue
		case lang == "json":
			before := strings.Split(strings.TrimRight(g.text[:m[0]], "\n"), "\n")
			cm := guideJSONCaption.FindStringSubmatch(before[len(before)-1])
			require.NotNil(t, cm, "every json block is captioned with its file: %q", before[len(before)-1])
			name = cm[2]
		default:
			pm := guideFileComment.FindStringSubmatch(first)
			if pm == nil {
				continue // the syntax sketch, not a project file
			}
			name = pm[1]
			if strings.Contains(name, "/generated/") {
				files, body = g.written, rest
			}
		}
		_, dup := files[name]
		require.False(t, dup, "the guide writes %s twice", name)
		files[name] = body
	}
	return g
}

// TestGuideColors: the colours guide's project formats, builds and lints
// clean; the CSS it quotes is exactly what build writes; every "$ airframe
// …" block prints exactly what the guide quotes; and the lint message it
// quotes for a bad expression is the real one.
func TestGuideColors(t *testing.T) {
	g := readColorsGuide(t)
	for _, want := range []string{"airframe.yaml", "design-system/tokens/primitive.tokens.json",
		"design-system/tokens/semantic.tokens.json", "design-system/invariants.yaml"} {
		require.Contains(t, g.files, want)
	}
	require.Contains(t, g.written, "design-system/generated/css/tokens.css")
	require.NotEmpty(t, g.commands)

	dir := t.TempDir()
	writeApp(t, dir, g.files)
	for _, args := range [][]string{{"fmt"}, {"build"}, {"lint", "--strict"}} {
		code, stdout, stderr := run(append([]string{"--root", dir}, args...)...)
		require.Equal(t, ExitOK, code, "airframe %s: %s%s", args[0], stdout, stderr)
	}
	for name, want := range g.written {
		got, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		require.NoError(t, err)
		assert.Equal(t, want, string(got), "the guide quotes %s as build writes it", name)
	}
	for _, c := range g.commands {
		code, stdout, stderr := run(append([]string{"--root", dir}, strings.Fields(c.args)...)...)
		require.Equal(t, ExitOK, code, "airframe %s: %s", c.args, stderr)
		assert.Equal(t, c.want, stdout, "the guide quotes airframe %s's output exactly", c.args)
	}

	// The schema-invalid message the guide quotes.
	bad := map[string]string{}
	for k, v := range g.files {
		bad[k] = v
	}
	bad["design-system/tokens/primitive.tokens.json"] = strings.Replace(bad["design-system/tokens/primitive.tokens.json"], `"c * 0.6"`, `"c ** 0.2"`, 1)
	dir = t.TempDir()
	writeApp(t, dir, bad)
	_, stdout, _ := run("--root", dir, "lint")
	msg := `expression "c ** 0.2": unexpected "*" at column 4`
	assert.Contains(t, stdout, "schema-invalid: "+msg)
	assert.Contains(t, strings.Join(strings.Fields(g.text), " "), msg)

	// The color-hex-mismatch warning the guide quotes, for the sRGB
	// colour it gives with components and a hex that has drifted.
	drift := map[string]string{}
	for k, v := range g.files {
		drift[k] = v
	}
	const pasted = `{"colorSpace": "srgb", "hex": "#d92d20"}`
	const edited = `{"colorSpace": "srgb", "components": [0.85, 0.18, 0.13], "hex": "#d92d20"}`
	require.Contains(t, drift["design-system/tokens/primitive.tokens.json"], pasted)
	require.Contains(t, strings.Join(strings.Fields(g.text), " "), edited, "the guide gives the drifted colour")
	drift["design-system/tokens/primitive.tokens.json"] = strings.Replace(drift["design-system/tokens/primitive.tokens.json"], pasted, edited, 1)
	dir = t.TempDir()
	writeApp(t, dir, drift)
	for _, args := range [][]string{{"fmt"}, {"build"}} {
		code, stdout, stderr := run(append([]string{"--root", dir}, args...)...)
		require.Equal(t, ExitOK, code, "airframe %s: %s%s", args[0], stdout, stderr)
	}
	code, stdout, _ := run("--root", dir, "lint")
	require.Equal(t, ExitOK, code, "a hex mismatch is a warning: %s", stdout)
	msg = `token "red-500" has hex "#d92d20", but its components give #d92e21; correct the hex or remove it`
	assert.Contains(t, stdout, "warn color-hex-mismatch: "+msg)
	assert.Contains(t, g.text, "warn color-hex-mismatch: "+msg)
}
