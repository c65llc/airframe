// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Package emit turns a loaded project into its generated outputs: CSS
// custom properties with mode scopes, a neutral JSON contract, for apple
// asset-catalog colorsets and a SwiftUI DesignTokens file, for android
// Jetpack Compose sources (DesignTokens and per-app DesignColorValues), and
// for windows WinUI 3 XAML resource dictionaries. Every output is
// deterministic and byte-stable (LF, final newline, sorted).
package emit

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

// Emitter writes one format of a platform: repo-relative path → bytes.
type Emitter func(p *project.Project, pl config.Platform) (map[string][]byte, error)

// Emitters maps each emit format to its emitter.
// Every format config.Formats accepts has one.
var Emitters = map[string]Emitter{"colorsets": Colorsets, "css": CSS, "figma": Figma, "json": JSON, "kotlin": Kotlin, "resolver": Resolver, "storybook": Storybook, "swift": Swift, "tokens-studio": TokensStudio, "xaml": XAML}

// defaultOut is where a format is written when its platform sets no out.
// Storybook is relative to the project root; other formats use the content directory.
var defaultOut = map[string]string{
	"css":   "generated/css/tokens.css",
	"json":  "generated/json/tokens.json",
	"swift": "generated/apple/DesignTokens.swift",
	// kotlin is the per-app values file; options.sharedOut names the shared one.
	"kotlin": "generated/android/DesignColorValues.kt",
	"xaml":   "generated/windows/DesignTokens.xaml",
	// colorsets is a catalog folder, not a file.
	"colorsets": "generated/apple/Assets.xcassets/Tokens",
	// tokens-studio is a folder of token sets, or with options.singleFile
	// the file tokens.json in it.
	"tokens-studio": "generated/tokens-studio",
	// figma is a folder of collections, one file per mode.
	"figma": config.DefaultFigmaOutput,
	// resolver writes a named document and its referenced files.
	"resolver": "generated/resolver/tokens.resolver.json",
	// Storybook discovers its preview configuration at the repository root.
	"storybook": ".storybook/airframe-modes.ts",
}

// configError is airframe.yaml spelling something an emitter cannot use.
// Path locates it in the config.
type configError struct{ path, msg string }

func (e *configError) Error() string { return e.msg }

// Build runs every emitter the filter selects and returns the outputs by
// repo-relative path. A filter entry selects a platform by name (all its
// formats) or a format by name (on every platform); an empty filter selects
// everything. config.Load accepts only formats Emitters builds, so a
// format with no emitter is an internal error: Build panics, which exits
// 2. A native platform selected by the filter also
// reports each build-bound axis it resolves at its base value
// (emit-axis-fixed, a warning). A failing format is reported and left out;
// the others still build. Each platform emits only the tokens its tokens
// filter allows. An unfiltered build of a project that extends a base
// also writes LockFile at the project root.
func Build(p *project.Project, filter []string) (map[string][]byte, []diag.Diagnostic) {
	if p == nil || p.Config == nil || p.Tokens == nil {
		return BuildExpected(p, filter)
	}
	if findings, _ := StudioReviewFindings(p, filter); len(findings) > 0 {
		return map[string][]byte{}, findings
	}
	return BuildExpected(p, filter)
}

