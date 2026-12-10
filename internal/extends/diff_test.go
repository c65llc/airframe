// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package extends

import (
	"errors"
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/gittest"
	"github.com/c65llc/airframe/internal/project"
)

// commits serves the base at whichever commit the extends block names,
// as a test's stand-in for git.
type commits map[string]project.MemFS

func (c commits) Base(e *config.Extends, _ string) (fs.FS, project.BaseInfo, []diag.Diagnostic) {
	info := project.BaseInfo{Name: e.Name, Repo: e.Repo, Commit: e.Commit}
	m, ok := c[e.Commit]
	if !ok {
		return nil, info, []diag.Diagnostic{Unavailable(e, "(test)", ErrNotFound)}
	}
	return m, info, nil
}

const (
	pinA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	pinB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

func semantic(value string, extra string) string {
	return `{"$type": "color", "$value": ` + value + `, "$extensions": {"com.c65llc.airframe": {"tier": "semantic"` + extra + `}}}`
}

var testBases = commits{
	pinA: {
		"airframe.yaml": "version: 1\n",
		"design-system/a.tokens.json": `{
  "ink": ` + semantic(`{"colorSpace": "oklch", "components": [0.2, 0, 0]}`, "") + `,
  "gone": ` + semantic(`{"colorSpace": "oklch", "components": [0.3, 0, 0]}`, "") + `,
  "surface": ` + semantic(`{"colorSpace": "oklch", "components": [0.9, 0, 0]}`, `, "overridable": true`) + `,
  "edge": ` + semantic(`{"colorSpace": "oklch", "components": [0.5, 0, 0]}`, `, "overridable": true`) + `
}`,
	},
	pinB: {
		"airframe.yaml": "version: 1\n",
		"design-system/a.tokens.json": `{
  "text": ` + semantic(`{"colorSpace": "oklch", "components": [0.2, 0, 0]}`, "") + `,
  "surface": ` + semantic(`{"colorSpace": "oklch", "components": [0.9, 0, 0]}`, "") + `,
  "brand": ` + semantic(`{"colorSpace": "oklch", "components": [0.6, 0.1, 30]}`, "") + `,
  "accent": ` + semantic(`{"colorSpace": "oklch", "components": [0.6, 0.1, 90]}`, `, "overridable": true`) + `
}`,
	},
}

// testApp extends the base at pinA, overrides surface and edge, aliases
// ink and declares brand and accent of its own.
func testApp(t *testing.T) *project.Project {
	t.Helper()
	app := project.MemFS{
		"airframe.yaml": "version: 1\nextends:\n  name: reef-ui\n  repo: https://example.invalid/reef-ui.git\n  commit: " + pinA + "\n" +
			"  overrides:\n    - token: surface\n      reason: lighter\n    - token: edge\n      reason: sharper\n" +
			"platforms:\n  web:\n    emit: [css]\n    consumers: [\"web/*.css\"]\n",
		"design-system/app.tokens.json": `{
  "surface": {"$value": {"colorSpace": "oklch", "components": [0.95, 0, 0]}},
  "edge": {"$value": {"colorSpace": "oklch", "components": [0.4, 0, 0]}},
  "body": {"$type": "color", "$value": "{ink}", "$extensions": {"com.c65llc.airframe": {"tier": "semantic"}}},
  "brand": ` + semantic(`{"colorSpace": "oklch", "components": [0.5, 0.2, 30]}`, "") + `,
  "accent": ` + semantic(`{"colorSpace": "oklch", "components": [0.5, 0.2, 90]}`, "") + `
}`,
		"web/a.css": ".a { color: var(--ink); }\n.b { color: var(--gone); }\n.c { color: var(--gone); }\n",
	}
	p, ds, err := project.LoadWith(app, testBases, "")
	require.NoError(t, err)
	require.NotNil(t, p, "%v", ds)
	return p
}

func TestCompareImpact(t *testing.T) {
	app := testApp(t)
	imp, err := Compare(app, pinB, testBases, "")
	require.NoError(t, err)

	var added, removed []string
	for _, tk := range imp.Diff.Added {
		added = append(added, tk.Name)
	}
	for _, tk := range imp.Diff.Removed {
		removed = append(removed, tk.Name)
	}
	assert.Equal(t, []string{"accent", "brand", "text"}, added)
	assert.Equal(t, []string{"edge", "gone", "ink"}, removed)
	require.Len(t, imp.Diff.Renamed, 1)
	assert.Equal(t, "ink", imp.Diff.Renamed[0].From)
	assert.Equal(t, "text", imp.Diff.Renamed[0].To)
	// The base alone is compared: the app's override of surface is not a
	// change in the base.
	assert.Empty(t, imp.Diff.Changed)

	assert.Equal(t, map[string][]string{
		"ink":  {"design-system/app.tokens.json:4", "web/a.css:1"},
		"gone": {"web/a.css:2", "web/a.css:3"},
	}, imp.Readers)
	assert.Equal(t, []string{
		"edge: the base removes it, so the override has nothing to override",
		"surface: override no longer allowed; the base no longer marks it overridable",
	}, imp.Overrides)
	// brand collides (not overridable); accent is overridable but not
	// declared, so it collides too.
	assert.Equal(t, []string{"accent", "brand"}, imp.Collisions)
	assert.False(t, imp.Empty())

	app2 := imp.App()
	assert.Equal(t, imp.Readers, app2.Readers)

	same, err := Compare(app, pinA, testBases, "")
	require.NoError(t, err)
	assert.True(t, same.Empty(), "%+v", same)
}

func TestCompareRefuses(t *testing.T) {
	app := testApp(t)
	_, err := Compare(app, "cccccccccccccccccccccccccccccccccccccccc", testBases, "")
	var nl *NotLoadedError
	require.True(t, errors.As(err, &nl), "%v", err)
	assert.Contains(t, err.Error(), "cccccccccccc")

	local := *app
	info := *app.Base
	info.Local = "/somewhere"
	local.Base = &info
	_, err = Compare(&local, pinB, testBases, "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "pin is not in use")

	plain, _, err := project.LoadWith(project.MemFS{"airframe.yaml": "version: 1\n", "design-system/a.tokens.json": `{"x": ` + semantic(`{"colorSpace": "oklch", "components": [0.2, 0, 0]}`, "") + `}`}, testBases, "")
	require.NoError(t, err)
	_, err = Compare(plain, pinB, testBases, "")
	assert.ErrorContains(t, err, "no extends")
}

func TestRepin(t *testing.T) {
	for name, tc := range map[string]struct{ in, want string }{
		"plain": {
			"version: 1\nextends:\n  name: reef-ui\n  repo: x\n  commit: " + pinA + "\n",
			"version: 1\nextends:\n  name: reef-ui\n  repo: x\n  commit: " + pinB + "\n",
		},
		"comments, quotes and CRLF": {
			"# top\r\nversion: 1 # v\r\nextends:\r\n  commit: \"" + pinA + "\"   # pinned\r\n  name: reef-ui\r\n",
			"# top\r\nversion: 1 # v\r\nextends:\r\n  commit: \"" + pinB + "\"   # pinned\r\n  name: reef-ui\r\n",
		},
		"flow mapping": {
			"extends: {name: reef-ui, commit: " + pinA + ", repo: x}\n",
			"extends: {name: reef-ui, commit: " + pinB + ", repo: x}\n",
		},
		"pin named elsewhere too": {
			"# was " + pinA + "\nextends:\n  repo: x\n  commit: '" + pinA + "'\n",
			"# was " + pinA + "\nextends:\n  repo: x\n  commit: '" + pinB + "'\n",
		},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := Repin([]byte(tc.in), pinA, pinB)
			require.NoError(t, err)
			assert.Equal(t, tc.want, string(got))
		})
	}
	_, err := Repin([]byte("version: 1\n"), pinA, pinB)
	assert.ErrorContains(t, err, "no extends.commit")
	_, err = Repin([]byte("extends:\n  commit: "+pinB+"\n"), pinA, pinB)
	assert.ErrorContains(t, err, "not "+pinA)
}

