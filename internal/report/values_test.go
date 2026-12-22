// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package report

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/lint"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokendiff"
)

func loadTestdata(t *testing.T, dir string) *project.Project {
	t.Helper()
	p, _, err := project.Load(os.DirFS(filepath.Join("..", "..", "testdata", dir)))
	require.NoError(t, err)
	require.NotNil(t, p)
	return p
}

func tokenNamed(t *testing.T, v ValuesReport, name string) ValuesToken {
	t.Helper()
	for _, tok := range v.Tokens {
		if tok.Name == name {
			return tok
		}
	}
	require.Failf(t, "no token", "%s", name)
	return ValuesToken{}
}

func TestValuesResolvesEachContext(t *testing.T) {
	p := loadTestdata(t, "consumers")
	ctxs := []config.Context{{"appearance": "light"}, {"appearance": "dark"}, {"density": "compact"}, {"density": "standard"}}
	v, err := Values(p, ctxs, nil, false)
	require.NoError(t, err)

	// Every token, in the set's order.
	require.Len(t, v.Tokens, len(p.Tokens.Order))
	for i, name := range p.Tokens.Order {
		assert.Equal(t, name, v.Tokens[i].Name)
	}

	// Each value is diff's, the same resolution for the same context.
	for _, tok := range v.Tokens {
		require.Len(t, tok.Values, len(ctxs), tok.Name)
		for i, ctx := range ctxs {
			assert.Equal(t, tokendiff.Resolve(p.Tokens, tok.Name, ctx), tok.Values[i], "%s in %v", tok.Name, ctx)
		}
	}

	surface := tokenNamed(t, v, "surface")
	assert.Equal(t, "semantic", surface.Tier)
	assert.Equal(t, []string{"surface"}, surface.Path)
	assert.Equal(t, []string{"appearance"}, surface.Varies)
	assert.NotEqual(t, surface.Values[0], surface.Values[1], "light and dark differ")
	assert.Regexp(t, `^#[0-9a-f]{6}$`, surface.Values[0].Hex)
	assert.Regexp(t, `^oklch\(`, surface.Values[0].Value)

	gap := tokenNamed(t, v, "gap")
	assert.Equal(t, []string{"density"}, gap.Varies)
	assert.Empty(t, gap.Values[0].Hex, "a dimension has no hex")

	// The emitted names, from the emitters themselves.
	assert.Contains(t, surface.Names, EmitName{Platform: "web", Format: "css", Name: "--surface"})
	assert.Contains(t, surface.Names, EmitName{Platform: "apple", Format: "swift", Name: "surface"})
	var gapKeys []string
	for _, n := range gap.Names {
		if n.Format == "xaml" {
			gapKeys = append(gapKeys, n.Key)
		}
	}
	assert.Contains(t, gapKeys, "")

	// The axes, in config order, as the switcher and columns need them.
	require.Len(t, v.Axes, 2)
	require.NotNil(t, v.Axes[0].Definition)
	require.Contains(t, v.Axes[0].Definition, "values")
	require.Contains(t, v.Axes[0].Definition, "web")
	axis := v.Axes[0]
	axis.Definition = nil
	assert.Equal(t, ValuesAxis{Name: "appearance", Values: []string{"light", "dark"}, Base: "light", Binding: "runtime"}, axis)
	assert.Equal(t, "standard", v.Axes[1].Base)

	// One specimen set, unnamed, for a project that does not fan out.
	assert.Equal(t, []string{""}, v.Sheets)

	// No file: no readable.
	assert.Nil(t, surface.Readable)
}

func TestValuesReadableIsCanRead(t *testing.T) {
	p := loadTestdata(t, "consumers")
	file := "web/src/page.tsx"
	v, err := Values(p, []config.Context{{}}, &file, false)
	require.NoError(t, err)
	allowed := 0
	for _, tok := range v.Tokens {
		require.NotNil(t, tok.Readable, tok.Name)
		ok, why := lint.CanRead(p, file, p.Tokens.Tokens[tok.Name])
		assert.Equal(t, CanRead{Allowed: ok, Why: why}, *tok.Readable, tok.Name)
		if ok {
			allowed++
		}
	}
	assert.Positive(t, allowed)
	assert.Less(t, allowed, len(v.Tokens))
}

func TestValuesFanOut(t *testing.T) {
	p := loadTestdata(t, "apple")
	v, err := Values(p, []config.Context{{"app": "notes"}, {"app": "tasks"}}, nil, false)
	require.NoError(t, err)
	var app ValuesAxis
	for _, a := range v.Axes {
		if a.Name == "app" {
			app = a
		}
	}
	assert.True(t, app.FanOut)
	assert.Equal(t, "build", app.Binding)
	assert.Equal(t, []string{"notes", "tasks"}, v.Sheets)
}

func TestValuesRefusesAnUnknownContext(t *testing.T) {
	p := loadTestdata(t, "consumers")
	_, err := Values(p, []config.Context{{"nope": "x"}}, nil, false)
	require.ErrorContains(t, err, `unknown axis "nope"`)
	_, err = Values(p, []config.Context{{"appearance": "sepia"}}, nil, false)
	require.ErrorContains(t, err, `unknown value "sepia" for axis appearance`)
}

// Serve a real base through the normal loader, without git or a vendored lock.
type axisOriginBase struct{ fs.FS }

func (b axisOriginBase) Base(e *config.Extends, _ string) (fs.FS, project.BaseInfo, []diag.Diagnostic) {
	return b.FS, project.BaseInfo{Name: e.Name, Repo: e.Repo, Commit: e.Commit}, nil
}

