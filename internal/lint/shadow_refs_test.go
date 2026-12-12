// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package lint

import (
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"io/fs"
	"os"
	"strings"
	"testing"
)

func TestSemanticShadowChecksEachProperty(t *testing.T) {
	root := os.DirFS("../../testdata/shadow-references")
	cfg, err := fs.ReadFile(root, "airframe.yaml")
	require.NoError(t, err)
	source, err := fs.ReadFile(root, "ds/a.tokens.json")
	require.NoError(t, err)
	for _, partial := range []bool{false, true} {
		data := string(source)
		if partial {
			data = strings.Replace(data, `"blur": "{distance}"`, `"blur": {"value": 3, "unit": "px"}`, 1)
		}
		p, ds, err := project.Load(project.MemFS{"airframe.yaml": string(cfg), "ds/a.tokens.json": data})
		require.NoError(t, err)
		require.Empty(t, ds)
		result := Run(p, ds, Options{})
		var messages []string
		for _, finding := range result.Diagnostics {
			if finding.Rule == "literal-in-semantic" {
				messages = append(messages, finding.Message)
			}
		}
		if partial {
			require.Len(t, messages, 1)
			assert.Contains(t, messages[0], "[0].blur")
		} else {
			assert.Empty(t, messages)
		}
	}
}
