// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package consumer

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/project"
)

var update = flag.Bool("update", false, "rewrite testdata/consumers/scan.golden.json")

const fixtureDir = "../../testdata/consumers"

// fixture is testdata/consumers as a MemFS. With consumers false it holds
// only airframe.yaml and the content root, so a test can add its own
// consumer files; files then replace or add entries.
func fixture(t testing.TB, consumers bool, files map[string]string) project.MemFS {
	t.Helper()
	m := project.MemFS{}
	require.NoError(t, fs.WalkDir(os.DirFS(fixtureDir), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || p == "scan.golden.json" {
			return err
		}
		if !consumers && p != "airframe.yaml" && !strings.HasPrefix(p, "design-system/") {
			return nil
		}
		b, err := os.ReadFile(filepath.Join(fixtureDir, filepath.FromSlash(p)))
		m[p] = string(b)
		return err
	}))
	for k, v := range files {
		m[k] = v
	}
	return m
}

func scan(t testing.TB, fsys fs.FS) Result {
	t.Helper()
	p, ds, err := project.Load(fsys)
	require.NoError(t, err)
	require.Empty(t, ds)
	res, err := Scan(p)
	require.NoError(t, err)
	return res
}

func refsIn(res Result, file string) []Reference {
	var out []Reference
	for _, r := range res.Refs {
		if r.File == file {
			out = append(out, r)
		}
	}
	return out
}

func problemsIn(res Result, file string) []Problem {
	var out []Problem
	for _, p := range res.Problems {
		if p.File == file {
			out = append(out, p)
		}
	}
	return out
}

func raws[T any](xs []T, f func(T) string) []string {
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i] = f(x)
	}
	return out
}

func TestScanGolden(t *testing.T) {
	res := scan(t, os.DirFS(fixtureDir))
	got, err := json.MarshalIndent(res, "", "  ")
	require.NoError(t, err)
	got = append(got, '\n')
	golden := filepath.Join(fixtureDir, "scan.golden.json")
	if *update {
		require.NoError(t, os.WriteFile(golden, got, 0o644))
	}
	want, err := os.ReadFile(golden)
	require.NoError(t, err)
	assert.Equal(t, string(want), string(got))

	// Generated outputs and the content root are never scanned.
	for _, r := range res.Refs {
		assert.NotContains(t, r.File, "generated/", r.Raw)
		assert.NotContains(t, r.File, "Generated/", r.Raw)
		assert.False(t, strings.HasPrefix(r.File, "design-system/"), r.Raw)
	}
	assert.Equal(t, map[string]int{"android": 2, "apple": 2, "web": 3, "windows": 3}, res.Files)
}

// TestVendoredBaseNotScanned: a consumers glob that takes in the whole
// project does not take in the vendored copy of a base.
func TestVendoredBaseNotScanned(t *testing.T) {
	m := fixture(t, false, map[string]string{
		"web/src/a.css":                     ".a { color: var(--accent); }\n",
		".airframe/base/reef-ui/dist/b.css": ".b { color: var(--nope); }\n",
	})
	m["airframe.yaml"] = strings.Replace(m["airframe.yaml"], `"web/src/**/*.css"`, `"**/*.css"`, 1)
	res := scan(t, m)
	assert.NotEmpty(t, refsIn(res, "web/src/a.css"))
	assert.Empty(t, refsIn(res, ".airframe/base/reef-ui/dist/b.css"))
	assert.Empty(t, problemsIn(res, ".airframe/base/reef-ui/dist/b.css"))
}

func TestCSSLocalProperty(t *testing.T) {
	res := scan(t, fixture(t, false, map[string]string{
		"web/src/a.css": ".a { --sidebar-w: 240px; width: var(--sidebar-w); color: var(--accnet); }\n",
		"web/src/b.tsx": `const s = { "--card-pad": "12px", '--quoted' : 1 };` + "\n",
		"web/src/c.css": ".c { padding: var(--card-pad) var(--quoted); margin: var(--accent); }\n",
	}))
	assert.Equal(t, []string{"--accnet"}, raws(problemsIn(res, "web/src/a.css"), func(p Problem) string { return p.Raw }))
	assert.Equal(t, Undeclared, problemsIn(res, "web/src/a.css")[0].Kind)
	assert.Equal(t, []Reference{{Platform: "web", File: "web/src/a.css", Line: 1, Col: 62, Raw: "--accnet", Via: Direct}}, refsIn(res, "web/src/a.css"))
	assert.Empty(t, problemsIn(res, "web/src/c.css"), "properties defined in another consumer file are app-local")
	assert.Equal(t, []Reference{{Platform: "web", File: "web/src/c.css", Line: 1, Col: 58, Raw: "--accent", Token: "accent", Via: Direct}}, refsIn(res, "web/src/c.css"))
}