// TestRepath: extends.path is replaced in place, added after the commit
// (block or flow), or removed for the root, every other byte kept.
func TestRepath(t *testing.T) {
	for name, tc := range map[string]struct{ in, to, want string }{
		"replace": {
			"extends:\n  commit: " + pinA + "\n  path: app-design  # the base\n  name: x\n", "ui/design",
			"extends:\n  commit: " + pinA + "\n  path: ui/design  # the base\n  name: x\n",
		},
		"replace quoted": {
			"extends:\n  commit: " + pinA + "\n  path: \"app-design\"\n", "ui",
			"extends:\n  commit: " + pinA + "\n  path: \"ui\"\n",
		},
		"add after the commit": {
			"extends:\n  name: x\n  commit: " + pinA + "  # pinned\n  overrides: []\n", "ui",
			"extends:\n  name: x\n  commit: " + pinA + "  # pinned\n  path: ui\n  overrides: []\n",
		},
		"add, CRLF": {
			"extends:\r\n  commit: " + pinA + "\r\n  name: x\r\n", "ui",
			"extends:\r\n  commit: " + pinA + "\r\n  path: ui\r\n  name: x\r\n",
		},
		"add at the end of the file": {
			"extends:\n  commit: " + pinA, "ui",
			"extends:\n  commit: " + pinA + "\n  path: ui",
		},
		"add, flow": {
			"extends: {name: x, commit: '" + pinA + "', repo: y}\n", "ui",
			"extends: {name: x, commit: '" + pinA + "', path: ui, repo: y}\n",
		},
		"remove": {
			"extends:\n  commit: " + pinA + "\n  path: ui  # the base\n  name: x\n", "",
			"extends:\n  commit: " + pinA + "\n  name: x\n",
		},
		"remove, flow": {
			"extends: {name: x, commit: " + pinA + ", path: \"ui\", repo: y}\n", "",
			"extends: {name: x, commit: " + pinA + ", repo: y}\n",
		},
		"unchanged": {
			"extends:\n  commit: " + pinA + "\n  path: ui\n", "ui",
			"extends:\n  commit: " + pinA + "\n  path: ui\n",
		},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := Repath([]byte(tc.in), tc.to)
			require.NoError(t, err)
			assert.Equal(t, tc.want, string(got))
		})
	}
	_, err := Repath([]byte("version: 1\n"), "ui")
	assert.ErrorContains(t, err, "no extends.commit")
}

