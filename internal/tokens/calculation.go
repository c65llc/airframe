// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package tokens

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/ojson"
)

// Calculation is a bounded, single-source scalar recipe. For example,
// {"from":"{space.unit}","expression":"value * 2"} scales a dimension
// without changing its unit. Recipes are constructed by the token parser.
type Calculation struct {
	From       string
	typ        string
	expression *expr
}

// CalculationError reports invalid typed arithmetic. Fix Expression and retry.
type CalculationError struct{ Expression, Reason string }

func (e *CalculationError) Error() string {
	return fmt.Sprintf("calculation %q: %s; fix the expression and retry", e.Expression, e.Reason)
}

var calculationNames = regexp.MustCompile(`[A-Za-z_][A-Za-z_0-9]*`)
var calculationVariable = regexp.MustCompile(`\bl\b`)

// Expression returns the recipe's canonical source expression.
func (c *Calculation) Expression() string {
	return calculationVariable.ReplaceAllString(c.expression.String(), "value")
}

func parseCalculation(n *ojson.Node, typ, path string) (*Calculation, *shapeErr) {
	if e := keys(n, path, "from", "expression"); e != nil {
		return nil, e
	}
	from := n.Fields["from"]
	var alias []string
	if from != nil && from.Kind == ojson.String {
		alias = aliasRE.FindStringSubmatch(from.Str)
	}
	if alias == nil || slices.Contains(strings.Split(alias[1], "."), "") {
		return nil, bad(n, path+".from", `from must name a %s token as "{group.token}"`, typ)
	}
	expression := n.Fields["expression"]
	if expression == nil || expression.Kind != ojson.String {
		return nil, bad(n, path+".expression", "expression must be a string over value; use value * 2 to scale the source")
	}
	text := expression.Str
	if len(text) > 1024 {
		return nil, bad(expression, path+".expression", "expression exceeds 1024 characters; simplify the recipe")
	}
	depth := 0
	for _, ch := range text {
		if ch == '(' {
			depth++
			if depth > 64 {
				return nil, bad(expression, path+".expression", "expression exceeds 64 nested parentheses; simplify the recipe")
			}
		} else if ch == ')' {
			depth--
		}
	}
	for _, name := range calculationNames.FindAllString(text, -1) {
		if name != "value" {
			if _, ok := fnArity[name]; !ok {
				return nil, bad(expression, path+".expression", "unknown name %q; use value, min, max, clamp or calc", name)
			}
		}
	}
	parsed, err := parseExpr(strings.ReplaceAll(text, "value", "l"))
	if err != nil {
		return nil, bad(expression, path+".expression", "invalid calculation: %v; fix the expression and retry", err)
	}
	return &Calculation{From: from.Str, typ: typ, expression: parsed}, nil
}

type quantity struct {
	value float64
	power int
}

// Apply evaluates the recipe against a resolved float64, Dim or Duration.
// It retains a dimension/duration's unit and returns a CalculationError for
// incompatible types, unit powers or nonfinite intermediate results.
func (c *Calculation) Apply(source any) (any, error) {
	fail := func(reason string) (any, error) {
		return nil, &CalculationError{Expression: c.Expression(), Reason: reason}
	}
	var input quantity
	unit := ""
	switch value := source.(type) {
	case float64:
		if c.typ != "number" {
			return fail("source must resolve to a " + c.typ)
		}
		input = quantity{value, 0}
	case Dim:
		if c.typ != "dimension" {
			return fail("source must resolve to a " + c.typ)
		}
		input, unit = quantity{value.V, 1}, value.Unit
	case Duration:
		if c.typ != "duration" {
			return fail("source must resolve to a " + c.typ)
		}
		input, unit = quantity{value.V, 1}, value.Unit
	default:
		return fail("source must resolve to a " + c.typ)
	}
	result, err := evaluateQuantity(c.expression, input)
	if err != nil {
		return fail(err.Error())
	}
	if result.value == 0 && result.power == 0 {
		result.power = input.power
	}
	if result.power != input.power {
		return fail("result has incompatible units; multiply or divide the source by unitless coefficients")
	}
	if result.value == 0 {
		result.value = 0
	}
	switch c.typ {
	case "dimension":
		return Dim{result.value, unit}, nil
	case "duration":
		return Duration{result.value, unit}, nil
	default:
		return result.value, nil
	}
}

func compatibleQuantities(a, b quantity) (quantity, quantity, error) {
	if a.power != b.power {
		if a.value == 0 && a.power == 0 {
			a.power = b.power
		} else if b.value == 0 && b.power == 0 {
			b.power = a.power
		} else {
			return a, b, fmt.Errorf("addition and comparisons require matching units; scale value with a unitless coefficient")
		}
	}
	return a, b, nil
}

func evaluateQuantity(e *expr, source quantity) (out quantity, err error) {
	defer func() {
		if err == nil && (math.IsNaN(out.value) || math.IsInf(out.value, 0)) {
			err = fmt.Errorf("result is not a finite number")
		}
	}()
	switch e.op {
	case opNum:
		return quantity{e.num, 0}, nil
	case opVar:
		return source, nil
	case opNeg:
		out, err = evaluateQuantity(e.args[0], source)
		out.value = -out.value
		return
	}
	a, err := evaluateQuantity(e.args[0], source)
	if err != nil {
		return out, err
	}
	if e.op == opFn {
		values := []float64{a.value}
		for _, arg := range e.args[1:] {
			b, err := evaluateQuantity(arg, source)
			if err != nil {
				return out, err
			}
			a, b, err = compatibleQuantities(a, b)
			if err != nil {
				return out, err
			}
			// Retain nonzero unit evidence when the first argument is a polymorphic zero.
			if a.value == 0 && a.power == 0 {
				a = b
			}
			values = append(values, b.value)
		}
		out = quantity{value: values[0], power: a.power}
		switch e.fn {
		case "min":
			for _, v := range values[1:] {
				out.value = math.Min(out.value, v)
			}
		case "max":
			for _, v := range values[1:] {
				out.value = math.Max(out.value, v)
			}
		case "clamp":
			out.value = math.Max(values[0], math.Min(values[1], values[2]))
		}
		return out, nil
	}
	b, err := evaluateQuantity(e.args[1], source)
	if err != nil {
		return out, err
	}
	switch e.op {
	case '+', '-':
		a, b, err = compatibleQuantities(a, b)
		if err != nil {
			return out, err
		}
		out = a
		if e.op == '+' {
			out.value += b.value
		} else {
			out.value -= b.value
		}
	case '*':
		out = quantity{a.value * b.value, a.power + b.power}
	case '/':
		if b.value == 0 {
			return out, fmt.Errorf("division by zero")
		}
		out = quantity{a.value / b.value, a.power - b.power}
	}
	return out, nil
}
