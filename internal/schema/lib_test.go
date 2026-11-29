// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package schema

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
	jskind "github.com/santhosh-tekuri/jsonschema/v6/kind"
	"go.yaml.in/yaml/v3"
	"golang.org/x/text/language"
	"golang.org/x/text/message"

	"github.com/c65llc/airframe/internal/diag"
)

var (
	libMu       sync.Mutex
	libCompiled = map[string]*jsonschema.Schema{}
)

func libCompile(kind string) (*jsonschema.Schema, error) {
	libMu.Lock()
	defer libMu.Unlock()
	if s, ok := libCompiled[kind]; ok {
		return s, nil
	}
	src, ok := sources[kind]
	if !ok {
		return nil, fmt.Errorf("unknown schema kind %q", kind)
	}
	raw, err := jsonschema.UnmarshalJSON(bytes.NewReader(src))
	if err != nil {
		return nil, err
	}
	url := "airframe://schema/" + kind + ".json"
	c := jsonschema.NewCompiler()
	if err := c.AddResource(url, raw); err != nil {
		return nil, err
	}
	s, err := c.Compile(url)
	if err != nil {
		return nil, err
	}
	libCompiled[kind] = s
	return s, nil
}

// libValidate is Validate as it was before Airframe had its own evaluator:
// it validates with github.com/santhosh-tekuri/jsonschema/v6 and prints its
// messages with golang.org/x/text. It is kept, verbatim, only for the
// differential test, so neither module is linked into a binary.
func libValidate(kind string, doc any) []diag.Diagnostic {
	s, err := libCompile(kind)
	if err != nil {
		return []diag.Diagnostic{invalid(err.Error(), "", 0)}
	}
	var root *yaml.Node
	value := doc
	if n, ok := doc.(*yaml.Node); ok {
		root = n
		if n.Kind == yaml.DocumentNode && len(n.Content) > 0 {
			root = n.Content[0]
		}
		value = nil
		if ds := checkKeys(root, nil); len(ds) > 0 {
			return ds
		}
		if root != nil && root.Kind != 0 {
			if err := root.Decode(&value); err != nil {
				return []diag.Diagnostic{invalid(err.Error(), "", root.Line)}
			}
		}
	}
	// Round-trip through JSON so the validator sees only JSON types.
	b, err := json.Marshal(value)
	if err != nil {
		return []diag.Diagnostic{invalid("document is not JSON-representable: "+err.Error(), "", 0)}
	}
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(b))
	if err != nil {
		return []diag.Diagnostic{invalid(err.Error(), "", 0)}
	}
	verr := s.Validate(inst)
	if verr == nil {
		return nil
	}
	ve, ok := verr.(*jsonschema.ValidationError)
	if !ok {
		return []diag.Diagnostic{invalid(verr.Error(), "", 0)}
	}
	p := message.NewPrinter(language.English)
	var out []diag.Diagnostic
	seen := map[string]bool{}
	var walk func(e *jsonschema.ValidationError)
	walk = func(e *jsonschema.ValidationError) {
		if len(e.Causes) > 0 {
			for _, c := range e.Causes {
				walk(c)
			}
			return
		}
		loc := e.InstanceLocation
		// An unknown key is reported at the key itself, one finding per key.
		if ap, ok := e.ErrorKind.(*jskind.AdditionalProperties); ok {
			for _, k := range ap.Properties {
				add(&out, seen, fmt.Sprintf("unknown key %q", k), append(append([]string{}, loc...), k), root)
			}
			return
		}
		add(&out, seen, e.ErrorKind.LocalizedString(p), loc, root)
	}
	walk(ve)
	return out
}
