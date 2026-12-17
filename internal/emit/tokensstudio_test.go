// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/project"
)

// tsGoldenDir holds the tokens-studio goldens, one folder per case.
var tsGoldenDir = filepath.Join("testdata", "tokens-studio")

// appDesignDir is the suite's shared app chrome, the issue's golden
// project.
var appDesignDir = filepath.Join("..", "..", "app-design")

// withPlatform is fsys with platform line added under platforms:.
func withPlatform(t *testing.T, fsys project.MemFS, platform string) project.MemFS {
	t.Helper()
	cfg := fsys["airframe.yaml"]
	require.Contains(t, cfg, "platforms:\n")
	fsys["airframe.yaml"] = strings.Replace(cfg, "platforms:\n", "platforms:\n  "+platform+"\n", 1)
	return fsys
}

// buildTS builds only platform name of fsys and returns its outputs and
// diagnostics.
func buildTS(t *testing.T, fsys project.MemFS, name string) (map[string][]byte, []diag.Diagnostic) {
	t.Helper()
	return Build(loadFS(t, fsys), []string{name})
}

// TestTokensStudioGolden: app-design in both profiles and single-file
// mode, and the composites fixture in both profiles, equal the committed
// goldens; -update rewrites them.
func TestTokensStudioGolden(t *testing.T) {
	cases := []struct {
		name, dir, platform string
		warnings            []string
	}{
		{"app-design", appDesignDir, "studio: {emit: [tokens-studio], out: ts/}", nil},
		{"app-design-penpot", appDesignDir, "studio: {emit: [tokens-studio], out: ts/, options: {profile: penpot}}", nil},
		{"app-design-single", appDesignDir, "studio: {emit: [tokens-studio], out: ts/tokens.json, options: {singleFile: true}}", nil},
		{"composites", compositesDir, "studio: {emit: [tokens-studio], out: ts/}", []string{
			"motion.duration.medium", "motion.duration.none", "motion.duration.short", "motion.ease.bouncy", "motion.ease.standard",
			"stroke.dashed", "stroke.solid", "transition.dialog-enter", "transition.pop", "transition.sheet-enter",
		}},
		{"composites-penpot", compositesDir, "studio: {emit: [tokens-studio], out: ts/, options: {profile: penpot}}",
			[]string{
				"border.focus", "border.subtle",
				"motion.duration.medium", "motion.duration.none", "motion.duration.short", "motion.ease.bouncy", "motion.ease.standard",
				"stroke.dashed", "stroke.solid", "transition.dialog-enter", "transition.pop", "transition.sheet-enter",
			}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			out, ds := buildTS(t, withPlatform(t, memFS(t, c.dir), c.platform), "studio")
			var warned []string
			for _, d := range ds {
				require.Equal(t, "emit-type-unsupported", d.Rule, d.Message)
				warned = append(warned, d.Path)
			}
			slices.Sort(warned)
			assert.Equal(t, c.warnings, warned)
			dir := filepath.Join(tsGoldenDir, c.name)
			if *update {
				require.NoError(t, os.RemoveAll(dir))
				for p, b := range out {
					full := filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(p, "ts/")))
					require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
					require.NoError(t, os.WriteFile(full, b, 0o644))
				}
			}
			golden := map[string][]byte{}
			require.NoError(t, filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return err
				}
				rel, err := filepath.Rel(dir, p)
				if err != nil {
					return err
				}
				golden["ts/"+filepath.ToSlash(rel)], err = os.ReadFile(p)
				return err
			}))
			require.Equal(t, slices.Sorted(maps.Keys(golden)), slices.Sorted(maps.Keys(out)), "run go test ./internal/emit -update")
			for p, b := range out {
				assert.Equal(t, string(golden[p]), string(b), p)
			}
		})
	}
}

