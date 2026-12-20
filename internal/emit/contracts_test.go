// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	componentmodel "github.com/c65llc/airframe/internal/component"
	"github.com/c65llc/airframe/internal/config"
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
	swift, kotlin := runtimeContracts(p, false, nativeContractMotion{}), runtimeContracts(p, true, nativeContractMotion{})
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

func TestNativeContractNamesRejectCollisionsAndBuiltinShadowing(t *testing.T) {
	base := func() *componentmodel.Contract {
		return &componentmodel.Contract{Properties: map[string]componentmodel.Property{"text": {Type: "string", Default: ""}}}
	}
	cases := map[string]map[string]*componentmodel.Component{}
	for _, id := range []string{"string", "bool", "long", "any", "equatable", "state"} {
		cases[id] = map[string]*componentmodel.Component{id: {Contract: base()}}
	}
	cases["components"] = map[string]*componentmodel.Component{"level-1": {Contract: base()}, "level1": {Contract: base()}}
	enum := base()
	enum.Properties["mode"] = componentmodel.Property{Type: "enum", Default: "level-1", Values: []string{"level-1", "level1"}}
	cases["enum"] = map[string]*componentmodel.Component{"row": {Contract: enum}}
	state := base()
	state.States = map[string]map[string]any{"level-1": {}, "level1": {}}
	cases["states"] = map[string]*componentmodel.Component{"row": {Contract: state}}
	event := base()
	event.Events = map[string][]string{"level-1": {}, "level1": {}}
	cases["events"] = map[string]*componentmodel.Component{"row": {Contract: event}}
	for name, components := range cases {
		t.Run(name, func(t *testing.T) {
			p := &project.Project{Components: components}
			require.ErrorContains(t, validateContracts(p, "swift"), "contract")
			_, err := Swift(p, config.Platform{})
			require.ErrorContains(t, err, "contract")
			_, err = Kotlin(p, config.Platform{})
			require.ErrorContains(t, err, "contract")
		})
	}
}

func TestContractContainerCannotShadowConfiguredTokenType(t *testing.T) {
	for _, format := range []string{"swift", "kotlin"} {
		t.Run(format, func(t *testing.T) {
			var p *project.Project
			var platform config.Platform
			emitter := Swift
			if format == "swift" {
				p = loadFS(t, memFS(t, appleDir))
				platform = applePlatform(t, p)
			} else {
				p = loadFS(t, memFS(t, androidDir))
				platform = androidPlatform(t, p)
				emitter = Kotlin
			}
			p.Config.Naming = map[string]string{format: "ComponentContracts.{camel}"}
			p.Components = map[string]*componentmodel.Component{"row": {Contract: &componentmodel.Contract{Properties: map[string]componentmodel.Property{"text": {Type: "string", Default: ""}}}}}
			_, err := emitter(p, platform)
			require.ErrorContains(t, err, "ComponentContracts")
			delete(p.Components, "row")
			_, err = emitter(p, platform)
			require.NoError(t, err, "namespace remains valid when no contract is emitted")
		})
	}
}

func TestSwiftContractRejectsReservedMetatypeName(t *testing.T) {
	p := loadFS(t, memFS(t, appleDir))
	p.Components = map[string]*componentmodel.Component{"protocol": {Contract: &componentmodel.Contract{Properties: map[string]componentmodel.Property{"text": {Type: "string", Default: ""}}}}}
	_, err := Swift(p, applePlatform(t, p))
	require.ErrorContains(t, err, "Protocol")
}

