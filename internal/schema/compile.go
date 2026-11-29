// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package schema

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Airframe validates its documents with its own JSON Schema evaluator, not a
// general-purpose library: the embedded schemas use a small subset of draft
// 2020-12, and a library that implements all of it (and localises its
// messages) costs airframe.wasm more than the rest of the schema package.
//
// The subset is exactly the keywords below. Compiling a schema that uses any
// other keyword is an error, so a schema edit that reaches for one fails the
// tests instead of silently going unchecked.

// annotations are keywords that never affect validation.
var annotations = map[string]bool{
	"$schema": true, "$comment": true, "title": true, "description": true,
	"examples": true, "default": true, "deprecated": true, "readOnly": true, "writeOnly": true,
}

// keywords are the assertions and applicators the evaluator implements.
var keywords = map[string]bool{
	"$defs": true, "$ref": true,
	"type": true, "const": true, "enum": true,
	"properties": true, "patternProperties": true, "additionalProperties": true,
	"propertyNames": true, "required": true, "minProperties": true,
	"items": true, "prefixItems": true, "minItems": true, "maxItems": true, "uniqueItems": true,
	"minLength": true, "pattern": true,
	"minimum": true, "maximum": true,
	"not": true, "allOf": true, "anyOf": true, "oneOf": true,
	"if": true, "then": true, "else": true,
}

// jsonType is one JSON Schema type; a set of them is a bitmask.
type jsonType uint8

const (
	nullType jsonType = 1 << iota
	booleanType
	numberType
	integerType
	stringType
	arrayType
	objectType
)

// typeOrder is the order types are listed in a "got X, want Y" message.
var typeOrder = []jsonType{nullType, booleanType, numberType, integerType, stringType, arrayType, objectType}

var typeNames = map[jsonType]string{
	nullType: "null", booleanType: "boolean", numberType: "number", integerType: "integer",
	stringType: "string", arrayType: "array", objectType: "object",
}

func (t jsonType) String() string { return typeNames[t] }

// names lists the types in a set in typeOrder.
func (t jsonType) names() []string {
	var out []string
	for _, one := range typeOrder {
		if t&one != 0 {
			out = append(out, one.String())
		}
	}
	return out
}

// typeOf is the JSON type of a decoded value. A number is always numberType:
// whether it is also an integer is a question only the type keyword asks.
func typeOf(v any) jsonType {
	switch v.(type) {
	case nil:
		return nullType
	case bool:
		return booleanType
	case json.Number:
		return numberType
	case string:
		return stringType
	case []any:
		return arrayType
	case map[string]any:
		return objectType
	}
	return 0
}

// node is one compiled schema or subschema.
type node struct {
	loc    string // JSON pointer from the document root; "" is the root
	always *bool  // set for the boolean schemas true and false

	types     jsonType
	hasConst  bool
	constVal  any
	hasEnum   bool
	enum      []any
	enumTypes jsonType
	ref       *node

	minProperties     *int
	required          []string
	properties        map[string]*node
	patternProperties []patternNode
	noAdditional      bool  // additionalProperties: false
	additional        *node // additionalProperties as a schema
	propertyNames     *node

	minItems, maxItems *int
	uniqueItems        bool
	prefixItems        []*node
	items              *node

	minLength *int
	pattern   *regexp.Regexp

	minimum, maximum *bound

	not                 *node
	allOf, anyOf, oneOf []*node
	ifNode, thenNode    *node
	elseNode            *node
}

// bound is a minimum or maximum: its value, and its text as the schema
// writes it.
type bound struct {
	d    decimal
	text string
}

type patternNode struct {
	re *regexp.Regexp
	n  *node
}

// compiler turns one schema document into nodes, one per JSON pointer, so a
// $ref and the subschema it names share a node.
type compiler struct {
	doc   any
	nodes map[string]*node
}

// compileSchema compiles the schema document src.
func compileSchema(src []byte) (*node, error) {
	dec := json.NewDecoder(bytes.NewReader(src))
	dec.UseNumber()
	var doc any
	if err := dec.Decode(&doc); err != nil {
		return nil, err
	}
	c := &compiler{doc: doc, nodes: map[string]*node{}}
	root, err := c.compile("", doc)
	if err != nil {
		return nil, err
	}
	if err := c.checkCycles(); err != nil {
		return nil, err
	}
	return root, nil
}

func escapeToken(tok string) string {
	return strings.ReplaceAll(strings.ReplaceAll(tok, "~", "~0"), "/", "~1")
}

