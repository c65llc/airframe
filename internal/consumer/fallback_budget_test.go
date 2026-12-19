// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package consumer

import (
	"github.com/stretchr/testify/require"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestFallbackSearchCannotReadPastItsBudget(t *testing.T) {
	for _, prefix := range []string{"", "prefix var(--gap,"} {
		for _, value := range []string{
			strings.Repeat("x", maxFallback+100),
			"\"" + strings.Repeat("x", maxFallback+100) + "\")",
			"'" + strings.Repeat("x", maxFallback+100) + "')",
		} {
			source := prefix + value
			require.LessOrEqual(t, fallbackEnd(source, len(prefix)).end-len(prefix), maxFallback, "fallback recovery and quote searches must stay inside the same window")
		}
	}
}

func TestClosedFallbackInsideBudgetRetainsItsFullValue(t *testing.T) {
	value := strings.Repeat("x", maxFallback-1)
	require.Equal(t, len(value), fallbackEnd(value+")tail", 0).end)
}

func TestTruncatedFallbackPreservesTextAndExplainsScanLimit(t *testing.T) {
	value := "x" + strings.Repeat("🐟", maxFallback/4+10)
	res := scan(t, fixture(t, false, map[string]string{"web/src/a.css": ".a { margin: var(--gap," + value + "); }"}))
	problems := problemsIn(res, "web/src/a.css")
	require.Len(t, problems, 1)
	require.LessOrEqual(t, len(problems[0].Raw), maxFallback)
	require.True(t, utf8.ValidString(problems[0].Raw))
	require.Contains(t, problems[0].Detail, "scan limit reached")
	require.Contains(t, problems[0].Detail, "shorten this fallback and rescan")
}

func TestRepeatedUnclosedFallbacksKeepEveryReferenceBounded(t *testing.T) {
	references := cssVars(strings.Repeat("var(--gap,x ", 1000))
	require.Len(t, references, 1000)
	for _, reference := range references {
		require.Equal(t, "--gap", reference.name)
		require.LessOrEqual(t, len(reference.fallback), maxFallback)
	}
}

func TestBudgetInsideQuotedFallbackPreservesItsPrefixAndLimitFlag(t *testing.T) {
	for _, quote := range []string{"\"", "'"} {
		for _, text := range []string{"a)b", "a;b", "a}b", "a!b"} {
			prefix := quote + text
			value := prefix + strings.Repeat("x", maxFallback+100) + quote
			references := cssVars("var(--font," + value + ")")
			require.Len(t, references, 1)
			require.True(t, references[0].truncated, "budget truncation must preserve quote state")
			require.True(t, strings.HasPrefix(references[0].fallback, prefix))
			require.LessOrEqual(t, len(references[0].fallback), maxFallback)
			require.Greater(t, len(references[0].fallback), maxFallback-4)
		}
	}
}

func TestFallbackWorkIsLinearWithinTheWindow(t *testing.T) {
	// Each quoted pair previously looked for the same newline again. With
	// many pairs, counting that actual search work exposes the repeated scan.
	for _, value := range []string{
		strings.Repeat(`"a" 'b' `, 100) + ")",
		strings.Repeat(`"a" 'b' `, 400) + ")",
		strings.Repeat(`"a" 'b' `, 700),
		strings.Repeat("var(--gap,a ", 500),
		strings.Repeat("x", maxFallback) + "\n",
		"'unterminated \"other\nvar(--gap, x);\n",
	} {
		span := fallbackEnd(value, 0)
		require.Positive(t, span.inspected)
		require.LessOrEqual(t, span.inspected, 8*min(len(value), maxFallback), "each byte is examined only a bounded number of times")
	}
}
