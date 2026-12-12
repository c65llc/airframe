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
		axes := map[string]bool{}
		for _, reached := range s.reach(name) {
			if target := s.Tokens[reached]; target != nil {
				for axis := range axesOf(target) {
					axes[axis] = true
				}
			}
		}
		count := 1
		for _, axis := range s.axes {
			if axes[axis.Name] && len(axis.Values) > 0 {
				if count > 4096/len(axis.Values) {
					count = 4097
					break
				}
				count *= len(axis.Values)
			}
		}
		if count > 4096 {
			out = append(out, finding("schema-invalid", token.File, name, token.Line, "calculation reaches more than 4096 mode contexts; reduce the affected axes and retry"))
			continue
		}
		contexts := []config.Context{nil}
		if len(axes) > 0 {
			contexts = append(contexts, s.extend(nil, axes)...)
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
