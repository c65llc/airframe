// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package extends

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"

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

// Repath is airframe.yaml's source src with extends.path changed to to,
// every other byte as it was: the path's text is replaced where it has
// one, a path is added after extends.commit where it has none, and with
// to "" (the repo's root) the path is removed. A flow-style extends block
// gets ", path: <to>" after the commit, and loses ", path: <old>".
func Repath(src []byte, to string) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(src, &doc); err != nil {
		return nil, fmt.Errorf("parse airframe.yaml: %w", err)
	}
	var root *yaml.Node
	if len(doc.Content) > 0 {
		root = doc.Content[0]
	}
	ext := field(root, "extends")
	commit := field(ext, "commit")
	if commit == nil || commit.Kind != yaml.ScalarNode {
		return nil, errors.New("airframe.yaml has no extends.commit")
	}
	var key, old *yaml.Node
	for i := 0; i+1 < len(ext.Content); i += 2 {
		if ext.Content[i].Value == "path" {
			key, old = ext.Content[i], ext.Content[i+1]
		}
	}
	switch {
	case old != nil && old.Kind != yaml.ScalarNode:
		return nil, errors.New("extends.path is not a string")
	case old != nil && old.Value == to:
		return src, nil
	case old == nil && to == "":
		return src, nil
	case old != nil && to != "":
		start, end, err := lineSpan(src, old.Line)
		if err != nil {
			return nil, err
		}
		at := min(start+old.Column-1, end)
		i := bytes.Index(src[at:end], []byte(old.Value))
		if i < 0 {
			return nil, fmt.Errorf("extends.path's text is not on line %d of airframe.yaml", old.Line)
		}
		return splice(src, at+i, at+i+len(old.Value), to), nil
	case old != nil: // remove it
		start, end, err := lineSpan(src, key.Line)
		if err != nil {
			return nil, err
		}
		if ext.Style&yaml.FlowStyle == 0 {
			// Block style: the line holds the key alone.
			if key.Line == old.Line && bytes.HasPrefix(bytes.TrimSpace(src[start:end]), []byte("path:")) {
				next := end
				if next < len(src) {
					next++
				}
				return splice(src, start, next, ""), nil
			}
			return nil, errors.New("extends.path shares its line with another key; remove it by hand")
		}
		line := src[start:end]
		at := bytes.Index(line, []byte("path:"))
		comma := bytes.LastIndexByte(line[:max(at, 0)], ',')
		vEnd := bytes.Index(line[max(at, 0):], []byte(old.Value))
		if at < 0 || comma < 0 || vEnd < 0 {
			return nil, errors.New("extends.path is not where airframe can remove it; remove it by hand")
		}
		cut := at + vEnd + len(old.Value)
		if cut < len(line) && (line[cut] == '"' || line[cut] == '\'') {
			cut++
		}
		return splice(src, start+comma, start+cut, ""), nil
	}
	// Add it after the commit.
	start, end, err := lineSpan(src, commit.Line)
	if err != nil {
		return nil, err
	}
	if ext.Style&yaml.FlowStyle != 0 {
		at := min(start+commit.Column-1, end)
		i := bytes.Index(src[at:end], []byte(commit.Value))
		if i < 0 {
			return nil, fmt.Errorf("extends.commit's text is not on line %d of airframe.yaml", commit.Line)
		}
		cut := at + i + len(commit.Value)
		if cut < end && (src[cut] == '"' || src[cut] == '\'') {
			cut++
		}
		return splice(src, cut, cut, ", path: "+to), nil
	}
	var ck *yaml.Node
	for i := 0; i+1 < len(ext.Content); i += 2 {
		if ext.Content[i].Value == "commit" {
			ck = ext.Content[i]
		}
	}
	nl := "\n"
	if end > start && src[end-1] == '\r' {
		nl = "\r\n"
	}
	line := strings.Repeat(" ", ck.Column-1) + "path: " + to + nl
	if end == len(src) {
		return append(append(slices.Clone(src), nl...), line[:len(line)-len(nl)]...), nil
	}
	return splice(src, end+1, end+1, line), nil
}

// lineSpan is the byte range of line n (1-based) of src, without its
// newline.
func lineSpan(src []byte, n int) (start, end int, err error) {
	for line := 1; line < n; line++ {
		i := bytes.IndexByte(src[start:], '\n')
		if i < 0 {
			return 0, 0, fmt.Errorf("airframe.yaml has no line %d", n)
		}
		start += i + 1
	}
	end = len(src)
	if i := bytes.IndexByte(src[start:], '\n'); i >= 0 {
		end = start + i
	}
	return start, end, nil
}

// splice is src with [from, to) replaced by s.
func splice(src []byte, from, to int, s string) []byte {
	out := make([]byte, 0, len(src)-(to-from)+len(s))
	out = append(out, src[:from]...)
	out = append(out, s...)
	return append(out, src[to:]...)
}