func TestForeignAndGeneratedSymbols(t *testing.T) {
	res := scan(t, fixture(t, false, map[string]string{
		"apple/Sources/A.swift": strings.Join([]string{
			"let t = DesignTokens(density: .compact)",
			"let d = DesignTokens.Density.compact",
			"let s = DesignTokens.Shadow.self",
			"let m = MyDesignTokens.accent",
			"let a = DesignTokens.accent",
			"let x = DesignTokens.acent",
		}, "\n") + "\n",
		"windows/App/A.xaml": strings.Join([]string{
			`<Grid Foreground="{ThemeResource SystemControlForegroundBaseHighBrush}"`,
			`  Background="{StaticResource DesignSurface}" BorderBrush="{StaticResource DesignSurfce}"`,
			`  Tag="{StaticResource Light}" />`,
		}, "\n") + "\n",
		"windows/App/A.cs": `var a = Resources["SystemAccentColor"]; var b = Resources["DesignGapCompact"];` + "\n",
		"android/src/A.kt": strings.Join([]string{
			"val c = DesignTokens.Companion",
			"val d = DesignTokens.Density.Compact",
			"val v = DesignColorValues.dark.ink",
			"val x = DesignTokens.inkk",
		}, "\n") + "\n",
	}))
	ref := func(r Reference) string { return r.Raw + "=" + r.Token }
	assert.Equal(t, []string{"DesignTokens.accent=accent", "DesignTokens.acent="}, raws(refsIn(res, "apple/Sources/A.swift"), ref))
	assert.Equal(t, []string{"DesignTokens.acent"}, raws(problemsIn(res, "apple/Sources/A.swift"), func(p Problem) string { return p.Raw }))
	assert.Equal(t, []string{"{StaticResource DesignSurface}=surface", "{StaticResource DesignSurfce}="}, raws(refsIn(res, "windows/App/A.xaml"), ref))
	assert.Len(t, problemsIn(res, "windows/App/A.xaml"), 1)
	assert.Equal(t, []string{`Resources["DesignGapCompact"]=gap`}, raws(refsIn(res, "windows/App/A.cs"), ref))
	assert.Empty(t, problemsIn(res, "windows/App/A.cs"))
	assert.Equal(t, []string{"DesignColorValues.dark.ink=ink", "DesignTokens.inkk="}, raws(refsIn(res, "android/src/A.kt"), ref))
	assert.Len(t, problemsIn(res, "android/src/A.kt"), 1)
}

func TestOurs(t *testing.T) {
	for _, tc := range []struct {
		name, prefix, suffix string
		want                 bool
	}{
		{"DesignAccent", "Design", "", true},
		{"Design", "Design", "", false},
		{"SystemAccentColor", "Design", "", false},
		{"accent", "", "", true},
		{"AppAccentRes", "App", "Res", true},
		{"AppGapResCompact", "App", "Res", true},
		{"AppCardShadowResLayer1OffsetX", "App", "Res", true},
		{"AppResResCompact", "App", "Res", true},
		{"AppAccent", "App", "Res", false},
		{"AppRes", "App", "Res", false},
		{"AppAccentResx", "App", "Res", false},
		{"AppAccentRes2", "App", "Res", false},
		{"ApplicationRes", "App", "Res", true},
		{"MyAppAccentRes", "App", "Res", false},
	} {
		assert.Equal(t, tc.want, ours(tc.name, tc.prefix, tc.suffix), "%s with %s…%s", tc.name, tc.prefix, tc.suffix)
	}
}

func TestOursNonDefaultTemplate(t *testing.T) {
	m := fixture(t, false, map[string]string{
		"windows/App/A.xaml": strings.Join([]string{
			`<a b="{StaticResource AppGapRes}" c="{StaticResource AppGapResCompact}" />`,
			`<a b="{StaticResource AppNopeRes}" c="{StaticResource AppNopeResCompact}" />`,
			`<a b="{StaticResource AppNope}" c="{StaticResource AppNopeResx}" d="{StaticResource DesignGap}" />`,
		}, "\n") + "\n",
	})
	m["airframe.yaml"] += "naming:\n  xaml: App{Pascal}Res\n"
	res := scan(t, m)
	ref := func(r Reference) string { return r.Raw + "=" + r.Token }
	assert.Equal(t, []string{
		"{StaticResource AppGapRes}=gap", "{StaticResource AppGapResCompact}=gap",
		"{StaticResource AppNopeRes}=", "{StaticResource AppNopeResCompact}=",
	}, raws(refsIn(res, "windows/App/A.xaml"), ref))
	assert.Len(t, problemsIn(res, "windows/App/A.xaml"), 2)
}

