// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	componentmodel "github.com/c65llc/airframe/internal/component"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
)

func contractLiteral(value any, kotlin bool) string {
	if text, ok := value.(string); ok && !kotlin {
		return swiftString(text)
	}
	if text, ok := value.(string); ok && kotlin {
		var b strings.Builder
		b.WriteByte('"')
		for _, r := range text {
			switch r {
			case '\\':
				b.WriteString(`\\`)
			case '"':
				b.WriteString(`\"`)
			case '$':
				b.WriteString(`\$`)
			case '\n':
				b.WriteString(`\n`)
			case '\r':
				b.WriteString(`\r`)
			case '\t':
				b.WriteString(`\t`)
			case '\b':
				b.WriteString(`\b`)
			default:
				if r < 0x20 {
					fmt.Fprintf(&b, `\u%04X`, r)
				} else {
					b.WriteRune(r)
				}
			}
		}
		b.WriteByte('"')
		return b.String()
	}
	data, _ := json.Marshal(value)
	return string(data)
}
func contractType(name string, p componentmodel.Property, kotlin bool) string {
	switch p.Type {
	case "boolean":
		if kotlin {
			return "Boolean"
		}
		return "Bool"
	case "integer":
		if kotlin {
			return "Long"
		}
		return "Int"
	case "enum":
		return Pascal(name) + "Value"
	default:
		return "String"
	}
}
func contractValue(name string, p componentmodel.Property, value any, kotlin bool) string {
	if p.Type == "enum" {
		if kotlin {
			return Pascal(name) + "Value." + KotlinIdent(Pascal(value.(string)))
		}
		return "." + SwiftIdent(Camel(value.(string)))
	}
	result := contractLiteral(value, kotlin)
	if kotlin && p.Type == "integer" {
		result += "L"
	}
	return result
}

