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
)

// guideWrittenCaption is the line above a block that quotes a file
// airframe build writes: "**Written: `path`**".
var guideWrittenCaption = regexp.MustCompile("^\\*\\*Written: `([A-Za-z0-9_./-]+)`\\*\\*$")

// TestGuideFigma: the Figma guide's project formats, builds and lints
// clean; the files it quotes as written are exactly what build writes;
// and every "$ airframe …" block prints exactly what the guide quotes.
func TestGuideFigma(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "guides", "figma.md"))
	require.NoError(t, err)
	text := string(b)
	files, written := map[string]string{}, map[string]string{}
	var commands []guideCommand
	for _, m := range guideFence.FindAllStringSubmatchIndex(text, -1) {
		lang, body := text[m[2]:m[3]], text[m[4]:m[5]]
		before := strings.Split(strings.TrimRight(text[:m[0]], "\n"), "\n")
		caption := before[len(before)-1]
		first, rest, _ := strings.Cut(body, "\n")
		switch {
		case guideWrittenCaption.MatchString(caption):
			written[guideWrittenCaption.FindStringSubmatch(caption)[1]] = body
		case guideJSONCaption.MatchString(caption):
			files[guideJSONCaption.FindStringSubmatch(caption)[2]] = body
		case lang == "text":
			if args, ok := strings.CutPrefix(first, "$ airframe "); ok {
				commands = append(commands, guideCommand{args, rest})
			}
		case lang == "yaml":
			if pm := guideFileComment.FindStringSubmatch(first); pm != nil {
				files[pm[1]] = rest
			}
		}
	}
	for _, want := range []string{"airframe.yaml", "design-system/tokens/primitive.tokens.json", "design-system/tokens/semantic.tokens.json"} {
		require.Contains(t, files, want)
	}
	require.Contains(t, written, "design/figma/IMPORT.md")
	require.Contains(t, written, "design/figma/Tokens/Value.tokens.json")
	require.Len(t, commands, 1)

	dir := t.TempDir()
	writeApp(t, dir, files)
	code, stdout, stderr := run("--root", dir, "fmt")
	require.Equal(t, ExitOK, code, "airframe fmt: %s%s", stdout, stderr)
	for _, c := range commands {
		code, stdout, stderr := run(append([]string{"--root", dir}, strings.Fields(c.args)...)...)
		require.Equal(t, ExitOK, code, "airframe %s: %s", c.args, stderr)
		assert.Equal(t, c.want, stdout, "the guide quotes airframe %s's output exactly", c.args)
	}
	code, stdout, stderr = run("--root", dir, "lint", "--strict")
	require.Equal(t, ExitOK, code, "airframe lint: %s%s", stdout, stderr)
	for name, want := range written {
		got, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
		require.NoError(t, err)
		assert.Equal(t, want, string(got), "the guide quotes %s as build writes it", name)
	}
}
