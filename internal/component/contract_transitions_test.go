// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package component

import (
	"github.com/c65llc/airframe/internal/tokens"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const motionContract = runtimeContract + `  transitions:
    "* -> *": "@token:fallback"
    "* -> editing": "@token:enter"
    "disabled -> *": "@token:exit"
    "disabled -> editing": "@token:exact"
    "editing -> editing": "@token:repeat"
`

func TestContractShouldResolveOwnedTransitionByDeterministicStateSpecificity(t *testing.T) {
	c, ds := Parse(file, []byte(motionContract))
	require.Empty(t, ds)
	for _, test := range []struct{ from, to, token string }{
		{"disabled", "editing", "exact"},
		{"", "editing", "enter"},
		{"disabled", "", "exit"},
		{"editing", "disabled", "fallback"},
		{"editing", "editing", "repeat"},
		{"disabled", "disabled", ""},
		{"", "", ""},
	} {
		t.Run(test.from+"->"+test.to, func(t *testing.T) {
			token, err := ResolveTransition(c.Contract, test.from, test.to)
			require.NoError(t, err)
			require.Equal(t, test.token, token)
		})
	}
	for _, states := range [][2]string{{"unknown", "editing"}, {"editing", "unknown"}, {"*", "editing"}} {
		_, err := ResolveTransition(c.Contract, states[0], states[1])
		require.Error(t, err)
	}
}

func TestContractTransitionStatesAndInheritance(t *testing.T) {
	base, ds := Parse(file, []byte(motionContract))
	require.Empty(t, ds)
	app, ds := Over(base, file, []byte("id: tabstrip\nshared: true\n"))
	require.Empty(t, ds)
	token, err := ResolveTransition(app.Contract, "disabled", "editing")
	require.NoError(t, err)
	require.Equal(t, "exact", token)
	replacement, ds := Over(base, file, []byte(runtimeContract))
	require.Empty(t, ds)
	token, err = ResolveTransition(replacement.Contract, "disabled", "editing")
	require.NoError(t, err)
	require.Empty(t, token)
	for _, entry := range []string{
		`    "* -> unknown": "@token:enter"`,
		`    "unknown -> *": "@token:exit"`,
	} {
		_, ds := Parse(file, []byte(runtimeContract+"  transitions:\n"+entry+"\n"))
		require.NotEmpty(t, ds)
		require.Equal(t, "transition-unknown", ds[0].Rule)
	}
	for _, entry := range []string{
		`    "*->editing": "@token:enter"`,
		`    "* -> editing": "enter"`,
	} {
		_, ds := Parse(file, []byte(runtimeContract+"  transitions:\n"+entry+"\n"))
		require.NotEmpty(t, ds)
	}
}

func TestContractTransitionTokensShouldBeOwnedAndLocated(t *testing.T) {
	source := strings.Replace(motionContract, "contract:", "tokens: [fallback, enter, exit, exact, repeat]\ncontract:", 1)
	base, ds := Parse("base/components/tabstrip.yaml", []byte(source))
	require.Empty(t, ds)
	app, ds := Over(FromBase(base), file, []byte("id: tabstrip\nshared: true\n"))
	require.Empty(t, ds)
	set := &tokens.Set{Tokens: map[string]*tokens.Token{}}
	for _, name := range base.Tokens {
		set.Tokens[name] = &tokens.Token{Name: name, Type: "transition", Tier: Tier, Component: base.ID}
		set.Order = append(set.Order, name)
	}
	require.Empty(t, Check(map[string]*Component{app.ID: app}, set))
	set.Tokens["enter"].Type = "duration"
	set.Tokens["exit"].Component = "another"
	delete(set.Tokens, "exact")
	set.Order = []string{"fallback", "enter", "exit", "repeat"}
	var found []string
	for _, finding := range Check(map[string]*Component{app.ID: app}, set) {
		if finding.Rule == "transition-unknown" {
			require.Equal(t, "base/components/tabstrip.yaml", finding.File)
			require.Greater(t, finding.Line, base.Line)
			found = append(found, finding.Path)
		}
	}
	require.Equal(t, []string{"contract.transitions.* -> editing", "contract.transitions.disabled -> *", "contract.transitions.disabled -> editing"}, found)
	token, err := ResolveTransition(nil, "", "")
	require.NoError(t, err)
	require.Empty(t, token)
}

func TestContractTransitionValidationRejectsMalformedProgrammaticCitation(t *testing.T) {
	contract := &Contract{States: map[string]map[string]any{"open": {}}, Transitions: map[string]string{"* -> open": "invalid"}}
	require.ErrorContains(t, contract.Validate(), "valid @token citation")
}

func TestTransitionDiagnosticsUseComponentLineWhenNoAuthoredLocationExists(t *testing.T) {
	item := &Component{ID: "tabstrip", File: file, Line: 77, Contract: &Contract{Transitions: map[string]string{"* -> *": "@token:missing"}}}
	set := &tokens.Set{Tokens: map[string]*tokens.Token{}}
	findings := Check(map[string]*Component{item.ID: item}, set)
	require.Len(t, findings, 1)
	require.Equal(t, 77, findings[0].Line)
	require.Equal(t, file, findings[0].File)
	item.Contract = nil
	require.Empty(t, Check(map[string]*Component{item.ID: item}, set))
}
