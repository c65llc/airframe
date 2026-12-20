// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package component

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/tokens"
)

// RuleTransitionUnknown identifies an invalid state transition reference.
const RuleTransitionUnknown = "transition-unknown"

type transitionProblem struct{ key, reason string }

func (p *transitionProblem) Error() string { return p.reason }

func (c *Contract) validateTransitions() error {
	for _, key := range slices.Sorted(maps.Keys(c.Transitions)) {
		from, to, ok := strings.Cut(key, " -> ")
		if !ok || !c.transitionEndpoint(from) || !c.transitionEndpoint(to) {
			return &transitionProblem{key, "Transition endpoints must be declared states or *. Check the contract state names"}
		}
		ref := c.Transitions[key]
		if name, ok := strings.CutPrefix(ref, "@token:"); !ok || !tokens.ValidName(name) {
			return &transitionProblem{key, "Transition requires a valid @token citation. Choose a component transition token"}
		}
	}
	return nil
}

func (c *Contract) transitionEndpoint(state string) bool {
	_, known := c.States[state]
	return state == "*" || known
}

func (c *Contract) runtimeStateKnown(state string) bool {
	_, known := c.States[state]
	return state == "" || known
}

// ResolveTransition finds the token name for a change between declared
// component states. Empty state denotes the defaults, and an absent rule
// returns an empty token. Exact rules precede destination, origin and
// all-wildcard fallbacks. Wildcards never animate unchanged state.
func ResolveTransition(c *Contract, from, to string) (string, error) {
	if c == nil {
		return "", nil
	}
	if !c.runtimeStateKnown(from) || !c.runtimeStateKnown(to) {
		return "", fmt.Errorf("transition state is unknown; choose a declared state or the component defaults")
	}
	if ref := c.Transitions[from+" -> "+to]; ref != "" {
		return strings.TrimPrefix(ref, "@token:"), nil
	}
	if from == to {
		return "", nil
	}
	for _, key := range []string{"* -> " + to, from + " -> *", "* -> *"} {
		if ref := c.Transitions[key]; ref != "" {
			return strings.TrimPrefix(ref, "@token:"), nil
		}
	}
	return "", nil
}

func transitionSourceLines(contract *yaml.Node) map[string]int {
	lines := map[string]int{}
	for i := 0; i+1 < len(contract.Content); i += 2 {
		if contract.Content[i].Value != "transitions" {
			continue
		}
		mapping := contract.Content[i+1]
		for j := 0; j+1 < len(mapping.Content); j += 2 {
			lines[mapping.Content[j].Value] = mapping.Content[j].Line
		}
	}
	return lines
}

func (c *Component) transitionFinding(key, message string) diag.Diagnostic {
	source, _ := c.ContractSources()
	line := c.transitionLines[key]
	if line == 0 {
		line = c.Line
	}
	return diag.Diagnostic{
		Rule: RuleTransitionUnknown, Severity: diag.Error, File: source, Line: line,
		Path: "contract.transitions." + key, Message: message, Docs: diag.DocsURL(RuleTransitionUnknown),
	}
}

func (c *Component) checkTransitions(set *tokens.Set) []diag.Diagnostic {
	if c.Contract == nil {
		return nil
	}
	var out []diag.Diagnostic
	for _, key := range slices.Sorted(maps.Keys(c.Contract.Transitions)) {
		name := strings.TrimPrefix(c.Contract.Transitions[key], "@token:")
		token := set.Tokens[name]
		if token == nil || token.Type != "transition" || token.Tier != Tier ||
			token.Component != c.ID || !slices.Contains(c.Tokens, name) {
			out = append(out, c.transitionFinding(key, fmt.Sprintf("Component %s needs its own transition token %s. Choose a declared component-tier transition token", c.ID, name)))
		}
	}
	return out
}
