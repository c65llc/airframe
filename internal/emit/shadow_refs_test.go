// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"os"
	"testing"
)

func TestShadowPropertyReferencesSurviveCSSAndStudioOutput(t *testing.T) {
	p, ds, err := project.Load(os.DirFS("../../testdata/shadow-references"))
	require.NoError(t, err)
	require.Empty(t, ds)
	files, ds := Build(p, nil)
	require.Empty(t, ds)
	assert.Contains(t, string(files["generated/tokens.css"]), "--lift: var(--distance) var(--distance) var(--distance) var(--distance) var(--ink);")
	assert.Contains(t, string(files["export/semantic.json"]), `"color": "{ink}"`)
	assert.Contains(t, string(files["export/semantic.json"]), `"x": "{distance}"`)
	assert.Contains(t, string(files["generated/tokens.json"]), `"value": 4`)
}

func TestShadowFilteredDependenciesAreResolved(t *testing.T) {
	p, ds, err := project.Load(os.DirFS("../../testdata/shadow-references"))
	require.NoError(t, err)
	require.Empty(t, ds)
	p.Config.Platforms[0].Tokens.Include = []string{"lift"}
	files, ds := Build(p, nil)
	require.Empty(t, ds)
	css := string(files["generated/tokens.css"])
	assert.Contains(t, css, "--lift: 2px 2px 2px 2px oklch(20% 0 0);")
	assert.Contains(t, css, "--lift: 4px 4px 4px 4px oklch(80% 0 0);")
	assert.NotContains(t, string(files["export/semantic.json"]), "{distance}")
	assert.Nil(t, ShadowValueDTCG(nil, nil))
}
