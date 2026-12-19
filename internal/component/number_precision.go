// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package component

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/schema"
	"go.yaml.in/yaml/v3"
)

// Schema validation has already resolved the YAML graph and refused cycles.
// Inspect the original scalars before decoding erases their numeric meaning.
func contractNumberPrecision(file string, node *yaml.Node, at string) *diag.Diagnostic {
	switch node.Kind {
	case yaml.AliasNode:
		return contractNumberPrecision(file, node.Alias, at)
	case yaml.MappingNode:
		for index := 0; index+1 < len(node.Content); index += 2 {
			if problem := contractNumberPrecision(file, node.Content[index+1], at+"."+node.Content[index].Value); problem != nil {
				return problem
			}
		}
	case yaml.SequenceNode:
		for index, item := range node.Content {
			if problem := contractNumberPrecision(file, item, at+"["+strconv.Itoa(index)+"]"); problem != nil {
				return problem
			}
		}
	case yaml.ScalarNode:
		if node.ShortTag() != "!!int" && node.ShortTag() != "!!float" {
			return nil
		}
		original, err := contractNumberText(node)
		if err != nil {
			problem := invalid(file, at, node.Line, "%s: cannot preserve numeric precision: %v; choose a number that survives native export and preview again", at, err)
			return &problem
		}
		var decoded float64
		if err := node.Decode(&decoded); err != nil {
			problem := invalid(file, at, node.Line, "%s: cannot decode number: %v; fix this numeric input and preview again", at, err)
			return &problem
		}
		if !schema.NumberRoundTrips(original, decoded) {
			problem := invalid(file, at, node.Line, "%s loses numeric precision before native export; choose a number that round-trips unchanged and preview again", at)
			return &problem
		}
	}
	return nil
}

func contractNumberText(node *yaml.Node) (string, error) {
	if node.ShortTag() == "!!int" {
		// Decode integer spellings without a floating-point intermediate.
		var value any
		if err := node.Decode(&value); err != nil {
			return "", err
		}
		encoded, err := json.Marshal(value)
		return string(encoded), err
	}
	text := strings.TrimPrefix(strings.ReplaceAll(node.Value, "_", ""), "+")
	mantissa, exponent, hasExponent := strings.Cut(strings.ToLower(text), "e")
	sign := ""
	if strings.HasPrefix(mantissa, "-") {
		sign, mantissa = "-", mantissa[1:]
	}
	whole, fraction, hasPoint := strings.Cut(mantissa, ".")
	whole = strings.TrimLeft(whole, "0")
	if whole == "" {
		whole = "0"
	}
	mantissa = sign + whole
	if hasPoint && fraction != "" {
		mantissa += "." + fraction
	}
	if hasExponent {
		return mantissa + "e" + exponent, nil
	}
	return mantissa, nil
}
