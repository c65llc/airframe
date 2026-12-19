// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"encoding/json"
	"os"
	"path"
	"testing"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func driftSnapshot(t *testing.T) (*project.Project, config.Platform) {
	t.Helper()
	p := figmaProjectionProject(t)
	platform := config.Platform{Name: "figma", Options: map[string]any{"fonts": map[string]any{"family": "Roboto"}}}
	files, err := emit.Figma(p, platform)
	require.NoError(t, err)
	for name, data := range files {
		if path.Ext(name) == ".json" {
			p.FS.(project.MemFS)[path.Join("snapshot", path.Base(path.Dir(name)), path.Base(name))] = string(data)
		}
	}
	return p, platform
}

func changeDriftSnapshot(t *testing.T, p *project.Project, file string, edit func(map[string]any)) {
	t.Helper()
	fsys := p.FS.(project.MemFS)
	var mode map[string]any
	require.Contains(t, fsys, file)
	require.NoError(t, json.Unmarshal([]byte(fsys[file]), &mode))
	edit(mode)
	data, err := json.Marshal(mode)
	require.NoError(t, err)
	fsys[file] = string(data)
}

func TestFigmaDriftAgreesWithNativeRoundTrip(t *testing.T) {
	p, platform := driftSnapshot(t)
	report, err := CompareFigmaSnapshot(p, platform, "snapshot")
	require.NoError(t, err)
	assert.Equal(t, "snapshot", report.Snapshot)
	assert.Equal(t, 9, report.Compared)
	assert.NotNil(t, report.Differences)
	assert.Empty(t, report.Differences)
}

func TestFigmaDriftReportsChangedMissingExtraAndDependentAlias(t *testing.T) {
	p, platform := driftSnapshot(t)
	changeDriftSnapshot(t, p, "snapshot/Primitives/Value.tokens.json", func(mode map[string]any) {
		mode["base"].(map[string]any)["$value"] = 17.0
		delete(mode, "gap")
		mode["new-variable"] = map[string]any{"$type": "number", "$value": 19.0}
	})
	changeDriftSnapshot(t, p, "snapshot/Appearance/dark.tokens.json", func(mode map[string]any) {
		mode["variant"].(map[string]any)["$value"] = 4.0
	})
	report, err := CompareFigmaSnapshot(p, platform, "snapshot")
	require.NoError(t, err)
	var changes []string
	for _, difference := range report.Differences {
		changes = append(changes, difference.Token+"/"+difference.Context+"/"+difference.Kind)
		assert.NotEmpty(t, difference.File)
	}
	assert.Equal(t, []string{"alias/base/changed", "base/base/changed", "gap/base/missing", "new-variable/base/extra", "variant/appearance:dark/changed"}, changes)
}

func TestFigmaDriftRefusesUnreadableSnapshot(t *testing.T) {
	p, platform := driftSnapshot(t)
	_, err := CompareFigmaSnapshot(p, platform, "missing")
	require.ErrorContains(t, err, "missing")
	p.FS.(project.MemFS)["snapshot/Primitives/Value.tokens.json"] = "{broken"
	_, err = CompareFigmaSnapshot(p, platform, "snapshot")
	require.ErrorContains(t, err, "snapshot/Primitives/Value.tokens.json")
}

func TestFigmaDriftDetectsTypeChangeAndAliasCycle(t *testing.T) {
	p, platform := driftSnapshot(t)
	changeDriftSnapshot(t, p, "snapshot/Primitives/Value.tokens.json", func(mode map[string]any) {
		base := mode["base"].(map[string]any)
		base["$type"] = "color"
		base["$value"] = map[string]any{"colorSpace": "srgb", "components": []float64{1, 0, 0}, "alpha": 1}
	})
	report, err := CompareFigmaSnapshot(p, platform, "snapshot")
	require.NoError(t, err)
	require.Len(t, report.Differences, 2)
	assert.Equal(t, "alias", report.Differences[0].Token)
	assert.Contains(t, report.Differences[0].Detail, "type")
	assert.Equal(t, "base", report.Differences[1].Token)

	p, platform = driftSnapshot(t)
	changeDriftSnapshot(t, p, "snapshot/Primitives/Value.tokens.json", func(mode map[string]any) {
		base := mode["base"].(map[string]any)
		base["$extensions"].(map[string]any)["com.figma.aliasData"] = map[string]any{"targetVariableName": "alias", "targetVariableSetName": "Tokens"}
	})
	report, err = CompareFigmaSnapshot(p, platform, "snapshot")
	require.NoError(t, err)
	require.Len(t, report.Differences, 2)
	assert.Equal(t, "alias", report.Differences[0].Token)
	assert.Contains(t, report.Differences[0].Detail, "cannot resolve")
}

