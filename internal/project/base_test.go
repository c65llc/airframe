// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package project

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
)

func TestUnsupportedBase(t *testing.T) {
	assert.IsType(t, Unsupported{}, DefaultBase)
	fsys, info, ds := DefaultBase.Base(&config.Extends{Name: "reef", Repo: "https://x", Commit: "c", Line: 4}, "")
	assert.Nil(t, fsys)
	assert.Equal(t, BaseInfo{}, info)
	require.Len(t, ds, 1)
	assert.Equal(t, diag.Diagnostic{
		Rule: "extends-unsupported", Severity: diag.Error, File: config.File, Path: "extends", Line: 4,
		Message: "extends needs git, which this build of Airframe does not have; run the airframe CLI",
		Docs:    diag.DocsURL("extends-unsupported"),
	}, ds[0])
}
