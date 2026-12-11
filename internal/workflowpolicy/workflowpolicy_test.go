// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC
package workflowpolicy

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestValidationWorkflowsRouteMacOSToOrganizationRunners(t *testing.T) {
	root, err := os.OpenRoot("../..")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	})
	paths, err := fs.Glob(root.FS(), ".github/workflows/*.yml")
	if err != nil || len(paths) == 0 {
		t.Fatalf("read workflows: %v", err)
	}
	for _, path := range paths {
		switch filepath.Base(path) {
		case "ci.yml", "action-test.yml", "action-release-test.yml", "site.yml":
		default:
			continue
		}
		data, err := root.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var workflow struct {
			Jobs map[string]struct {
				RunsOn   any    `yaml:"runs-on"`
				Uses     string `yaml:"uses"`
				If       string `yaml:"if"`
				Strategy struct {
					Matrix struct {
						OS      []string `yaml:"os"`
						Include []struct {
							OS string `yaml:"os"`
						} `yaml:"include"`
					} `yaml:"matrix"`
				} `yaml:"strategy"`
			} `yaml:"jobs"`
		}
		if err := yaml.Unmarshal(data, &workflow); err != nil {
			t.Fatal(err)
		}
		for name, job := range workflow.Jobs {
			if job.Uses != "" {
				continue
			}
			selfHosted := false
			valid := false
			switch runner := job.RunsOn.(type) {
			case string:
				valid = runner == "ubuntu-latest" || runner == "ubuntu-22.04" || runner == "windows-latest"
				if runner == "${{ matrix.os }}" {
					valid = true
					if strings.Contains(job.If, "github.event.pull_request.head.repo.full_name") {
						t.Errorf("%s job %s: keep hosted validation available to forks", path, name)
					}
					systems := append([]string{}, job.Strategy.Matrix.OS...)
					for _, row := range job.Strategy.Matrix.Include {
						systems = append(systems, row.OS)
					}
					if len(systems) == 0 {
						t.Errorf("%s job %s: missing platform matrix", path, name)
					}
					for _, system := range systems {
						if system != "ubuntu-latest" && system != "ubuntu-22.04" && system != "windows-latest" {
							t.Errorf("%s job %s: unsupported platform runner %s", path, name, system)
						}
					}
				}
			case []any:
				valid = len(runner) == 3 && runner[0] == "self-hosted" && runner[1] == "macOS" && runner[2] == "ARM64"
				selfHosted = true
			}
			if !valid {
				t.Errorf("%s job %s: use the organization macOS pool and GitHub-hosted Linux/Windows", path, name)
			}
			if selfHosted && !strings.Contains(job.If, "github.event.pull_request.head.repo.full_name == github.repository") {
				t.Errorf("%s job %s: restrict self-hosted execution to same-repository PRs", path, name)
			}
		}
	}
}
