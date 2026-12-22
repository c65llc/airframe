// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package wasmbridge

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type gamutRow struct {
	Platform string   `json:"platform"`
	Format   string   `json:"format"`
	Gamut    string   `json:"gamut"`
	Written  string   `json:"written"`
	Clipped  bool     `json:"clipped"`
	DeltaE   *float64 `json:"deltaE"`
}

type gamutDoc struct {
	OKLCH     string          `json:"oklch"`
	Value     json.RawMessage `json:"value"`
	Hex       string          `json:"hex"`
	InSRGB    bool            `json:"inSRGB"`
	InP3      bool            `json:"inP3"`
	Platforms []gamutRow      `json:"platforms"`
}

// outOfGamut is an OKLCH red past Display P3, let alone sRGB.
const outOfGamut = `{"colorSpace":"oklch","components":[0.7,0.35,30]}`

// withBlue500 is testdata/consumers with blue.500 (and so accent) set to value.
func withBlue500(t *testing.T, value string) map[string]string {
	t.Helper()
	files := consumers(t)
	name := "design-system/tokens/primitive.tokens.json"
	before := files[name]
	files[name] = strings.Replace(before, `{ "colorSpace": "oklch", "components": [0.55, 0.2, 260] }`, value, 1)
	require.NotEqual(t, before, files[name])
	return files
}

// built is what the bridge's build writes for files.
func built(t *testing.T, files map[string]string) map[string]string {
	t.Helper()
	var r struct {
		Files map[string]string `json:"files"`
	}
	mustCall(t, "build", map[string]any{"files": files}, &r)
	require.NotEmpty(t, r.Files)
	return r.Files
}

func row(t *testing.T, doc gamutDoc, format string) gamutRow {
	t.Helper()
	for _, r := range doc.Platforms {
		if r.Format == format {
			return r
		}
	}
	t.Fatalf("no %s row in %+v", format, doc.Platforms)
	return gamutRow{}
}

// colorsetWritten is the colorset's components as gamut spells them.
func colorsetWritten(t *testing.T, contents string) string {
	t.Helper()
	var doc struct {
		Colors []struct {
			Color struct {
				Components map[string]string `json:"components"`
			} `json:"color"`
		} `json:"colors"`
	}
	require.NoError(t, json.Unmarshal([]byte(contents), &doc))
	require.NotEmpty(t, doc.Colors)
	c := doc.Colors[0].Color.Components
	return fmt.Sprintf("red %s green %s blue %s alpha %s", c["red"], c["green"], c["blue"], c["alpha"])
}

// Review focus: for an out-of-gamut OKLCH, the picker's per-platform
// written values are exactly what build writes for a token holding it.
func TestGamutWrittenIsWhatBuildWrites(t *testing.T) {
	files := withBlue500(t, outOfGamut)
	out := built(t, files)

	var doc gamutDoc
	mustCall(t, "gamut", map[string]any{"files": files, "color": json.RawMessage(outOfGamut)}, &doc)
	assert.Equal(t, "oklch(70% 0.35 30)", doc.OKLCH)
	assert.JSONEq(t, outOfGamut, string(doc.Value))
	assert.Regexp(t, `^#[0-9a-f]{6}$`, doc.Hex, "the nearest sRGB, as a system colour picker takes it")
	assert.False(t, doc.InSRGB)
	assert.False(t, doc.InP3)
	formats := []string{}
	for _, r := range doc.Platforms {
		formats = append(formats, r.Platform+"."+r.Format)
	}
	// swift names the colorsets and writes no value of its own.
	assert.Equal(t, []string{"web.css", "apple.colorsets", "android.kotlin", "windows.xaml"}, formats)

	css := row(t, doc, "css")
	assert.Contains(t, out["web/src/generated/tokens.css"], "  --blue-500: "+css.Written+";\n")
	assert.False(t, css.Clipped, "css writes oklch() as it is; the browser maps it")
	assert.Nil(t, css.DeltaE)
	assert.Empty(t, css.Gamut)

	cs := row(t, doc, "colorsets")
	assert.Equal(t, colorsetWritten(t, out["apple/Generated/Assets.xcassets/Tokens/Blue500.colorset/Contents.json"]), cs.Written)
	assert.Equal(t, "css-color-4", cs.Gamut)

	kt := row(t, doc, "kotlin")
	assert.Contains(t, out["android/generated/DesignTokens.kt"], "        blue500 = "+kt.Written+",\n")
	assert.Regexp(t, `^Color\(0xFF[0-9A-F]{6}\)$`, kt.Written)

	xaml := row(t, doc, "xaml")
	assert.Contains(t, out["windows/Generated/DesignTokens.xaml"], `x:Key="DesignBlue500" Color="`+xaml.Written+`"`)
	assert.Regexp(t, `^#FF[0-9A-F]{6}$`, xaml.Written)

	for _, r := range []gamutRow{cs, kt, xaml} {
		assert.True(t, r.Clipped, r.Format)
		require.NotNil(t, r.DeltaE, r.Format)
		assert.Greater(t, *r.DeltaE, 0.01, r.Format)
	}
}

