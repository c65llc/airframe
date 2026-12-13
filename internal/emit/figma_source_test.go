// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit_test

import (
	"fmt"
	"path"
	"testing"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/format"
	"github.com/c65llc/airframe/internal/lint"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFigmaGeneratedModesDoNotBecomeCanonicalSources(t *testing.T) {
	for _, test := range []struct{ content, out string }{{"ds", ""}, {".", ""}, {"ds", "ds/native/"}, {".", "nested/figma/"}} {
		t.Run(fmt.Sprint(test), func(t *testing.T) {
			config := "version: 1\ncontent: " + test.content + "\nplatforms:\n  design:\n    emit: [figma]\n"
			if test.out != "" {
				config += "    out: " + test.out + "\n"
			}
			source := path.Join(test.content, "tokens/main.tokens.json")
			files := project.MemFS{"airframe.yaml": config, source: `{"x":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`}
			for name, data := range files {
				formatted, err := format.File(name, []byte(data))
				require.NoError(t, err)
				files[name] = string(formatted)
			}
			before, ds, err := project.Load(files)
			require.NoError(t, err)
			require.Empty(t, ds)
			generated, ds := emit.Build(before, nil)
			require.Empty(t, ds)
			for name, data := range generated {
				files[name] = string(data)
			}
			after, ds, err := project.Load(files)
			require.NoError(t, err)
			require.Empty(t, ds)
			require.NotNil(t, after)
			assert.Equal(t, before.TokenFiles, after.TokenFiles)
			assert.Equal(t, before.Tokens.Tokens, after.Tokens.Tokens)
			result := lint.Run(after, ds, lint.Options{})
			for _, finding := range result.Diagnostics {
				assert.NotEqual(t, diag.Error, finding.Severity, "%+v", finding)
			}
		})
	}
}

func TestFigmaBuildRefusesOverwritingCanonicalSource(t *testing.T) {
	files := project.MemFS{"airframe.yaml": "version: 1\ncontent: ds\nplatforms:\n  design: {emit: [figma]}\n", "ds/generated/figma/Primitives/Value.tokens.json": `{"x":{"$type":"number","$value":1,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`}
	p, ds, err := project.Load(files)
	require.NoError(t, err)
	require.Empty(t, ds)
	generated, ds := emit.Build(p, nil)
	require.NotEmpty(t, ds)
	assert.NotContains(t, generated, "ds/generated/figma/Primitives/Value.tokens.json")
	assert.Contains(t, ds[0].Message, "source")
}
