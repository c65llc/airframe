// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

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
)

// compositesDir is the fixture of typography, border and strokeStyle
// tokens, emitted to every format.
var compositesDir = filepath.Join("..", "..", "testdata", "composites")

// TestCompositesGolden: every format's output of the composites fixture
// equals the committed golden; -update rewrites them. Swift, Kotlin and
// XAML leave the borders out, each with an emit-type-unsupported warning,
// and XAML clamps the bouncy curve and writes its spring's fallback, a
// warning for each, on the curve and on the transition that uses it.
func TestCompositesGolden(t *testing.T) {
	out, ds := Build(loadFS(t, os.DirFS(compositesDir)), nil)
	var warned []string
	for _, d := range ds {
		require.Equal(t, "emit-type-unsupported", d.Rule, d.Message)
		assert.Equal(t, diag.Warn, d.Severity)
		warned = append(warned, d.Message[:strings.Index(d.Message, ":")]+" "+d.Path)
	}
	slices.Sort(warned)
	assert.Equal(t, []string{
		"platform android border.focus", "platform android border.subtle",
		"platform apple border.focus", "platform apple border.subtle",
		"platform windows border.focus", "platform windows border.subtle",
		"platform windows motion.ease.bouncy", "platform windows motion.ease.bouncy",
		"platform windows transition.pop", "platform windows transition.pop",
	}, warned)
	if *update {
		require.NoError(t, os.RemoveAll(filepath.Join(compositesDir, "design-system", "generated")))
		for path, b := range out {
			full := filepath.Join(compositesDir, filepath.FromSlash(path))
			require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
			require.NoError(t, os.WriteFile(full, b, 0o644))
		}
	}
	golden := map[string][]byte{}
	gen := filepath.Join(compositesDir, "design-system", "generated")
	require.NoError(t, filepath.WalkDir(gen, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(compositesDir, path)
		if err != nil {
			return err
		}
		golden[filepath.ToSlash(rel)], err = os.ReadFile(path)
		return err
	}))
	require.Equal(t, slices.Sorted(maps.Keys(golden)), slices.Sorted(maps.Keys(out)), "run go test ./internal/emit -update")
	for path, b := range out {
		assert.Equal(t, string(golden[path]), string(b), path)
	}
}

// TestCompositeCSSPartCollision: a part property that another token's
// property already is fails the CSS build.
func TestCompositeCSSPartCollision(t *testing.T) {
	fsys := memFS(t, compositesDir)
	fsys["design-system/tokens/clash.tokens.json"] = `{ "text": { "body": { "font": { "size": { "$type": "dimension",
  "$value": { "value": 3, "unit": "px" }, "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } } } } } }`
	_, err := CSS(loadFS(t, fsys), loadFS(t, fsys).Config.Platforms[0])
	assert.ErrorContains(t, err, "--text-body-font-size is both token text-body-font-size and typography token text-body's fontSize")
}

// TestCompositeEmitListSilencesUnsupported: a border (or a sprung curve)
// whose emit list leaves the native formats out is not sent to them, so
// nothing warns.
func TestCompositeEmitListSilencesUnsupported(t *testing.T) {
	fsys := memFS(t, compositesDir)
	for _, f := range []string{"design-system/tokens/semantic.tokens.json"} {
		fsys[f] = strings.ReplaceAll(fsys[f], `"tier": "semantic"`, `"tier": "semantic", "emit": ["css", "json"]`)
	}
	prim := "design-system/tokens/primitive.tokens.json"
	fsys[prim] = strings.Replace(fsys[prim], `"spring": {`, `"emit": ["css", "json"], "spring": {`, 1)
	_, ds := Build(loadFS(t, fsys), nil)
	assert.Empty(t, ds)
}

// TestCompositeReferenceNames: CSS names each part property for its
// token, and the XAML part keys are told apart by part.
func TestCompositeReferenceNames(t *testing.T) {
	p := loadFS(t, os.DirFS(compositesDir))
	css, err := ReferenceVariants(p, p.Config.Platforms[0], "css")
	require.NoError(t, err)
	assert.Equal(t, Variant{"text-body", "fontSize"}, css["--text-body-font-size"])
	assert.Equal(t, Variant{"border-subtle", "color"}, css["--border-subtle-color"])
	assert.Equal(t, Variant{"border-subtle", ""}, css["--border-subtle"])
	var windows int
	for i, pl := range p.Config.Platforms {
		if pl.Name == "windows" {
			windows = i
		}
	}
	xaml, err := ReferenceVariants(p, p.Config.Platforms[windows], "xaml")
	require.NoError(t, err)
	assert.Equal(t, Variant{"text-title", "fontSize"}, xaml["DesignTextTitleFontSize"])
	assert.Equal(t, Variant{"text-title", "characterSpacing"}, xaml["DesignTextTitleCharacterSpacing"])
	assert.Equal(t, Variant{"transition-sheet-enter", "beginTime:density=compact"}, xaml["DesignTransitionSheetEnterBeginTimeCompact"])
	assert.Equal(t, Variant{"transition-sheet-enter", "duration"}, css["--transition-sheet-enter-duration"])
	for i, pl := range p.Config.Platforms {
		if pl.Name == "apple" {
			swift, err := ReferenceVariants(p, p.Config.Platforms[i], "swift")
			require.NoError(t, err)
			assert.Equal(t, Variant{"", "symbol:MotionTransition"}, swift["MotionTransition"])
			assert.Equal(t, Variant{"transition-sheet-enter", ""}, swift["transitionSheetEnter"])
		}
	}
}

// TestTransitionCSSValue: a resolved transition reads as the transition
// shorthand's times and curve, duration first, as show and diff print it.
func TestTransitionCSSValue(t *testing.T) {
	p := loadFS(t, os.DirFS(compositesDir))
	v, err := p.Tokens.Resolve("transition-dialog-enter", config.Context{"density": "compact"})
	require.NoError(t, err)
	assert.Equal(t, "150ms cubic-bezier(0.2, 0, 0, 1) 0ms", CSSValue(v))
}
