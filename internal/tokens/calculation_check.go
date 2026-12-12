// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package tokens

import (
	"errors"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"slices"
)

func (s *Set) calculationProblems() []diag.Diagnostic {
	var out []diag.Diagnostic
	for _, name := range s.Order {
		token := s.Tokens[name]
		_, values := token.values()
		if !slices.ContainsFunc(values, func(v *Value) bool { return v.Calculate != nil }) {
			continue
		}
		contexts, bounded := s.calculationContexts(name)
		if !bounded {
			out = append(out, finding("schema-invalid", token.File, name, token.Line, "calculation reaches more than 4096 mode contexts; reduce the affected axes and retry"))
			continue
		}
		for _, ctx := range contexts {
			_, err := s.resolve(name, ctx)
			var problem *CalculationError
			if errors.As(err, &problem) {
				out = append(out, finding("schema-invalid", token.File, name, token.Line, "%s%s", err, inMode(keyOf(ctx))))
			}
		}
	}
	return out
}

// calculationContexts includes the shared fallback and every compatible union
// of reachable mode keys, including partial contexts used by exporters.
func (s *Set) calculationContexts(name string) ([]config.Context, bool) {
	contexts := map[config.ModeKey]config.Context{"": nil}
	for _, reached := range s.reach(name) {
		token := s.Tokens[reached]
		if token == nil {
			continue
		}
		for _, mode := range sortedKeys(token.Modes) {
			for _, existing := range sortedKeys(contexts) {
				context, compatible := union(mode, existing)
				if !compatible {
					continue
				}
				key := keyOf(context)
				if _, present := contexts[key]; present {
					continue
				}
				if len(contexts) == 4096 {
					return nil, false
				}
				contexts[key] = context
			}
		}
	}
	out := make([]config.Context, 0, len(contexts))
	for _, key := range sortedKeys(contexts) {
		out = append(out, contexts[key])
	}
	return out, true
}
