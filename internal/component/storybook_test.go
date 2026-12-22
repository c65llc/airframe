// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package component

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStorybookMappingValidatesFrameworkExportAndStoryPath(t *testing.T) {
	for _, example := range []StorybookMapping{
		{Framework: "react", Component: "Button", Stories: "stories/Button.stories.tsx"},
		{Framework: "web-components", Component: "airframe-button", Stories: "stories/button.stories.ts"},
		{Framework: "vue3", Component: "default", Stories: "stories/Button.stories.ts"},
		{Framework: "svelte", Component: "Button", Stories: "examples/my stories/Button.stories.js"},
	} {
		input := fmt.Sprintf("id: tabstrip\nshared: true\nstorybook: {framework: %s, component: %s, stories: %s}\n", example.Framework, example.Component, strconv.Quote(example.Stories))
		c := mustParse(t, input)
		require.NotNil(t, c.Storybook)
		assert.Equal(t, example, *c.Storybook)
	}
	for _, example := range []struct{ framework, component, stories string }{
		{"unknown", "Button", "stories/Button.stories.ts"},
		{"react", "x; doThing()", "story.stories.ts"},
		{"web-components", "button", "story.stories.ts"},
		{"web-components", "Bad-Tag", "story.stories.ts"},
		{"react", "Button", "../story.stories.ts"},
		{"react", "Button", "/story.stories.ts"},
		{"react", "Button", `C:\\story.stories.ts`},
		{"react", "Button", "src/Button.tsx"},
		{"react", "Button", "src/first\nsecond.stories.ts"},
	} {
		input := fmt.Sprintf("id: tabstrip\nshared: true\nstorybook: {framework: %s, component: %s, stories: %s}\n", strconv.Quote(example.framework), strconv.Quote(example.component), strconv.Quote(example.stories))
		c, findings := Parse(file, []byte(input))
		require.Nil(t, c, example)
		require.NotEmpty(t, findings, example)
		assert.Contains(t, findings[0].Path, "storybook")
	}
}

func TestStorybookMappingIsLocalWhenComponentExtendsBase(t *testing.T) {
	base := mustParse(t, "id: tabstrip\nshared: true\nstorybook: {framework: react, component: Tabstrip, stories: base/Tabstrip.stories.tsx}\n")
	inherited := FromBase(base)
	assert.Nil(t, inherited.Storybook)
	local, ds := Over(inherited, file, []byte("id: tabstrip\n"))
	require.Empty(t, ds)
	assert.Nil(t, local.Storybook)
	local, ds = Over(inherited, file, []byte("id: tabstrip\nstorybook: {framework: web-components, component: app-tabstrip, stories: app/Tabstrip.stories.ts}\n"))
	require.Empty(t, ds)
	require.NotNil(t, local.Storybook)
	assert.Equal(t, "app/Tabstrip.stories.ts", local.Storybook.Stories)
	assert.Equal(t, "base/Tabstrip.stories.tsx", base.Storybook.Stories)
}
