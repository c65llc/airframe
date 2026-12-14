// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package project

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/tokens"
)

func TestUnsupportedBase(t *testing.T) {
	assert.IsType(t, Unsupported{}, DefaultBase)
	fsys, info, ds := DefaultBase.Base(&config.Extends{Name: "reef", Repo: "https://x", Commit: "c", Line: 4}, "")
	assert.Nil(t, fsys)
	assert.Equal(t, BaseInfo{}, info)
	require.Len(t, ds, 1)
	assert.Equal(t, diag.Diagnostic{
		Rule: "extends-unsupported", Severity: diag.Error, File: config.File, Path: "extends", Line: 4,
		Message: "extends needs git, which this build of Airframe does not have; run the airframe CLI",
		Docs:    diag.DocsURL("extends-unsupported"),
	}, ds[0])
}

const (
	appearance = "modes:\n  appearance: {values: [light, dark], base: light, binding: runtime, web: {light: \":root\", dark: [\":root[data-theme='dark']\"]}}\n"
	extendsCfg = "extends:\n  name: reef-ui\n  repo: https://github.com/dalbrecht/reef-ui.git\n  commit: 254d15f0123456789abcdef0123456789abcdef0\n"
	baseInv    = "- {id: ink-on-surface, kind: contrast, fg: ink, bg: surface, min: 4.5, forEach: [appearance]}\n"
)

// reefUI is a base modelled on reef-ui: two primitives, two semantic
// tokens (surface overridable, ink locked), one contrast invariant, a
// retired treatment and a shared component the app inherits.
func reefUI() MemFS {
	return MemFS{
		"airframe.yaml": "version: 1\n" + appearance,
		"design-system/tokens/primitive.tokens.json": `{
  "gray-900": { "$type": "color", "$value": { "colorSpace": "oklch", "components": [0.2, 0, 0] },
    "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } },
  "gray-50": { "$type": "color", "$value": { "colorSpace": "oklch", "components": [0.98, 0, 0] },
    "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } }
}`,
		"design-system/tokens/semantic.tokens.json": `{
  "ink": { "$type": "color", "$value": "{gray-900}",
    "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } },
  "surface": { "$type": "color", "$value": "{gray-50}",
    "$extensions": { "com.c65llc.airframe": { "tier": "semantic", "overridable": true } } }
}`,
		"design-system/invariants.yaml":        baseInv,
		"design-system/retired.yaml":           "- id: flush-left-bar\n  spellings:\n    css: [\"inset 3px 0 0\"]\n  marker: audited-bar\n",
		"design-system/components/button.yaml": "id: button\nnoun: Button\nruling: \"@ruling:button\"\nshared: true\nowners: [src/**]\nimplementations: {web: src/Button.tsx}\n",
	}
}

// appOf is an app extending reef-ui whose airframe.yaml adds extra after
// the extends block, with one token of its own and one invariant.
func appOf(extra string) MemFS {
	return MemFS{
		"airframe.yaml": "version: 1\n" + appearance + extendsCfg + extra,
		"design-system/app.tokens.json": `{
  "brand": { "$type": "color", "$value": "{gray-900}",
    "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } }
}`,
		"design-system/invariants.yaml": "- {id: brand-on-surface, kind: contrast, fg: brand, bg: surface, min: 3, forEach: [appearance]}\n",
	}
}

// memSource serves one fixed base FS, and reports Local as given.
type memSource struct {
	fsys  fs.FS
	local string
}

func (m memSource) Base(e *config.Extends, _ string) (fs.FS, BaseInfo, []diag.Diagnostic) {
	return m.fsys, BaseInfo{Name: e.Name, Repo: e.Repo, Commit: e.Commit, Local: m.local}, nil
}

func loadWith(t *testing.T, app, base MemFS) (*Project, []diag.Diagnostic) {
	t.Helper()
	p, ds, err := LoadWith(app, memSource{fsys: base}, "")
	require.NoError(t, err)
	return p, ds
}

func rules(ds []diag.Diagnostic) []string {
	var out []string
	for _, d := range ds {
		out = append(out, d.Rule)
	}
	return out
}