// The gamut options each emitter reads change what gamut reports, as
// they change what build writes.
func TestGamutFollowsEachPlatformsOptions(t *testing.T) {
	files := withBlue500(t, outOfGamut)
	cfg := files["airframe.yaml"]
	cfg = strings.Replace(cfg, "emit: [swift, colorsets]", "emit: [swift, colorsets]\n    options: {gamut: clip-p3}", 1)
	cfg = strings.Replace(cfg, "options: {package: com.example.design}", "options: {package: com.example.design, colorSpace: display-p3, gamut: clip}", 1)
	cfg = strings.Replace(cfg, "emit: [xaml]", "emit: [xaml]\n    options: {gamut: clip-srgb}", 1)
	files["airframe.yaml"] = cfg
	out := built(t, files)

	var doc gamutDoc
	mustCall(t, "gamut", map[string]any{"files": files, "color": json.RawMessage(outOfGamut)}, &doc)
	cs := row(t, doc, "colorsets")
	assert.Equal(t, "clip-p3", cs.Gamut)
	assert.Equal(t, colorsetWritten(t, out["apple/Generated/Assets.xcassets/Tokens/Blue500.colorset/Contents.json"]), cs.Written)
	kt := row(t, doc, "kotlin")
	assert.Equal(t, "clip", kt.Gamut)
	assert.Contains(t, kt.Written, "colorSpace = ColorSpaces.DisplayP3")
	assert.Contains(t, out["android/generated/DesignTokens.kt"], "        blue500 = "+kt.Written+",\n")
	xaml := row(t, doc, "xaml")
	assert.Equal(t, "clip-srgb", xaml.Gamut)
	assert.Contains(t, out["windows/Generated/DesignTokens.xaml"], `x:Key="DesignBlue500" Color="`+xaml.Written+`"`)
	for _, r := range []gamutRow{cs, kt, xaml} {
		assert.True(t, r.Clipped, r.Format)
	}
}

// A colour inside sRGB is clipped nowhere, and so carries no deltaE.
func TestGamutInSRGBIsNotClipped(t *testing.T) {
	files := consumers(t)
	var doc gamutDoc
	mustCall(t, "gamut", map[string]any{"files": files, "color": json.RawMessage(`{"colorSpace":"oklch","components":[0.55,0.1,260],"alpha":0.5}`)}, &doc)
	assert.True(t, doc.InSRGB)
	assert.True(t, doc.InP3)
	assert.Equal(t, "oklch(55% 0.1 260 / 0.5)", doc.OKLCH)
	assert.JSONEq(t, `{"colorSpace":"oklch","components":[0.55,0.1,260],"alpha":0.5}`, string(doc.Value))
	for _, r := range doc.Platforms {
		assert.False(t, r.Clipped, r.Format)
		assert.Nil(t, r.DeltaE, r.Format)
	}
	assert.Regexp(t, `^#80[0-9A-F]{6}$`, row(t, doc, "xaml").Written)
}

// A P3 colour outside sRGB is clipped only where sRGB is written.
func TestGamutP3ButNotSRGB(t *testing.T) {
	var doc gamutDoc
	mustCall(t, "gamut", map[string]any{"files": consumers(t), "color": "oklch(64% 0.27 29)"}, &doc)
	assert.False(t, doc.InSRGB)
	assert.True(t, doc.InP3)
	assert.False(t, row(t, doc, "colorsets").Clipped)
	assert.True(t, row(t, doc, "xaml").Clipped)
	assert.True(t, row(t, doc, "kotlin").Clipped)
}

