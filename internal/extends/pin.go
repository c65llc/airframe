// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package extends

import (
	"bytes"
	"errors"
	"fmt"

	"go.yaml.in/yaml/v3"
)

// Repin is airframe.yaml's source src with extends.commit changed from
// from to to and every other byte, comments, quoting and line endings
// included, as it was. The yaml node locates the scalar; only its text
// is replaced.
func Repin(src []byte, from, to string) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(src, &doc); err != nil {
		return nil, fmt.Errorf("parse airframe.yaml: %w", err)
	}
	var root *yaml.Node
	if len(doc.Content) > 0 {
		root = doc.Content[0]
	}
	n := field(field(root, "extends"), "commit")
	if n == nil || n.Kind != yaml.ScalarNode {
		return nil, errors.New("airframe.yaml has no extends.commit")
	}
	if n.Value != from {
		return nil, fmt.Errorf("extends.commit is %s, not %s", n.Value, from)
	}
	start := 0
	for line := 1; line < n.Line; line++ {
		i := bytes.IndexByte(src[start:], '\n')
		if i < 0 {
			return nil, fmt.Errorf("airframe.yaml has no line %d", n.Line)
		}
		start += i + 1
	}
	end := len(src)
	if i := bytes.IndexByte(src[start:], '\n'); i >= 0 {
		end = start + i
	}
	// The column counts characters, at most the bytes before the value,
	// so searching from it cannot skip the value; a comment after it may
	// name the commit too, and is left alone.
	at := min(start+n.Column-1, end)
	i := bytes.Index(src[at:end], []byte(from))
	if i < 0 {
		return nil, fmt.Errorf("extends.commit's text is not on line %d of airframe.yaml", n.Line)
	}
	at += i
	out := make([]byte, 0, len(src)-len(from)+len(to))
	out = append(out, src[:at]...)
	out = append(out, to...)
	return append(out, src[at+len(from):]...), nil
}

// field is mapping n's value under key, or nil.
func field(n *yaml.Node, key string) *yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}