func TestCSSFallbackNesting(t *testing.T) {
	res := scan(t, fixture(t, false, map[string]string{
		"web/src/a.css": strings.Join([]string{
			".a { box-shadow: var(--accent, rgb(0 0 0 / 0.5)); }",
			".b { margin: var(--gap, var(--hairline, 4px)); }",
			".c { margin: var( --gap , calc(1px + (2px * 3)) ) var(--hairline,1px); }",
			".d { font: var(--ink, \"a)b\"); width: myvar(--nope); x: var(--gap,); }",
		}, "\n") + "\n",
	}))
	ref := func(r Reference) string { return r.Raw + "=" + r.Token }
	assert.Equal(t, []string{
		"--accent=accent", "--gap=gap", "--hairline=hairline", "--gap=gap", "--hairline=hairline", "--ink=ink", "--gap=gap",
	}, raws(refsIn(res, "web/src/a.css"), ref))
	ps := problemsIn(res, "web/src/a.css")
	assert.Equal(t, []string{"rgb(0 0 0 / 0.5)", "4px", "calc(1px + (2px * 3))", "1px", `"a)b"`},
		raws(ps, func(p Problem) string { return p.Raw }))
	for _, p := range ps {
		assert.Equal(t, FallbackLiteral, p.Kind)
	}
	assert.Equal(t, [2]int{2, 41}, [2]int{ps[1].Line, ps[1].Col}, "the inner var's fallback")
	assert.Contains(t, ps[3].Detail, "(it equals the token's base value)", "1px is hairline's value")
	assert.NotContains(t, ps[1].Detail, "equals", "4px is not hairline's value")
}

func TestWrapperPrecedence(t *testing.T) {
	res := scan(t, fixture(t, false, map[string]string{
		"web/src/a.tsx": strings.Join([]string{
			"a(theme.space.space4, theme.space.space2, theme.space.small)",
			"b(theme.space.huge, x.theme.space.small, tokens.accent, tokens.nope)",
		}, "\n") + "\n",
		"apple/Sources/A.swift": "f(AppTheme.spacing.space4, Theme.gap, Theme.Density, AppTheme.spacing.hairlineStrong)\n",
	}))
	ref := func(r Reference) string { return r.Raw + "=" + r.Token + " " + r.Via }
	assert.Equal(t, []string{
		"theme.space.space4=gap wrapper:theme.space",
		"theme.space.space2=space-2 wrapper:theme.space",
		"theme.space.small=space-2 wrapper:theme.space",
		"theme.space.huge= wrapper:theme.space",
		"tokens.accent=accent wrapper:tokens",
		"tokens.nope= wrapper:tokens",
	}, raws(refsIn(res, "web/src/a.tsx"), ref))
	assert.Equal(t, []string{"theme.space.huge", "tokens.nope"},
		raws(problemsIn(res, "web/src/a.tsx"), func(p Problem) string { return p.Raw }))
	assert.Equal(t, []string{
		"AppTheme.spacing.space4=space-4 wrapper:AppTheme.spacing",
		"Theme.gap=gap wrapper:Theme",
		"Theme.Density= wrapper:Theme",
		"AppTheme.spacing.hairlineStrong=hairline wrapper:AppTheme.spacing",
	}, raws(refsIn(res, "apple/Sources/A.swift"), ref))
	ps := problemsIn(res, "apple/Sources/A.swift")
	require.Len(t, ps, 1)
	assert.Equal(t, WrapperUnmapped, ps[0].Kind)
	assert.Contains(t, ps[0].Detail, "not a token")
}

func TestGeneratedWrapperContextMetadata(t *testing.T) {
	m := fixture(t, false, map[string]string{
		"apple/Sources/A.swift": strings.Join([]string{
			"let changed = DesignTokens(appearance: Theme.appearance, density: Theme.density, platform: Theme.platform, textScale: Theme.textScale)",
			"let gap = Theme.gap",
			"let primitive = Theme.space2",
			"let directPrimitive = DesignTokens.space2",
			"let typo = Theme.textScael",
			"let unknown = Theme.unused",
			"let typeName = Theme.Density",
			"let nested = Theme.density.unknown",
			"let annotated = Theme.density /* preserve this context */",
			"let annotatedNested = Theme.density /* outer /* inner */ comment */ .unknown",
		}, "\n"),
		"android/src/A.kt": strings.Join([]string{
			"val changed = DesignTokens(LocalTokens.current.colors, LocalTokens.current.appearance, LocalTokens.current.density, LocalTokens.current.platform, LocalTokens.current.textScale)",
			"val gap = LocalTokens.current.gap",
			"val primitive = LocalTokens.current.blue500",
			"val directPrimitive = DesignTokens.blue500",
			"val typo = LocalTokens.current.textScael",
			"val unknown = LocalTokens.current.unused",
			"val typeName = LocalTokens.current.Density",
			"val nested = LocalTokens.current.colors.blue500",
			"val annotated = LocalTokens.current.colors /* preserve this context */",
			"val annotatedNested = LocalTokens.current.colors /* outer /* inner */ comment */ ?.blue500",
		}, "\n"),
	})
	m["airframe.yaml"] = strings.Replace(m["airframe.yaml"], "platforms:\n", `  platform: {values: [desktop, phone], base: desktop, binding: runtime}
  text-scale: {values: [standard, large], base: standard, binding: runtime}
  unused: {values: [a, b], base: a, binding: runtime}
platforms:
`, 1)
	path := "design-system/tokens/semantic.tokens.json"
	m[path] = strings.Replace(m[path], `"density:compact": "{space.2}"`, `"density:compact": "{space.2}", "appearance:dark": "{space.4}", "platform:phone": "{space.4}", "text-scale:large": "{space.4}"`, 1)
	res := scan(t, m)
	for _, tc := range []struct {
		file, root, primitiveToken, nested string
	}{
		{"apple/Sources/A.swift", "Theme.", "space-2", "density"},
		{"android/src/A.kt", "LocalTokens.current.", "blue-500", "colors"},
	} {
		assert.Equal(t, []string{tc.root + "textScael", tc.root + "unused", tc.root + "Density", tc.root + tc.nested, tc.root + tc.nested}, raws(problemsIn(res, tc.file), func(p Problem) string { return p.Raw }))
		assert.Equal(t, []string{"gap", tc.primitiveToken, tc.primitiveToken}, raws(slices.DeleteFunc(refsIn(res, tc.file), func(ref Reference) bool { return ref.Token == "" }), func(ref Reference) string { return ref.Token }))
	}
}

