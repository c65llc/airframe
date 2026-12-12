// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package tokens

import (
	"encoding/json"
	"github.com/c65llc/airframe/internal/ojson"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"math"
	"strings"
	"testing"
)

func calculationForTest(t *testing.T, typ, expression string) *Calculation {
	t.Helper()
	data, err := json.Marshal(map[string]string{"from": "{space.unit}", "expression": expression})
	require.NoError(t, err)
	node, err := ojson.Parse(data)
	require.NoError(t, err)
	calculation, problem := parseCalculation(node, typ, "$value")
	require.Nil(t, problem)
	return calculation
}

func TestCalculationAppliesTypedArithmetic(t *testing.T) {
	for _, tc := range []struct {
		typ, expression string
		source, want    any
	}{
		{"dimension", "value + 0", Dim{2, "px"}, Dim{2, "px"}},
		{"dimension", "0", Dim{2, "px"}, Dim{0, "px"}},
		{"dimension", "value * 2", Dim{4, "px"}, Dim{8, "px"}},
		{"duration", "value / 4", Duration{200, "ms"}, Duration{50, "ms"}},
		{"number", "clamp(0, value + 0.2, 1)", 0.9, 1.0},
		{"number", "max(1, min(4, value))", 2.0, 2.0},
		{"number", "min(0, 2, value)", 8.0, 0.0},
		{"number", "max(0, 2, value)", 8.0, 8.0},
		{"number", "clamp(0, 2, value)", 8.0, 2.0},
		{"dimension", "min(0, value * 2, value)", Dim{8, "px"}, Dim{0, "px"}},
		{"dimension", "clamp(0, value, value * 2)", Dim{8, "px"}, Dim{8, "px"}},
		{"dimension", "max(0, -value)", Dim{-2, "rem"}, Dim{2, "rem"}},
		{"duration", "calc((value + value) / 2)", Duration{0.5, "s"}, Duration{0.5, "s"}},
		{"number", "+value - 1", 1.0, 0.0},
		{"dimension", "value * value / value", Dim{2, "px"}, Dim{2, "px"}},
	} {
		t.Run(tc.expression, func(t *testing.T) {
			calculation := calculationForTest(t, tc.typ, tc.expression)
			got, err := calculation.Apply(tc.source)
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
			assert.Equal(t, "{space.unit}", calculation.From)
		})
	}
}

func TestCalculationRejectsInvalidUnitsAndResults(t *testing.T) {
	for _, tc := range []struct {
		typ, expression string
		source          any
	}{
		{"dimension", "value + 2", Dim{2, "px"}},
		{"dimension", "min(value, 2)", Dim{2, "px"}},
		{"dimension", "clamp(0, 2, value)", Dim{8, "px"}},
		{"dimension", "min(0, 2, value)", Dim{8, "px"}},
		{"dimension", "max(0, 2, value)", Dim{8, "px"}},
		{"dimension", "value * value", Dim{2, "px"}},
		{"dimension", "value / value", Dim{2, "px"}},
		{"number", "value / 0", 2.0},
		{"number", "(value / 0) + 1", 2.0},
		{"number", "min(1, value / 0)", 2.0},
		{"number", "1 + value / 0", 2.0},
		{"number", "value", Duration{2, "ms"}},
		{"number", "value", "invalid source"},
		{"number", "value * value", math.MaxFloat64},
		{"number", "value", Dim{2, "px"}},
		{"dimension", "value", 2.0},
		{"duration", "value", Dim{2, "px"}},
	} {
		t.Run(tc.typ+tc.expression, func(t *testing.T) {
			_, err := calculationForTest(t, tc.typ, tc.expression).Apply(tc.source)
			var typed *CalculationError
			require.ErrorAs(t, err, &typed)
			assert.Contains(t, err.Error(), "fix")
		})
	}
}

func TestCalculationRejectsUnsafeOrMalformedRecipes(t *testing.T) {
	for _, text := range []string{
		`{"from":"space.unit","expression":"value"}`,
		`{"from":"{space..unit}","expression":"value"}`,
		`{"from":"{space.unit}","expression":2}`,
		`{"from":"{space.unit}","expression":"l * 2"}`,
		`{"from":"{space.unit}","expression":"value;alert(1)"}`,
		`{"from":"{space.unit}","expression":"min()"}`,
		`{"from":"{space.unit}","expression":"clamp(1,2)"}`,
		`{"from":"{space.unit}","expression":"value", "unit":"px"}`,
		`{"expression":"value"}`,
		`{"from":"{space.unit}"}`,
		`{"from":"{space.unit}","expression":""}`,
	} {
		node, err := ojson.Parse([]byte(text))
		require.NoError(t, err)
		_, problem := parseCalculation(node, "number", "$value")
		require.NotNil(t, problem, text)
	}
	for _, expression := range []string{strings.Repeat("(", 65) + "value" + strings.Repeat(")", 65), strings.Repeat("value + ", 200) + "value"} {
		data, _ := json.Marshal(map[string]string{"from": "{space.unit}", "expression": expression})
		node, _ := ojson.Parse(data)
		_, problem := parseCalculation(node, "number", "$value")
		require.NotNil(t, problem)
	}
	calculation := calculationForTest(t, "number", "calc(value*2)")
	assert.Equal(t, "value * 2", calculation.Expression())
}
