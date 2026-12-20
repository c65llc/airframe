// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	"fmt"
	"slices"
	"strings"

	componentmodel "github.com/c65llc/airframe/internal/component"
	"github.com/c65llc/airframe/internal/project"
)

// nativeContractMotion names only transition members actually emitted to the
// platform. Resolving against this inventory prevents filtered token
// references from generating a nonexistent native member.
type nativeContractMotion struct {
	typeName string
	members  map[string]string
}

func (m nativeContractMotion) validate(p *project.Project) error {
	if len(m.members) == 0 {
		return nil
	}
	hasMotion := false
	for _, c := range p.Components {
		if c.Contract != nil && len(c.Contract.Transitions) != 0 && len(c.Contract.States) != 0 {
			hasMotion = true
			break
		}
	}
	if !hasMotion {
		return nil
	}
	for _, id := range contractKeys(p.Components) {
		c := p.Components[id].Contract
		if c == nil {
			continue
		}
		if Pascal(id) == m.typeName {
			return fmt.Errorf("native transition helper cannot reference token type %s because component %s shadows it; choose another token type", m.typeName, id)
		}
		if len(c.Transitions) == 0 || len(c.States) == 0 {
			continue
		}
		if slices.Contains([]string{"State", "Event", "Companion"}, m.typeName) {
			return fmt.Errorf("native transition helper for %s cannot reference token type %s; choose another token type", id, m.typeName)
		}
		for name, property := range c.Properties {
			if property.Type == "enum" && Pascal(name)+"Value" == m.typeName {
				return fmt.Errorf("native transition helper for %s cannot reference token type %s because property %s shadows it; choose another token type", id, m.typeName, name)
			}
		}
	}
	return nil
}

// method projects the same state-pair lookup as the domain resolver into
// native exhaustive state enums. The caller's token instance supplies the
// currently effective motion values, including reduced-motion overrides.
func (m nativeContractMotion) method(c *componentmodel.Contract, kotlin bool) string {
	if len(m.members) == 0 || len(c.Transitions) == 0 || len(c.States) == 0 {
		return ""
	}
	var b strings.Builder
	if kotlin {
		fmt.Fprintf(&b, "            /** Resolves a transition in the supplied token context. Null means no available transition. */\n            public fun transition(from: State?, to: State?, tokens: %[1]s): %[1]s.MotionTransition? = when {\n", m.typeName)
	} else {
		fmt.Fprintf(&b, "        /// Resolves a transition in the supplied token context. Nil means no available transition.\n        public static func transition(from: State?, to: State?, tokens: %[1]s) -> %[1]s.MotionTransition? {\n            switch (from, to) {\n", m.typeName)
	}
	states := append([]string{""}, contractKeys(c.States)...)
	for _, from := range states {
		for _, to := range states {
			// Both endpoints came from the declared state inventory.
			name, _ := componentmodel.ResolveTransition(c, from, to)
			member := m.members[name]
			if member == "" {
				continue
			}
			if kotlin {
				fmt.Fprintf(&b, "                from == %s && to == %s -> tokens.%s\n", nativeTransitionState(from, true), nativeTransitionState(to, true), member)
			} else {
				fmt.Fprintf(&b, "            case (%s, %s): return tokens.%s\n", nativeTransitionState(from, false), nativeTransitionState(to, false), member)
			}
		}
	}
	if kotlin {
		b.WriteString("                else -> null\n            }\n")
	} else {
		b.WriteString("            default: return nil\n            }\n        }\n")
	}
	return b.String()
}

func nativeTransitionState(state string, kotlin bool) string {
	if kotlin {
		if state == "" {
			return "null"
		}
		return "State." + KotlinIdent(Pascal(state))
	}
	if state == "" {
		return "nil"
	}
	return ".some(." + SwiftIdent(Camel(state)) + ")"
}