// resolve follows a local $ref ("#" or "#/a/b") through the document and
// returns the canonical pointer and the value it names.
func (c *compiler) resolve(ref string) (string, any, error) {
	frag, ok := strings.CutPrefix(ref, "#")
	if !ok {
		return "", nil, fmt.Errorf("$ref %q: only local references (#/...) are supported", ref)
	}
	if strings.Contains(frag, "%") {
		return "", nil, fmt.Errorf("$ref %q: percent-encoded references are not supported", ref)
	}
	if frag == "" {
		return "", c.doc, nil
	}
	if !strings.HasPrefix(frag, "/") {
		return "", nil, fmt.Errorf("$ref %q: anchors are not supported", ref)
	}
	v, ptr := c.doc, ""
	for _, tok := range strings.Split(frag[1:], "/") {
		tok = strings.ReplaceAll(strings.ReplaceAll(tok, "~1", "/"), "~0", "~")
		switch cur := v.(type) {
		case map[string]any:
			next, ok := cur[tok]
			if !ok {
				return "", nil, fmt.Errorf("$ref %q: no such location", ref)
			}
			v = next
		case []any:
			i, err := strconv.Atoi(tok)
			if err != nil || i < 0 || i >= len(cur) {
				return "", nil, fmt.Errorf("$ref %q: no such location", ref)
			}
			v = cur[i]
		default:
			return "", nil, fmt.Errorf("$ref %q: no such location", ref)
		}
		ptr += "/" + escapeToken(tok)
	}
	return ptr, v, nil
}

func (c *compiler) compile(loc string, raw any) (*node, error) {
	if n, ok := c.nodes[loc]; ok {
		return n, nil
	}
	n := &node{loc: loc}
	c.nodes[loc] = n
	fail := func(kw, format string, args ...any) error {
		return fmt.Errorf("schema %s/%s: %s", loc, kw, fmt.Sprintf(format, args...))
	}
	if b, ok := raw.(bool); ok {
		n.always = &b
		return n, nil
	}
	obj, ok := raw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("schema %s: a schema is an object or a boolean", loc)
	}
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if !keywords[k] && !annotations[k] {
			return nil, fmt.Errorf("schema %s: keyword %q is not supported by Airframe's validator", loc, k)
		}
	}
	sub := func(kw string, v any) (*node, error) { return c.compile(loc+"/"+escapeToken(kw), v) }
	subs := func(kw string) ([]*node, error) {
		arr, ok := obj[kw].([]any)
		if !ok || len(arr) == 0 {
			return nil, fail(kw, "want a non-empty array of schemas")
		}
		out := make([]*node, len(arr))
		for i, v := range arr {
			s, err := c.compile(loc+"/"+kw+"/"+strconv.Itoa(i), v)
			if err != nil {
				return nil, err
			}
			out[i] = s
		}
		return out, nil
	}
	schemaMap := func(kw string) (map[string]any, error) {
		m, ok := obj[kw].(map[string]any)
		if !ok {
			return nil, fail(kw, "want an object of schemas")
		}
		return m, nil
	}
	count := func(kw string) (*int, error) {
		num, ok := obj[kw].(json.Number)
		if !ok {
			return nil, fail(kw, "want a non-negative integer")
		}
		i, err := strconv.Atoi(num.String())
		if err != nil || i < 0 {
			return nil, fail(kw, "want a non-negative integer")
		}
		return &i, nil
	}
	number := func(kw string) (*bound, error) {
		num, ok := obj[kw].(json.Number)
		if !ok {
			return nil, fail(kw, "want a number")
		}
		d, ok := numberOf(num)
		if !ok {
			return nil, fail(kw, "want a number")
		}
		return &bound{d, num.String()}, nil
	}
	var err error
	for _, k := range keys {
		v := obj[k]
		switch k {
		case "$defs":
			defs, err := schemaMap(k)
			if err != nil {
				return nil, err
			}
			for name, d := range defs {
				if _, err := c.compile(loc+"/$defs/"+escapeToken(name), d); err != nil {
					return nil, err
				}
			}
		case "$ref":
			s, ok := v.(string)
			if !ok {
				return nil, fail(k, "want a string")
			}
			ptr, target, err := c.resolve(s)
			if err != nil {
				return nil, fmt.Errorf("schema %s: %w", loc, err)
			}
			if n.ref, err = c.compile(ptr, target); err != nil {
				return nil, err
			}
		case "type":
			var names []any
			switch t := v.(type) {
			case string:
				names = []any{t}
			case []any:
				names = t
			}
			for _, name := range names {
				s, _ := name.(string)
				found := false
				for _, one := range typeOrder {
					if one.String() == s {
						n.types |= one
						found = true
					}
				}
				if !found {
					return nil, fail(k, "unknown type %v", name)
				}
			}
			if n.types == 0 {
				return nil, fail(k, "want a type name or an array of them")
			}
		case "const":
			n.hasConst, n.constVal = true, v
		case "enum":
			arr, ok := v.([]any)
			if !ok {
				return nil, fail(k, "want an array")
			}
			n.hasEnum, n.enum = true, arr
			for _, item := range arr {
				n.enumTypes |= typeOf(item)
			}
		case "properties":
			props, err := schemaMap(k)
			if err != nil {
				return nil, err
			}
			n.properties = map[string]*node{}
			for name, p := range props {
				if n.properties[name], err = c.compile(loc+"/properties/"+escapeToken(name), p); err != nil {
					return nil, err
				}
			}
		case "patternProperties":
			pats, err := schemaMap(k)
			if err != nil {
				return nil, err
			}
			names := make([]string, 0, len(pats))
			for p := range pats {
				names = append(names, p)
			}
			sort.Strings(names)
			for _, p := range names {
				re, err := regexp.Compile(p)
				if err != nil {
					return nil, fail(k, "%v", err)
				}
				s, err := c.compile(loc+"/patternProperties/"+escapeToken(p), pats[p])
				if err != nil {
					return nil, err
				}
				n.patternProperties = append(n.patternProperties, patternNode{re, s})
			}
		case "additionalProperties":
			// As in draft 2020-12 evaluators, false is kept apart from a
			// schema so every extra key is named in one finding.
			if b, ok := v.(bool); ok {
				n.noAdditional = !b
			} else if n.additional, err = sub(k, v); err != nil {
				return nil, err
			}
		case "propertyNames":
			if n.propertyNames, err = sub(k, v); err != nil {
				return nil, err
			}
		case "required":
			arr, ok := v.([]any)
			if !ok {
				return nil, fail(k, "want an array of strings")
			}
			for _, item := range arr {
				s, ok := item.(string)
				if !ok {
					return nil, fail(k, "want an array of strings")
				}
				n.required = append(n.required, s)
			}
		case "minProperties":
			if n.minProperties, err = count(k); err != nil {
				return nil, err
			}
		case "items":
			if n.items, err = sub(k, v); err != nil {
				return nil, err
			}
		case "prefixItems":
			if n.prefixItems, err = subs(k); err != nil {
				return nil, err
			}
		case "minItems":
			if n.minItems, err = count(k); err != nil {
				return nil, err
			}
		case "maxItems":
			if n.maxItems, err = count(k); err != nil {
				return nil, err
			}
		case "uniqueItems":
			b, ok := v.(bool)
			if !ok {
				return nil, fail(k, "want a boolean")
			}
			n.uniqueItems = b
		case "minLength":
			if n.minLength, err = count(k); err != nil {
				return nil, err
			}
		case "pattern":
			s, ok := v.(string)
			if !ok {
				return nil, fail(k, "want a string")
			}
			if n.pattern, err = regexp.Compile(s); err != nil {
				return nil, fail(k, "%v", err)
			}
		case "minimum":
			if n.minimum, err = number(k); err != nil {
				return nil, err
			}
		case "maximum":
			if n.maximum, err = number(k); err != nil {
				return nil, err
			}
		case "not":
			if n.not, err = sub(k, v); err != nil {
				return nil, err
			}
		case "allOf":
			if n.allOf, err = subs(k); err != nil {
				return nil, err
			}
		case "anyOf":
			if n.anyOf, err = subs(k); err != nil {
				return nil, err
			}
		case "oneOf":
			if n.oneOf, err = subs(k); err != nil {
				return nil, err
			}
		case "if":
			if n.ifNode, err = sub(k, v); err != nil {
				return nil, err
			}
		case "then":
			if n.thenNode, err = sub(k, v); err != nil {
				return nil, err
			}
		case "else":
			if n.elseNode, err = sub(k, v); err != nil {
				return nil, err
			}
		}
	}
	return n, nil
}