func only(t *testing.T, ds []diag.Diagnostic, rule string) diag.Diagnostic {
	t.Helper()
	var hits []diag.Diagnostic
	for _, d := range ds {
		if d.Rule == rule {
			hits = append(hits, d)
		}
	}
	require.Len(t, hits, 1, "%s in %v", rule, ds)
	return hits[0]
}

func TestLoadMergesBase(t *testing.T) {
	p, ds := loadWith(t, appOf(""), reefUI())
	require.Empty(t, ds)
	require.NotNil(t, p)
	require.NotNil(t, p.Base)
	assert.Equal(t, "reef-ui", p.Base.Name)
	assert.Equal(t, "https://github.com/dalbrecht/reef-ui.git", p.Base.Repo)
	assert.Equal(t, "254d15f0123456789abcdef0123456789abcdef0", p.Base.Commit)
	require.NotNil(t, p.Base.Config)
	for _, name := range []string{"gray-900", "gray-50", "ink", "surface"} {
		require.Contains(t, p.Tokens.Tokens, name)
		assert.Equal(t, tokens.LayerBase, p.Tokens.Tokens[name].Layer, name)
	}
	assert.Equal(t, "", p.Tokens.Tokens["brand"].Layer)
	assert.Equal(t, []string{
		"design-system/app.tokens.json",
		"extends/reef-ui/design-system/tokens/primitive.tokens.json",
		"extends/reef-ui/design-system/tokens/semantic.tokens.json",
	}, p.TokenFiles)
	assert.Contains(t, p.Sources, "extends/reef-ui/design-system/tokens/semantic.tokens.json")
	assert.Contains(t, p.Sources, "extends/reef-ui/design-system/invariants.yaml")
	assert.Contains(t, p.Sources, "extends/reef-ui/design-system/retired.yaml")
	assert.Contains(t, p.Sources, "extends/reef-ui/airframe.yaml")
	require.Contains(t, p.Components, "button")
	b := p.Components["button"]
	assert.True(t, b.Base)
	assert.True(t, b.Shared)
	assert.Equal(t, "extends/reef-ui/design-system/components/button.yaml", b.File)
	assert.Empty(t, b.Owners, "a base's owners name its own files")
	assert.Empty(t, b.Implementations)
	assert.Contains(t, p.Sources, "extends/reef-ui/design-system/components/button.yaml")
	assert.Empty(t, p.ComponentFiles)
	require.Len(t, p.Invariants, 2)
	assert.Equal(t, "ink-on-surface", p.Invariants[0].ID)
	assert.Equal(t, "extends/reef-ui/design-system/invariants.yaml", p.Invariants[0].File)
	assert.Equal(t, "brand-on-surface", p.Invariants[1].ID)
	assert.Equal(t, "design-system/invariants.yaml", p.Invariants[1].File)
	require.Len(t, p.Retired, 1)
	assert.Equal(t, "extends/reef-ui/design-system/retired.yaml", p.Retired[0].File)
	assert.True(t, p.IsBase("extends/reef-ui/design-system/tokens/semantic.tokens.json"))
	assert.False(t, p.IsBase("design-system/app.tokens.json"))
	assert.False(t, p.IsBase("extends/other/x.tokens.json"))
}

func TestLoadWithoutExtendsHasNoBase(t *testing.T) {
	p, ds, err := LoadWith(MemFS{"airframe.yaml": cfg, "design-system/c.tokens.json": tokA}, memSource{}, "")
	require.NoError(t, err)
	require.Empty(t, ds)
	assert.Nil(t, p.Base)
	assert.False(t, p.IsBase("extends/reef-ui/a.tokens.json"))
	assert.False(t, p.IsBase("design-system/c.tokens.json"))
}

func TestInvariantFileWithoutBase(t *testing.T) {
	p, _, err := Load(MemFS{"airframe.yaml": cfg, "design-system/c.tokens.json": tokA, "design-system/invariants.yaml": invs})
	require.NoError(t, err)
	require.NotEmpty(t, p.Invariants)
	for _, inv := range p.Invariants {
		assert.Equal(t, "design-system/invariants.yaml", inv.File)
	}
}

