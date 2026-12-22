// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	componentmodel "github.com/c65llc/airframe/internal/component"
	"github.com/c65llc/airframe/internal/schema"
	"github.com/stretchr/testify/require"
)

func TestNativeInstanceOverlaysPreserveResolvedProperties(t *testing.T) {
	var cases []struct {
		Name      string
		Overrides map[string]any
	}
	data, err := os.ReadFile("testdata/native-overlays.json")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &cases))
	for _, kotlin := range []bool{false, true} {
		language := "swift"
		if kotlin {
			language = "kotlin"
		}
		for _, presets := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/presets=%t", language, presets), func(t *testing.T) {
				p, _ := assignmentFixture(t)
				contract := p.Components["row"].Contract
				// A newly authored property must survive without changing shell overlays.
				for _, name := range []string{"futureValue", "repeat", "result", "updating"} {
					contract.Properties[name] = componentmodel.Property{Type: "string", Default: "default"}
				}
				if !presets {
					contract.States = nil
				}
				document, err := json.Marshal(map[string]any{"id": "row", "contract": contract})
				require.NoError(t, err)
				var authored any
				require.NoError(t, json.Unmarshal(document, &authored))
				require.Empty(t, schema.Validate("component", authored))
				require.NoError(t, validateContracts(p, language))
				base := map[string]any{"count": 9, "enabled": true, "text": "resolved 日本語", "mode": "ready",
					"futureValue": "later authored value 🐟", "repeat": "keyword", "result": "local name", "updating": "method name"}
				arguments := func(values map[string]any) string {
					args := []string{}
					for _, name := range contractKeys(values) {
						ident, separator := SwiftIdent(name), ": "
						if kotlin {
							ident, separator = KotlinIdent(name), " = "
						}
						value := contractValue(name, contract.Properties[name], values[name], kotlin)
						if kotlin && contract.Properties[name].Type == "enum" {
							value = "ComponentContracts.Row." + value
						}
						args = append(args, ident+separator+value)
					}
					return strings.Join(args, ", ")
				}
				constructor := "ComponentContracts.Row"
				var body strings.Builder
				if kotlin {
					body.WriteString("\nfun main() {\n")
				}
				declaration := "let original = "
				if kotlin {
					declaration = "val original = "
				}
				fmt.Fprintf(&body, "%s%s(%s)", declaration, constructor, arguments(base))
				if presets {
					if kotlin {
						body.WriteString(".applying(ComponentContracts.Row.State.Empty)")
					} else {
						body.WriteString(".applying(.empty)")
					}
					base["text"] = ""
				}
				body.WriteString("\n")
				method, assertion := "updating", "precondition"
				if kotlin {
					method, assertion = "copy", "check"
				}
				for _, c := range cases {
					want := map[string]any{}
					for name, value := range base {
						want[name] = value
					}
					for name, value := range c.Overrides {
						want[name] = value
					}
					fmt.Fprintf(&body, "%s(original.%s(%s) == %s(%s))\n", assertion, method, arguments(c.Overrides), constructor, arguments(want))
				}
				if !kotlin {
					body.WriteString("precondition(original.updating(count: nil, enabled: nil, mode: nil, text: nil) == original)\n")
				}
				fmt.Fprintf(&body, "%s(original == %s(%s))\n", assertion, constructor, arguments(base))
				// Chained overlays must start from their receiver too.
				textArgument := "text: \"first\""
				if kotlin {
					textArgument = "text = \"first\""
				}
				fmt.Fprintf(&body, "%s(original.%s(%s).%s() == original.%s(%s))\n", assertion, method, textArgument, method, method, textArgument)
				if kotlin {
					body.WriteString("print(\"assignments-ok\")\n}\n")
				} else {
					body.WriteString("print(\"assignments-ok\", terminator: \"\")\n")
				}
				if !kotlin {
					require.Contains(t, runtimeContracts(p, false, nativeContractMotion{}), "public func updating(")
				}
				runNativeAssignmentConsumer(t, p, body.String(), kotlin)
			})
		}
	}
}
