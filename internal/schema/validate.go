// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package schema

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// finding is one failed assertion: where in the instance it failed and the
// message Airframe prints for it.
type finding struct {
	loc []string
	msg string
}

func at(loc []string, tok string) []string {
	out := make([]string, len(loc), len(loc)+1)
	copy(out, loc)
	return append(out, tok)
}

// valid reports whether v satisfies n.
func valid(n *node, v any) bool { return len(check(n, v, nil)) == 0 }

// check checks v (decoded with json.Number numbers) against n and returns
// every failed assertion that is not explained by a deeper one. The
// keywords are evaluated in a fixed order: type, const and enum each stop
// the evaluation of n when they fail; then $ref, the keywords of v's type,
// and last not, allOf, anyOf, oneOf and if/then/else. The keys of an object
// are visited in sorted order.
//
// The messages are the ones Airframe has always printed, which are those of
// the general-purpose validator it used before this one.
func check(n *node, v any, loc []string) []finding {
	if n.always != nil {
		if *n.always {
			return nil
		}
		return []finding{{loc, "false schema"}}
	}
	t := typeOf(v)
	if n.types != 0 && n.types&t == 0 && (n.types&integerType == 0 || t != numberType || !isInteger(v)) {
		return []finding{{loc, fmt.Sprintf("got %s, want %s", t, strings.Join(n.types.names(), " or "))}}
	}
	if n.hasConst && !equals(v, n.constVal) {
		msg := "'const' failed"
		if primitive(n.constVal) {
			msg = "value must be " + display(n.constVal)
		}
		return []finding{{loc, msg}}
	}
	if n.hasEnum && !inEnum(n, v) {
		return []finding{{loc, enumMessage(n.enum)}}
	}

	var out []finding
	add := func(msg string) { out = append(out, finding{loc, msg}) }
	if n.ref != nil {
		out = append(out, check(n.ref, v, loc)...)
	}

	switch v := v.(type) {
	case map[string]any:
		if n.minProperties != nil && len(v) < *n.minProperties {
			add("minProperties: got " + groupInt(len(v)) + ", want " + groupInt(*n.minProperties))
		}
		var missing []string
		for _, name := range n.required {
			if _, ok := v[name]; !ok {
				missing = append(missing, name)
			}
		}
		switch len(missing) {
		case 0:
		case 1:
			add("missing property " + quote(missing[0]))
		default:
			add("missing properties " + joinQuoted(missing))
		}
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var unknown []string
		for _, k := range keys {
			evaluated := false
			if p, ok := n.properties[k]; ok {
				evaluated = true
				out = append(out, check(p, v[k], at(loc, k))...)
			}
			for _, pp := range n.patternProperties {
				if pp.re.MatchString(k) {
					evaluated = true
					out = append(out, check(pp.n, v[k], at(loc, k))...)
				}
			}
			if evaluated {
				continue
			}
			if n.noAdditional {
				unknown = append(unknown, k)
			} else if n.additional != nil {
				out = append(out, check(n.additional, v[k], at(loc, k))...)
			}
		}
		// An unknown key is reported at the key itself, one finding per key.
		for _, k := range unknown {
			out = append(out, finding{at(loc, k), fmt.Sprintf("unknown key %q", k)})
		}
		if n.propertyNames != nil {
			// A key is checked as a document of its own, so what it fails
			// is reported at the root, as it always has been.
			for _, k := range keys {
				out = append(out, check(n.propertyNames, k, nil)...)
			}
		}
	case []any:
		if n.minItems != nil && len(v) < *n.minItems {
			add("minItems: got " + groupInt(len(v)) + ", want " + groupInt(*n.minItems))
		}
		if n.maxItems != nil && len(v) > *n.maxItems {
			add("maxItems: got " + groupInt(len(v)) + ", want " + groupInt(*n.maxItems))
		}
		if n.uniqueItems {
			if i, j, ok := duplicate(v); ok {
				add("items at " + groupInt(i) + " and " + groupInt(j) + " are equal")
			}
		}
		prefix := min(len(n.prefixItems), len(v))
		for i := 0; i < prefix; i++ {
			out = append(out, check(n.prefixItems[i], v[i], at(loc, strconv.Itoa(i)))...)
		}
		if n.items != nil {
			for i := prefix; i < len(v); i++ {
				out = append(out, check(n.items, v[i], at(loc, strconv.Itoa(i)))...)
			}
		}
	case string:
		if n.minLength != nil {
			if got := utf8.RuneCountInString(v); got < *n.minLength {
				add("minLength: got " + groupInt(got) + ", want " + groupInt(*n.minLength))
			}
		}
		if n.pattern != nil && !n.pattern.MatchString(v) {
			add(quote(v) + " does not match pattern " + quote(n.pattern.String()))
		}
	case json.Number:
		if got, ok := numberOf(v); ok {
			if n.minimum != nil && got.cmp(n.minimum.d) < 0 {
				add("minimum: got " + formatFloat(float(v.String())) + ", want " + formatFloat(float(n.minimum.text)))
			}
			if n.maximum != nil && got.cmp(n.maximum.d) > 0 {
				add("maximum: got " + formatFloat(float(v.String())) + ", want " + formatFloat(float(n.maximum.text)))
			}
		}
	}

	if n.not != nil && valid(n.not, v) {
		add("'not' failed")
	}
	for _, s := range n.allOf {
		out = append(out, check(s, v, loc)...)
	}
	if len(n.anyOf) > 0 {
		var failed []finding
		matched := false
		for _, s := range n.anyOf {
			fs := check(s, v, loc)
			if len(fs) == 0 {
				matched = true
				break
			}
			failed = append(failed, fs...)
		}
		if !matched {
			out = append(out, failed...)
		}
	}
	if len(n.oneOf) > 0 {
		var failed []finding
		matched := -1
		for i, s := range n.oneOf {
			fs := check(s, v, loc)
			if len(fs) > 0 {
				if matched == -1 {
					failed = append(failed, fs...)
				}
				continue
			}
			if matched != -1 {
				add("'oneOf' failed, subschemas " + groupInt(matched) + ", " + groupInt(i) + " matched")
				break
			}
			matched = i
		}
		if matched == -1 {
			out = append(out, failed...)
		}
	}
	if n.ifNode != nil {
		if valid(n.ifNode, v) {
			if n.thenNode != nil {
				out = append(out, check(n.thenNode, v, loc)...)
			}
		} else if n.elseNode != nil {
			out = append(out, check(n.elseNode, v, loc)...)
		}
	}
	return out
}