func TestModeMismatch(t *testing.T) {
	for name, modes := range map[string]string{
		"values": "modes:\n  appearance: {values: [light, dim], binding: runtime, web: {light: \":root\", dim: [\":root[data-theme='dim']\"]}}\n",
		"base":   "modes:\n  appearance: {values: [light, dark], base: dark, binding: runtime, web: {light: \":root[data-theme='light']\", dark: [\":root\"]}}\n",
	} {
		t.Run(name, func(t *testing.T) {
			app := appOf("")
			app["airframe.yaml"] = "version: 1\n" + modes + extendsCfg
			p, ds := loadWith(t, app, reefUI())
			assert.Nil(t, p)
			d := only(t, ds, "extends-mode-mismatch")
			assert.Equal(t, diag.Error, d.Severity)
			assert.Equal(t, config.File, d.File)
			assert.Contains(t, d.Message, "appearance")
		})
	}
	t.Run("absent axis is the base's", func(t *testing.T) {
		app := appOf("")
		app["airframe.yaml"] = "version: 1\n" + extendsCfg
		p, ds := loadWith(t, app, reefUI())
		require.Empty(t, ds)
		require.Len(t, p.Config.Axes, 1)
		assert.Equal(t, p.Base.Config.Axes[0], p.Config.Axes[0], "the base's axis, web spellings included")
	})
	t.Run("web spelled the app's way", func(t *testing.T) {
		app := appOf("")
		app["airframe.yaml"] = "version: 1\nmodes:\n  appearance: {values: [light, dark], base: light, binding: runtime, web: {attr: data-theme}}\n" + extendsCfg
		p, ds := loadWith(t, app, reefUI())
		require.Empty(t, ds)
		assert.Equal(t, "data-theme", p.Config.Axes[0].Web.Attr)
	})
	t.Run("deferred base axis must be declared", func(t *testing.T) {
		base := reefUI()
		base["airframe.yaml"] = "version: 1\n" + appearance + "  accent: {values: from accents.yaml, binding: runtime}\n"
		_, ds := loadWith(t, appOf(""), base)
		assert.Contains(t, only(t, ds, "extends-mode-mismatch").Message, `"accent", which takes its values from accents.yaml`)
	})
	t.Run("extra axis", func(t *testing.T) {
		app := appOf("")
		app["airframe.yaml"] = "version: 1\n" + appearance +
			"  density: {values: [compact, standard], base: standard, binding: runtime, web: {attr: data-density}}\n" + extendsCfg
		p, ds := loadWith(t, app, reefUI())
		require.Empty(t, ds)
		assert.NotNil(t, p)
	})
}

func TestTierMismatch(t *testing.T) {
	base := reefUI()
	base["airframe.yaml"] = "version: 1\n" + appearance +
		"tiers:\n  primitive: {readableBy: [semantic]}\n  semantic: {readableBy: [consumers]}\n"
	p, ds := loadWith(t, appOf(""), base)
	assert.Nil(t, p)
	d := only(t, ds, "extends-tier-mismatch")
	assert.Equal(t, config.File, d.File)
	assert.Contains(t, d.Message, "semantic")
}

func TestBaseChain(t *testing.T) {
	base := reefUI()
	base["airframe.yaml"] = "version: 1\n" + appearance +
		"extends:\n  name: abyss\n  repo: https://example.com/abyss.git\n  commit: 0123456789abcdef0123456789abcdef01234567\n"
	p, ds := loadWith(t, appOf(""), base)
	assert.Nil(t, p)
	d := only(t, ds, "extends-invalid")
	assert.Contains(t, d.Message, "abyss")
}

func TestBaseConfigMissing(t *testing.T) {
	base := reefUI()
	delete(base, "airframe.yaml")
	p, ds := loadWith(t, appOf(""), base)
	assert.Nil(t, p)
	assert.Contains(t, only(t, ds, "extends-invalid").Message, "airframe.yaml")
}

func TestBaseConfigInvalidNamesFile(t *testing.T) {
	base := reefUI()
	base["airframe.yaml"] = "version: [\n"
	p, ds := loadWith(t, appOf(""), base)
	assert.Nil(t, p)
	assert.Contains(t, only(t, ds, "extends-invalid").Message, "extends/reef-ui/airframe.yaml")
}