func TestMetadataSelectorLookaheadIsBounded(t *testing.T) {
	for _, tail := range []string{" .slot", "?.slot", "!!.slot", "[0]", " /* unfinished", " // note\n .slot", strings.Repeat(" ", 4096) + ".slot", strings.Repeat(" ", 4095) + "?.slot"} {
		assert.True(t, hasMetadataSelector(tail), "selector or ambiguous tail must remain checked")
	}
	for _, tail := range []string{"", ",", " /* keep */ ,", " // end of line\n let next = 1", " != other", " // end of file"} {
		assert.False(t, hasMetadataSelector(tail), "complete metadata read")
	}
}

func TestWrapperMapsMissingToken(t *testing.T) {
	m := fixture(t, false, map[string]string{"web/src/a.tsx": "f(theme.space.gone, theme.space.space9)\n"})
	m["airframe.yaml"] = strings.Replace(m["airframe.yaml"], "space4: gap}", "space4: gap, gone: no-such-token}", 1)
	res := scan(t, m)
	assert.Equal(t, []string{
		"wrapper-unmapped theme.space.gone: wrapper theme.space's map entry gone maps gone to no-such-token, which is not a token",
		`wrapper-unmapped theme.space.space9: wrapper theme.space's pattern 1 (^space(\d+)$) maps space9 to space-9, which is not a token`,
	}, raws(problemsIn(res, "web/src/a.tsx"), func(p Problem) string { return p.Kind + " " + p.Detail }))
}

func TestExemptionMarkers(t *testing.T) {
	res := scan(t, fixture(t, false, map[string]string{
		"web/src/a.css": strings.Join([]string{
			"/* airframe-exempt fallback-literal: legacy theme */",
			".a { margin: var(--gap, 4px); }",
			".b { margin: var(--gap, 4px); } /* airframe-exempt fallback-literal */",
			".c { margin: var(--gap, 4px); } /* airframe-exempt fallback-literal:   */",
			"/* airframe-exempt primitive-read-by-consumer: one-off airframe-exempt token-owner-violation: shared */",
			".d { color: var(--blue-500); }",
			"/* airframe-exempt fallback-literal: no reference here */",
			".e { }",
		}, "\n") + "\n",
	}))
	assert.Equal(t, []Exemption{
		{Rule: "fallback-literal", Platform: "web", File: "web/src/a.css", Line: 2, MarkerLine: 1, Reason: "legacy theme"},
		{Rule: "fallback-literal", Platform: "web", File: "web/src/a.css", Line: 3, MarkerLine: 3, Reason: ""},
		{Rule: "fallback-literal", Platform: "web", File: "web/src/a.css", Line: 4, MarkerLine: 4, Reason: ""},
		{Rule: "primitive-read-by-consumer", Platform: "web", File: "web/src/a.css", Line: 6, MarkerLine: 5, Reason: "one-off"},
		{Rule: "token-owner-violation", Platform: "web", File: "web/src/a.css", Line: 6, MarkerLine: 5, Reason: "shared"},
	}, res.Exempt)
	// Scan suppresses nothing itself: the rules decide.
	assert.Len(t, problemsIn(res, "web/src/a.css"), 3)
}