// sameInstance lists the subschemas that n applies to the very value n
// applies to, without descending into it.
func (n *node) sameInstance() []*node {
	var out []*node
	for _, s := range []*node{n.ref, n.not, n.ifNode, n.thenNode, n.elseNode} {
		if s != nil {
			out = append(out, s)
		}
	}
	out = append(out, n.allOf...)
	out = append(out, n.anyOf...)
	return append(out, n.oneOf...)
}

// checkCycles refuses a schema that can reach itself without descending
// into the value, which would evaluate forever.
func (c *compiler) checkCycles() error {
	const (
		visiting = 1
		done     = 2
	)
	state := map[*node]int{}
	var visit func(n *node) error
	visit = func(n *node) error {
		switch state[n] {
		case visiting:
			return fmt.Errorf("schema %s: reference cycle", n.loc)
		case done:
			return nil
		}
		state[n] = visiting
		for _, s := range n.sameInstance() {
			if err := visit(s); err != nil {
				return err
			}
		}
		state[n] = done
		return nil
	}
	locs := make([]string, 0, len(c.nodes))
	for loc := range c.nodes {
		locs = append(locs, loc)
	}
	sort.Strings(locs)
	for _, loc := range locs {
		if err := visit(c.nodes[loc]); err != nil {
			return err
		}
	}
	return nil
}