func TestResolve(t *testing.T) {
	r := gittest.New(t)
	r.Write(map[string]string{"a": "1"})
	first := r.Commit("one")
	r.Git("tag", "-a", "-m", "v1", "v1")
	r.Write(map[string]string{"a": "2"})
	second := r.Commit("two")
	r.Git("branch", "side", first)
	url := fileURL(r.Dir)
	isolate(t)

	for ref, want := range map[string]string{
		"":                second, // HEAD
		"HEAD":            second,
		"main":            second,
		"side":            first,
		"v1":              first, // the annotated tag's commit, not the tag
		"refs/tags/v1":    first,
		second:            second,
		"refs/heads/main": second,
	} {
		got, err := Resolve(url, ref)
		require.NoError(t, err, ref)
		assert.Equal(t, want, got, ref)
	}

	_, err := Resolve(url, "nope")
	assert.ErrorContains(t, err, `no ref "nope"`)
	_, err = Resolve(url, first[:7])
	assert.ErrorContains(t, err, "full commit SHA")

	r.Git("tag", "side", second)
	_, err = Resolve(url, "side")
	assert.ErrorContains(t, err, "ambiguous")
	assert.ErrorContains(t, err, "refs/heads/side")
	assert.ErrorContains(t, err, "refs/tags/side")

	t.Setenv("AIRFRAME_OFFLINE", "1")
	_, err = Resolve(url, "main")
	assert.ErrorIs(t, err, ErrOffline)
	got, err := Resolve(url, second)
	require.NoError(t, err, "a full SHA needs no network")
	assert.Equal(t, second, got)
}

func TestCached(t *testing.T) {
	b := newBase(t)
	isolate(t)
	assert.False(t, Cached(b.url, b.first))
	_, err := Fetch(b.url, b.first)
	require.NoError(t, err)
	assert.True(t, Cached(b.url, b.first))
	assert.False(t, Cached(b.url, b.second))
}
