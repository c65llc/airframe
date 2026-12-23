// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package project_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/report"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOwnedReadIncludesActualNativeComponentReportConsumers(t *testing.T) {
	source := os.DirFS(filepath.Join("..", "..", "testdata", "consumers"))
	var answer report.Component
	inputs, err := project.ReadWith(source, project.Unsupported{}, "", func(p *project.Project, _ []diag.Diagnostic) error {
		var err error
		answer, err = report.DescribeComponent(p, p.Components["button"])
		return err
	})
	require.NoError(t, err)
	assert.NotEmpty(t, answer.Consumers["apple"])
	assert.NotEmpty(t, answer.Consumers["android"])
	require.Len(t, inputs.Sources, 1)
	captured := map[string]bool{}
	for _, observation := range inputs.Sources[0].Observations {
		if observation.Kind == "file" {
			captured[observation.Path] = true
		}
	}
	assert.True(t, captured["apple/Sources/ButtonStyle.swift"])
	assert.True(t, captured["android/src/button/Button.kt"])
}