func TestBaseTokenFileBroken(t *testing.T) {
	base := reefUI()
	base["design-system/tokens/semantic.tokens.json"] = `{"ink": {,}}`
	p, ds := loadWith(t, appOf(""), base)
	assert.Nil(t, p)
	require.NotEmpty(t, ds)
	assert.Equal(t, []string{"extends-invalid"}, slices.Compact(rules(ds)))
	d := ds[0]
	assert.Equal(t, diag.Error, d.Severity)
	assert.Equal(t, config.File, d.File)
	assert.Contains(t, d.Message, "extends/reef-ui/design-system/tokens/semantic.tokens.json")
	assert.Contains(t, d.Message, "json-syntax")
}

func TestBaseInvariantsBroken(t *testing.T) {
	base := reefUI()
	base["design-system/invariants.yaml"] = "- {id: x, kind: nope}\n"
	p, ds := loadWith(t, appOf(""), base)
	assert.Nil(t, p)
	assert.Contains(t, only(t, ds, "extends-invalid").Message, "extends/reef-ui/design-system/invariants.yaml")
}

func TestInvariantIDCollision(t *testing.T) {
	app := appOf("")
	app["design-system/invariants.yaml"] = "- {id: brand-on-surface, kind: contrast, fg: brand, bg: surface, min: 3}\n" + baseInv
	p, ds := loadWith(t, app, reefUI())
	require.NotNil(t, p)
	d := only(t, ds, "schema-invalid")
	assert.Equal(t, "design-system/invariants.yaml", d.File)
	assert.Equal(t, 2, d.Line)
	assert.Contains(t, d.Message, "ink-on-surface")
	assert.Contains(t, d.Message, "extends/reef-ui/design-system/invariants.yaml")
	require.Len(t, p.Invariants, 2, "the app's duplicate is dropped")
	assert.Equal(t, "extends/reef-ui/design-system/invariants.yaml", p.Invariants[0].File)
}

func TestOverrideChecks(t *testing.T) {
	overrides := "  overrides:\n" +
		"    - token: nope\n      reason: gone\n" + // line 9
		"    - token: ink\n      reason: darker\n" + // line 11
		"    - token: surface\n      reason: \"\"\n" // line 13
	p, ds := loadWith(t, appOf(overrides), reefUI())
	require.NotNil(t, p)
	want := map[string]int{"override-unknown": 9, "override-not-allowed": 11, "override-unused": 13, "override-without-reason": 13}
	for rule, line := range want {
		d := only(t, ds, rule)
		assert.Equal(t, config.File, d.File, rule)
		assert.Equal(t, line, d.Line, rule)
		assert.Equal(t, "extends.overrides", d.Path, rule)
		assert.Equal(t, diag.DocsURL(rule), d.Docs, rule)
	}
	assert.Equal(t, diag.Warn, only(t, ds, "override-unused").Severity)
	assert.Equal(t, diag.Error, only(t, ds, "override-unknown").Severity)
	assert.ElementsMatch(t, slices.Collect(maps.Keys(want)), rules(ds))
}

func TestOverrideUsed(t *testing.T) {
	app := appOf("  overrides:\n    - token: surface\n      reason: warmer page\n")
	app["design-system/surface.tokens.json"] = `{"surface": {"$value": "{gray-900}"}}`
	p, ds := loadWith(t, app, reefUI())
	require.Empty(t, ds)
	assert.True(t, p.Tokens.Tokens["surface"].Overridden)
}

func TestOverrideCollisionsReachLoad(t *testing.T) {
	app := appOf("")
	app["design-system/clash.tokens.json"] = `{"ink": {"$value": "{gray-50}"}, "surface": {"$value": "{gray-900}"}}`
	p, ds := loadWith(t, app, reefUI())
	require.NotNil(t, p)
	assert.ElementsMatch(t, []string{"token-base-collision", "override-undeclared"}, rules(ds))
}

