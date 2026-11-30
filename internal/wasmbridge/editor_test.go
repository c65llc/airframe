// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package wasmbridge

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/consumer"
	"github.com/c65llc/airframe/internal/lint"
	"github.com/c65llc/airframe/internal/project"
)

// scanned is the consumer scan of files, loaded as the bridge loads them.
func scanned(t *testing.T, files map[string]string) (*project.Project, consumer.Result) {
	t.Helper()
	p, _, err := project.Load(project.MemFS(files))
	require.NoError(t, err)
	require.NotNil(t, p)
	res, err := consumer.Scan(p)
	require.NoError(t, err)
	return p, res
}

// Every reference refs gives is the scanner's, in every consumer file of
// every platform, at the scanner's line; its columns are the scanner's
// byte columns, which are UTF-16 columns in these ASCII files.
func TestRefsAgreeWithTheScanner(t *testing.T) {
	files := consumers(t)
	_, res := scanned(t, files)
	byFile := map[string][]consumer.Reference{}
	for _, r := range res.Refs {
		byFile[r.File] = append(byFile[r.File], r)
	}
	require.NotEmpty(t, byFile)
	for _, file := range slices.Sorted(maps.Keys(byFile)) {
		var got []Ref
		mustCall(t, "refs", map[string]any{"files": files, "file": file}, &got)
		want := []Ref{}
		for _, r := range byFile[file] {
			want = append(want, Ref{Line: r.Line, Col: r.Col, EndCol: r.Col + len(r.Raw), Raw: r.Raw, Token: r.Token, Via: r.Via, Platform: r.Platform})
		}
		assert.Equal(t, want, got, file)
	}
}

func TestRefsCountColumnsInUTF16(t *testing.T) {
	files := consumers(t)
	files["web/src/wide.css"] = ".a { content: \"é😀\"; color: var(--ink); }\n"
	var got []Ref
	mustCall(t, "refs", map[string]any{"files": files, "file": "web/src/wide.css"}, &got)
	require.Len(t, got, 1)
	// "é" is one UTF-16 unit and two bytes; "😀" two units and four bytes.
	at := strings.Index(files["web/src/wide.css"], "--ink")
	assert.Equal(t, Ref{Line: 1, Col: at + 1 - 3, EndCol: at + 1 - 3 + 5, Raw: "--ink", Token: "ink", Via: "direct", Platform: "web"}, got[0])
}

func TestRefsOfAFileNoPlatformScans(t *testing.T) {
	files := consumers(t)
	for _, file := range []string{"README.md", "design-system/docs/example.css", "web/src/generated/tokens.css", "nowhere.css"} {
		var got []Ref
		mustCall(t, "refs", map[string]any{"files": files, "file": file}, &got)
		assert.Empty(t, got, file)
	}
	ok, _, msg := call(t, "refs", map[string]any{"files": files, "file": "/abs.css"})
	assert.False(t, ok)
	assert.Contains(t, msg, `refs: file "/abs.css" is absolute`)
}

// consumerFiles are the consumer files the fixture's scan reads, one per
// adapter, with an owner of the button component among them.
var consumerFiles = []string{
	"web/src/app.css", "web/src/page.tsx", "web/src/button/Button.tsx",
	"apple/Sources/ContentView.swift", "apple/Sources/ButtonStyle.swift",
	"android/src/main/Screen.kt", "android/src/button/Button.kt",
	"windows/App/MainPage.xaml", "windows/App/ButtonView.xaml", "windows/App/MainPage.xaml.cs",
}

