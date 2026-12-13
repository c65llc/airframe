// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package report

import (
	"fmt"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/consumer"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

// UsageImpact lists potentially affected tokens in one effective mode
// context. It describes dependencies, not a prediction of a value change.
type UsageImpact struct {
	Context string          `json:"context"`
	Tokens  []ImpactedToken `json:"tokens"`
}

// ImpactedToken is a downstream token with one deterministic shortest
// Chain from the selected token and its direct consumer References.
type ImpactedToken struct {
	Name       string     `json:"name"`
	Tier       string     `json:"tier"`
	Component  string     `json:"component"`
	Chain      []string   `json:"chain"`
	References []UsageRef `json:"references"`
}

// DescribeImpact follows active references downstream from t, including
// composite parts and relative colors, in each relevant context. platform
// filters consumer reads only. context is an optional axis:value selector;
// omitted axes vary when a potential dependent has overrides on them.
// Invalid selectors, more than 4096 contexts, or a consumer I/O failure
// return an error; no partial report is returned.
func DescribeImpact(p *project.Project, t *tokens.Token, platform, context string) ([]UsageImpact, error) {
	key, err := p.Config.ParseModeKey(context)
	if err != nil {
		return nil, fmt.Errorf("invalid impact context: %w; use configured axis:value pairs", err)
	}
	names := potentialDependents(p.Tokens, t.Name)
	contexts, err := impactContexts(p, names, key)
	if err != nil {
		return nil, err
	}
	scan, err := consumer.Scan(p)
	if err != nil {
		return nil, fmt.Errorf("scan impact consumers: %w", err)
	}
	reads := map[string][]UsageRef{}
	for _, r := range scan.Refs {
		if platform == "" || r.Platform == platform {
			reads[r.Token] = append(reads[r.Token], usageReference(p, p.Tokens.Tokens[r.Token], r))
		}
	}
	out := make([]UsageImpact, 0, len(contexts))
	for _, ctx := range contexts {
		reverse := map[string][]string{}
		for _, name := range names {
			v, _ := p.Tokens.ValueFor(name, ctx)
			for _, ref := range v.Refs() {
				reverse[ref.Target()] = append(reverse[ref.Target()], name)
			}
		}
		chains := map[string][]string{t.Name: {t.Name}}
		queue := []string{t.Name}
		for i := 0; i < len(queue); i++ {
			for _, name := range reverse[queue[i]] {
				if _, seen := chains[name]; seen {
					continue
				}
				chains[name] = append(slices.Clone(chains[queue[i]]), name)
				queue = append(queue, name)
			}
		}
		impact := UsageImpact{Context: impactContextKey(p.Config, ctx), Tokens: []ImpactedToken{}}
		for _, name := range names {
			chain, reached := chains[name]
			if !reached || name == t.Name {
				continue
			}
			token := p.Tokens.Tokens[name]
			refs := reads[name]
			if refs == nil {
				refs = []UsageRef{}
			}
			impact.Tokens = append(impact.Tokens, ImpactedToken{Name: name, Tier: token.Tier,
				Component: token.Component, Chain: chain, References: refs})
		}
		out = append(out, impact)
	}
	return out, nil
}

// potentialDependents bounds context enumeration to the reverse-reachable
// graph. Unrelated theme axes must not multiply the report.
func potentialDependents(set *tokens.Set, root string) []string {
	reverse := map[string][]string{}
	for _, name := range set.Order {
		_, values := set.Tokens[name].Values()
		for _, v := range values {
			for _, ref := range v.Refs() {
				reverse[ref.Target()] = append(reverse[ref.Target()], name)
			}
		}
	}
	seen := map[string]bool{root: true}
	queue := []string{root}
	for i := 0; i < len(queue); i++ {
		for _, name := range reverse[queue[i]] {
			if !seen[name] {
				seen[name] = true
				queue = append(queue, name)
			}
		}
	}
	slices.Sort(queue)
	return queue
}

func impactContexts(p *project.Project, names []string, fixed config.ModeKey) ([]config.Context, error) {
	relevant := map[string]bool{}
	for _, name := range names {
		for key := range p.Tokens.Tokens[name].Modes {
			for axis := range key.Context() {
				relevant[axis] = true
			}
		}
	}
	filter := fixed.Context()
	var varying []string
	count := 1
	for _, axis := range p.Config.Axes {
		if _, set := filter[axis.Name]; set || !relevant[axis.Name] {
			continue
		}
		if len(axis.Values) > 0 && count > 4096/len(axis.Values) {
			return nil, fmt.Errorf("impact exceeds 4096 mode contexts; supply --context axis:value to narrow the report")
		}
		count *= len(axis.Values)
		varying = append(varying, axis.Name)
	}
	contexts := p.Config.Contexts(varying)
	for _, ctx := range contexts {
		for axis, value := range filter {
			ctx[axis] = value
		}
	}
	return contexts, nil
}

func impactContextKey(cfg *config.Config, ctx config.Context) string {
	pairs := make([]string, 0, len(cfg.Axes))
	for _, axis := range cfg.Axes {
		if value, ok := ctx[axis.Name]; ok {
			pairs = append(pairs, axis.Name+":"+value)
		}
	}
	slices.Sort(pairs)
	return strings.Join(pairs, "+")
}