func TestOverridableInExtendingApp(t *testing.T) {
	app := appOf("")
	app["design-system/app.tokens.json"] = `{
  "brand": { "$type": "color", "$value": "{gray-900}",
    "$extensions": { "com.c65llc.airframe": { "tier": "semantic", "overridable": true } } }
}`
	p, ds := loadWith(t, app, reefUI())
	require.NotNil(t, p)
	d := only(t, ds, "schema-invalid")
	assert.Equal(t, "design-system/app.tokens.json", d.File)
	assert.Equal(t, 2, d.Line)
	assert.Contains(t, d.Message, "brand")
	assert.Contains(t, d.Message, "overridable")

	// Without extends, overridable is accepted and does nothing.
	plain := MemFS{"airframe.yaml": "version: 1\n" + appearance, "design-system/app.tokens.json": app["design-system/app.tokens.json"]}
	_, ds, err := Load(plain)
	require.NoError(t, err)
	assert.NotContains(t, rules(ds), "schema-invalid")
}

func TestThinAppLoads(t *testing.T) {
	app := MemFS{"airframe.yaml": "version: 1\n" + appearance + extendsCfg}
	p, ds := loadWith(t, app, reefUI())
	require.Empty(t, ds)
	require.NotNil(t, p)
	assert.Contains(t, p.Tokens.Tokens, "ink")
	assert.Len(t, p.TokenFiles, 2)
}

func TestNoTokensInEitherLayer(t *testing.T) {
	base := MemFS{"airframe.yaml": "version: 1\n" + appearance}
	app := MemFS{"airframe.yaml": "version: 1\n" + appearance + extendsCfg}
	p, ds := loadWith(t, app, base)
	assert.Nil(t, p)
	assert.Equal(t, []string{"no-tokens"}, rules(ds))
}

func TestLocalOverrideIsApp(t *testing.T) {
	dir := t.TempDir() // on macOS under /var, a symlink to /private/var
	for name, body := range appOf("") {
		require.NoError(t, os.MkdirAll(filepath.Join(dir, filepath.Dir(name)), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644))
	}
	real, err := filepath.EvalSymlinks(dir)
	require.NoError(t, err)
	p, ds, err := LoadWith(os.DirFS(dir), memSource{fsys: os.DirFS(real), local: real}, dir)
	require.NoError(t, err)
	assert.Nil(t, p)
	d := only(t, ds, "extends-invalid")
	assert.Contains(t, d.Message, "points at this project")
	assert.Equal(t, config.File, d.File)
	assert.Equal(t, "extends", d.Path)
}

func TestWasmRefuses(t *testing.T) {
	p, ds, err := Load(appOf(""))
	require.NoError(t, err)
	assert.Nil(t, p)
	assert.Equal(t, []string{"extends-unsupported"}, rules(ds))
}

// warnSource returns a base with a warning, as AIRFRAME_EXTENDS_DIR does.
type warnSource struct{ memSource }

func (w warnSource) Base(e *config.Extends, d string) (fs.FS, BaseInfo, []diag.Diagnostic) {
	fsys, info, _ := w.memSource.Base(e, d)
	return fsys, info, []diag.Diagnostic{{Rule: "extends-local", Severity: diag.Warn, File: config.File}}
}

func TestSourceWarningKept(t *testing.T) {
	p, ds, err := LoadWith(appOf(""), warnSource{memSource{fsys: reefUI()}}, "")
	require.NoError(t, err)
	require.NotNil(t, p)
	assert.Equal(t, []string{"extends-local"}, rules(ds))
}

// closingFS records whether Load closed it.
type closingFS struct {
	MemFS
	closed *bool
}

func (c closingFS) Close() error { *c.closed = true; return nil }

func TestBaseClosed(t *testing.T) {
	for name, base := range map[string]MemFS{"ok": reefUI(), "broken": {"airframe.yaml": "version: [\n"}} {
		t.Run(name, func(t *testing.T) {
			closed := false
			_, _, err := LoadWith(appOf(""), memSource{fsys: closingFS{base, &closed}}, "")
			require.NoError(t, err)
			assert.True(t, closed)
		})
	}
}

// namelessSource serves a base but echoes no name, as a careless source
// might: IsBase must still know the base's files.
type namelessSource struct{ fsys fs.FS }

func (n namelessSource) Base(e *config.Extends, _ string) (fs.FS, BaseInfo, []diag.Diagnostic) {
	return n.fsys, BaseInfo{Repo: e.Repo, Commit: e.Commit}, nil
}