// BuildExpected computes the current source projection for read-only scope and
// lint comparisons. Normal write planning must call Build, which protects
// unreconciled designer files.
func BuildExpected(p *project.Project, filter []string) (map[string][]byte, []diag.Diagnostic) {
	out := map[string][]byte{}
	var ds []diag.Diagnostic
	if p == nil || p.Config == nil || p.Tokens == nil {
		return out, nil
	}
	written := map[string]string{} // path → the platform.format that wrote it
	studio := map[string]StudioSnapshot{}
	studioConfigured := HasStudioOutputs(p)
	for _, pl := range p.Config.Platforms {
		native := false
		for _, format := range pl.Emit {
			if len(filter) > 0 && !slices.Contains(filter, pl.Name) && !slices.Contains(filter, format) {
				continue
			}
			native = native || slices.Contains(nativeFormats, format)
			em, ok := Emitters[format]
			if !ok {
				// config.Load accepts only formats with an emitter
				// (TestBuildEveryAcceptedFormatHasAnEmitter), so this is
				// a bug, not a finding.
				panic(fmt.Sprintf("emit: no emitter for format %s, which config accepted (platform %s)", format, pl.Name))
			}
			var files map[string][]byte
			var err error
			if format == "xaml" {
				// The XAML emitter clamps an overshooting curve, writes a spring's
				// fallback curve, and says so.
				var x *xamler
				if files, x, _, err = buildXAML(p, pl); err == nil {
					ds = append(ds, x.warnings(pl)...)
				}
			} else {
				files, err = em(p, pl)
			}
			if err != nil {
				ds = append(ds, failure(pl, format, err))
				continue
			}
			if format == "tokens-studio" && len(filter) == 0 {
				snapshot, err := SnapshotTokensStudio(files, tsOutPath(p, pl), tsSingle(pl))
				if err != nil {
					ds = append(ds, failure(pl, format, err))
					continue
				}
				studio[pl.Name] = snapshot
			}
			for _, f := range slices.Sorted(maps.Keys(files)) {
				if studioConfigured && f == LockFile {
					ds = append(ds, diag.Diagnostic{Rule: "schema-invalid", Severity: diag.Error, File: config.File, Path: "platforms." + pl.Name + ".out", Message: fmt.Sprintf("%s.%s writes %s, reserved for the Tokens Studio output lock", pl.Name, format, LockFile), Docs: diag.DocsURL("schema-invalid")})
					continue
				}
				if _, isSource := p.Sources[f]; isSource && (format == "figma" || format == "tokens-studio" || format == "resolver") {
					provider := "Figma"
					switch format {
					case "tokens-studio":
						provider = "Tokens Studio"
					case "resolver":
						provider = "Resolver"
					}
					ds = append(ds, diag.Diagnostic{
						Rule: "schema-invalid", Severity: diag.Error, File: config.File,
						Path:    "platforms." + pl.Name + ".out",
						Message: fmt.Sprintf("%s output would overwrite source %s; choose another output folder", provider, f),
						Docs:    diag.DocsURL("schema-invalid"),
					})
					continue
				}
				by := pl.Name + "." + format
				if prev, dup := written[f]; dup {
					ds = append(ds, diag.Diagnostic{
						Rule: "schema-invalid", Severity: diag.Error, File: config.File,
						Path:    "platforms." + pl.Name + ".out",
						Message: fmt.Sprintf("%s and %s both write %s", prev, by, f),
						Docs:    diag.DocsURL("schema-invalid"),
					})
					continue
				}
				written[f] = by
				out[f] = files[f]
			}
		}
		if native {
			ds = append(ds, PlanNative(p.Config, pl).FixedWarnings(p)...)
		}
		for _, format := range pl.Emit {
			if len(filter) > 0 && !slices.Contains(filter, pl.Name) && !slices.Contains(filter, format) {
				continue
			}
			ds = append(ds, unsupportedWarnings(p, pl, format)...)
			if format == "tokens-studio" {
				ds = append(ds, unappliedWarnings(p, pl)...)
			}
		}
	}
	if len(filter) == 0 || slices.Contains(filter, FigmaConnectFormat) {
		files, findings := FigmaConnect(p)
		ds = append(ds, findings...)
		for _, file := range slices.Sorted(maps.Keys(files)) {
			if _, source := p.Sources[file]; source || written[file] != "" {
				ds = append(ds, diag.Diagnostic{Rule: "emit-failed", Severity: diag.Error, File: file, Message: "Code Connect output conflicts with another output or source; move the conflicting file", Docs: diag.DocsURL("emit-failed")})
				continue
			}
			out[file] = files[file]
		}
	}
	// Do not advance a studio baseline when any part of a full build failed.
	if lock := lockWithStudio(p, studio); lock != nil && len(filter) == 0 && (!studioConfigured || !slices.ContainsFunc(ds, func(d diag.Diagnostic) bool { return d.Severity == diag.Error })) {
		if prev, dup := written[LockFile]; dup {
			ds = append(ds, diag.Diagnostic{
				Rule: "schema-invalid", Severity: diag.Error, File: config.File, Path: "platforms",
				Message: fmt.Sprintf("%s writes %s, the lock airframe writes for extends", prev, LockFile),
				Docs:    diag.DocsURL("schema-invalid"),
			})
		} else {
			out[LockFile] = lock
		}
	}
	return out, ds
}