func TestFigmaDriftBudgetCoversAliasTraversal(t *testing.T) {
	records := driftVariables{"first": {{Token: "first", Alias: "second", Source: figmaVariable{Type: "number"}}}, "second": {{Token: "second"}}}
	_, err := driftAxes("first", records, nil, &driftBudget{remaining: 2})
	require.ErrorContains(t, err, "1000000 work units")
	_, err = driftResolve(&records["first"][0], records, config.Context{}, "number", 16, &driftBudget{remaining: 1})
	require.ErrorContains(t, err, "1000000 work units")
}

func TestFigmaDriftAgreesWithAppDesignExport(t *testing.T) {
	p, diagnostics, err := project.Load(os.DirFS("../../app-design"))
	require.NoError(t, err)
	require.Empty(t, diagnostics)
	platform := config.Platform{Name: "figma"}
	files, err := emit.Figma(p, platform)
	require.NoError(t, err)
	snapshot := project.MemFS{}
	for name, data := range files {
		if path.Ext(name) == ".json" {
			snapshot[path.Join("snapshot", path.Base(path.Dir(name)), path.Base(name))] = string(data)
		}
	}
	p.FS = snapshot
	report, err := CompareFigmaSnapshot(p, platform, "snapshot")
	require.NoError(t, err)
	assert.GreaterOrEqual(t, report.Compared, 272)
	assert.Empty(t, report.Differences)
}

func TestFigmaDriftDetectsChangedAliasTypeWithSameTarget(t *testing.T) {
	p, platform := driftSnapshot(t)
	changeDriftSnapshot(t, p, "snapshot/Tokens/Value.tokens.json", func(mode map[string]any) {
		alias := mode["alias"].(map[string]any)
		alias["$type"] = "color"
		alias["$value"] = map[string]any{"colorSpace": "srgb", "components": []float64{1, 0, 0}, "alpha": 1}
	})
	report, err := CompareFigmaSnapshot(p, platform, "snapshot")
	require.NoError(t, err)
	require.Len(t, report.Differences, 1)
	assert.Equal(t, "alias", report.Differences[0].Token)
	assert.Contains(t, report.Differences[0].Detail, "type")
}

func TestFigmaDriftValidatesIntermediateAliasTypes(t *testing.T) {
	records := driftVariables{
		"first":  {{Token: "first", Alias: "second", Source: figmaVariable{Type: "number"}}},
		"second": {{Token: "second", Alias: "third", Source: figmaVariable{Type: "color"}}},
		"third":  {{Token: "third", Source: figmaVariable{Type: "number"}}},
	}
	resolution, err := driftResolve(&records["first"][0], records, config.Context{}, "number", 16, &driftBudget{remaining: 100})
	require.NoError(t, err)
	assert.Nil(t, resolution.record)
	assert.Contains(t, resolution.problem, "type")
}

func TestFigmaDriftPlatformMatchesExportSelection(t *testing.T) {
	cfg := &config.Config{Platforms: []config.Platform{{Name: "web", Emit: []string{"css"}}}}
	platform, err := FigmaDriftPlatform(cfg, "")
	require.NoError(t, err)
	assert.Equal(t, "figma", platform.Name)
	cfg.Platforms = append(cfg.Platforms, config.Platform{Name: "design", Emit: []string{"figma"}})
	platform, err = FigmaDriftPlatform(cfg, "")
	require.NoError(t, err)
	assert.Equal(t, "design", platform.Name)
	cfg.Platforms = append(cfg.Platforms, config.Platform{Name: "review", Emit: []string{"figma"}})
	_, err = FigmaDriftPlatform(cfg, "")
	require.ErrorContains(t, err, "figma.platform")
	platform, err = FigmaDriftPlatform(cfg, "review")
	require.NoError(t, err)
	assert.Equal(t, "review", platform.Name)
	_, err = FigmaDriftPlatform(cfg, "web")
	require.ErrorContains(t, err, "does not emit figma")
}