func isInteger(v any) bool {
	n, ok := v.(json.Number)
	if !ok {
		return false
	}
	d, ok := numberOf(n)
	return ok && d.isInt()
}

// equals is JSON equality: numbers compare by value, so 1 equals 1.0.
func equals(a, b any) bool {
	switch a := a.(type) {
	case map[string]any:
		b, ok := b.(map[string]any)
		if !ok || len(a) != len(b) {
			return false
		}
		for k, av := range a {
			bv, ok := b[k]
			if !ok || !equals(av, bv) {
				return false
			}
		}
		return true
	case []any:
		b, ok := b.([]any)
		if !ok || len(a) != len(b) {
			return false
		}
		for i := range a {
			if !equals(a[i], b[i]) {
				return false
			}
		}
		return true
	case nil:
		return b == nil
	case bool:
		b, ok := b.(bool)
		return ok && a == b
	case string:
		b, ok := b.(string)
		return ok && a == b
	case json.Number:
		b, ok := b.(json.Number)
		if !ok {
			return false
		}
		da, okA := numberOf(a)
		db, okB := numberOf(b)
		return okA && okB && da.cmp(db) == 0
	}
	return false
}

// duplicate returns the first pair of equal items, earlier index first: the
// later item is the first one that equals an earlier one, and the earlier is
// the first item it equals.
func duplicate(arr []any) (int, int, bool) {
	for i := 1; i < len(arr); i++ {
		for j := 0; j < i; j++ {
			if equals(arr[i], arr[j]) {
				return j, i, true
			}
		}
	}
	return 0, 0, false
}

func inEnum(n *node, v any) bool {
	if n.enumTypes&typeOf(v) == 0 {
		return false
	}
	for _, item := range n.enum {
		if equals(v, item) {
			return true
		}
	}
	return false
}

func primitive(v any) bool {
	switch v.(type) {
	case []any, map[string]any:
		return false
	}
	return true
}

func enumMessage(want []any) string {
	for _, item := range want {
		if !primitive(item) {
			return "'enum' failed"
		}
	}
	if len(want) == 1 {
		return "value must be " + display(want[0])
	}
	shown := make([]string, len(want))
	for i, item := range want {
		shown[i] = display(item)
	}
	return "value must be one of " + strings.Join(shown, ", ")
}

// display renders a primitive schema value: a string single-quoted, anything
// else as Go prints it.
func display(v any) string {
	if s, ok := v.(string); ok {
		return quote(s)
	}
	return fmt.Sprintf("%v", v)
}

// quote single-quotes s with Go escapes, leaving double quotes bare and
// escaping single ones.
func quote(s string) string {
	s = strconv.Quote(s)
	s = strings.ReplaceAll(s, `\"`, `"`)
	s = strings.ReplaceAll(s, `'`, `\'`)
	return "'" + s[1:len(s)-1] + "'"
}

func joinQuoted(arr []string) string {
	quoted := make([]string, len(arr))
	for i, s := range arr {
		quoted[i] = quote(s)
	}
	return strings.Join(quoted, ", ")
}
