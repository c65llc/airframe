// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package tokendiff

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func markdown(t *testing.T, d Diff) string {
	t.Helper()
	var b strings.Builder
	require.NoError(t, WriteMarkdown(&b, d, Side{Ref: "v1", Commit: strings.Repeat("a", 40)}, Side{}))
	return b.String()
}

// A colour cell is the swatch, then the hex and the oklch as two code
// spans, so neither reads as part of the other.
func TestMarkdownColourCell(t *testing.T) {
	md := markdown(t, Diff{Added: []Token{{Name: "ink", Type: "color", Value: Value{Value: "oklch(20% 0.01 250)", Hex: "#12171b"}}}})
	assert.Contains(t, md, "| ■ `#12171b` `oklch(20% 0.01 250)` |")
}

// Descriptions are prose: HTML and Markdown in them are shown, not
// rendered, and a pipe does not end the cell.
func TestMarkdownEscapesDescriptions(t *testing.T) {
	md := markdown(t, Diff{Changed: []Changed{{Name: "ink", Changes: []Change{
		{Kind: KindDescription, From: "Plain.", To: "<b>Bold</b> & a|b *x* _y_ `z` \\n"},
	}}}})
	assert.Contains(t, md, "| *description* | Plain. | &lt;b&gt;Bold&lt;/b&gt; &amp; a\\|b \\*x\\* \\_y\\_ \\`z\\` \\\\n |\n")
	assert.NotContains(t, md, "<b>")
}

// A description cannot render as a link or an image.
func TestMarkdownEscapesLinks(t *testing.T) {
	md := markdown(t, Diff{Changed: []Changed{{Name: "ink", Changes: []Change{
		{Kind: KindDescription, From: "Plain.", To: "See [the docs](https://example.invalid) or ![x](y.png)"},
	}}}})
	assert.Contains(t, md, "| See \\[the docs\\](https://example.invalid) or \\!\\[x\\](y.png) |\n")
	assert.NotContains(t, md, "[the docs]")
}

// Past 50 changed tokens the per-token tables fold into one <details>; a
// short added list stays open.
func TestMarkdownFoldsManyChanges(t *testing.T) {
	changed := func(n int) Diff {
		d := Diff{Added: []Token{{Name: "new", Type: "dimension", Value: Value{Value: "1px"}}}}
		for i := range n {
			d.Changed = append(d.Changed, Changed{Name: fmt.Sprintf("t%03d", i), Changes: []Change{
				{Kind: KindValue, Before: Value{Value: "1px"}, After: Value{Value: "2px"}},
			}})
		}
		return d
	}
	md := markdown(t, changed(50))
	assert.NotContains(t, md, "<details>")

	md = markdown(t, changed(51))
	assert.Contains(t, md, "### Changed (51)\n\n<details><summary>51 changed tokens</summary>\n\n#### `t000`\n")
	assert.True(t, strings.HasSuffix(md, "| base | `1px` | `2px` |\n\n</details>\n"), md[len(md)-80:])
	assert.Less(t, strings.Index(md, "### Added (1)"), strings.Index(md, "<details>"))
}

// Past 50 added or removed tokens, that group's table folds into its own
// <details>, so an adoption pull request (every token added) stays well
// under the job summary's size limit. A group of 50 stays open.
func TestMarkdownFoldsManyAddedAndRemoved(t *testing.T) {
	toks := func(prefix string, n int) []Token {
		var out []Token
		for i := range n {
			out = append(out, Token{Name: fmt.Sprintf("%s%03d", prefix, i), Type: "dimension", Tier: "semantic", Value: Value{Value: "1px"}})
		}
		return out
	}
	md := markdown(t, Diff{Added: toks("a", 50), Removed: toks("r", 50)})
	assert.NotContains(t, md, "<details>")

	md = markdown(t, Diff{Added: toks("a", 51), Removed: toks("r", 3)})
	assert.Contains(t, md, "### Added (51)\n\n<details><summary>51 added tokens</summary>\n\n| token | type | tier | value |\n")
	assert.Contains(t, md, "| `a050` | dimension | semantic | `1px` |\n\n</details>\n\n### Removed (3)\n\n| token |")
	assert.Equal(t, 1, strings.Count(md, "<details>"), "the short removed list stays open")

	md = markdown(t, Diff{Added: toks("a", 2), Removed: toks("r", 51)})
	assert.Contains(t, md, "### Removed (51)\n\n<details><summary>51 removed tokens</summary>\n\n| token |")
	assert.True(t, strings.HasSuffix(md, "| `r050` | dimension | semantic | `1px` |\n\n</details>\n"), md[len(md)-80:])
	assert.Equal(t, 1, strings.Count(md, "<details>"), "the short added list stays open")
}
