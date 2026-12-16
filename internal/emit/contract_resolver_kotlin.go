// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"fmt"
	componentmodel "github.com/c65llc/airframe/internal/component"
	"strings"
)

func kotlinAssignmentResolver(id string, c *componentmodel.Contract) string {
	var b strings.Builder
	b.WriteString("            /** Resolves complete assignments into fresh defaults; never mutates views or inputs.\n")
	b.WriteString("             * @param assignments explicit properties; omission restores generated defaults.\n")
	if len(c.States) > 0 {
		b.WriteString("             * @param state optional authored preset, applied before assignments.\n")
	}
	b.WriteString("             * @return a validated component record.\n             * @throws ComponentContracts.State.Failure for invalid or duplicate assignments.\n             */\n")
	args := "assignments: kotlin.collections.List<ComponentContracts.State.Assignment>"
	if len(c.States) > 0 {
		args += ", state: State? = null"
	}
	fmt.Fprintf(&b, "            public fun resolveAssignments(%s): %s {\n", args, Pascal(id))
	if len(c.States) > 0 {
		fmt.Fprintf(&b, "                var _result = if (state == null) %s() else %s().applying(state)\n", Pascal(id), Pascal(id))
	} else {
		fmt.Fprintf(&b, "                var _result = %s()\n", Pascal(id))
	}
	b.WriteString("                val _seen = kotlin.collections.mutableSetOf<kotlin.String>()\n                for (_assignment in assignments) {\n")
	refusal := func(code string) string {
		return fmt.Sprintf("throw ComponentContracts.State.Failure(%s, _assignment.name, ComponentContracts.State.FailureCode.%s)", contractLiteral(id, true), code)
	}
	fmt.Fprintf(&b, "                    if (!_seen.add(_assignment.name)) %s\n", refusal("DuplicateProperty"))
	b.WriteString("                    when (_assignment.name) {\n")
	for _, name := range contractKeys(c.Properties) {
		prop := c.Properties[name]
		tag := map[string]string{"string": "Text", "enum": "Enumeration", "integer": "Integer", "boolean": "BooleanValue"}[prop.Type]
		fmt.Fprintf(&b, "                        %s -> {\n", contractLiteral(name, true))
		fmt.Fprintf(&b, "                            val _value = (_assignment.value as? ComponentContracts.State.Value.%s)?.value ?: %s\n", tag, refusal("WrongType"))
		if prop.Type == "integer" {
			fmt.Fprintf(&b, "                            if (_value < -9007199254740991L || _value > 9007199254740991L) %s\n", refusal("IntegerRange"))
			if prop.Minimum != nil {
				fmt.Fprintf(&b, "                            if (_value.toDouble() < (%s).toDouble()) %s\n", contractLiteral(*prop.Minimum, true), refusal("BelowMinimum"))
			}
		}
		if prop.Type == "enum" {
			b.WriteString("                            val _enum = when (_value) {\n")
			for _, v := range prop.Values {
				fmt.Fprintf(&b, "                                %s -> %sValue.%s\n", contractLiteral(v, true), Pascal(name), KotlinIdent(Pascal(v)))
			}
			fmt.Fprintf(&b, "                                else -> %s\n                            }\n", refusal("InvalidEnum"))
			fmt.Fprintf(&b, "                            _result = _result.copy(%s = _enum)\n", KotlinIdent(name))
		} else {
			fmt.Fprintf(&b, "                            _result = _result.copy(%s = _value)\n", KotlinIdent(name))
		}
		b.WriteString("                        }\n")
	}
	fmt.Fprintf(&b, "                        else -> %s\n", refusal("UnknownProperty"))
	b.WriteString("                    }\n                }\n                return _result\n            }\n")
	return b.String()
}