// A CSS colour string is read as import reads one, and given back as
// OKLCH rounded as the emitters write it.
func TestGamutReadsCSSColours(t *testing.T) {
	var doc gamutDoc
	mustCall(t, "gamut", map[string]any{"files": consumers(t), "color": "#ff0000"}, &doc)
	assert.Equal(t, "oklch(62.8% 0.2577 29.2339)", doc.OKLCH)
	assert.JSONEq(t, `{"colorSpace":"oklch","components":[0.628,0.2577,29.2339]}`, string(doc.Value))
	assert.True(t, doc.InSRGB)
	// The rounded OKLCH still lands on #FF0000 where sRGB is written.
	assert.Equal(t, "#FFFF0000", row(t, doc, "xaml").Written)
	assert.False(t, row(t, doc, "xaml").Clipped)

	mustCall(t, "gamut", map[string]any{"files": consumers(t), "color": "oklch(70% 0.35 30)"}, &doc)
	assert.JSONEq(t, outOfGamut, string(doc.Value))
	assert.Regexp(t, `^#[0-9a-f]{6}$`, doc.Hex, "the nearest sRGB, as a system colour picker takes it")
}

// A DTCG sRGB colour, by components or by hex, is read as the token
// parser reads one: the same colour as the CSS hex.
func TestGamutReadsDTCGSRGB(t *testing.T) {
	for _, in := range []string{`{"colorSpace":"srgb","components":[1,0,0]}`, `{"colorSpace":"srgb","hex":"#ff0000"}`} {
		var doc gamutDoc
		mustCall(t, "gamut", map[string]any{"files": consumers(t), "color": json.RawMessage(in)}, &doc)
		assert.Equal(t, "oklch(62.8% 0.2577 29.2339)", doc.OKLCH, in)
		assert.JSONEq(t, `{"colorSpace":"oklch","components":[0.628,0.2577,29.2339]}`, string(doc.Value), in)
		assert.Equal(t, "#FFFF0000", row(t, doc, "xaml").Written, in)
	}
	var doc gamutDoc
	mustCall(t, "gamut", map[string]any{"files": consumers(t), "color": json.RawMessage(`{"colorSpace":"srgb","hex":"#ff000080"}`)}, &doc)
	assert.Equal(t, "oklch(62.8% 0.2577 29.2339 / 0.502)", doc.OKLCH, "an 8-digit hex carries alpha")
}

func TestGamutRefusesWhatIsNotAColour(t *testing.T) {
	for _, bad := range []any{
		"{blue.500}",
		"16px",
		"not a colour",
		json.RawMessage(`{"colorSpace":"display-p3","components":[1,0,0]}`),
		json.RawMessage(`{"colorSpace":"srgb","components":[255,0,0]}`),
		json.RawMessage(`{"colorSpace":"srgb","hex":"red"}`),
		json.RawMessage(`{"colorSpace":"oklch","components":[2,0,0]}`),
		// A relative colour is no colour until a project resolves it:
		// the picker starts from what the token resolves to instead.
		json.RawMessage(`{"colorSpace":"oklch","from":"{blue.500}","components":["l - 0.1","c","h"]}`),
		json.RawMessage(`12`),
		json.RawMessage(`null`),
	} {
		ok, _, msg := call(t, "gamut", map[string]any{"files": consumers(t), "color": bad})
		assert.False(t, ok, "%v", bad)
		assert.Contains(t, msg, "gamut: color", "%v", bad)
	}
	ok, _, msg := call(t, "gamut", map[string]any{"files": map[string]string{}, "color": "#fff"})
	assert.False(t, ok)
	assert.Contains(t, msg, "no airframe.yaml")
	ok, _, msg = call(t, "gamut", map[string]any{"files": map[string]string{"airframe.yaml": "version: 9\n"}, "color": "#fff"})
	assert.False(t, ok)
	assert.Contains(t, msg, "the config does not load")
}
