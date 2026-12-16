// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"fmt"
	componentmodel "github.com/c65llc/airframe/internal/component"
	"strings"
)

func swiftAssignmentResolver(id string, c *componentmodel.Contract) string {
	var b strings.Builder
	b.WriteString("        /// Resolves a complete assignment list into fresh defaults; no views are mutated.\n")
	b.WriteString("        /// - Parameters: assignments: explicit properties; state: optional authored preset.\n")
	b.WriteString("        /// - Throws: ComponentContracts.State.Failure for invalid or duplicate assignments.\n")
	b.WriteString("        /// - Returns: a validated record. Empty assignments restore generated defaults.\n")
	args := "_ assignments: [ComponentContracts.State.Assignment]"
	if len(c.States) > 0 {
		args += ", state: State? = nil"
	}
	fmt.Fprintf(&b, "        public static func resolveAssignments(%s) throws -> Self {\n", args)
	if len(c.States) > 0 {
		b.WriteString("            var _result = state.map { Self().applying($0) } ?? Self()\n")
	} else {
		b.WriteString("            var _result = Self()\n")
	}
	b.WriteString("            var _seen = Swift.Set<Swift.Array<Swift.UInt8>>()\n            for _assignment in assignments {\n")
	refusal := func(code string) string {
		return fmt.Sprintf("throw ComponentContracts.State.Failure(component: %s, property: _assignment.name, code: .%s)", contractLiteral(id, false), code)
	}
	fmt.Fprintf(&b, "                guard _seen.insert(Swift.Array(_assignment.name.utf8)).inserted else { %s }\n", refusal("duplicateProperty"))
	for i, name := range contractKeys(c.Properties) {
		prop := c.Properties[name]
		prefix := "if"
		if i > 0 {
			prefix = "else if"
		}
		fmt.Fprintf(&b, "                %s _assignment.name.utf8.elementsEqual(%s.utf8) {\n", prefix, contractLiteral(name, false))
		tag := prop.Type
		if tag == "enum" {
			tag = "enumeration"
		}
		fmt.Fprintf(&b, "                    guard case .%s(let _value) = _assignment.value else { %s }\n", tag, refusal("wrongType"))
		if prop.Type == "integer" {
			fmt.Fprintf(&b, "                    guard _value >= -9007199254740991 && _value <= 9007199254740991 else { %s }\n", refusal("integerRange"))
			if prop.Minimum != nil {
				fmt.Fprintf(&b, "                    guard Swift.Double(_value) >= %s else { %s }\n", contractLiteral(*prop.Minimum, false), refusal("belowMinimum"))
			}
		}
		if prop.Type == "enum" {
			fmt.Fprintf(&b, "                    guard let _enum = %sValue.allCases.first(where: { $0.rawValue.utf8.elementsEqual(_value.utf8) }) else { %s }\n", Pascal(name), refusal("invalidEnum"))
			fmt.Fprintf(&b, "                    _result.%s = _enum\n", SwiftIdent(name))
		} else {
			fmt.Fprintf(&b, "                    _result.%s = _value\n", SwiftIdent(name))
		}
		b.WriteString("                } ")
	}
	if len(c.Properties) == 0 {
		fmt.Fprintf(&b, "                %s\n", refusal("unknownProperty"))
	} else {
		fmt.Fprintf(&b, "else { %s }\n", refusal("unknownProperty"))
	}
	b.WriteString("            }\n            return _result\n        }\n")
	return b.String()
}
