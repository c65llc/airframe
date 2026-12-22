// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	componentmodel "github.com/c65llc/airframe/internal/component"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/require"
)

func transitionProject(t *testing.T) *project.Project {
	t.Helper()
	values := []string{}
	for name, duration := range map[string]int{"enter": 200, "fallback": 100, "repeat": 300, "exact": 400, "exit": 500} {
		values = append(values, fmt.Sprintf(`%q:{"$type":"transition","$value":{"duration":{"value":%d,"unit":"ms"},"delay":{"value":0,"unit":"ms"},"timingFunction":[0.2,0,0.8,1]},"$extensions":{"com.c65llc.airframe":{"tier":"component","component":"row","modes":{"motion:reduced":{"duration":{"value":0,"unit":"ms"},"delay":{"value":0,"unit":"ms"},"timingFunction":[0.2,0,0.8,1]}}}}}`, name, duration))
	}
	return loadFS(t, project.MemFS{
		"airframe.yaml":         "version: 1\ncontent: ds\nmodes:\n  motion: {values: [standard, reduced], base: standard, web: {attr: data-motion}}\nplatforms:\n  apple: {emit: swift, tokens: {include: [enter]}}\n  android: {emit: kotlin, tokens: {include: [enter]}, options: {package: com.example.design}}\n",
		"ds/motion.tokens.json": "{" + strings.Join(values, ",") + "}",
		"ds/components/row.yaml": `id: row
shared: true
tokens: [enter, fallback, repeat, exact, exit]
contract:
  properties:
    text: {type: string, default: ""}
  states:
    editing: {}
    disabled: {}
    all-cases-other: {}
  transitions:
    "* -> *": "@token:fallback"
    "* -> editing": "@token:enter"
    "disabled -> *": "@token:exit"
    "disabled -> editing": "@token:exact"
    "editing -> editing": "@token:repeat"
`,
	})
}

func TestNativeComponentTransitionsUseCurrentTokenContext(t *testing.T) {
	p := transitionProject(t)
	// Deliberately filter the exact and origin transitions. These must
	// resolve to no value rather than fall through to another rule.
	motion := nativeContractMotion{typeName: "CustomTokens", members: map[string]string{
		"enter": "enterMotion", "fallback": "fallbackMotion", "repeat": "repeatMotion",
	}}
	states := []string{"", "disabled", "editing", "all-cases-other"}
	for _, kotlin := range []bool{false, true} {
		t.Run(fmt.Sprint(kotlin), func(t *testing.T) {
			source := runtimeContracts(p, kotlin, motion)
			require.Contains(t, source, "transition(from:")
			require.Contains(t, source, "tokens.enterMotion")
			require.NotContains(t, source, "tokens.exact")
			var body strings.Builder
			if kotlin {
				body.WriteString(`
class CustomTokens(private val reduced: Boolean) {
    data class MotionTransition(val duration: Int)
    val enterMotion get() = MotionTransition(if (reduced) 0 else 200)
    val fallbackMotion get() = MotionTransition(if (reduced) 0 else 100)
    val repeatMotion get() = MotionTransition(if (reduced) 0 else 300)
}
fun main() {
`)
			} else {
				body.WriteString(`
public struct CustomTokens {
    public struct MotionTransition { let duration: Int }
    let reduced: Bool
    var enterMotion: MotionTransition { .init(duration: reduced ? 0 : 200) }
    var fallbackMotion: MotionTransition { .init(duration: reduced ? 0 : 100) }
    var repeatMotion: MotionTransition { .init(duration: reduced ? 0 : 300) }
}
`)
			}
			for _, reduced := range []bool{false, true} {
				for _, from := range states {
					for _, to := range states {
						name, err := componentmodel.ResolveTransition(p.Components["row"].Contract, from, to)
						require.NoError(t, err)
						expected := map[string]int{"enter": 200, "fallback": 100, "repeat": 300}
						want, available := expected[name]
						if reduced {
							want = 0
						}
						if kotlin {
							state := func(s string) string {
								if s == "" {
									return "null"
								}
								return "ComponentContracts.Row.State." + KotlinIdent(Pascal(s))
							}
							value := "null"
							if available {
								value = fmt.Sprint(want)
							}
							fmt.Fprintf(&body, "check(ComponentContracts.Row.transition(from = %s, to = %s, tokens = CustomTokens(%t))?.duration == %s)\n", state(from), state(to), reduced, value)
						} else {
							state := func(s string) string {
								if s == "" {
									return "nil"
								}
								return "." + SwiftIdent(Camel(s))
							}
							value := "nil"
							if available {
								value = fmt.Sprint(want)
							}
							fmt.Fprintf(&body, "precondition(ComponentContracts.Row.transition(from: %s, to: %s, tokens: CustomTokens(reduced: %t))?.duration == %s)\n", state(from), state(to), reduced, value)
						}
					}
				}
			}
			if kotlin {
				body.WriteString("println(\"motion-ok\")\n}\n")
			} else {
				body.WriteString("print(\"motion-ok\")\n")
			}
			runMotionConsumer(t, source+body.String(), kotlin)
		})
	}
}

