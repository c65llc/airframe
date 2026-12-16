// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"encoding/json"
	"fmt"
	componentmodel "github.com/c65llc/airframe/internal/component"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/require"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type nativeAssignmentCase struct {
	Name        string
	Assignments []struct {
		Name, Kind string
		Value      any
	}
	State string
	Want  *struct {
		Count, Text, Mode string
		Enabled           bool
	}
	Error *struct{ Code, Property string }
}

func assignmentFixture(t *testing.T) (*project.Project, []nativeAssignmentCase) {
	t.Helper()
	minimum := float64(1)
	c := &componentmodel.Contract{Properties: map[string]componentmodel.Property{
		"count":   {Type: "integer", Default: 3, Minimum: &minimum},
		"enabled": {Type: "boolean", Default: true},
		"text":    {Type: "string", Default: "default"},
		"mode":    {Type: "enum", Default: "read-only", Values: []string{"read-only", "ready", "café"}},
	}, States: map[string]map[string]any{"empty": {"text": ""}}}
	require.NoError(t, c.Validate())
	p := &project.Project{Components: map[string]*componentmodel.Component{"row": {Contract: c}}}
	data, err := os.ReadFile("testdata/native-assignments.json")
	require.NoError(t, err)
	var cases []nativeAssignmentCase
	require.NoError(t, json.Unmarshal(data, &cases))
	return p, cases
}

func runNativeAssignmentConsumer(t *testing.T, p *project.Project, body string, kotlin bool) {
	t.Helper()
	compiler, extension := "swiftc", ".swift"
	if kotlin {
		compiler, extension = "kotlinc", ".kt"
	}
	path, err := exec.LookPath(compiler)
	if err != nil {
		if runtime.GOOS == "darwin" {
			require.NoError(t, err, "macOS native consumer compiler is required")
		}
		t.Log("native compiler unavailable; portable source assertions run separately")
		return
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "Main"+extension)
	binary := filepath.Join(dir, "consumer")
	require.NoError(t, os.WriteFile(file, []byte(runtimeContracts(p, kotlin)+body), 0600))
	args := []string{file, "-o", binary}
	if kotlin {
		args = []string{file, "-d", binary}
	}
	output, err := exec.Command(path, args...).CombinedOutput()
	require.NoError(t, err, "%s", output)
	command := exec.Command(binary)
	if kotlin {
		command = exec.Command("kotlin", "-classpath", binary, "MainKt")
	}
	output, err = command.CombinedOutput()
	require.NoError(t, err, "%s", output)
	require.Equal(t, "assignments-ok\n", string(output))
}

func TestSwiftAssignmentResolverExecutesSharedCases(t *testing.T) {
	p, cases := assignmentFixture(t)
	require.Contains(t, runtimeContracts(p, false), "public static func resolveAssignments(")
	var body strings.Builder
	for _, c := range cases {
		assignments := []string{}
		for _, a := range c.Assignments {
			tag := a.Kind
			if tag == "enum" {
				tag = "enumeration"
			}
			value := contractLiteral(a.Value, false)
			if a.Kind == "integer" {
				value = a.Value.(string)
			}
			assignments = append(assignments, fmt.Sprintf(".init(name: %s, value: .%s(%s))", contractLiteral(a.Name, false), tag, value))
		}
		state := "nil"
		if c.State != "" {
			state = "." + SwiftIdent(Camel(c.State))
		}
		fmt.Fprintf(&body, "do {\n let inputs: [ComponentContracts.State.Assignment] = [%s]\n", strings.Join(assignments, ","))
		fmt.Fprintf(&body, " do {\n let value = try ComponentContracts.Row.resolveAssignments(inputs, state: %s)\n", state)
		if c.Error != nil {
			fmt.Fprintf(&body, " preconditionFailure(%s)\n", contractLiteral(c.Name+": expected refusal", false))
		} else {
			fmt.Fprintf(&body, " precondition(value.count == %s && value.enabled == %t)\n", c.Want.Count, c.Want.Enabled)
			fmt.Fprintf(&body, " precondition(value.text.utf8.elementsEqual(%s.utf8))\n precondition(value.mode.rawValue.utf8.elementsEqual(%s.utf8))\n", contractLiteral(c.Want.Text, false), contractLiteral(c.Want.Mode, false))
		}
		body.WriteString(" } catch let failure as ComponentContracts.State.Failure {\n")
		if c.Error == nil {
			body.WriteString(" preconditionFailure(failure.description)\n")
		} else {
			fmt.Fprintf(&body, " precondition(failure.component == \"row\" && failure.property == %s && failure.code.rawValue == %s)\n", contractLiteral(c.Error.Property, false), contractLiteral(c.Error.Code, false))
		}
		body.WriteString(" }\n precondition(ComponentContracts.Row().count == 3)\n}\n")
	}
	body.WriteString("let plain = try ComponentContracts.Plain.resolveAssignments([])\nprecondition(plain.text == \"plain\")\nprint(\"assignments-ok\")\n")
	p.Components["plain"] = &componentmodel.Component{Contract: &componentmodel.Contract{Properties: map[string]componentmodel.Property{"text": {Type: "string", Default: "plain"}}}}
	runNativeAssignmentConsumer(t, p, body.String(), false)
}

func TestSwiftAssignmentResolverSupportsEmptyContracts(t *testing.T) {
	p := &project.Project{Components: map[string]*componentmodel.Component{"marker": {Contract: &componentmodel.Contract{}}}}
	runNativeAssignmentConsumer(t, p, `
let marker = try ComponentContracts.Marker.resolveAssignments([])
_ = marker
do {
 _ = try ComponentContracts.Marker.resolveAssignments([.init(name: "text", value: .string("no"))])
 preconditionFailure("unknown assignment accepted")
} catch let failure as ComponentContracts.State.Failure {
 precondition(failure.code == .unknownProperty)
}
print("assignments-ok")
`, false)
}