func TestUnadaptedExtension(t *testing.T) {
	m := fixture(t, false, map[string]string{
		"web/src/a.css":          ".a { color: var(--accent); }\n",
		"web/src/notes.md":       "theme.space.small\n",
		"web/src/Makefile":       "x\n",
		"apple/Sources/A.swift":  "let a = DesignTokens.accent\n",
		"apple/Sources/b.kt":     "val a = DesignTokens.accent\n",
		"windows/App/A.xaml":     `<a b="{StaticResource DesignAccent}" />` + "\n",
		"android/src/A.kt":       "val a = DesignTokens.accent\n",
		"android/src/legacy.rb":  "x\n",
		"android/src/sub/b.java": "x\n",
	})
	m["airframe.yaml"] = strings.Replace(m["airframe.yaml"], `"web/src/**/*.tsx"`, `"web/src/**/*.tsx", "web/src/*.md", "web/src/Makefile"`, 1)
	m["airframe.yaml"] = strings.Replace(m["airframe.yaml"], `consumers: ["apple/**/*.swift"]`, `consumers: ["apple/**/*.swift", "apple/**/*.kt"]`, 1)
	m["airframe.yaml"] = strings.Replace(m["airframe.yaml"], `consumers: ["android/src/**/*.kt"]`, `consumers: ["android/src/**"]`, 1)
	res := scan(t, m)
	var got []string
	for _, p := range res.Problems {
		if p.Kind == SchemaInvalid {
			assert.Equal(t, "airframe.yaml", p.File)
			got = append(got, p.Detail)
		}
	}
	assert.Equal(t, []string{
		"platform android: no adapter reads 2 consumer file(s): android/src/legacy.rb (no adapter reads .rb), android/src/sub/b.java (no adapter reads .java)",
		"platform apple: no adapter reads 1 consumer file(s): apple/Sources/b.kt (.kt is read through kotlin names, which platform apple does not emit)",
		"platform web: no adapter reads 2 consumer file(s): web/src/Makefile (no adapter reads a file with no extension), web/src/notes.md (no adapter reads .md)",
	}, got)
	// An unadapted file is still read for wrappers; the adapted ones are scanned.
	assert.Equal(t, []string{"theme.space.small=space-2"}, raws(refsIn(res, "web/src/notes.md"), func(r Reference) string { return r.Raw + "=" + r.Token }))
	assert.Empty(t, refsIn(res, "apple/Sources/b.kt"))
	assert.Len(t, refsIn(res, "apple/Sources/A.swift"), 1)
	assert.Len(t, refsIn(res, "android/src/A.kt"), 1)
}

func TestEmptyScan(t *testing.T) {
	m := fixture(t, false, map[string]string{"web/src/a.css": ".a { color: var(--accent); }\n"})
	m["airframe.yaml"] = strings.Replace(m["airframe.yaml"], `"web/src/**/*.tsx"`, `"web/src/**/*.tssx", "web/[bad"`, 1)
	res := scan(t, m)
	kinds := map[string][]string{}
	for _, p := range res.Problems {
		kinds[p.Platform] = append(kinds[p.Platform], p.Kind+": "+p.Raw)
	}
	// A dead glob is reported even when another glob on the platform
	// matches; the design-system glob matches only excluded files.
	assert.Equal(t, []string{
		`empty-scan: design-system/**/*.css`, `empty-scan: web/src/**/*.tssx`, `schema-invalid: web/[bad`,
	}, kinds["web"], "web still scans a.css")
	assert.Equal(t, []string{`empty-scan: apple/**/*.swift`}, kinds["apple"])
	assert.Equal(t, []string{`empty-scan: android/src/**/*.kt`}, kinds["android"])
	assert.Equal(t, []string{`empty-scan: windows/App/**/*.cs`, `empty-scan: windows/App/**/*.xaml`}, kinds["windows"],
		"a platform matching no file gets one problem per glob")
	assert.Equal(t, map[string]int{"web": 1}, res.Files)
	assert.Len(t, refsIn(res, "web/src/a.css"), 1)
	for _, p := range res.Problems {
		if p.Kind == EmptyScan && p.Platform == "apple" {
			assert.Equal(t, "airframe.yaml", p.File)
			assert.Equal(t, `platform apple: consumers glob "apple/**/*.swift" matches no file (generated outputs and the design-system/ content root are not scanned); a declared input that is never scanned is a failure, not a pass`, p.Detail)
		}
	}
}

func TestDeadGlobBesideLiveOne(t *testing.T) {
	m := fixture(t, false, map[string]string{
		"web/src/a.css": ".a { color: var(--accent); }\n",
		"web/src/b.css": ".b { color: var(--ink); }\n",
	})
	m["airframe.yaml"] = strings.Replace(m["airframe.yaml"],
		`consumers: ["web/src/**/*.css", "web/src/**/*.tsx", "design-system/**/*.css"]`,
		`consumers: ["web/src/**/*.css", "web/src/b.css", "web/**/*.tssx"]`, 1)
	res := scan(t, m)
	var web []string
	for _, p := range res.Problems {
		if p.Platform == "web" {
			web = append(web, p.Kind+": "+p.Raw)
		}
	}
	// web/src/b.css is also matched by the first glob, but it matches a
	// file, so it is not dead.
	assert.Equal(t, []string{"empty-scan: web/**/*.tssx"}, web)
	assert.Equal(t, 2, res.Files["web"])
}

