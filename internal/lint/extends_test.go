// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package lint

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/extends"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

const (
	extModes   = "modes:\n  appearance: {values: [light, dark], base: light}\n"
	extBlock   = "extends:\n  name: reef-ui\n  repo: https://github.com/dalbrecht/reef-ui.git\n  commit: 254d15f0123456789abcdef0123456789abcdef0\n"
	extOverSfc = "  overrides:\n    - token: surface\n      reason: a darker page\n"
	baseInvs   = "extends/reef-ui/design-system/invariants.yaml"
	appTokens  = "design-system/app.tokens.json"
)

// extBase is a base with two primitives, ink (locked) and surface
// (overridable) over them, a semantic literal its own lint would flag,
// and one contrast invariant, ink on surface. extra adds token entries.
func extBase(extra, invs string) project.MemFS {
	return project.MemFS{
		"airframe.yaml": "version: 1\n" + extModes,
		"design-system/tokens.tokens.json": `{
  "gray-900": { "$type": "color", "$value": ` + lch(0.2, 0, 0) + `, ` + ext(`"tier": "primitive"`) + ` },
  "gray-50": { "$type": "color", "$value": ` + lch(0.98, 0, 0) + `, ` + ext(`"tier": "primitive"`) + ` },
  "ink": { "$type": "color", "$value": "{gray-900}", ` + ext(`"tier": "semantic"`) + ` },
  "surface": { "$type": "color", "$value": "{gray-50}", ` + ext(`"tier": "semantic", "overridable": true`) + ` },
  "loud": { "$type": "color", "$value": ` + lch(0.6, 0.2, 140) + `, ` + ext(`"tier": "semantic"`) + ` }` + extra + `
}`,
		"design-system/invariants.yaml": "- {id: ink-on-surface, kind: contrast, fg: ink, bg: surface, min: 4.5, forEach: [appearance]}\n" + invs,
	}
}

// memBase serves one fixed base FS.
type memBase struct{ fsys fs.FS }

func (m memBase) Base(e *config.Extends, _ string) (fs.FS, project.BaseInfo, []diag.Diagnostic) {
	return m.fsys, project.BaseInfo{Name: e.Name, Repo: e.Repo, Commit: e.Commit}, nil
}

// extLoad loads an app (config after its modes and extends block, and
// app token and invariants files under design-system/) over base.
func extLoad(t *testing.T, cfg string, files map[string]string, base project.MemFS) (*project.Project, []diag.Diagnostic) {
	t.Helper()
	app := project.MemFS{"airframe.yaml": "version: 1\n" + extModes + extBlock + cfg}
	for k, v := range files {
		app["design-system/"+k] = v
	}
	p, ds, err := project.LoadWith(app, memBase{base}, "")
	require.NoError(t, err)
	require.NotNil(t, p, "%v", ds)
	return p, ds
}

func withRule(ds []diag.Diagnostic, rule string) []diag.Diagnostic {
	var out []diag.Diagnostic
	for _, d := range ds {
		if d.Rule == rule {
			out = append(out, d)
		}
	}
	return out
}

// A base finding the app cannot fix is dropped; the same finding on an
// app token is not.
func TestBaseFindingsDropped(t *testing.T) {
	files := map[string]string{"app.tokens.json": `{
  "brand": { "$type": "color", "$value": ` + lch(0.5, 0.1, 250) + `, ` + ext(`"tier": "semantic"`) + ` }
}`}
	p, ds := extLoad(t, "", files, extBase("", ""))
	require.Empty(t, ds)
	res := Run(p, ds, Options{})
	hits := withRule(res.Diagnostics, "literal-in-semantic")
	require.Len(t, hits, 1, "%v", res.Diagnostics)
	assert.Equal(t, appTokens, hits[0].File, "the app's own literal is reported")
	for _, d := range res.Diagnostics {
		assert.False(t, p.IsBase(d.File), "%s on a base file: %s", d.Rule, d.Message)
	}
}

// A base invariant an app override breaks is an error at the base's
// invariants.yaml, naming the override, whatever lint.rules says; an app
// invariant's finding still honours lint.rules.
func TestBaseInvariantAlwaysError(t *testing.T) {
	files := map[string]string{
		"app.tokens.json": `{
  "surface": { "$value": "{gray-900}" },
  "brand": { "$type": "color", "$value": "{gray-900}", ` + ext(`"tier": "semantic"`) + ` }
}`,
		"invariants.yaml": "- {id: brand-on-surface, kind: contrast, fg: brand, bg: surface, min: 3, forEach: [appearance]}\n",
	}
	p, ds := extLoad(t, extOverSfc, files, extBase("", ""))
	require.Empty(t, ds)

	res := Run(p, ds, Options{})
	hits := withRule(res.Diagnostics, "contrast-below")
	require.Len(t, hits, 2, "%v", hits)
	byFile := map[string]diag.Diagnostic{}
	for _, d := range hits {
		byFile[d.File] = d
	}
	require.Contains(t, byFile, baseInvs)
	require.Contains(t, byFile, appTokens, "the app invariant's finding is on the app token")
	base := byFile[baseInvs]
	assert.Equal(t, diag.Error, base.Severity)
	assert.Equal(t, "ink-on-surface", base.Path)
	assert.Equal(t, 1, base.Line)
	assert.Contains(t, base.Message, "ink-on-surface: ink on surface")
	assert.Contains(t, base.Message, appTokens, "names the app-side cause")

	for _, sev := range []string{"off", "warn"} {
		cfg := extOverSfc + "lint:\n  rules: { contrast-below: " + sev + " }\n"
		p, ds := extLoad(t, cfg, files, extBase("", ""))
		res := Run(p, ds, Options{})
		hits := withRule(res.Diagnostics, "contrast-below")
		require.Len(t, hits, map[string]int{"off": 1, "warn": 2}[sev], "%s: %v", sev, hits)
		for _, d := range hits {
			if d.File == baseInvs {
				assert.Equal(t, diag.Error, d.Severity, "%s: a base invariant cannot be loosened", sev)
			} else {
				assert.Equal(t, diag.Warn, d.Severity, "%s: an app invariant can", sev)
			}
		}
	}
}

