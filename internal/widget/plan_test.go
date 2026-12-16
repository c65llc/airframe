// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package widget

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/project"
)

func TestPlan(t *testing.T) {
	p, _, err := project.Load(os.DirFS("../../testdata/minimal"))
	require.NoError(t, err)
	ws, err := ReadStarboard(starboard("widgets:\n  card:\n    layout: [{region: box, kind: section, style: {surface: surface, border: accent}}]\n"))
	require.NoError(t, err)
	d, err := Plan(p, ws[0])
	require.NoError(t, err)
	assert.Equal(t, "design-system/widgets/card.tokens.json", d.File)
	assert.Contains(t, string(d.Files[d.File]), `"$value": "{accent}"`)
	assert.Len(t, d.Minted, 2)
	assert.True(t, d.Loaded)
	assert.False(t, d.Refused())

	ws, err = ReadStarboard(starboard("widgets:\n  card:\n    layout: [{region: box, kind: section, style: {surface: nope}}]\n"))
	require.NoError(t, err)
	_, err = Plan(p, ws[0])
	assert.ErrorIs(t, err, ErrUnknownTokens)
}

func TestRefused(t *testing.T) {
	assert.True(t, Declaration{}.Refused(), "a project that did not load")
	assert.True(t, Declaration{Loaded: true, Diagnostics: []diag.Diagnostic{{Severity: diag.Error}}}.Refused())
	assert.False(t, Declaration{Loaded: true, Diagnostics: []diag.Diagnostic{{Severity: diag.Warn}}}.Refused())
}
