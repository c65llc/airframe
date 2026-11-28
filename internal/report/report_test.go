// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package report

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/lint"
	"github.com/c65llc/airframe/internal/project"
)

func TestPageBody(t *testing.T) {
	assert.Equal(t, "# x\n\nbody\n", PageBody("---\nseverity: error\n---\n\n# x\n\nbody\n"))
	assert.Equal(t, "# x\n", PageBody("# x\n"))
	assert.Equal(t, "Tokens alias each other in a loop, so none of them has a value.", DocSummary("---\na: b\n---\n\n# alias-cycle\n\nTokens alias each other in a loop, so none of them has a value.\n"))
}

func TestComponentsIsShowForEach(t *testing.T) {
	p, _, err := project.Load(os.DirFS(filepath.Join("..", "..", "testdata", "consumers")))
	require.NoError(t, err)
	all, err := Components(p)
	require.NoError(t, err)
	require.Len(t, all, len(p.Components))
	for _, c := range all {
		one, err := DescribeComponent(p, p.Components[c.ID])
		require.NoError(t, err)
		assert.Equal(t, one, c)
	}
	assert.NotEmpty(t, all[0].Consumers)

	none, err := Components(&project.Project{})
	require.NoError(t, err)
	assert.Equal(t, []Component{}, none)
}

// TestLintNamesTheSubject: a finding about a component's file or a token's
// declaration carries the record it is about, so a client links to it
// without parsing paths; any other finding carries neither.
func TestLintNamesTheSubject(t *testing.T) {
	p, ds, err := project.Load(os.DirFS(filepath.Join("..", "..", "testdata", "consumers")))
	require.NoError(t, err)
	res := Lint(p, ds, lint.Options{})
	var component, token, neither bool
	for _, d := range res.Diagnostics {
		switch {
		case d.File == "design-system/components/button.yaml":
			assert.Equal(t, "button", d.Component, d.Message)
			assert.Empty(t, d.Token)
			component = true
		case d.File == "design-system/tokens/semantic.tokens.json" && d.Path == "hairline":
			assert.Equal(t, "hairline", d.Token, d.Message)
			assert.Empty(t, d.Component)
			token = true
		case d.File == "airframe.yaml":
			assert.Empty(t, d.Component)
			assert.Empty(t, d.Token)
			neither = true
		}
	}
	assert.True(t, component && token && neither, "the fixture has each kind of finding")
}