func TestSwiftContractRejectsSynthesizedCaseIterableMember(t *testing.T) {
	for _, kind := range []string{"property", "state", "event"} {
		t.Run(kind, func(t *testing.T) {
			p := loadFS(t, memFS(t, appleDir))
			contract := &componentmodel.Contract{Properties: map[string]componentmodel.Property{"text": {Type: "string", Default: ""}}}
			switch kind {
			case "property":
				contract.Properties["mode"] = componentmodel.Property{Type: "enum", Default: "all-cases", Values: []string{"all-cases"}}
			case "state":
				contract.States = map[string]map[string]any{"all-cases": {}}
			case "event":
				contract.Events = map[string][]string{"all-cases": {}}
			}
			p.Components = map[string]*componentmodel.Component{"row": {Contract: contract}}
			_, err := Swift(p, applePlatform(t, p))
			require.ErrorContains(t, err, "allCases")
			require.ErrorContains(t, err, "rename")
			_, err = Kotlin(p, config.Platform{})
			require.NoError(t, err, "Kotlin's AllCases case has no synthesized-member conflict")
			require.Contains(t, runtimeContracts(p, true, nativeContractMotion{}), "AllCases")
		})
	}
}

func TestConfiguredTokenTypeCannotShadowContractBuiltins(t *testing.T) {
	for _, tc := range []struct{ format, name string }{{"swift", "Int"}, {"kotlin", "Long"}, {"kotlin", "Boolean"}, {"kotlin", "String"}} {
		t.Run(tc.format+tc.name, func(t *testing.T) {
			p := loadFS(t, memFS(t, appleDir))
			platform := applePlatform(t, p)
			emitter := Swift
			if tc.format == "kotlin" {
				p = loadFS(t, memFS(t, androidDir))
				platform = androidPlatform(t, p)
				emitter = Kotlin
			}
			p.Config.Naming = map[string]string{tc.format: tc.name + ".{camel}"}
			p.Components = map[string]*componentmodel.Component{"row": {Contract: &componentmodel.Contract{Properties: map[string]componentmodel.Property{
				"count": {Type: "integer", Default: 0}, "enabled": {Type: "boolean", Default: true}, "text": {Type: "string", Default: ""},
			}}}}
			_, err := emitter(p, platform)
			require.ErrorContains(t, err, tc.name)
			require.ErrorContains(t, err, "contract")
			delete(p.Components, "row")
			_, err = emitter(p, platform)
			require.NoError(t, err, "existing token-only naming is unchanged")
		})
	}
}

func TestNativeComponentTypesRejectInvalidConvertedIdentifiers(t *testing.T) {
	for _, id := range []string{"123-row", "row.name", "🐟"} {
		t.Run(id, func(t *testing.T) {
			p := loadFS(t, memFS(t, androidDir))
			p.Components = map[string]*componentmodel.Component{id: {Contract: &componentmodel.Contract{Properties: map[string]componentmodel.Property{"text": {Type: "string", Default: ""}}}}}
			_, err := Kotlin(p, androidPlatform(t, p))
			require.ErrorContains(t, err, "contract")
			require.ErrorContains(t, err, "component ID")
		})
	}
}

func TestRuntimeAssignmentModelsAreAdditive(t *testing.T) {
	p := &project.Project{Components: map[string]*componentmodel.Component{"row": {Contract: &componentmodel.Contract{Properties: map[string]componentmodel.Property{"text": {Type: "string", Default: ""}}}}}}
	for _, kotlin := range []bool{false, true} {
		output := runtimeContracts(p, kotlin, nativeContractMotion{})
		for _, name := range []string{"State", "Value", "Assignment", "Failure", "unknown-property", "duplicate-property", "wrong-type", "integer-range", "below-minimum", "invalid-enum"} {
			require.Contains(t, output, name)
		}
	}
	require.Empty(t, runtimeContracts(&project.Project{}, false, nativeContractMotion{}))
	require.Empty(t, runtimeContracts(&project.Project{}, true, nativeContractMotion{}))
}