// complete offers exactly the tokens lint.CanRead lets the file read,
// each spelt so the scanner reads it back as that token: written into the
// file, every spelling is a reference to its token, through the way it
// names (direct or the wrapper root).
func TestCompleteIsCanReadAndScansBack(t *testing.T) {
	files := consumers(t)
	p, _ := scanned(t, files)
	for _, file := range consumerFiles {
		t.Run(file, func(t *testing.T) {
			var got []Completion
			mustCall(t, "complete", map[string]any{"files": files, "file": file}, &got)
			require.NotEmpty(t, got)

			direct := map[string]bool{}
			for _, c := range got {
				if c.Via == consumer.Direct {
					direct[c.Token] = true
				}
				allowed, why := lint.CanRead(p, file, p.Tokens.Tokens[c.Token])
				assert.True(t, allowed, "%s offered: %s", c.Token, why)
				assert.NotEqual(t, "primitive", c.Tier, c.Token)
			}
			for _, name := range p.Tokens.Order {
				allowed, _ := lint.CanRead(p, file, p.Tokens.Tokens[name])
				assert.Equal(t, allowed, direct[name], "%s: offered directly iff CanRead", name)
			}

			// Each spelling, on a line of its own, scans back as its token.
			var b strings.Builder
			for _, c := range got {
				fmt.Fprintf(&b, "x %s y\n", c.Spelling)
			}
			edited := maps.Clone(files)
			edited[file] = b.String()
			_, res := scanned(t, edited)
			var back []consumer.Reference
			for _, r := range res.Refs {
				if r.File == file {
					back = append(back, r)
				}
			}
			require.Len(t, back, len(got))
			for i, c := range got {
				assert.Equal(t, c.Token, back[i].Token, c.Spelling)
				assert.Equal(t, c.Via, back[i].Via, c.Spelling)
				assert.Equal(t, i+1, back[i].Line)
			}
		})
	}
}

// Ownership: a file outside the button's owners is never offered its
// tokens, an owner is; and the adapters' spellings are the ones the plan
// names.
func TestCompleteSpellings(t *testing.T) {
	files := consumers(t)
	get := func(file string) map[string]Completion {
		var got []Completion
		mustCall(t, "complete", map[string]any{"files": files, "file": file}, &got)
		out := map[string]Completion{}
		for _, c := range got {
			if c.Via == consumer.Direct {
				out[c.Token] = c
			}
		}
		return out
	}
	app := get("web/src/app.css")
	assert.NotContains(t, app, "button-bg")
	assert.NotContains(t, app, "gray-50")
	assert.Equal(t, "var(--surface)", app["surface"].Spelling)
	assert.Equal(t, []string{"var(--"}, app["surface"].Stems)
	assert.Equal(t, "semantic", app["surface"].Tier)
	assert.NotEmpty(t, app["surface"].Hex)
	assert.Equal(t, "var(--button-bg)", get("web/src/button/Button.tsx")["button-bg"].Spelling)

	assert.Equal(t, "DesignTokens.ink", get("apple/Sources/ContentView.swift")["ink"].Spelling)
	assert.NotContains(t, get("apple/Sources/ContentView.swift"), "button-bg")
	assert.Contains(t, get("apple/Sources/ButtonStyle.swift"), "button-bg")
	assert.Equal(t, "DesignTokens.ink", get("android/src/main/Screen.kt")["ink"].Spelling)

	xaml := get("windows/App/MainPage.xaml")
	assert.Equal(t, "{ThemeResource DesignSurface}", xaml["surface"].Spelling)
	assert.Equal(t, "{StaticResource DesignGap}", xaml["gap"].Spelling)
	assert.Equal(t, []string{"{ThemeResource ", "{StaticResource "}, xaml["gap"].Stems)
	assert.Equal(t, `Resources["DesignAccent"]`, get("windows/App/MainPage.xaml.cs")["accent"].Spelling)

	var none []Completion
	mustCall(t, "complete", map[string]any{"files": files, "file": "design-system/docs/example.css"}, &none)
	assert.Empty(t, none)
}

