// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	componentmodel "github.com/c65llc/airframe/internal/component"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/require"
)

func TestRuntimeContractsEmitTypedDefaultsPresetsAndOverrides(t *testing.T) {
	c := &componentmodel.Contract{
		Properties: map[string]componentmodel.Property{
			"result": {Type: "string", Default: "Café 🐟\f$"},
			"mode":   {Type: "enum", Default: "read-only", Values: []string{"read-only", "default"}},
			"count":  {Type: "integer", Default: 0},
		},
		States: map[string]map[string]any{"empty": {"result": ""}},
		Events: map[string][]string{"commit": {"result"}},
	}
	p := &project.Project{Components: map[string]*componentmodel.Component{"outline-row": {Contract: c}}}
	require.Equal(t, `"\\f"`, contractLiteral(`\f`, true))
	swift, kotlin := runtimeContracts(p, false), runtimeContracts(p, true)
	require.Contains(t, swift, "public enum ModeValue: String")
	require.Contains(t, swift, "if let result { _result.result = result }")
	require.Contains(t, kotlin, "result = result ?: _preset.result")
	require.Contains(t, kotlin, `\u000C\$`)
	require.Contains(t, kotlin, "count: Long = 0L")
	require.Contains(t, kotlin, "public enum class Event { Commit }")
	if compiler, err := exec.LookPath("swiftc"); err == nil {
		file := filepath.Join(t.TempDir(), "Contracts.swift")
		require.NoError(t, os.WriteFile(file, []byte(swift), 0600))
		output, err := exec.Command(compiler, "-typecheck", file).CombinedOutput()
		require.NoError(t, err, "%s", output)
	}
	if compiler, err := exec.LookPath("kotlinc"); err == nil {
		dir := t.TempDir()
		file := filepath.Join(dir, "Contracts.kt")
		require.NoError(t, os.WriteFile(file, []byte(kotlin), 0600))
		output, err := exec.Command(compiler, file, "-d", filepath.Join(dir, "out")).CombinedOutput()
		require.NoError(t, err, "%s", output)
	}
}