// A base invariant that catches an app token is still the base's: it is
// filed at the base's invariants.yaml and stays an error when its rule is
// off.
func TestBaseHueReservedCatchesAppToken(t *testing.T) {
	invs := "- {id: danger-hue, kind: hue-reserved, hue: 25, tolerance: 10, only: [danger]}\n"
	extra := `,
  "danger": { "$type": "color", "$value": ` + lch(0.6, 0.2, 25) + `, ` + ext(`"tier": "primitive"`) + ` }`
	files := map[string]string{"app.tokens.json": `{
  "brick": { "$type": "color", "$value": ` + lch(0.55, 0.18, 27) + `, ` + ext(`"tier": "primitive"`) + ` }
}`}
	p, ds := extLoad(t, "lint:\n  rules: { hue-reserved: off }\n", files, extBase(extra, invs))
	require.Empty(t, ds)
	res := Run(p, ds, Options{})
	hits := withRule(res.Diagnostics, "hue-reserved")
	require.Len(t, hits, 1, "%v", res.Diagnostics)
	assert.Equal(t, baseInvs, hits[0].File)
	assert.Equal(t, "danger-hue", hits[0].Path)
	assert.Equal(t, diag.Error, hits[0].Severity)
	assert.Contains(t, hits[0].Message, "brick")
	assert.Contains(t, hits[0].Message, appTokens)
}

// token-base-collision is a load finding: lint.rules cannot lower it.
func TestCollisionNotDowngradable(t *testing.T) {
	files := map[string]string{"app.tokens.json": `{ "ink": { "$type": "color", "$value": "{gray-50}" } }`}
	p, ds := extLoad(t, "lint:\n  rules: { token-base-collision: warn }\n", files, extBase("", ""))
	require.Len(t, withRule(ds, "token-base-collision"), 1, "%v", ds)
	res := Run(p, ds, Options{})
	hits := withRule(res.Diagnostics, "token-base-collision")
	require.Len(t, hits, 1)
	assert.Equal(t, diag.Error, hits[0].Severity)
	assert.Equal(t, appTokens, hits[0].File)
}

// An alias cycle the app closes through a base token is reported, though
// it is filed at the base token where the cycle starts: Tokens.Check's
// findings are never dropped.
func TestAppCausedCycleThroughBaseReported(t *testing.T) {
	// edge is declared before surface, so the cycle edge → surface → edge
	// is filed at edge, in the base.
	base := extBase("", "")
	base["design-system/a.tokens.json"] = `{
  "edge": { "$type": "color", "$value": "{surface}", ` + ext(`"tier": "semantic"`) + ` }
}`
	files := map[string]string{"app.tokens.json": `{ "surface": { "$value": "{edge}" } }`}
	p, ds := extLoad(t, extOverSfc, files, base)
	require.Empty(t, ds)
	res := Run(p, ds, Options{})
	hits := withRule(res.Diagnostics, "alias-cycle")
	require.Len(t, hits, 1, "%v", res.Diagnostics)
	assert.True(t, p.IsBase(hits[0].File), "filed on the base: %s", hits[0].File)
	assert.Equal(t, diag.Error, hits[0].Severity)
}

// extends-local is a warning, which --strict makes an error.
func TestExtendsLocalStrict(t *testing.T) {
	dir := t.TempDir()
	for name, body := range extBase("", "") {
		path := filepath.Join(dir, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(body), 0o644))
	}
	t.Setenv("AIRFRAME_EXTENDS_DIR", dir)
	app := project.MemFS{"airframe.yaml": "version: 1\n" + extModes + extBlock}
	p, ds, err := project.LoadWith(app, extends.Source{}, "")
	require.NoError(t, err)
	require.NotNil(t, p, "%v", ds)

	res := Run(p, ds, Options{})
	hits := withRule(res.Diagnostics, "extends-local")
	require.Len(t, hits, 1, "%v", res.Diagnostics)
	assert.Equal(t, diag.Warn, hits[0].Severity)

	res = Run(p, ds, Options{Strict: true})
	hits = withRule(res.Diagnostics, "extends-local")
	require.Len(t, hits, 1)
	assert.Equal(t, diag.Error, hits[0].Severity)
}