func failure(pl config.Platform, format string, err error) diag.Diagnostic {
	if ce, ok := errors.AsType[*configError](err); ok {
		return diag.Diagnostic{
			Rule: "schema-invalid", Severity: diag.Error, File: config.File, Path: ce.path,
			Message: ce.msg, Docs: diag.DocsURL("schema-invalid"),
		}
	}
	return diag.Diagnostic{
		Rule: "emit-failed", Severity: diag.Error, File: config.File, Path: "platforms." + pl.Name,
		Message: fmt.Sprintf("platform %s: %s: %v", pl.Name, format, err),
		Docs:    diag.DocsURL("emit-failed"),
	}
}

// outPath is where pl writes format.
func outPath(p *project.Project, pl config.Platform, format string) string {
	if o := pl.Out[format]; o != "" {
		return o
	}
	if format == "resolver" {
		return path.Join(p.Config.Content, path.Dir(defaultOut[format]), resolverSegment(pl.Name)+".resolver.json")
	}
	if format == "storybook" {
		return defaultOut[format]
	}
	return path.Join(p.Config.Content, defaultOut[format])
}

// header is the do-not-edit notice every output carries. In a project
// that extends a base it names the base at its short pin ("local" for a
// base read from a working tree), so moving the pin makes every output
// stale.
func header(p *project.Project) string {
	from := p.Config.Content + "/"
	if b := p.Base; b != nil {
		commit := lockCommit(b)
		from += " + " + b.Name + "@" + commit[:min(len(commit), 7)]
	}
	return "GENERATED by airframe from " + from + " — do not edit. Regenerate with `airframe build`."
}

// emitted lists the tokens that go to format on platform pl, sorted by
// name: those whose emit list is empty or names the format, that pl's
// tokens filter (names and tiers) allows, and whose type the format can
// write (see unsupported).
func emitted(p *project.Project, pl config.Platform, format string) []*tokens.Token {
	var out []*tokens.Token
	for _, t := range selected(p, pl, format) {
		if _, no := unsupported(pl, format, t.Type); !no {
			out = append(out, t)
		}
	}
	return out
}

// selected lists the tokens pl's tokens filter and their emit lists send
// to format, whether or not the format can write them.
func selected(p *project.Project, pl config.Platform, format string) []*tokens.Token {
	var out []*tokens.Token
	for _, t := range inFormat(p, format) {
		if pl.Tokens.Allows(t.Name, t.Tier) {
			out = append(out, t)
		}
	}
	return out
}

// unsupportedTypes are, per format, the token types it has no type or
// resource for, with why. Such a token is left out of the format, and
// Build reports it (emit-type-unsupported, a warning) unless its emit list
// names the formats it goes to.
var unsupportedTypes = map[string]map[string]string{
	"swift":  {"border": "a border's colour would need a colorset of its own; read its parts' colour, dimension and strokeStyle tokens"},
	"kotlin": {"border": "a border's colour would need a colour slot of its own; read its parts' colour, dimension and strokeStyle tokens"},
	"xaml":   {"border": "WinUI has no border resource; read its parts' colour, dimension and strokeStyle tokens"},
	"figma": {
		"shadow":      "Figma has no shadow variable; shadows are effect styles, which the suite plugin writes",
		"typography":  "Figma has no typography variable; text styles are the suite plugin's",
		"border":      "Figma has no border variable or style; read its parts' colour and dimension tokens",
		"strokeStyle": "Figma has no stroke style variable",
		"cubicBezier": "Figma's variables import has no easing type",
		"transition":  "Figma's variables import has no transition type; read its parts' duration tokens",
	},
	"tokens-studio": {
		"duration":    "Tokens Studio has no duration type",
		"cubicBezier": "Tokens Studio has no cubicBezier type",
		"strokeStyle": "Tokens Studio has no strokeStyle type; a border writes its style inline",
		"transition":  "Tokens Studio has no transition type",
	},
}

// penpotUnsupported are the types the tokens-studio format's penpot profile
// leaves out besides unsupportedTypes["tokens-studio"]: Penpot reads the
// Tokens Studio format but has no token type for them.
var penpotUnsupported = map[string]string{
	"duration":    "Penpot has no duration token",
	"cubicBezier": "Penpot has no cubicBezier token",
	"strokeStyle": "Penpot has no strokeStyle token",
	"border":      "Penpot has no border token; read its parts' colour and dimension tokens",
	"transition":  "Penpot has no transition token",
}

// unsupported is why format, as platform pl configures it, cannot write a
// token of type typ; no is false when it can.
func unsupported(pl config.Platform, format, typ string) (why string, no bool) {
	if format == "tokens-studio" && tsProfile(pl) == ProfilePenpot {
		why, no = penpotUnsupported[typ]
		return why, no
	}
	why, no = unsupportedTypes[format][typ]
	return why, no
}

