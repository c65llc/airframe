// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"strings"
	"testing"
)

func TestStudioImportsSingleSourceArithmeticAcrossThemes(t *testing.T) {
	source := strings.Replace(studioExample, `"value":"{space.unit}"`, `"value":"{space.unit} * 2"`, 1)
	source = strings.Replace(source, `"dark": {"surface"`, `"dark": {"space":{"unit":{"type":"spacing","value":"8px"}},"surface"`, 1)
	result, err := ImportTokensStudio(project.MemFS{"tokens.json": source}, "tokens.json", nil, StudioOptions{})
	require.NoError(t, err)
	files := project.MemFS{}
	for name, data := range result.Files {
		files[name] = string(data)
	}
	p, ds, err := project.Load(files)
	require.NoError(t, err)
	require.Empty(t, ds)
	require.NotNil(t, p.Tokens.Tokens["gap"].Default.Calculate)
	assert.Equal(t, "value * 2", p.Tokens.Tokens["gap"].Default.Calculate.Expression())
	for _, tc := range []struct {
		mode string
		want float64
	}{{"light", 8}, {"dark", 16}} {
		value, err := p.Tokens.Resolve("gap", config.Context{"appearance": tc.mode})
		require.NoError(t, err)
		assert.Equal(t, tokens.Dim{V: tc.want, Unit: "px"}, value.Lit)
	}
	assert.Equal(t, 10, result.Comparisons)
}

func TestStudioRefusesUnsupportedArithmeticWithoutFiles(t *testing.T) {
	for _, expression := range []string{"{space.unit} + {gray.100}", "{space.unit} / 0", "{space.unit} + value", "min({space.unit}, value)", "{broken * 2", "{space.unit} + 2", "{space.unit} * process(2)", "{space.unit} + {space.unit} }"} {
		source := strings.Replace(studioExample, `"value":"{space.unit}"`, `"value":"`+expression+`"`, 1)
		result, err := ImportTokensStudio(project.MemFS{"tokens.json": source}, "tokens.json", nil, StudioOptions{})
		require.Error(t, err, expression)
		assert.Empty(t, result.Files)
	}
}

func TestStudioRefusesDescriptionsThatDifferByTheme(t *testing.T) {
	source := strings.Replace(studioExample, `"dark": {"surface"`, `"dark": {"gap":{"type":"spacing","value":"{space.unit}","description":"Other description"},"surface"`, 1)
	result, err := ImportTokensStudio(project.MemFS{"tokens.json": source}, "tokens.json", nil, StudioOptions{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "description")
	assert.Empty(t, result.Files)
}

func TestStudioCalculationsKeepRepeatedSourcesAndDurationUnits(t *testing.T) {
	source := `{"core":{"base":{"type":"number","value":2},"square":{"type":"number","value":"{base} * {base}"},"delay":{"type":"duration","value":"0.4s"},"fast":{"type":"duration","value":"{delay} / 2"}}}`
	result, err := ImportTokensStudio(project.MemFS{"tokens.json": source}, "tokens.json", nil, StudioOptions{})
	require.NoError(t, err)
	files := project.MemFS{}
	for name, data := range result.Files {
		files[name] = string(data)
	}
	p, ds, err := project.Load(files)
	require.NoError(t, err)
	require.Empty(t, ds)
	square, err := p.Tokens.Resolve("square", nil)
	require.NoError(t, err)
	assert.Equal(t, 4.0, square.Lit)
	fast, err := p.Tokens.Resolve("fast", nil)
	require.NoError(t, err)
	assert.Equal(t, tokens.Duration{V: 0.2, Unit: "s"}, fast.Lit)
}

func TestStudioImportsArithmeticFromATokenNamedValue(t *testing.T) {
	source := `{"global":{"value":{"$type":"number","$value":2},"result":{"$type":"number","$value":"max({value} * 2, 1)"}}}`
	imported, err := ImportTokensStudio(project.MemFS{"tokens.json": source}, "tokens.json", nil, StudioOptions{})
	require.NoError(t, err)
	files := project.MemFS{}
	for name, data := range imported.Files {
		files[name] = string(data)
	}
	p, findings, err := project.Load(files)
	require.NoError(t, err)
	require.Empty(t, findings)
	result, err := p.Tokens.Resolve("result", nil)
	require.NoError(t, err)
	assert.Equal(t, float64(4), result.Lit)
}