func TestNamesUnavailable(t *testing.T) {
	m := fixture(t, false, map[string]string{
		"web/src/a.css":         ".a { color: var(--accent); }\n",
		"apple/Sources/A.swift": "let a = DesignTokens.accent\nlet b = AppTheme.spacing.small\n",
		"android/src/A.kt":      "val a = DesignTokens.accent\n",
	})
	// Swift colours read colorsets: without them the swift emitter fails.
	m["airframe.yaml"] = strings.Replace(m["airframe.yaml"], "emit: [swift, colorsets]", "emit: [swift]", 1)
	m["airframe.yaml"] = strings.Replace(m["airframe.yaml"], ", colorsets: apple/Generated/Assets.xcassets/Tokens/", "", 1)
	p, ds, err := project.Load(m)
	require.NoError(t, err)
	require.Empty(t, ds)
	res, err := Scan(p)
	require.NoError(t, err, "an emitter failure is a problem, not an error")
	var apple []Problem
	for _, pr := range res.Problems {
		if pr.Platform == "apple" {
			apple = append(apple, pr)
		}
	}
	require.Len(t, apple, 1)
	assert.Equal(t, NamesUnavailable, apple[0].Kind)
	assert.Equal(t, "airframe.yaml", apple[0].File)
	assert.Equal(t, "swift", apple[0].Raw)
	assert.Contains(t, apple[0].Detail, "add colorsets to platform apple's emit")
	assert.Contains(t, apple[0].Detail, "cannot be checked")
	assert.Empty(t, refsIn(res, "apple/Sources/A.swift"), "no adapter or wrapper reads the platform")
	assert.NotContains(t, res.Files, "apple")
	assert.Len(t, refsIn(res, "web/src/a.css"), 1, "other platforms carry on")
	assert.Len(t, refsIn(res, "android/src/A.kt"), 1)
}

// reversedFS lists every directory in reverse order.
type reversedFS struct{ fs.FS }

func (r reversedFS) ReadDir(name string) ([]fs.DirEntry, error) {
	ents, err := fs.ReadDir(r.FS, name)
	slices.Reverse(ents)
	return ents, err
}

func TestScanDeterministic(t *testing.T) {
	m := fixture(t, true, nil)
	want := scan(t, m)
	for range 3 {
		assert.Equal(t, want, scan(t, m))
	}
	assert.Equal(t, want, scan(t, reversedFS{m}))
}

func TestSymlinksNotFollowed(t *testing.T) {
	dir := t.TempDir()
	for p, src := range fixture(t, false, map[string]string{"web/src/a.css": ".a { color: var(--accent); }\n"}) {
		full := filepath.Join(dir, filepath.FromSlash(p))
		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
		require.NoError(t, os.WriteFile(full, []byte(src), 0o644))
	}
	src := filepath.Join(dir, "web", "src")
	if err := os.Symlink("a.css", filepath.Join(src, "link.css")); err != nil {
		t.Skipf("symlinks not permitted here: %v", err)
	}
	// A directory symlink loop and a directory symlink with a matching name.
	require.NoError(t, os.Symlink(".", filepath.Join(src, "loop")))
	require.NoError(t, os.Symlink(".", filepath.Join(src, "dir.css")))
	res := scan(t, os.DirFS(dir))
	var web []string
	for _, p := range res.Problems {
		if p.Platform == "web" && p.Kind == SchemaInvalid {
			web = append(web, p.Detail)
		}
	}
	assert.Equal(t, []string{"platform web: consumer symlinks are not followed, so 2 matched file(s) were not scanned: web/src/dir.css, web/src/link.css"}, web)
	assert.Equal(t, 1, res.Files["web"])
	assert.Equal(t, []string{"web/src/a.css"}, raws(res.Refs, func(r Reference) string { return r.File }))
}

// unclosedFallbacks is a stylesheet of n groups of unclosed var(
// fallbacks, between a leading and a trailing case.
func unclosedFallbacks(n int) string {
	var b strings.Builder
	// An unclosed fallback must not run on to a ")" on a later line.
	b.WriteString(".z { margin: var(--gap, 7px; }\n.y ) {}\n")
	for range n {
		b.WriteString(".a { margin: var(--gap, 4px; }\n")
		b.WriteString("x var(--gap, 1px 2px\n")
		b.WriteString("y var(--gap, 3px } z\n")
		b.WriteString("w var(--gap, 5px !important\n")
	}
	b.WriteString(".b { margin: var(--gap,\n  6px); }\n")
	return b.String()
}

// fallbackWork measures the same fallback spans cssVars searches. Each span's
// counted accesses are bounded by the UTF-8 clipping, main scan, line/quote
// searches and recovery passes, independently of the host scheduler.
func fallbackWork(t *testing.T, css string) int {
	t.Helper()
	work := 0
	for _, reference := range cssVars(css) {
		require.GreaterOrEqual(t, reference.fbOff, 0)
		span := fallbackEnd(css, reference.fbOff)
		require.Positive(t, span.inspected)
		require.LessOrEqual(t, span.inspected, 8*min(maxFallback, len(css)-reference.fbOff))
		work += span.inspected
	}
	return work
}

