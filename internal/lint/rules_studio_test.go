// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package lint

import (
	"strings"
	"testing"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/emit"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/require"
)

func TestStudioUnreconciledRuleNamesDesignerChangesAndDefaultsToError(t *testing.T) {
	files := project.MemFS{
		"airframe.yaml":                    "version: 1\nplatforms:\n  studio: {emit: [tokens-studio], out: ts/tokens.json, options: {singleFile: true}}\n",
		"design-system/tokens.tokens.json": `{"gap":{"$type":"dimension","$value":{"value":4,"unit":"px"},"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`,
	}
	p, ds, err := project.Load(files)
	require.NoError(t, err)
	require.Empty(t, ds)
	out, ds := emit.Build(p, nil)
	require.Empty(t, ds)
	for name, contents := range out {
		files[name] = string(contents)
	}
	clean := lintFS(t, files, Options{})
	require.Empty(t, byRule(clean.Diagnostics, "tokens-studio-unreconciled"))
	files["ts/tokens.json"] = strings.Replace(files["ts/tokens.json"], `"4px"`, `"8px"`, 1)
	reported := byRule(lintFS(t, files, Options{}).Diagnostics, "tokens-studio-unreconciled")
	require.Len(t, reported, 1)
	require.Equal(t, diag.Error, reported[0].Severity)
	require.Equal(t, "gap", reported[0].Token)
	require.Contains(t, reported[0].Message, "reconcile tokens-studio")
	require.Equal(t, "ts/tokens.json", reported[0].File)
}