// validateContracts rejects native declarations whose converted names cannot coexist.
func validateContracts(p *project.Project, format string) error {
	reserved := map[string]bool{}
	for _, name := range strings.Fields("Any AnyObject Bool Boolean Int Long String Self Type State Event Equatable Sendable CaseIterable ComponentContracts") {
		reserved[name] = true
	}
	if format == "swift" {
		reserved["Swift"] = true
	}
	check := func(scope string, ids []string) error {
		seen := map[string]string{}
		for _, id := range ids {
			name := Pascal(id)
			if previous, exists := seen[name]; exists {
				return fmt.Errorf("contract %s: %q and %q both emit as %s; rename one", scope, previous, id, name)
			}
			seen[name] = id
		}
		return nil
	}
	checkCases := func(scope string, ids []string) error {
		if err := check(scope, ids); err != nil {
			return err
		}
		if format == "swift" {
			for _, id := range ids {
				if Camel(id) == "allCases" {
					return fmt.Errorf("contract %s: %q emits as synthesized Swift member allCases; rename it", scope, id)
				}
			}
		}
		return nil
	}
	ids := []string{}
	for id, component := range p.Components {
		if component.Contract != nil {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	if len(ids) > 0 && p.Config != nil {
		typ, _ := Apply(p.Config.NamingFor(format), "sample")
		nativeTypes := []string{"ComponentContracts"}
		if format == "swift" {
			nativeTypes = append(nativeTypes, "Int", "Swift")
		} else if format == "kotlin" {
			nativeTypes = append(nativeTypes, "Long", "Boolean", "String", "kotlin")
		}
		if slices.Contains(nativeTypes, typ) {
			return fmt.Errorf("contract output needs native type %s, which conflicts with %s token naming; choose another token type", typ, format)
		}
	}
	if err := check("components", ids); err != nil {
		return err
	}
	for _, id := range ids {
		typ := Pascal(id)
		if format == "kotlin" && (!kotlinIdentRE.MatchString(typ) || slices.Contains(config.KotlinKeywords, typ)) {
			return fmt.Errorf("contract %s: native type %q is not a Kotlin type name; choose a different component ID", id, typ)
		}
		if reserved[typ] || (format == "swift" && !swiftTypeName(typ)) {
			return fmt.Errorf("contract %s: native type %s is reserved; choose a different component ID", id, Pascal(id))
		}
		contract := p.Components[id].Contract
		if err := checkCases(id+" states", contractKeys(contract.States)); err != nil {
			return err
		}
		if err := checkCases(id+" events", contractKeys(contract.Events)); err != nil {
			return err
		}
		for _, name := range contractKeys(contract.Properties) {
			property := contract.Properties[name]
			if property.Type != "enum" {
				continue
			}
			if Pascal(name)+"Value" == Pascal(id) {
				return fmt.Errorf("contract %s: property %s shadows its native component type; rename it", id, name)
			}
			if err := checkCases(id+" property "+name, property.Values); err != nil {
				return err
			}
		}
	}
	return nil
}

// runtimeContracts appends independently reusable typed properties and events to
// native token output. Empty inventories leave every existing output unchanged.
func runtimeContracts(p *project.Project, kotlin bool, motion nativeContractMotion) string {
	ids := []string{}
	for id, c := range p.Components {
		if c.Contract != nil {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	if len(ids) == 0 {
		return ""
	}
	var b strings.Builder
	if kotlin {
		b.WriteString("\npublic object ComponentContracts {\n")
	} else {
		b.WriteString("\npublic enum ComponentContracts {\n")
	}
	b.WriteString(runtimeAssignmentModels(kotlin))
	for _, id := range ids {
		c := p.Components[id].Contract
		names := contractKeys(c.Properties)
		typ := Pascal(id)
		if kotlin {
			fmt.Fprintf(&b, "    public data class %s(\n", typ)
		} else {
			fmt.Fprintf(&b, "    public struct %s: Equatable, Sendable {\n", typ)
		}
		for _, name := range names {
			prop := c.Properties[name]
			t := contractType(name, prop, kotlin)
			if kotlin {
				fmt.Fprintf(&b, "        public val %s: %s = %s,\n", KotlinIdent(name), t, contractValue(name, prop, prop.Default, true))
			} else {
				fmt.Fprintf(&b, "        public private(set) var %s: %s\n", SwiftIdent(name), t)
			}
		}
		if kotlin {
			b.WriteString("    ) {\n")
		} else {
			args := []string{}
			for _, name := range names {
				prop := c.Properties[name]
				args = append(args, fmt.Sprintf("%s: %s = %s", SwiftIdent(name), contractType(name, prop, false), contractValue(name, prop, prop.Default, false)))
			}
			fmt.Fprintf(&b, "        public init(%s) {\n", strings.Join(args, ", "))
			for _, name := range names {
				fmt.Fprintf(&b, "            self.%s = %s\n", SwiftIdent(name), SwiftIdent(name))
			}
			b.WriteString("        }\n")
		}
		for _, name := range names {
			prop := c.Properties[name]
			if prop.Type != "enum" {
				continue
			}
			if kotlin {
				fmt.Fprintf(&b, "        public enum class %s { %s }\n", Pascal(name)+"Value", strings.Join(func() []string {
					out := []string{}
					for _, v := range prop.Values {
						out = append(out, KotlinIdent(Pascal(v)))
					}
					return out
				}(), ", "))
			} else {
				fmt.Fprintf(&b, "        public enum %s: String, CaseIterable, Sendable {\n", Pascal(name)+"Value")
				for _, v := range prop.Values {
					fmt.Fprintf(&b, "            case %s = %s\n", SwiftIdent(Camel(v)), contractLiteral(v, false))
				}
				b.WriteString("        }\n")
			}
		}
		for _, group := range []struct {
			name string
			keys []string
		}{{"State", contractKeys(c.States)}, {"Event", contractKeys(c.Events)}} {
			if len(group.keys) == 0 {
				continue
			}
			if kotlin {
				fmt.Fprintf(&b, "        public enum class %s { ", group.name)
				values := []string{}
				for _, v := range group.keys {
					values = append(values, KotlinIdent(Pascal(v)))
				}
				b.WriteString(strings.Join(values, ", ") + " }\n")
			} else {
				fmt.Fprintf(&b, "        public enum %s: String, CaseIterable, Sendable {\n", group.name)
				for _, v := range group.keys {
					fmt.Fprintf(&b, "            case %s = %s\n", SwiftIdent(Camel(v)), contractLiteral(v, false))
				}
				b.WriteString("        }\n")
			}
		}
		if !kotlin {
			args := []string{}
			for _, name := range names {
				args = append(args, fmt.Sprintf("%s: %s? = nil", SwiftIdent(name), contractType(name, c.Properties[name], false)))
			}
			b.WriteString("        /// Copies this value, replacing only supplied properties. Does not validate authored constraints.\n")
			fmt.Fprintf(&b, "        public func updating(%s) -> Self {\n            var _result = self\n", strings.Join(args, ", "))
			for _, name := range names {
				fmt.Fprintf(&b, "            if let %s { _result.%s = %s }\n", SwiftIdent(name), SwiftIdent(name), SwiftIdent(name))
			}
			b.WriteString("            return _result\n        }\n")
		}
		if len(c.States) > 0 {
			if kotlin {
				fmt.Fprintf(&b, "        public fun applying(state: State): %s = when (state) {\n", typ)
			} else {
				b.WriteString("        public func applying(_ state: State) -> Self {\n            var _result = self\n            switch state {\n")
			}
			for _, state := range contractKeys(c.States) {
				if kotlin {
					fmt.Fprintf(&b, "            State.%s -> copy(", KotlinIdent(Pascal(state)))
					args := []string{}
					for _, name := range contractKeys(c.States[state]) {
						args = append(args, fmt.Sprintf("%s = %s", KotlinIdent(name), contractValue(name, c.Properties[name], c.States[state][name], true)))
					}
					b.WriteString(strings.Join(args, ", ") + ")\n")
				} else {
					fmt.Fprintf(&b, "            case .%s:\n", SwiftIdent(Camel(state)))
					assignments := c.States[state]
					if len(assignments) == 0 {
						b.WriteString("                break\n")
					}
					for _, name := range contractKeys(assignments) {
						fmt.Fprintf(&b, "                _result.%s = %s\n", SwiftIdent(name), contractValue(name, c.Properties[name], assignments[name], false))
					}
				}
			}
			if kotlin {
				b.WriteString("        }\n")
			} else {
				b.WriteString("            }\n            return _result\n        }\n")
			}
		}
		if len(c.States) > 0 {
			args := []string{}
			for _, name := range names {
				prop := c.Properties[name]
				if kotlin {
					args = append(args, fmt.Sprintf("%s: %s? = null", KotlinIdent(name), contractType(name, prop, true)))
				} else {
					args = append(args, fmt.Sprintf("%s: %s? = nil", SwiftIdent(name), contractType(name, prop, false)))
				}
			}
			if kotlin {
				fmt.Fprintf(&b, "        public companion object {\n            public fun resolved(state: State? = null, %s): %s {\n                val _preset = if (state == null) %s() else %s().applying(state)\n                return _preset.copy(\n", strings.Join(args, ", "), typ, typ, typ)
				for _, name := range names {
					fmt.Fprintf(&b, "                    %s = %s ?: _preset.%s,\n", KotlinIdent(name), KotlinIdent(name), KotlinIdent(name))
				}
				b.WriteString("                )\n            }\n")
				b.WriteString(kotlinAssignmentResolver(id, c))
				b.WriteString(motion.method(c, true))
				b.WriteString("        }\n")
			} else {
				fmt.Fprintf(&b, "        public static func resolved(state: State? = nil, %s) -> Self {\n            var _result = state.map { Self().applying($0) } ?? Self()\n", strings.Join(args, ", "))
				for _, name := range names {
					fmt.Fprintf(&b, "            if let %s { _result.%s = %s }\n", SwiftIdent(name), SwiftIdent(name), SwiftIdent(name))
				}
				b.WriteString("            return _result\n        }\n")
			}
		}
		if kotlin && len(c.States) == 0 {
			b.WriteString("        public companion object {\n")
			b.WriteString(kotlinAssignmentResolver(id, c))
			b.WriteString("        }\n")
		}
		if !kotlin {
			b.WriteString(swiftAssignmentResolver(id, c))
			b.WriteString(motion.method(c, false))
		}
		b.WriteString("    }\n")
	}
	b.WriteString("}\n")
	return b.String()
}

func contractKeys[T any](values map[string]T) []string {
	result := make([]string, 0, len(values))
	for key := range values {
		result = append(result, key)
	}
	slices.Sort(result)
	return result
}
