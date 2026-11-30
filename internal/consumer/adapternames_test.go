// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package consumer

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/config"
)

// config.AdapterNames is what retired.yaml spellings are keyed by; it must
// name exactly the adapters this package has.
func TestAdapterNamesMatchConfig(t *testing.T) {
	var got []string
	for _, a := range adapters {
		if !slices.Contains(got, a.name) {
			got = append(got, a.name)
		}
	}
	assert.ElementsMatch(t, config.AdapterNames, got)
}

// Every adapter reports where its references open and the characters that
// trigger completion there, so an adapter added later gets completion
// without the editor learning its syntax; and every stem Spelling gives
// is built from those opens, and starts the spelling it completes.
func TestEveryAdapterReportsOpeners(t *testing.T) {
	cfg := &config.Config{}
	got := Openers()
	var names []string
	for _, o := range got {
		names = append(names, o.Adapter)
		assert.NotEmpty(t, o.Extensions, o.Adapter)
		assert.NotEmpty(t, o.Opens, o.Adapter)
		assert.NotEmpty(t, o.Triggers, o.Adapter)
		for _, open := range o.Opens {
			assert.NotEmpty(t, open, o.Adapter)
			last := []rune(open)[len([]rune(open))-1]
			assert.Contains(t, o.Triggers, string(last), "%s: %q", o.Adapter, open)
		}
		for _, ext := range o.Extensions {
			assert.Equal(t, o.Adapter, adapters[ext].name, ext)
		}
		name := "Name"
		if adapterNamed(o.Adapter).format == "css" {
			name = "--name" // css names are custom properties
		}
		for _, themed := range []bool{false, true} {
			spelling, stems := Spelling(cfg, o.Adapter, name, themed)
			require.NotEmpty(t, stems, o.Adapter)
			assert.True(t, slices.ContainsFunc(stems, func(s string) bool { return strings.HasPrefix(spelling, s) }), "%s: %q opens with none of %q", o.Adapter, spelling, stems)
			for _, s := range stems {
				assert.True(t, slices.ContainsFunc(o.Opens, func(open string) bool { return strings.HasSuffix(s, open) }), "%s: stem %q ends with none of %q", o.Adapter, s, o.Opens)
			}
		}
	}
	assert.Equal(t, config.AdapterNames, names)

	w := WrapperOpener()
	assert.NotEmpty(t, w.Opens)
	assert.NotEmpty(t, w.Triggers)
	assert.True(t, slices.ContainsFunc(w.Opens, func(open string) bool { return strings.HasSuffix(WrapperStem("theme"), open) }))
}

// The triggers are the opens' last characters, each once, in order.
func TestOpenersTriggers(t *testing.T) {
	byName := map[string]Opener{}
	for _, o := range Openers() {
		byName[o.Adapter] = o
	}
	assert.Equal(t, []string{"var(--"}, byName["css"].Opens)
	assert.Equal(t, []string{"-"}, byName["css"].Triggers)
	assert.Equal(t, []string{"."}, byName["swift"].Triggers)
	assert.Equal(t, []string{"{ThemeResource ", "{StaticResource "}, byName["xaml"].Opens)
	assert.Equal(t, []string{" "}, byName["xaml"].Triggers)
	assert.Equal(t, []string{`"`}, byName["cs"].Triggers)
	assert.Contains(t, byName["css"].Extensions, ".tsx")
	assert.Equal(t, []string{".kt", ".kts"}, byName["kotlin"].Extensions)
}