func TestValuesAxisReportsInheritedAndOverrideOrigins(t *testing.T) {
	definition := "  density: {values: [standard, compact], base: standard, binding: runtime}\n"
	base := project.MemFS{"airframe.yaml": "version: 1\nmodes:\n" + definition}
	for _, scenario := range []struct {
		name, definition string
		local, required  bool
	}{
		{"inherited", definition, false, false},
		{"override", definition, true, false},
		{"file-backed declaration", "  density: {values: from densities.yaml, binding: runtime}\n", true, true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			base["airframe.yaml"] = "version: 1\nmodes:\n" + scenario.definition
			app := project.MemFS{"airframe.yaml": "version: 1\nextends: {name: foundation, repo: https://example.com/base, commit: aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa}\n"}
			app["design-system/app.tokens.json"] = `{ "gap": {"$type": "number", "$value": 8} }`
			if scenario.local {
				app["airframe.yaml"] += "modes:\n" + scenario.definition
			}
			p, ds, err := project.LoadWith(app, axisOriginBase{base}, "")
			require.NoError(t, err)
			require.Empty(t, ds)
			report, err := Values(p, nil, nil, false)
			require.NoError(t, err)
			require.Len(t, report.Axes, 1)
			encoded, err := json.Marshal(report.Axes[0])
			require.NoError(t, err)
			var fields map[string]any
			require.NoError(t, json.Unmarshal(encoded, &fields))
			assert.Equal(t, "foundation", fields["inheritedFrom"])
			assert.Equal(t, scenario.local, fields["isOverride"] == true)
			assert.Equal(t, scenario.required, fields["requiresLocalDefinition"] == true)
		})
	}
}

func TestValuesPreservesExplicitFigmaScopeLists(t *testing.T) {
	files := project.MemFS{
		"airframe.yaml": "version: 1\ncontent: ds\nplatforms: {web: {emit: [css]}}\n",
		"ds/tokens/scopes.tokens.json": `{
		  "inferred":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}},
		  "empty":{"$type":"number","$value":2,"$extensions":{"com.c65llc.airframe":{"tier":"primitive","figma":{"scopes":[]}}}},
		  "explicit":{"$type":"number","$value":3,"$extensions":{"com.c65llc.airframe":{"tier":"primitive","figma":{"scopes":["OPACITY"]}}}}
		}`,
	}
	p, findings, err := project.Load(files)
	require.NoError(t, err)
	require.Empty(t, findings)
	values, err := Values(p, []config.Context{{}}, nil, false)
	require.NoError(t, err)
	assert.NotContains(t, tokenNamed(t, values, "inferred").Set, "figma.scopes")
	assert.Equal(t, []string{}, tokenNamed(t, values, "empty").Set["figma.scopes"])
	assert.Equal(t, []string{"OPACITY"}, tokenNamed(t, values, "explicit").Set["figma.scopes"])
}

func TestValuesCanReportActualAuthoredContextOrigin(t *testing.T) {
	p := loadTestdata(t, "consumers")
	contexts := []config.Context{{}, {"appearance": "dark"}, {"appearance": "dark", "density": "compact"}}
	result, err := Values(p, contexts, nil, true)
	require.NoError(t, err)
	surface := tokenNamed(t, result, "surface")
	require.Len(t, surface.Origins, len(contexts))
	for i, ctx := range contexts {
		value, key := p.Tokens.ValueFor(surface.Name, ctx)
		require.NotNil(t, value)
		assert.Equal(t, ValueOrigin{Mode: key, File: p.Tokens.FileOf(value), Line: value.Line}, surface.Origins[i])
	}
	assert.Empty(t, surface.Origins[0].Mode)
	assert.EqualValues(t, "appearance:dark", surface.Origins[1].Mode)
	assert.Equal(t, surface.Origins[1], surface.Origins[2], "a broader matching context supplies the effective value")
	without, err := Values(p, contexts, nil, false)
	require.NoError(t, err)
	assert.Nil(t, tokenNamed(t, without, "surface").Origins)
}

func TestValuesSaysWhichCurvesStandForASpring(t *testing.T) {
	v, err := Values(loadTestdata(t, "composites"), []config.Context{{}}, nil, false)
	require.NoError(t, err)
	springs := []string{}
	for _, tok := range v.Tokens {
		if tok.Springs != nil {
			assert.Equal(t, []bool{true}, tok.Springs)
			springs = append(springs, tok.Name)
		}
	}
	assert.Equal(t, []string{"motion-ease-bouncy", "transition-pop"}, springs, "a spring, and the transition whose easing aliases it")
}

func TestValuesSaysWhereACurveStandsForASpring(t *testing.T) {
	p, ds, err := project.Load(fstest.MapFS{
		"airframe.yaml": {Data: []byte("version: 1\nmodes:\n  density: { values: [standard, compact], base: standard }\nplatforms:\n  web: { emit: [css], out: gen/tokens.css, consumers: [\"web/**\"] }\n")},
		"design-system/tokens/m.tokens.json": {Data: []byte(`{
  "bouncy": { "$type": "cubicBezier", "$value": [0.3, 1.4, 0.6, 1],
    "$extensions": { "com.c65llc.airframe": { "tier": "primitive", "spring": { "stiffness": 300, "damping": 15 },
      "modes": { "density:compact": [0.2, 0, 0, 1] } } } },
  "flat": { "$type": "cubicBezier", "$value": [0.2, 0, 0, 1], "$extensions": { "com.c65llc.airframe": { "tier": "primitive" } } }
}`)},
	})
	require.NoError(t, err)
	require.Empty(t, ds)
	v, err := Values(p, []config.Context{{}, {"density": "compact"}}, nil, false)
	require.NoError(t, err)
	assert.Equal(t, []bool{true, false}, tokenNamed(t, v, "bouncy").Springs, "a mode that replaces the curve has no spring")
	assert.Nil(t, tokenNamed(t, v, "flat").Springs)
}