// literals finds a token by the very equality fallback-literal uses: for
// each fallback, the scanner says it "equals the token's base value"
// exactly when literals, asked about that fallback, lists the token.
func TestLiteralsAgreeWithFallbackLiteral(t *testing.T) {
	files := consumers(t)
	p, _ := scanned(t, files)
	fallbacks := []string{"#fff", "#FAFAFA", "oklch(0.98 0.004 250)", "oklch(98% 0.004 250)", "8px", "0.5rem", "1px", "1.0px", "red", "12px", "oklch(0.55 0.2 260)"}
	var css strings.Builder
	var semantic []string
	for _, name := range p.Tokens.Order {
		if p.Tokens.Tokens[name].Tier == "semantic" {
			semantic = append(semantic, name)
		}
	}
	for _, name := range semantic {
		for _, fb := range fallbacks {
			fmt.Fprintf(&css, ".a { x: var(--%s, %s); }\n", name, fb)
		}
	}
	files["web/src/fallbacks.css"] = css.String()
	_, res := scanned(t, files)
	equal := map[[2]string]bool{}
	for _, pr := range res.Problems {
		if pr.File == "web/src/fallbacks.css" && pr.Kind == consumer.FallbackLiteral {
			name := strings.TrimPrefix(strings.Fields(strings.TrimPrefix(pr.Detail, "var("))[0], "--")
			name = strings.TrimSuffix(name, ")")
			equal[[2]string{name, pr.Raw}] = strings.HasSuffix(pr.Detail, "(it equals the token's base value)")
		}
	}
	require.Len(t, equal, len(semantic)*len(fallbacks))
	matched := 0
	for _, fb := range fallbacks {
		var got []Literal
		mustCall(t, "literals", map[string]any{"files": files, "file": "web/src/app.css", "text": fb}, &got)
		listed := map[string]bool{}
		for _, l := range got {
			listed[l.Token] = true
		}
		for _, name := range semantic {
			assert.Equal(t, equal[[2]string{name, fb}], listed[name], "%s = %s", name, fb)
			if listed[name] {
				matched++
			}
		}
	}
	assert.Positive(t, matched, "some fallback must equal a token")
}

func TestLiteralsReadableFirst(t *testing.T) {
	files := consumers(t)
	var got []Literal
	// gray-50, surface and (through surface) button-ink are all #fafafa-ish oklch(0.98 0.004 250).
	mustCall(t, "literals", map[string]any{"files": files, "file": "web/src/app.css", "text": "oklch(0.98 0.004 250)"}, &got)
	var names []string
	for _, l := range got {
		names = append(names, l.Token)
	}
	require.Contains(t, names, "surface")
	require.Contains(t, names, "gray-50")
	seenUnreadable := false
	for _, l := range got {
		if !l.Readable.Allowed {
			seenUnreadable = true
		} else {
			assert.False(t, seenUnreadable, "a readable token after an unreadable one: %v", names)
		}
	}
	for _, l := range got {
		if l.Token == "surface" {
			assert.Equal(t, "var(--surface)", l.Spelling)
			assert.True(t, l.Readable.Allowed)
		}
		if l.Token == "gray-50" {
			assert.False(t, l.Readable.Allowed)
		}
	}

	mustCall(t, "literals", map[string]any{"files": files, "file": "windows/App/MainPage.xaml", "text": "1px"}, &got)
	require.NotEmpty(t, got)
	assert.Equal(t, "hairline", got[0].Token)
	assert.Equal(t, "{StaticResource DesignHairline}", got[0].Spelling)

	for _, text := range []string{"", "  ", "not a value at all"} {
		mustCall(t, "literals", map[string]any{"files": files, "file": "web/src/app.css", "text": text}, &got)
		assert.Empty(t, got, text)
	}
}

func TestValuesGiveTheDeclarationLine(t *testing.T) {
	files := consumers(t)
	var r struct {
		Tokens []struct {
			Name string `json:"name"`
			File string `json:"file"`
			Line int    `json:"line"`
		} `json:"tokens"`
	}
	mustCall(t, "values", map[string]any{"files": files, "contexts": []config.Context{{}}}, &r)
	for _, tok := range r.Tokens {
		lines := strings.Split(files[tok.File], "\n")
		require.Less(t, tok.Line-1, len(lines), tok.Name)
		require.Positive(t, tok.Line, tok.Name)
		last := tok.Name[strings.LastIndex(tok.Name, "-")+1:]
		assert.Contains(t, lines[tok.Line-1], `"`+last+`"`, tok.Name)
	}
}

// triggers is every adapter's openers and the wrapper's, as the consumer
// package defines them, needing no project: the editor builds completion
// from it before it reads one.
func TestTriggersAreTheAdaptersOpeners(t *testing.T) {
	var got struct {
		Adapters []consumer.Opener `json:"adapters"`
		Wrapper  struct {
			Opens    []string `json:"opens"`
			Triggers []string `json:"triggers"`
		} `json:"wrapper"`
	}
	mustCall(t, "triggers", map[string]any{}, &got)
	assert.Equal(t, consumer.Openers(), got.Adapters)
	assert.Equal(t, []string{"."}, got.Wrapper.Opens)
	assert.Equal(t, []string{"."}, got.Wrapper.Triggers)
	for _, a := range got.Adapters {
		assert.NotEmpty(t, a.Triggers, a.Adapter)
	}
}