func TestFallbackBound(t *testing.T) {
	// Linear fallback work grows 4x from n to 4n; the former quadratic
	// scan grows 16x. Retain the full scanner's reference/problem checks.
	small := fallbackWork(t, unclosedFallbacks(1500))
	largeCSS := unclosedFallbacks(6000)
	large := fallbackWork(t, largeCSS)
	t.Logf("fallback byte work: %d for 1500 groups, %d for 6000", small, large)
	assert.LessOrEqual(t, large, 5*small)
	res := scan(t, fixture(t, false, map[string]string{"web/src/a.css": largeCSS}))
	ps := problemsIn(res, "web/src/a.css")
	require.Len(t, ps, 4*6000+2)
	assert.Equal(t, []string{"7px", "4px", "1px 2px", "3px", "5px"}, raws(ps[:5], func(p Problem) string { return p.Raw }))
	assert.Equal(t, "6px", ps[len(ps)-1].Raw, "a closed fallback may span lines")
	for _, p := range ps {
		assert.LessOrEqual(t, len(p.Raw), 8)
	}
	assert.Len(t, refsIn(res, "web/src/a.css"), 4*6000+2)
}

// BenchmarkFallbackScan retains the full-project scan measurement separately
// from the deterministic fallback complexity assertion.
func BenchmarkFallbackScan(b *testing.B) {
	for _, groups := range []int{1500, 6000} {
		b.Run(fmt.Sprint(groups), func(b *testing.B) {
			css := unclosedFallbacks(groups)
			fsys := fixture(b, false, map[string]string{"web/src/a.css": css})
			b.ReportAllocs()
			b.SetBytes(int64(len(css)))
			for b.Loop() {
				_ = scan(b, fsys)
			}
		})
	}
}

func TestStylesheetCommentsBlanked(t *testing.T) {
	res := scan(t, fixture(t, false, map[string]string{
		"web/src/a.css": strings.Join([]string{
			".a { /* var(--nope) theme.space.huge */ color: var(--accent); }",
			"/* multi",
			"   line var(--nope2) */ .b { margin: var(--gap); }",
			`.c { content: "/* not a comment"; color: var(--ink); }`,
			"/* --ghost: 1px */ .d { width: var(--ghost); }",
			"/* unclosed var(--nope3)",
		}, "\n") + "\n",
		"web/src/b.tsx": "/* var(--nope4) */\n",
	}))
	ref := func(r Reference) string { return fmt.Sprintf("%d:%d %s=%s", r.Line, r.Col, r.Raw, r.Token) }
	assert.Equal(t, []string{"1:52 --accent=accent", "3:42 --gap=gap", "4:46 --ink=ink", "5:36 --ghost="},
		raws(refsIn(res, "web/src/a.css"), ref), "a commented custom property defines nothing")
	assert.Equal(t, []string{"1:8 --nope4="}, raws(refsIn(res, "web/src/b.tsx"), ref), "only stylesheets have comments blanked")
}

func TestUnicodeIdentifiers(t *testing.T) {
	res := scan(t, fixture(t, false, map[string]string{
		"apple/Sources/A.swift": "let a = DesignTokens.café\nlet b = éDesignTokens.accent\nlet c = DesignTokens.accent\n",
		"windows/App/A.xaml":    `<a b="{StaticResource DesignCafé}" c="{StaticResource DesignAccent}" />` + "\n",
		"web/src/a.css":         ".a { color: var(--accenté); }\n",
		"web/src/a.tsx":         "f(theme.space.smallé, tokens.accentñ)\n",
	}))
	ref := func(r Reference) string { return r.Raw + "=" + r.Token }
	assert.Equal(t, []string{"DesignTokens.café=", "DesignTokens.accent=accent"}, raws(refsIn(res, "apple/Sources/A.swift"), ref))
	assert.Equal(t, []string{"{StaticResource DesignCafé}=", "{StaticResource DesignAccent}=accent"}, raws(refsIn(res, "windows/App/A.xaml"), ref))
	assert.Equal(t, []string{"--accenté="}, raws(refsIn(res, "web/src/a.css"), ref))
	assert.Equal(t, []string{"theme.space.smallé=", "tokens.accentñ="}, raws(refsIn(res, "web/src/a.tsx"), ref))
	assert.Equal(t, 2, len(problemsIn(res, "web/src/a.tsx")))
}

