// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package lint

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/project"
)

// compBase is extBase with component tokens and two components: button,
// shared, and sidebar, which only its own files may read.
func compBase() project.MemFS {
	b := extBase(`,
  "button-bg": { "$type": "color", "$value": "{surface}", `+ext(`"tier": "component", "component": "button"`)+` },
  "sidebar-bg": { "$type": "color", "$value": "{surface}", `+ext(`"tier": "component", "component": "sidebar"`)+` }`, "")
	b["design-system/components/button.yaml"] = "id: button\nnoun: Button\nruling: \"@ruling:button\"\ntokens: [button-bg]\nshared: true\n"
	b["design-system/components/sidebar.yaml"] = "id: sidebar\ndescription: The source list.\nruling: \"@ruling:sidebar\"\ntokens: [sidebar-bg]\n" +
		"variants: [{id: plain, tokens: [sidebar-bg]}]\nowners: [src/Sidebar.css]\n"
	return b
}

const compPlatform = "platforms:\n  web:\n    emit: [css]\n    out: {css: web/gen/tokens.css}\n    consumers: [\"web/src/**/*.css\"]\n"

// A base's components are the app's defaults: a shared one needs no app
// file, and one that is not shared is read only once the app gives it
// owners in a file of its own, which may add tokens of the app's.
func TestBaseComponents(t *testing.T) {
	read := ".a { color: var(--button-bg); background: var(--sidebar-bg); }\n"
	app := func(files map[string]string) (*project.Project, Result) {
		all := project.MemFS{"airframe.yaml": "version: 1\n" + extModes + extBlock + compPlatform, "web/src/a.css": read}
		for k, v := range files {
			all[k] = v
		}
		p, ds, err := project.LoadWith(all, memBase{compBase()}, "")
		require.NoError(t, err)
		require.NotNil(t, p, "%v", ds)
		return p, Run(p, ds, Options{})
	}

	// No app component files: button's tokens are anyone's, sidebar's
	// no one's, and the base's ruling and implementations are not the app's.
	p, res := app(nil)
	require.Contains(t, p.Components, "button")
	assert.True(t, p.Components["button"].Base)
	hits := withRule(res.Diagnostics, "token-owner-violation")
	require.Len(t, hits, 1, "%v", res.Diagnostics)
	assert.Contains(t, hits[0].Message, "--sidebar-bg")
	assert.Contains(t, hits[0].Message, "base component sidebar is not shared, and this project gives it no owners: declare them in components/sidebar.yaml")
	assert.Empty(t, withRule(res.Diagnostics, "component-incomplete"))
	assert.Empty(t, withRule(res.Diagnostics, "component-unruled"))

	// An app file over sidebar gives owners and implementations and adds
	// a token of its own; the ruling stays the base's.
	p, res = app(map[string]string{
		"design-system/app.tokens.json": `{
  "sidebar-edge": { "$type": "color", "$value": "{ink}", ` + ext(`"tier": "component", "component": "sidebar"`) + ` }
}`,
		"design-system/components/sidebar.yaml": "id: sidebar\ntokens: [sidebar-edge]\nowners: [web/src/**]\nimplementations: {web: web/src/a.css}\n",
	})
	s := p.Components["sidebar"]
	assert.False(t, s.Base)
	assert.Equal(t, []string{"sidebar-bg", "sidebar-edge"}, s.Tokens)
	assert.Equal(t, []string{"@ruling:sidebar"}, s.Rulings)
	assert.Equal(t, "The source list.", s.Description, "the base's description stays")
	require.Len(t, s.Variants, 1, "the base's variants stay")
	assert.Equal(t, "plain", s.Variants[0].ID)
	file, _, _ := s.RulingAt(0)
	assert.Equal(t, "extends/reef-ui/design-system/components/sidebar.yaml", file)
	for _, rule := range []string{"token-owner-violation", "component-incomplete", "component-unruled", "schema-invalid", "tier-violation"} {
		assert.Empty(t, withRule(res.Diagnostics, rule), rule)
	}

	// An app token of a base component the app does not list is reported
	// at the token, which is the app's to fix.
	_, ds := extLoad(t, "", map[string]string{"app.tokens.json": `{
  "button-edge": { "$type": "color", "$value": "{ink}", ` + ext(`"tier": "component", "component": "button"`) + ` }
}`}, compBase())
	require.Len(t, ds, 1, "%v", ds)
	assert.Equal(t, appTokens, ds[0].File)
	assert.Contains(t, ds[0].Message, "button-edge is a component-tier token of base component button, which only the base lists; list it in components/button.yaml")

	// An app file over a shared base component needs no owners; one that
	// sets shared: false does.
	_, ds = extLoad(t, "", map[string]string{"components/button.yaml": "id: button\nnoun: Push button\n"}, compBase())
	assert.Empty(t, ds)
	_, ds = extLoad(t, "", map[string]string{"components/button.yaml": "id: button\nshared: false\n"}, compBase())
	require.Len(t, ds, 1, "%v", ds)
	assert.Contains(t, ds[0].Message, "owners is required")
}