func TestBaseNameIsTheApps(t *testing.T) {
	p, ds, err := LoadWith(appOf(""), namelessSource{reefUI()}, "")
	require.NoError(t, err)
	require.Empty(t, ds)
	require.NotNil(t, p)
	assert.Equal(t, "reef-ui", p.Base.Name)
	assert.True(t, p.IsBase("extends/reef-ui/design-system/tokens/semantic.tokens.json"))
}

// Only an error in a base token file stops the load; a warning there is
// not relayed as extends-invalid.
func TestBaseTokenProblemsErrorsOnly(t *testing.T) {
	p := &Project{Config: &config.Config{Extends: &config.Extends{Name: "reef-ui", Line: 3}}, Base: &BaseInfo{Name: "reef-ui"}}
	at := "extends/reef-ui/design-system/a.tokens.json"
	assert.Empty(t, p.baseTokenProblems([]diag.Diagnostic{{Rule: "some-warning", Severity: diag.Warn, File: at}}))
	bad := p.baseTokenProblems([]diag.Diagnostic{
		{Rule: "some-warning", Severity: diag.Warn, File: at},
		{Rule: "json-syntax", Severity: diag.Error, File: at, Line: 2, Message: "bad"},
		{Rule: "json-syntax", Severity: diag.Error, File: "design-system/app.tokens.json", Line: 2, Message: "app's own"},
	})
	require.Len(t, bad, 1)
	assert.Equal(t, "extends-invalid", bad[0].Rule)
	assert.Contains(t, bad[0].Message, at+":2: bad (json-syntax)")
}

// inSubfolder is base's files under dir/ in a repo whose root holds a
// project of its own (the repo's website tokens, say), which must not be
// read.
func inSubfolder(dir string, base MemFS) MemFS {
	repo := MemFS{
		"airframe.yaml": "version: 1\ncontent: tokens\n",
		"tokens/site.tokens.json": `{"site-ink": {"$type": "color", "$value": {"colorSpace": "oklch", "components": [0.2, 0, 0]},
  "$extensions": {"com.c65llc.airframe": {"tier": "semantic"}}}}`,
	}
	for name, body := range base {
		repo[dir+"/"+name] = body
	}
	return repo
}

const subfolderCfg = "  path: app-design\n"

// TestBaseInSubfolder: with extends.path the base is the project in that
// directory of the repo, and its content directory, invariants and
// retired treatments resolve there. Its files keep their paths relative
// to the subfolder under extends/<name>/, and the repo's root project is
// not read.
func TestBaseInSubfolder(t *testing.T) {
	p, ds := loadWith(t, appOf(subfolderCfg), inSubfolder("app-design", reefUI()))
	require.Empty(t, ds)
	require.NotNil(t, p)
	assert.Equal(t, "app-design", p.Base.Path)
	assert.Equal(t, tokens.LayerBase, p.Tokens.Tokens["ink"].Layer)
	assert.NotContains(t, p.Tokens.Tokens, "site-ink", "the repo's root project is not the base")
	assert.Contains(t, p.Sources, "extends/reef-ui/airframe.yaml")
	assert.Contains(t, p.Sources, "extends/reef-ui/design-system/tokens/semantic.tokens.json")
	require.Len(t, p.Invariants, 2)
	assert.Equal(t, "extends/reef-ui/design-system/invariants.yaml", p.Invariants[0].File)
	require.Len(t, p.Retired, 1)

	// Nested deeper, too.
	p, ds = loadWith(t, appOf("  path: packages/app-design\n"), inSubfolder("packages/app-design", reefUI()))
	require.Empty(t, ds)
	require.NotNil(t, p)
	assert.Contains(t, p.Tokens.Tokens, "ink")
}