func TestGeneratedAssignmentModelsExecute(t *testing.T) {
	p := &project.Project{Components: map[string]*componentmodel.Component{"row": {Contract: &componentmodel.Contract{Properties: map[string]componentmodel.Property{"text": {Type: "string", Default: ""}}}}}}
	consumers := []struct {
		compiler, extension, source string
		kotlin                      bool
	}{
		{"swiftc", ".swift", `
let assignments = [ComponentContracts.State.Assignment(name: "text", value: .string("Café 🐟"))]
precondition(assignments[0].name == "text")
if case .string(let value) = assignments[0].value { precondition(value == "Café 🐟") } else { fatalError("wrong tag") }
let failure = ComponentContracts.State.Failure(component: "row", property: "text", code: .wrongType)
precondition(failure.component == "row" && failure.property == "text")
precondition(failure.code.rawValue == "wrong-type")
precondition(failure.description.contains("retry") && failure.description.contains("text"))
print("models-ok", terminator: "")
`, false},
		{"kotlinc", ".kt", `
fun main() {
 val assignments = listOf(ComponentContracts.State.Assignment("text", ComponentContracts.State.Value.Text("Café 🐟")))
 check(assignments[0].name == "text")
 check((assignments[0].value as ComponentContracts.State.Value.Text).value == "Café 🐟")
 val failure = ComponentContracts.State.Failure("row", "text", ComponentContracts.State.FailureCode.WrongType)
 check(failure.component == "row" && failure.property == "text")
 check(failure.code.value == "wrong-type")
 check(failure.message!!.contains("retry") && failure.message!!.contains("text"))
 print("models-ok")
}
`, true},
	}
	for _, consumer := range consumers {
		t.Run(consumer.compiler, func(t *testing.T) {
			compiler, err := exec.LookPath(consumer.compiler)
			if err != nil {
				if runtime.GOOS == "darwin" {
					require.NoError(t, err, "macOS native consumer compiler is required")
				}
				t.Log("native compiler unavailable on this platform; portable emission tests run separately")
				return
			}
			dir := t.TempDir()
			file := filepath.Join(dir, "Main"+consumer.extension)
			require.NoError(t, os.WriteFile(file, []byte(runtimeContracts(p, consumer.kotlin, nativeContractMotion{})+consumer.source), 0600))
			binary := filepath.Join(dir, "consumer")
			args := []string{file, "-o", binary}
			if consumer.kotlin {
				args = []string{file, "-d", binary}
			}
			output, err := exec.Command(compiler, args...).CombinedOutput()
			require.NoError(t, err, "%s", output)
			var run *exec.Cmd
			if consumer.kotlin {
				run = exec.Command("kotlin", "-classpath", binary, "MainKt")
			} else {
				run = exec.Command(binary)
			}
			var diagnostics bytes.Buffer
			run.Stderr = &diagnostics
			output, err = run.Output()
			require.NoError(t, err, "stdout: %s\nstderr: %s", output, diagnostics.String())
			require.Equal(t, "models-ok", string(output))
		})
	}
}

func TestNativeContractsRejectStandardModuleShadowing(t *testing.T) {
	p := &project.Project{Components: map[string]*componentmodel.Component{"swift": {Contract: &componentmodel.Contract{Properties: map[string]componentmodel.Property{"text": {Type: "string", Default: ""}}}}}}
	require.ErrorContains(t, validateContracts(p, "swift"), "Swift")
	require.NoError(t, validateContracts(p, "kotlin"))
	for _, tc := range []struct{ format, name string }{{"swift", "Swift"}, {"kotlin", "kotlin"}} {
		p.Config = &config.Config{Naming: map[string]string{tc.format: tc.name + ".{camel}"}}
		p.Components = map[string]*componentmodel.Component{"row": {Contract: &componentmodel.Contract{Properties: map[string]componentmodel.Property{"text": {Type: "string", Default: ""}}}}}
		require.ErrorContains(t, validateContracts(p, tc.format), tc.name)
		p.Components = nil
		require.NoError(t, validateContracts(p, tc.format), "token-only output has no native helper dependency")
	}
}
