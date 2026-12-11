// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
package workflowpolicy

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestCIGatePreservesHostedForkValidationAndRequiresTrustedMacResults(t *testing.T) {
	root, err := os.OpenRoot("../..")
	if err != nil {
		t.Fatal(err)
	}
	data, err := root.ReadFile(".github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	if err := root.Close(); err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		Jobs map[string]struct {
			Needs any `yaml:"needs"`
			Steps []struct {
				Run string `yaml:"run"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(data, &workflow); err != nil {
		t.Fatal(err)
	}
	gate := workflow.Jobs["ci-gate"]
	macJobs := []string{"test-macos", "desktop-macos", "desktop-bundle-macos"}
	if _, exists := workflow.Jobs["vscode-macos"]; exists {
		macJobs = append(macJobs, "vscode-macos")
	}
	for _, name := range macJobs {
		found := false
		for _, need := range gate.Needs.([]any) {
			if need == name {
				found = true
			}
		}
		if !found {
			t.Errorf("CI Gate must wait for %s", name)
		}
	}
	if len(gate.Steps) != 1 {
		t.Fatalf("expected one gate script, got %d", len(gate.Steps))
	}
	for _, tc := range []struct {
		name   string
		values map[string]string
		pass   bool
	}{
		{"trusted complete", nil, true},
		{"fork hosted success", map[string]string{"MACOS_REQUIRED": "false", "MACOS_TEST_RESULT": "skipped", "MACOS_VSCODE_RESULT": "skipped", "MACOS_DESKTOP_RESULT": "skipped", "MACOS_BUNDLE_RESULT": "skipped"}, true},
		{"hosted failure", map[string]string{"LANE_RESULTS": "success failure"}, false},
		{"fork hosted failure", map[string]string{"LANE_RESULTS": "success failure", "MACOS_REQUIRED": "false", "MACOS_TEST_RESULT": "skipped", "MACOS_VSCODE_RESULT": "skipped", "MACOS_DESKTOP_RESULT": "skipped", "MACOS_BUNDLE_RESULT": "skipped"}, false},
		{"mac test failure", map[string]string{"MACOS_TEST_RESULT": "failure"}, false},
		{"wanted mac lane skipped", map[string]string{"MACOS_DESKTOP_RESULT": "skipped"}, false},
		{"unwanted mac lanes skipped", map[string]string{"MACOS_VSCODE_WANTED": "false", "MACOS_VSCODE_RESULT": "skipped", "MACOS_DESKTOP_WANTED": "false", "MACOS_DESKTOP_RESULT": "skipped", "MACOS_BUNDLE_WANTED": "false", "MACOS_BUNDLE_RESULT": "skipped"}, true},
		{"fork must not use mac", map[string]string{"MACOS_REQUIRED": "false"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			values := map[string]string{
				"LANE_RESULTS":  "success success success success success success",
				"BUNDLE_RESULT": "success", "BUNDLES_WANTED": "true", "SITE_RESULT": "skipped", "SITE_WANTED": "false",
				"VSCODE_RESULT": "success", "VSCODE_WANTED": "true", "DESKTOP_RESULT": "success", "DESKTOP_WANTED": "true", "DESKTOP_BUNDLE_RESULT": "success", "DESKTOP_BUNDLE_WANTED": "true",
				"MACOS_REQUIRED": "true", "MACOS_TEST_RESULT": "success", "MACOS_VSCODE_RESULT": "success", "MACOS_VSCODE_WANTED": "true", "MACOS_DESKTOP_RESULT": "success", "MACOS_DESKTOP_WANTED": "true", "MACOS_BUNDLE_RESULT": "success", "MACOS_BUNDLE_WANTED": "true",
			}
			for key, value := range tc.values {
				values[key] = value
			}
			cmd := exec.Command("bash")
			cmd.Stdin = strings.NewReader(gate.Steps[0].Run)
			cmd.Env = os.Environ()
			for key, value := range values {
				cmd.Env = append(cmd.Env, key+"="+value)
			}
			output, err := cmd.CombinedOutput()
			if (err == nil) != tc.pass {
				t.Fatalf("gate result=%v want pass=%v: %s", err, tc.pass, output)
			}
		})
	}
}
