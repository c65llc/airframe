// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package widget

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func starboard(screens string) fstest.MapFS {
	return fstest.MapFS{
		"starboard.yaml":          {Data: []byte("version: 1\n")},
		"docs/flows/screens.yaml": {Data: []byte(screens)},
	}
}

func TestReadStarboard(t *testing.T) {
	ws, err := ReadStarboard(starboard(`widgets:
  card:
    title: Card
    layout:
      - region: box
        kind: section
        style: {text: ink, surface: paper}
        children:
          - {region: inner, widget: other}
          - region: rows
            kind: list
            item: {kind: card, style: {border: line}}
          - {region: plain, kind: text}
  other:
    layout: [{region: x, kind: text}]
`))
	require.NoError(t, err)
	require.Len(t, ws, 2)
	assert.Equal(t, "Card", ws[0].Title)
	assert.Equal(t, []Style{
		{Region: "box", Role: "surface", Token: "paper"},
		{Region: "box", Role: "text", Token: "ink"},
		{Region: "rows-item", Role: "border", Token: "line"},
	}, ws[0].Styles, "roles sorted per region; an instance's picks are its widget's")
	assert.Equal(t, "other", ws[1].ID)
	assert.Empty(t, ws[1].Styles)
}

func TestReadStarboardEdges(t *testing.T) {
	cases := []struct {
		name string
		fs   fstest.MapFS
		err  string
		n    int
	}{
		{"no config", fstest.MapFS{}, "no Starboard project", 0},
		{"bad config", fstest.MapFS{"starboard.yaml": {Data: []byte("content: [")}}, "starboard.yaml", 0},
		{"no screens", fstest.MapFS{"starboard.yaml": {Data: []byte("content: x\n")}}, "x/screens.yaml", 0},
		{"bad screens", starboard("widgets: ["), "docs/flows/screens.yaml", 0},
		{"empty screens", starboard(""), "", 0},
		{"no widgets", starboard("screens: {}\n"), "", 0},
		{"widgets not a map", starboard("widgets: [1]\n"), "", 0},
		{"odd regions", starboard("widgets:\n  w:\n    layout: [1, {kind: text, style: {text: ink}}]\n"), "", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ws, err := ReadStarboard(tc.fs)
			if tc.err != "" {
				require.ErrorContains(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			assert.Len(t, ws, tc.n)
			for _, w := range ws {
				assert.Empty(t, w.Styles, "a region with no name has no token name to take")
			}
		})
	}
}

func TestAliasOf(t *testing.T) {
	assert.Equal(t, "", aliasOf(object()))
	n := object()
	set(n, "$value", str("{a}"))
	assert.Equal(t, "a", aliasOf(n))
	assert.Nil(t, at(n, []string{"$value", "x"}))
	assert.Nil(t, at(n, []string{"$value"}))
}