func TestAllIDsIncludeExtends(t *testing.T) {
	want := map[string]diag.Severity{
		"extends-unavailable": diag.Error, "extends-invalid": diag.Error, "extends-local": diag.Warn,
		"extends-mode-mismatch": diag.Error, "extends-tier-mismatch": diag.Error, "extends-unsupported": diag.Error,
		"extends-vendor-stale": diag.Error,
		"token-base-collision": diag.Error, "override-undeclared": diag.Error, "override-not-allowed": diag.Error,
		"override-unknown": diag.Error, "override-unused": diag.Warn, "override-without-reason": diag.Error,
	}
	for id, sev := range want {
		assert.Contains(t, AllIDs(), id)
		assert.Equal(t, sev, DefaultSeverity(id), id)
		assert.NotContains(t, BuildWarningIDs(), id, "%s is reported while loading", id)
	}
}

// TestLockStaleAfterPinMove: a lock built at the old pin is stale once the
// pin moves, with no platform configured to make any other output.
func TestLockStaleAfterPinMove(t *testing.T) {
	const newPin = "abcdefabcdefabcdefabcdefabcdefabcdefabcd"
	old, ds := extLoad(t, "", nil, extBase("", ""))
	require.Empty(t, ds)
	gen, bds := emit.Build(old, nil)
	require.Empty(t, bds)
	require.Contains(t, gen, emit.LockFile)

	app := project.MemFS{
		"airframe.yaml": "version: 1\n" + extModes + strings.Replace(extBlock, "254d15f0123456789abcdef0123456789abcdef0", newPin, 1),
		emit.LockFile:   string(gen[emit.LockFile]),
	}
	moved, ds, err := project.LoadWith(app, memBase{extBase("", "")}, "")
	require.NoError(t, err)
	require.Empty(t, ds)
	now, bds := emit.Build(moved, nil)
	require.Empty(t, bds)
	res := Run(moved, ds, Options{Generated: now})
	hits := withRule(res.Diagnostics, "emitted-stale")
	require.Len(t, hits, 1, "%v", res.Diagnostics)
	assert.Equal(t, emit.LockFile, hits[0].File)

	// At the old pin, the lock on disk is fresh.
	app["airframe.yaml"] = "version: 1\n" + extModes + extBlock
	same, ds, err := project.LoadWith(app, memBase{extBase("", "")}, "")
	require.NoError(t, err)
	require.Empty(t, ds)
	assert.Empty(t, withRule(Run(same, ds, Options{}).Diagnostics, "emitted-stale"))
}

// TestLockStaleWithoutExtends: once extends is dropped, a lock left at the
// root is stale, platforms or not; with no lock there is nothing to report.
func TestLockStaleWithoutExtends(t *testing.T) {
	p, ds := extLoad(t, "", nil, extBase("", ""))
	require.Empty(t, ds)
	gen, _ := emit.Build(p, nil)
	for _, cfg := range []string{"", "platforms:\n  web: {emit: [css]}\n"} {
		app := project.MemFS{
			"airframe.yaml": "version: 1\n" + extModes + cfg, emit.LockFile: string(gen[emit.LockFile]),
			appTokens: `{ "gap": { "$type": "number", "$value": 4, ` + ext(`"tier": "primitive"`) + ` } }`,
		}
		plain, ds, err := project.LoadWith(app, memBase{extBase("", "")}, "")
		require.NoError(t, err)
		require.Empty(t, ds)
		hits := withRule(Run(plain, ds, Options{}).Diagnostics, "emitted-stale")
		var lock []diag.Diagnostic
		for _, d := range hits {
			if d.File == emit.LockFile {
				lock = append(lock, d)
			}
		}
		require.Len(t, lock, 1, "%q: %v", cfg, hits)
		assert.Equal(t, diag.Error, lock[0].Severity)
		assert.Contains(t, lock[0].Message, "no longer extends a base")

		delete(app, emit.LockFile)
		plain, ds, err = project.LoadWith(app, memBase{extBase("", "")}, "")
		require.NoError(t, err)
		for _, d := range withRule(Run(plain, ds, Options{}).Diagnostics, "emitted-stale") {
			assert.NotEqual(t, emit.LockFile, d.File)
		}
	}
}

// TestAppPartOverriddenWithoutLocation: a base token the app overrode but
// none of whose values the app file located still names the app's part,
// with no dangling "at".
func TestAppPartOverriddenWithoutLocation(t *testing.T) {
	p := &project.Project{Base: &project.BaseInfo{Name: "reef-ui"}, Tokens: &tokens.Set{}}
	tok := &tokens.Token{Name: "surface", File: "extends/reef-ui/design-system/a.tokens.json", Line: 3, Layer: tokens.LayerBase, Overridden: true}
	assert.Equal(t, "app side: surface is overridden by the app", appPart(p, []*tokens.Token{tok}))
}
