// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package treatment

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/project"
)

// load reads testdata/consumers, with extra files laid over it.
func load(t *testing.T, extra map[string]string) *project.Project {
	t.Helper()
	m := fstest.MapFS{}
	src := os.DirFS("../../testdata/consumers")
	files, err := fsGlob(src)
	require.NoError(t, err)
	for name, b := range files {
		m[name] = &fstest.MapFile{Data: b}
	}
	for name, text := range extra {
		m[name] = &fstest.MapFile{Data: []byte(text)}
	}
	p, ds, err := project.Load(m)
	require.NoError(t, err)
	require.NotNil(t, p, ds)
	return p
}

func refusal(t *testing.T, err error) *Refusal {
	t.Helper()
	var r *Refusal
	require.True(t, errors.As(err, &r), "%v", err)
	return r
}

func TestParseSpelling(t *testing.T) {
	sp, err := ParseSpelling(`css=box-shadow:\s*none`)
	require.NoError(t, err)
	assert.Equal(t, Spelling{"css", `box-shadow:\s*none`}, sp)
	for s, msg := range map[string]string{
		"css":   `spelling "css" is not ADAPTER=RE2`,
		"css=":  `spelling "css=" is not ADAPTER=RE2`,
		"go=x":  `unknown adapter "go" in spelling "go=x"; the adapters are`,
		"css=(": `spelling "(" is not a valid RE2 pattern`,
	} {
		_, err := ParseSpelling(s)
		assert.Contains(t, refusal(t, err).Msg, msg, s)
	}
}

func TestRetire(t *testing.T) {
	p := load(t, nil)
	pl, err := Retire(p, Request{ID: "hairline-shadow", Ruling: "@ruling:x", Marker: "audited", Spellings: []Spelling{
		{"css", `0 0 0 1px`}, {"swift", `\.shadow\(`}, {"css", `box-shadow:\s*none`},
	}})
	require.NoError(t, err)
	assert.Equal(t, "design-system/retired.yaml", pl.File)
	assert.Equal(t, "- id: hairline-shadow\n  ruling: '@ruling:x'\n  marker: audited\n  spellings:\n    css:\n      - 0 0 0 1px\n      - box-shadow:\\s*none\n    swift:\n      - \\.shadow\\(\n",
		string(pl.Files[pl.File]))
	require.NotEmpty(t, pl.Uses)
	assert.Equal(t, "web", pl.Uses[0].Platform)
	assert.Equal(t, "web/src/app.css", pl.Uses[0].File)

	// A second treatment is appended, the first kept; no use is an empty list.
	p2 := load(t, map[string]string{pl.File: string(pl.Files[pl.File])})
	pl2, err := Retire(p2, Request{ID: "unused", Spellings: []Spelling{{"kotlin", "nothing-spells-this"}}})
	require.NoError(t, err)
	assert.Contains(t, string(pl2.Files[pl.File]), "id: hairline-shadow")
	assert.Contains(t, string(pl2.Files[pl.File]), "id: unused")
	assert.Equal(t, []Use{}, pl2.Uses)

	_, err = Retire(p2, Request{ID: "hairline-shadow", Spellings: []Spelling{{"css", "x"}}})
	assert.Equal(t, "treatment hairline-shadow is already retired (design-system/retired.yaml:1)", refusal(t, err).Msg)
}

func TestRetireRefusals(t *testing.T) {
	p := load(t, nil)
	for name, c := range map[string]struct {
		req Request
		msg string
	}{
		"none":    {Request{ID: "t"}, "treatment t needs at least one spelling"},
		"adapter": {Request{ID: "t", Spellings: []Spelling{{"go", "x"}}}, `unknown adapter "go" in spelling "go=x"`},
		"pattern": {Request{ID: "t", Spellings: []Spelling{{"css", "("}}}, `spelling "(" is not a valid RE2 pattern`},
	} {
		_, err := Retire(p, c.req)
		assert.Contains(t, refusal(t, err).Msg, c.msg, name)
	}

	// An id retired.yaml's schema refuses: the project would not load.
	_, err := Retire(p, Request{ID: "Bad_ID", Spellings: []Spelling{{"css", "x"}}})
	r := refusal(t, err)
	assert.Empty(t, r.Msg)
	assert.NotEmpty(t, r.Diagnostics)
	assert.Empty(t, r.Error())

	// retired.yaml that is not a list, or not YAML.
	notList := load(t, nil)
	notList.Sources = maps.Clone(notList.Sources)
	notList.Sources["design-system/retired.yaml"] = []byte("a: b\n")
	_, err = Retire(notList, Request{ID: "t", Spellings: []Spelling{{"css", "x"}}})
	assert.Equal(t, "design-system/retired.yaml is not a list of treatments", refusal(t, err).Msg)
	notList.Sources["design-system/retired.yaml"] = []byte("[\n")
	_, err = Retire(notList, Request{ID: "t", Spellings: []Spelling{{"css", "x"}}})
	require.Error(t, err)
	assert.False(t, errors.As(err, new(*Refusal)))
}

// fsGlob is every regular file under fsys, read.
func fsGlob(fsys fs.FS) (map[string][]byte, error) {
	out := map[string][]byte{}
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(fsys, p)
		out[p] = b
		return err
	})
	return out, err
}