// tsFixture is a small project exercising the mapping: references, a
// widget, a derived colour, a combined key, a retired token and a token
// another platform filter leaves out.
func tsFixture(platform string) project.MemFS {
	return project.MemFS{
		"airframe.yaml": `version: 1
content: ds
modes:
  appearance: {values: [light, dark], base: light, binding: runtime}
  density: {values: [standard, touch], base: standard, binding: runtime}
platforms:
  ` + platform + "\n",
		"ds/tokens/primitive.tokens.json": `{
  "blue": { "$type": "color",
    "500": { "$value": { "colorSpace": "srgb", "components": [0, 0.4, 0.8] }, "$extensions": { "com.c65llc.airframe": { "tier": "primitive", "modes": { "appearance:dark": { "colorSpace": "srgb", "components": [0.2, 0.6, 1] } } } } },
    "old": { "$value": { "colorSpace": "srgb", "components": [0, 0, 1] }, "$extensions": { "com.c65llc.airframe": { "tier": "primitive", "retired": true } } }
  },
  "space": { "$type": "dimension",
    "base": { "$value": { "value": 0.5, "unit": "rem" }, "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } },
    "hidden": { "$value": { "value": 3, "unit": "px" }, "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } },
    "pinned": { "$value": { "value": 8, "unit": "px" }, "$extensions": { "com.c65llc.airframe": { "tier": "primitive", "modes": { "appearance:light": { "value": 12, "unit": "px" } } } } }
  },
  "ratio": { "$type": "number", "$value": 1.5, "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } }
}`,
		"ds/tokens/semantic.tokens.json": `{
  "accent": { "$type": "color", "$value": "{blue.500}", "$description": "The brand colour.", "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } },
  "accent-soft": { "$type": "color", "$value": { "colorSpace": "oklch", "from": "{blue.500}", "components": ["l", "c", "h"], "alpha": 0.5 }, "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } },
  "gap": { "$type": "dimension", "$value": "{space.base}", "$extensions": { "com.c65llc.airframe": { "tier": "semantic", "density": { "touch": { "value": 12, "unit": "px" } }, "modes": { "appearance:dark+density:touch": { "value": 14, "unit": "px" } } } } },
  "pad": { "$type": "dimension", "$value": "{space.pinned}", "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } },
  "inset": { "$type": "dimension", "$value": "{space.hidden}", "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } },
  "legacy": { "$type": "color", "$value": "{blue.old}", "$extensions": { "com.c65llc.airframe": { "tier": "semantic" } } }
}`,
	}
}

// tsJSON decodes file p of out.
func tsJSON(t *testing.T, out map[string][]byte, p string) map[string]any {
	t.Helper()
	require.Contains(t, out, p)
	var v map[string]any
	require.NoError(t, json.Unmarshal(out[p], &v), p)
	return v
}

// leaf is the token at dotted path in set.
func leaf(t *testing.T, set map[string]any, path string) map[string]any {
	t.Helper()
	var cur any = set
	for _, seg := range strings.Split(path, ".") {
		m, ok := cur.(map[string]any)
		require.True(t, ok, path)
		cur, ok = m[seg]
		require.True(t, ok, "%s has no %s", path, seg)
	}
	return cur.(map[string]any)
}

func TestTokensStudioMapping(t *testing.T) {
	fsys := tsFixture("studio: {emit: [tokens-studio], tokens: {exclude: [space-hidden, space-pinned]}}")
	out, ds := buildTS(t, fsys, "studio")
	const dir = "ds/generated/tokens-studio/"
	assert.Equal(t, []string{
		dir + "$metadata.json", dir + "$themes.json",
		dir + "appearance/dark+density/touch.json", dir + "appearance/dark.json", dir + "appearance/light.json", dir + "density/touch.json",
		dir + "primitive.json", dir + "semantic.json",
	}, slices.Sorted(maps.Keys(out)))

	prim := tsJSON(t, out, dir+"primitive.json")
	assert.Equal(t, map[string]any{"$type": "color", "$value": "#0066cc"}, leaf(t, prim, "blue.500"))
	assert.NotContains(t, prim["blue"], "old", "a retired token is not written")
	assert.NotContains(t, prim["space"], "hidden", "the platform's filter leaves it out")
	assert.Equal(t, map[string]any{"$type": "dimension", "$value": "0.5rem"}, leaf(t, prim, "space.base"))
	assert.Equal(t, map[string]any{"$type": "number", "$value": 1.5}, leaf(t, prim, "ratio"))

	sem := tsJSON(t, out, dir+"semantic.json")
	assert.Equal(t, map[string]any{"$type": "color", "$value": "{blue.500}", "$description": "The brand colour."}, leaf(t, sem, "accent"))
	assert.Equal(t, "{space.base}", leaf(t, sem, "gap")["$value"], "an alias stays a reference")
	assert.Equal(t, "3px", leaf(t, sem, "inset")["$value"], "an alias to a token left out is inlined")
	assert.Equal(t, "#0000ff", leaf(t, sem, "legacy")["$value"], "an alias to a retired token is inlined")
	assert.Equal(t, "8px", leaf(t, sem, "pad")["$value"], "an inlined value keeps the unconstrained fallback, not the base value's override")
	light := tsJSON(t, out, dir+"appearance/light.json")
	assert.Equal(t, "12px", leaf(t, light, "pad")["$value"], "the base value's override stays in its own set")
	assert.Equal(t, "#0066cc80", leaf(t, sem, "accent-soft")["$value"], "a derived colour is resolved")

	dark := tsJSON(t, out, dir+"appearance/dark.json")
	assert.Equal(t, "#3399ff", leaf(t, dark, "blue.500")["$value"])
	assert.Equal(t, "#3399ff80", leaf(t, dark, "accent-soft")["$value"], "a derived colour is resolved under every key that changes it")
	assert.NotContains(t, dark, "accent", "a reference needs no mode value: Tokens Studio resolves it through the active sets")
	touch := tsJSON(t, out, dir+"density/touch.json")
	assert.Equal(t, "12px", leaf(t, touch, "gap")["$value"])
	both := tsJSON(t, out, dir+"appearance/dark+density/touch.json")
	assert.Equal(t, "14px", leaf(t, both, "gap")["$value"])

	meta := tsJSON(t, out, dir+"$metadata.json")
	assert.Equal(t, []any{"primitive", "semantic", "appearance/light", "appearance/dark", "density/touch", "appearance/dark+density/touch"}, meta["tokenSetOrder"])

	var themes []map[string]any
	require.NoError(t, json.Unmarshal(out[dir+"$themes.json"], &themes))
	require.Len(t, themes, 4)
	var names []string
	for _, th := range themes {
		names = append(names, th["group"].(string)+"/"+th["name"].(string))
	}
	assert.Equal(t, []string{"appearance/light", "appearance/dark", "density/standard", "density/touch"}, names)
	assert.Equal(t, map[string]any{"primitive": "source", "semantic": "enabled", "appearance/light": "enabled"}, themes[0]["selectedTokenSets"])
	assert.Equal(t, map[string]any{"primitive": "source", "semantic": "enabled", "appearance/dark": "enabled"}, themes[1]["selectedTokenSets"])
	assert.Equal(t, themeID("appearance", "dark"), themes[1]["id"])
	assert.Len(t, themes[1]["id"], 40)
	assert.NotEqual(t, themes[0]["id"], themes[1]["id"])

	require.Len(t, ds, 1)
	assert.Equal(t, "emit-axis-fixed", ds[0].Rule)
	assert.Equal(t, diag.Warn, ds[0].Severity)
	assert.Contains(t, ds[0].Message, "appearance:dark+density:touch")
	assert.Contains(t, ds[0].Message, "no theme enables")
}