func TestNativeComponentTransitionsAreConnectedToEmittedTokenMembers(t *testing.T) {
	p := transitionProject(t)
	p.Tokens.Tokens["enter"].Names = map[string]string{"swift": "customEnter", "kotlin": "customEnter"}
	for _, pl := range p.Config.Platforms {
		files, ds := Build(p, []string{pl.Name})
		require.Empty(t, ds)
		require.Len(t, files, 1)
		for _, data := range files {
			require.Contains(t, string(data), "transition(from:")
			require.Contains(t, string(data), "tokens.customEnter")
			require.Contains(t, string(data), "MotionTransition")
		}
		filtered := pl
		filtered.Tokens = config.TokenFilter{Include: []string{"enter"}, Exclude: []string{"enter"}}
		var output map[string][]byte
		var err error
		if pl.Name == "apple" {
			output, err = Swift(p, filtered)
		} else {
			output, err = Kotlin(p, filtered)
		}
		require.NoError(t, err)
		for _, data := range output {
			require.NotContains(t, string(data), "transition(from:")
		}
	}
}

func TestSwiftGeneratedMotionTransitionExecutesInNativeContext(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("SwiftUI requires macOS")
	}
	p := transitionProject(t)
	files, findings := Build(p, []string{"apple"})
	require.Empty(t, findings)
	require.Len(t, files, 1)
	for _, data := range files {
		runMotionConsumer(t, string(data)+`
let standard = DesignTokens(motion: .standard)
let reduced = DesignTokens(motion: .reduced)
let moving = ComponentContracts.Row.transition(from: nil, to: .editing, tokens: standard)
let still = ComponentContracts.Row.transition(from: nil, to: .editing, tokens: reduced)
precondition(moving?.duration == 0.2)
precondition(still?.duration == 0)
precondition(ComponentContracts.Row.transition(from: .disabled, to: .editing, tokens: standard) == nil)
precondition(ComponentContracts.Row.transition(from: .disabled, to: .disabled, tokens: reduced) == nil)
print("motion-ok")
`, false)
	}
}

func TestNativeContractMotionRejectsTokenTypeShadowing(t *testing.T) {
	p := transitionProject(t)
	members := map[string]string{"enter": "enter"}
	for _, typ := range []string{"Row", "State", "Event", "Companion"} {
		require.ErrorContains(t, (nativeContractMotion{typeName: typ, members: members}).validate(p), "choose another token type")
	}
	p.Components["no-contract"] = &componentmodel.Component{}
	p.Components["other"] = &componentmodel.Component{Contract: &componentmodel.Contract{}}
	p.Components["row"].Contract.Properties["mode"] = componentmodel.Property{Type: "enum", Values: []string{"default"}}
	require.ErrorContains(t, (nativeContractMotion{typeName: "ModeValue", members: members}).validate(p), "choose another token type")
	require.NoError(t, (nativeContractMotion{typeName: "DesignTokens", members: members}).validate(p))
	require.NoError(t, (nativeContractMotion{}).validate(p))
	delete(p.Components["row"].Contract.Transitions, "* -> *")
	p.Components["row"].Contract.Transitions = nil
	require.NoError(t, (nativeContractMotion{typeName: "Row", members: members}).validate(p))
}

func runMotionConsumer(t *testing.T, source string, kotlin bool) {
	t.Helper()
	compiler, extension := "swiftc", ".swift"
	if kotlin {
		compiler, extension = "kotlinc", ".kt"
	}
	program, err := exec.LookPath(compiler)
	if err != nil {
		if runtime.GOOS == "darwin" {
			require.NoError(t, err)
		}
		t.Log("native compiler unavailable")
		return
	}
	dir := t.TempDir()
	file, binary := filepath.Join(dir, "Main"+extension), filepath.Join(dir, "consumer")
	require.NoError(t, os.WriteFile(file, []byte(source), 0600))
	args := []string{file, "-o", binary}
	if kotlin {
		args = []string{file, "-d", binary}
	}
	output, err := exec.Command(program, args...).CombinedOutput()
	require.NoError(t, err, "%s", output)
	command := exec.Command(binary)
	if kotlin {
		command = exec.Command("kotlin", "-classpath", binary, "MainKt")
	}
	// The program's own output is stdout. Newer Kotlin launchers also print a
	// deprecation warning, on stderr, which says nothing of the transitions.
	var stderr strings.Builder
	command.Stderr = &stderr
	output, err = command.Output()
	require.NoError(t, err, "%s%s", output, stderr.String())
	require.Equal(t, "motion-ok", strings.TrimSpace(string(output)))
}