// unsupportedWarnings reports each token platform pl sends to format that
// the format cannot write (emit-type-unsupported, a warning). A token whose
// own emit list names format asked for it explicitly, and is reported
// too; one whose emit list leaves format out is never selected.
func unsupportedWarnings(p *project.Project, pl config.Platform, format string) []diag.Diagnostic {
	var out []diag.Diagnostic
	for _, t := range selected(p, pl, format) {
		why, no := unsupported(pl, format, t.Type)
		if !no {
			continue
		}
		out = append(out, diag.Diagnostic{
			Rule: "emit-type-unsupported", Severity: diag.Warn, File: t.File, Path: strings.Join(t.Path, "."), Line: t.Line,
			Message: fmt.Sprintf("platform %s: %s leaves out %s token %q: %s; or set its emit list to the formats that write it",
				pl.Name, format, t.Type, t.Name, why),
			Docs: diag.DocsURL("emit-type-unsupported"),
		})
	}
	return out
}

// inFormat lists the tokens whose emit list is empty or names format,
// sorted by name, before any platform's tokens filter.
func inFormat(p *project.Project, format string) []*tokens.Token {
	var out []*tokens.Token
	for _, name := range slices.Sorted(maps.Keys(p.Tokens.Tokens)) {
		t := p.Tokens.Tokens[name]
		if len(t.Emit) == 0 || slices.Contains(t.Emit, format) {
			out = append(out, t)
		}
	}
	return out
}

// modeKeys lists the keys that can change t's value: every mode key of a
// token reachable from t through aliases (a composite's parts' too), closed under compatible unions,
// sorted by (pair count, key).
func modeKeys(s *tokens.Set, t *tokens.Token) []config.ModeKey {
	keys := map[config.ModeKey]bool{}
	seen := map[string]bool{t.Name: true}
	for queue := []string{t.Name}; len(queue) > 0; queue = queue[1:] {
		u := s.Tokens[queue[0]]
		if u == nil {
			continue
		}
		vals := []*tokens.Value{u.Default}
		for k, v := range u.Modes {
			keys[k] = true
			vals = append(vals, v)
		}
		for _, v := range vals {
			for _, r := range v.Refs() {
				if a := r.Target(); !seen[a] {
					seen[a] = true
					queue = append(queue, a)
				}
			}
		}
	}
	for grown := true; grown; {
		grown = false
		sorted := slices.SortedFunc(maps.Keys(keys), compareKeys)
		for i, a := range sorted {
			for _, b := range sorted[i+1:] {
				if u, ok := unionKey(a, b); ok && !keys[u] {
					keys[u], grown = true, true
				}
			}
		}
	}
	return slices.SortedFunc(maps.Keys(keys), compareKeys)
}

// unionKey joins two mode keys; ok is false when they set one axis to
// different values.
func unionKey(a, b config.ModeKey) (config.ModeKey, bool) {
	vals := map[string]string{}
	for _, pr := range slices.Concat(pairsOf(a), pairsOf(b)) {
		if prev, ok := vals[pr[0]]; ok && prev != pr[1] {
			return "", false
		}
		vals[pr[0]] = pr[1]
	}
	parts := make([]string, 0, len(vals))
	for _, axis := range slices.Sorted(maps.Keys(vals)) {
		parts = append(parts, axis+":"+vals[axis])
	}
	return config.ModeKey(strings.Join(parts, "+")), true
}

// compareKeys orders mode keys by pair count, then as strings.
func compareKeys(a, b config.ModeKey) int {
	if c := a.Pairs() - b.Pairs(); c != 0 {
		return c
	}
	return strings.Compare(string(a), string(b))
}

// pairsOf splits a mode key into its axis and value pairs, in key order.
func pairsOf(k config.ModeKey) [][2]string {
	if k == "" {
		return nil
	}
	var out [][2]string
	for _, p := range strings.Split(string(k), "+") {
		a, v, _ := strings.Cut(p, ":")
		out = append(out, [2]string{a, v})
	}
	return out
}

// num formats v rounded to 4 decimal places, never as "-0".
func num(v float64) string {
	r := math.Round(v*1e4) / 1e4
	if r == 0 {
		r = 0
	}
	return strconv.FormatFloat(r, 'f', -1, 64)
}