func TestTokensStudioPenpotProfile(t *testing.T) {
	out, _ := buildTS(t, (tsFixture("studio: {emit: [tokens-studio], options: {profile: penpot}}")), "studio")
	prim := tsJSON(t, out, "ds/generated/tokens-studio/primitive.json")
	assert.Equal(t, "8px", leaf(t, prim, "space.base")["$value"], "penpot takes px only: rem at 16px")
	assert.Equal(t, "1.5", leaf(t, prim, "ratio")["$value"], "penpot's export writes numbers as strings")
}

func TestTokensStudioSingleFile(t *testing.T) {
	out, _ := buildTS(t, (tsFixture("studio: {emit: [tokens-studio], options: {singleFile: true}}")), "studio")
	require.Equal(t, []string{"ds/generated/tokens-studio/tokens.json"}, slices.Sorted(maps.Keys(out)))
	doc := tsJSON(t, out, "ds/generated/tokens-studio/tokens.json")
	assert.Contains(t, doc, "$themes")
	assert.Equal(t, []any{"primitive", "semantic", "appearance/light", "appearance/dark", "density/touch", "appearance/dark+density/touch"},
		doc["$metadata"].(map[string]any)["tokenSetOrder"])
	assert.Equal(t, "#0066cc", leaf(t, doc, "primitive.blue.500")["$value"])
}

// TestTokensStudioStable: two builds are byte for byte the same, theme IDs
// included.
func TestTokensStudioStable(t *testing.T) {
	a, _ := buildTS(t, (tsFixture("studio: {emit: [tokens-studio]}")), "studio")
	b, _ := buildTS(t, (tsFixture("studio: {emit: [tokens-studio]}")), "studio")
	assert.Equal(t, a, b)
}

// TestTokensStudioColorWrite: a colour in sRGB is written as hex, with an
// alpha byte when not opaque, and one outside sRGB is mapped and marked
// clipped.
func TestTokensStudioColorWrite(t *testing.T) {
	pl := config.Platform{Name: "studio", Emit: []string{"tokens-studio"}}
	w, ok := colorWrite(pl, "tokens-studio", color.FromSRGB(0, 0.4, 0.8, 0.5))
	require.True(t, ok)
	assert.Equal(t, "#0066cc80", w.Written)
	assert.False(t, w.Clipped)
	w, _ = colorWrite(pl, "tokens-studio", color.OKLCH{L: 0.7, C: 0.35, H: 145, Alpha: 1})
	assert.True(t, w.Clipped)
	assert.Regexp(t, `^#[0-9a-f]{6}$`, w.Written)
}