// TestExemptionNoSpillOver: a marker on the line before a reference counts
// only when that line is nothing but comment; a trailing marker, or one
// beside code or another reference, exempts its own line and no other.
func TestExemptionNoSpillOver(t *testing.T) {
	res := scan(t, fixture(t, false, map[string]string{
		"web/src/a.css": strings.Join([]string{
			".a { color: var(--blue-500); } /* airframe-exempt primitive-read-by-consumer: trailing */",
			".b { color: var(--gray-900); }",
			".c { display: block; } /* airframe-exempt primitive-read-by-consumer: beside code */",
			".d { color: var(--gray-900); }",
			"  /* airframe-exempt primitive-read-by-consumer: comment only */",
			".e { color: var(--gray-900); }",
			"/* one */ /* airframe-exempt primitive-read-by-consumer: two comments */",
			".f { color: var(--gray-900); }",
		}, "\n") + "\n",
		"web/src/b.tsx": strings.Join([]string{
			`const a = "var(--blue-500)"; // airframe-exempt primitive-read-by-consumer: trailing`,
			`const b = "var(--gray-900)";`,
			`  {/* airframe-exempt primitive-read-by-consumer: jsx */}`,
			`  <i style={{ color: "var(--gray-900)" }} />`,
			`// airframe-exempt primitive-read-by-consumer: line comment`,
			`const c = "var(--gray-900)";`,
		}, "\n") + "\n",
	}))
	at := func(e Exemption) string { return fmt.Sprintf("%s:%d<-%d %s", e.File, e.Line, e.MarkerLine, e.Reason) }
	assert.Equal(t, []string{
		"web/src/a.css:1<-1 trailing",
		"web/src/a.css:6<-5 comment only",
		"web/src/a.css:8<-7 two comments",
		"web/src/b.tsx:1<-1 trailing",
		"web/src/b.tsx:4<-3 jsx",
		"web/src/b.tsx:6<-5 line comment",
	}, raws(res.Exempt, at))
}

// TestExemptionReasonCut: a reason ends at its comment's closer, so two
// markers on a line keep their own reasons and a leading block comment
// does not take the code after it as its reason.
func TestExemptionReasonCut(t *testing.T) {
	for _, tc := range []struct {
		line string
		want []marker
	}{
		{"/* airframe-exempt a: one */ /* airframe-exempt b: two */", []marker{{"a", "one"}, {"b", "two"}}},
		{"/* airframe-exempt a: why */ color: var(--x);", []marker{{"a", "why"}}},
		{"<!-- airframe-exempt a: xaml --> <Grid />", []marker{{"a", "xaml"}}},
		{"{/* airframe-exempt a: jsx */}", []marker{{"a", "jsx"}}},
		{"// airframe-exempt a: one airframe-exempt b: two", []marker{{"a", "one"}, {"b", "two"}}},
		{"/* airframe-exempt a */ x", []marker{{"a", ""}}},
		{"/* airframe-exempt a: */ x", []marker{{"a", ""}}},
	} {
		assert.Equal(t, tc.want, markers(tc.line), tc.line)
	}
}

// TestExternalProperties: a var() of a property a platform's
// externalProperties match is foreign, never undeclared and never
// fallback-checked; one a script sets (setProperty, a computed key) is
// app-local.
func TestExternalProperties(t *testing.T) {
	files := map[string]string{
		"web/src/a.css": strings.Join([]string{
			".a { color: var(--radix-accent-9); background: var(--radix-gray-1, #fff); }",
			".b { font-family: var(--font-inter, sans-serif); }",
			".c { width: var(--sheet-w); height: var(--sheet-h); top: var(--panel-top, 0); }",
			".d { color: var(--radixx); }",
		}, "\n") + "\n",
		"web/src/b.tsx": strings.Join([]string{
			`el.style.setProperty("--sheet-w", w);`,
			`el.style.setProperty( '--sheet-h' , h);`,
			`const s = { ["--panel-top"]: top };`,
		}, "\n") + "\n",
	}
	cfg := strings.Replace(fixture(t, false, nil)["airframe.yaml"],
		`consumers: ["web/src/**/*.css"`, `externalProperties: ["--radix-*", "--font-*"]`+"\n    "+`consumers: ["web/src/**/*.css"`, 1)
	require.Contains(t, cfg, "externalProperties")
	files["airframe.yaml"] = cfg
	res := scan(t, fixture(t, false, files))
	prob := func(p Problem) string { return p.Kind + " " + p.Raw }
	assert.Equal(t, []string{"undeclared --radixx"}, raws(problemsIn(res, "web/src/a.css"), prob))
	assert.Equal(t, []string{"--radixx"}, raws(refsIn(res, "web/src/a.css"), func(r Reference) string { return r.Raw }))

	// Without the declaration the same file trips the rules.
	delete(files, "airframe.yaml")
	delete(files, "web/src/b.tsx")
	res = scan(t, fixture(t, false, files))
	assert.Contains(t, raws(problemsIn(res, "web/src/a.css"), prob), "undeclared --radix-accent-9")
	assert.Contains(t, raws(problemsIn(res, "web/src/a.css"), prob), "fallback-literal sans-serif")
	assert.Contains(t, raws(problemsIn(res, "web/src/a.css"), prob), "undeclared --sheet-w")
}

func TestSwiftMetatypes(t *testing.T) {
	res := scan(t, fixture(t, false, map[string]string{
		"apple/Sources/A.swift": strings.Join([]string{
			"let a = DesignTokens.self",
			"let b: DesignTokens.Type = DesignTokens.self",
			"let c = DesignTokens.Protocol.self",
			"let d = DesignTokens.accent",
		}, "\n") + "\n",
	}))
	assert.Empty(t, problemsIn(res, "apple/Sources/A.swift"))
	assert.Equal(t, []string{"DesignTokens.accent"}, raws(refsIn(res, "apple/Sources/A.swift"), func(r Reference) string { return r.Raw }))
}