// TestBaseSubfolderMissing: a path the repo does not have, or one with no
// airframe.yaml, is extends-invalid naming the path, the repo and the
// commit.
func TestBaseSubfolderMissing(t *testing.T) {
	p, ds := loadWith(t, appOf("  path: app-desing\n"), inSubfolder("app-design", reefUI()))
	assert.Nil(t, p)
	d := only(t, ds, "extends-invalid")
	assert.Equal(t, `base "reef-ui" (path app-desing): no directory app-desing in https://github.com/dalbrecht/reef-ui.git at commit 254d15f0123456789abcdef0123456789abcdef0`, d.Message)
	assert.Equal(t, "extends", d.Path)

	// A file is not a directory.
	p, ds = loadWith(t, appOf("  path: airframe.yaml\n"), inSubfolder("app-design", reefUI()))
	assert.Nil(t, p)
	assert.Contains(t, only(t, ds, "extends-invalid").Message, "no directory airframe.yaml in")

	base := reefUI()
	delete(base, "airframe.yaml")
	p, ds = loadWith(t, appOf(subfolderCfg), inSubfolder("app-design", base))
	assert.Nil(t, p)
	assert.Contains(t, only(t, ds, "extends-invalid").Message, "no airframe.yaml in app-design/ of https://github.com/dalbrecht/reef-ui.git at commit")
}

// TestBaseSubfolderLocal: from a working tree, a base in a subfolder is
// that directory of the tree, and a path that leads back to the app is
// refused as the app extending itself.
func TestBaseSubfolderLocal(t *testing.T) {
	repo := t.TempDir()
	app := filepath.Join(repo, "app-design")
	for name, body := range appOf(subfolderCfg) {
		require.NoError(t, os.MkdirAll(filepath.Join(app, filepath.Dir(name)), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(app, name), []byte(body), 0o644))
	}
	p, ds, err := LoadWith(os.DirFS(app), memSource{fsys: os.DirFS(repo), local: repo}, app)
	require.NoError(t, err)
	assert.Nil(t, p)
	d := only(t, ds, "extends-invalid")
	assert.Contains(t, d.Message, "points at this project")
	assert.Contains(t, d.Message, app)

	_, ds, err = LoadWith(appOf("  path: nope\n"), memSource{fsys: MemFS{"airframe.yaml": "version: 1\n"}, local: "/src/repo"}, "")
	require.NoError(t, err)
	assert.Contains(t, only(t, ds, "extends-invalid").Message, "no directory nope in the working tree at /src/repo (AIRFRAME_EXTENDS_DIR)")
}

// TestBaseSubfolderMismatchNamesPath: a finding about the base names its
// path, so a repo with two projects says which one disagrees.
func TestBaseSubfolderMismatchNamesPath(t *testing.T) {
	app := appOf("")
	app["airframe.yaml"] = "version: 1\nmodes:\n  appearance: {values: [light, dim], base: light, binding: runtime, web: {attr: data-theme}}\n" + extendsCfg + subfolderCfg
	p, ds := loadWith(t, app, inSubfolder("app-design", reefUI()))
	assert.Nil(t, p)
	assert.Contains(t, only(t, ds, "extends-mode-mismatch").Message, `base "reef-ui" (path app-design): `)
}

func TestDeclarationsNameAnInheritedAxis(t *testing.T) {
	plat := "platforms:\n  web:\n    emit: [css]\n    out: {css: out/tokens.css}\n    options:\n      declarations:\n        base: {color-scheme: light}\n        appearance:dark: {color-scheme: dark}\n"
	app := appOf("")
	app["airframe.yaml"] = "version: 1\n" + extendsCfg + plat
	p, ds := loadWith(t, app, reefUI())
	require.Empty(t, ds)
	key, err := p.Config.ParseModeKey("appearance:dark")
	require.NoError(t, err)
	assert.Equal(t, []config.Declaration{{Property: "color-scheme", Value: "dark"}}, p.Config.Platforms[0].CSSDeclarations[key])
	assert.Equal(t, []config.Declaration{{Property: "color-scheme", Value: "light"}}, p.Config.Platforms[0].CSSDeclarations[""])

	t.Run("an axis neither declares is still refused", func(t *testing.T) {
		app := appOf("")
		app["airframe.yaml"] = "version: 1\n" + extendsCfg + strings.Replace(plat, "appearance:dark", "density:compact", 1)
		p, ds := loadWith(t, app, reefUI())
		assert.Nil(t, p)
		d := only(t, ds, "schema-invalid")
		assert.Equal(t, `platform web: declarations key "density:compact" is not base or a mode key: unknown axis "density"`, d.Message)
		assert.Equal(t, "platforms.web.options.declarations.density:compact", d.Path)
		assert.Equal(t, 13, d.Line)
	})
}
