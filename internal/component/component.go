// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Package component loads the component records under <content>/components/:
// one <id>.yaml per component, naming the component-tier tokens it owns and
// the files allowed to read them.
package component

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"go.yaml.in/yaml/v3"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/schema"
	"github.com/c65llc/airframe/internal/tokens"
)

// Dir is the directory, under the content root, that holds component files.
const Dir = "components"

// Tier is the token tier a component owns.
const Tier = "component"

// Component is one components/<id>.yaml. Owners are repo-relative globs of
// the files allowed to read Tokens; a Shared component's tokens are readable
// by any consumer. Noun, Description, Rulings, Variants, HostedBy and
// Implementations are accepted and type-checked, and given rules later.
// Rulings holds the one ruling of the string form, or each of the list
// form, in file order. HostedBy is "" when null or unset. Line is the line
// of the record's top-level mapping.
//
// In an app that extends a base, a component may come from the base's
// components/ (see FromBase and Over). Base is then true when no app file
// lays anything over it: File is the base's virtual path, and it has no
// owners, implementations or Storybook mappings, which name files in the
// base's repository.
type Component struct {
	Contract          *Contract
	contractFile      string
	baseContractFile  string
	transitionLines   map[string]int
	ID, File          string
	Line              int
	Tokens, Owners    []string
	Shared            bool
	Noun, Description string
	Figma             string
	Storybook         *StorybookMapping
	Rulings           []string
	Variants          []Variant
	HostedBy          string
	Implementations   map[string]string
	Base              bool

	variantDefinitions             []VariantDefinition
	variantsFile, baseVariantsFile string

	tokensLine int   // line of the tokens key; 0 when unset
	tokenLines []int // line of each Tokens item
	// rulingLines is the line of each Rulings item; rulingList is set when
	// the file gives ruling as a list.
	rulingLines []int
	rulingList  bool
	// variantLines is the line of each Variants item.
	variantLines []int
	// lines are the lines of the ruling and hostedBy values, of the
	// implementations key, and of each implementations.<platform> value.
	lines map[string]int
	// inherited is how many of Tokens, at the front, the base listed:
	// the base's CI checked them, so Check does not.
	inherited  int
	sharedSet  bool   // the file sets shared
	rulingFile string // the file the rulings are from, when not File
}

// Variant is one of a component's named forms: a button's primary or
// plain. Tokens are the component's own tokens it reads, a subset of the
// component's Tokens.
type Variant struct {
	ID          string   `json:"id"`
	Description string   `json:"description"`
	Tokens      []string `json:"tokens"`
}

// RulingAt is the file, line and path of Rulings[i]: the base's when an
// app file over a base component gives none of its own. The path is
// "ruling" for the string form and "ruling.<i>" for the list form.
func (c *Component) RulingAt(i int) (file string, line int, at string) {
	file, line, at = c.File, c.LineOf("ruling"), "ruling"
	if c.rulingFile != "" {
		file = c.rulingFile
	}
	if c.rulingList && i < len(c.rulingLines) {
		line, at = c.rulingLines[i], "ruling."+strconv.Itoa(i)
	}
	return file, line, at
}

// LineOf is the line of at in the file: "ruling", "hostedBy",
// "implementations" (its key) or "implementations.<platform>" (that
// value). It is the record's Line when at is not set.
func (c *Component) LineOf(at string) int {
	if l, ok := c.lines[at]; ok {
		return l
	}
	return c.Line
}

func invalid(file, at string, line int, format string, a ...any) diag.Diagnostic {
	return diag.Diagnostic{
		Rule: schema.RuleID, Severity: diag.Error, File: file, Path: at, Line: line,
		Message: fmt.Sprintf(format, a...), Docs: diag.DocsURL(schema.RuleID),
	}
}

// isString is a plain YAML string scalar, not a timestamp or other scalar
// that JSON validation would see as a string.
func isString(n *yaml.Node) bool { return n.Kind == yaml.ScalarNode && n.ShortTag() == "!!str" }

var driveLetter = regexp.MustCompile(`^[A-Za-z]:`)

// Parse reads the component file at file, a repo-relative path whose
// basename (minus .yaml) the id must equal. On any diagnostic it returns
// nil; every diagnostic carries file.
func Parse(file string, data []byte) (*Component, []diag.Diagnostic) { return Over(nil, file, data) }

// ContractSources reports the effective declaration and the shared declaration
// beneath it. Empty paths mean that no corresponding contract exists.
func (c *Component) ContractSources() (source, base string) {
	if c.Contract == nil {
		return "", ""
	}
	source = cmpOr(c.contractFile, c.File)
	base = c.baseContractFile
	if c.Base {
		base = source
	}
	return source, base
}

// FromBase is base component c as an extending app sees it before any app
// file is laid over it: Base set, and no local owners, implementations or
// Storybook mapping.
func FromBase(c *Component) *Component {
	b := *c
	b.Base, b.Owners, b.Implementations, b.Storybook = true, nil, nil, nil
	b.inherited = len(b.Tokens)
	return &b
}

// Over is Parse for an app's file over base component base (nil for none):
// the app's owners and implementations, its noun, ruling and hostedBy
// when it sets them and the base's otherwise, shared as the app sets it or
// else as the base does, and the base's tokens followed by any the app
// lists too. Owners are required unless the result is shared.
func Over(base *Component, file string, data []byte) (*Component, []diag.Diagnostic) {
	root, bad := schema.DecodeYAML(data)
	if bad != nil {
		bad.File = file
		return nil, []diag.Diagnostic{*bad}
	}
	if ds := schema.Validate("component", &root); len(ds) > 0 {
		for i := range ds {
			ds[i].File = file
			// Unlike ordinary schema values, a rejected copied link
			// may contain authentication material. Keep its location
			// and severity without including the supplied URL.
			if ds[i].Path == "figma" {
				ds[i].Message = figmaLinkProblem + ", or null to clear an inherited mapping; " + figmaLinkRecovery
			}
		}
		return nil, ds
	}
	n := root.Content[0]
	c := &Component{File: file, Line: n.Line, lines: map[string]int{}}
	stringAt := func(at string, v *yaml.Node) (string, *diag.Diagnostic) {
		if !isString(v) {
			d := invalid(file, at, v.Line, "%s must be a string", at)
			return "", &d
		}
		return v.Value, nil
	}
	var idNode, ownersNode *yaml.Node
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i].Value, n.Content[i+1]
		var err *diag.Diagnostic
		switch k {
		case "id":
			idNode = v
			c.ID, err = stringAt(k, v)
		case "noun":
			c.Noun, err = stringAt(k, v)
		case "description":
			c.Description, err = stringAt(k, v)
		case "figma":
			c.lines[k] = v.Line
			if v.ShortTag() != "!!null" {
				c.Figma = v.Value
				if _, failure := ParseFigmaComponentURL(c.Figma); failure != nil {
					return nil, []diag.Diagnostic{invalid(file, k, v.Line, "%v", failure)}
				}
			}
		case "storybook":
			mapping := &StorybookMapping{}
			if failure := v.Decode(mapping); failure != nil {
				return nil, []diag.Diagnostic{invalid(file, k, v.Line, "invalid Storybook mapping; declare its framework, component and stories path")}
			}
			if field, problem := mapping.validate(); problem != "" {
				line := v.Line
				for j := 0; j+1 < len(v.Content); j += 2 {
					if v.Content[j].Value == field {
						line = v.Content[j+1].Line
						break
					}
				}
				return nil, []diag.Diagnostic{invalid(file, k+"."+field, line, "%s", problem)}
			}
			c.Storybook = mapping
		case "ruling":
			c.lines[k] = v.Line
			if v.Kind != yaml.SequenceNode {
				var s string
				s, err = stringAt(k, v)
				c.Rulings, c.rulingLines = []string{s}, []int{v.Line}
				break
			}
			c.rulingList = true
			for j, it := range v.Content {
				var s string
				if s, err = stringAt(k+"."+strconv.Itoa(j), it); err != nil {
					break
				}
				c.Rulings = append(c.Rulings, s)
				c.rulingLines = append(c.rulingLines, it.Line)
			}
		case "variants":
			c.lines[k] = n.Content[i].Line
			err = c.parseVariants(file, v)
		case "hostedBy":
			c.lines[k] = v.Line
			if v.ShortTag() != "!!null" {
				c.HostedBy, err = stringAt(k, v)
			}
		case "contract":
			if problem := contractNumberPrecision(file, v, k); problem != nil {
				return nil, []diag.Diagnostic{*problem}
			}
			c.Contract = &Contract{}
			c.transitionLines = transitionSourceLines(v)
			if failure := v.Decode(c.Contract); failure != nil {
				return nil, []diag.Diagnostic{invalid(file, k, v.Line, "contract: %v", failure)}
			}
			if failure := c.Contract.Validate(); failure != nil {
				if problem, ok := failure.(*transitionProblem); ok {
					return nil, []diag.Diagnostic{c.transitionFinding(problem.key, problem.reason)}
				}
				return nil, []diag.Diagnostic{invalid(file, k, v.Line, "contract: %v", failure)}
			}
		case "shared":
			c.Shared = v.Value == "true" // the schema checked it is a boolean
			c.sharedSet = true
		case "tokens":
			c.tokensLine = n.Content[i].Line
			for j, it := range v.Content {
				var s string
				if s, err = stringAt(k+"."+strconv.Itoa(j), it); err != nil {
					break
				}
				c.Tokens = append(c.Tokens, s)
				c.tokenLines = append(c.tokenLines, it.Line)
			}
		case "owners":
			ownersNode = n.Content[i]
			for j, it := range v.Content {
				at := k + "." + strconv.Itoa(j)
				var s string
				if s, err = stringAt(at, it); err != nil {
					break
				}
				if e := ownerProblem(s); e != "" {
					d := invalid(file, at, it.Line, "owner %q %s", s, e)
					err = &d
					break
				}
				c.Owners = append(c.Owners, s)
			}
		case "implementations":
			c.Implementations = map[string]string{}
			c.lines[k] = n.Content[i].Line
			for j := 0; j+1 < len(v.Content); j += 2 {
				c.lines[k+"."+v.Content[j].Value] = v.Content[j+1].Line
				var s string
				if s, err = stringAt(k+"."+v.Content[j].Value, v.Content[j+1]); err != nil {
					break
				}
				c.Implementations[v.Content[j].Value] = s
			}
		}
		if err != nil {
			return nil, []diag.Diagnostic{*err}
		}
	}
	if want := strings.TrimSuffix(path.Base(file), ".yaml"); c.ID != want {
		return nil, []diag.Diagnostic{invalid(file, "id", idNode.Line,
			"id %s must equal the file's basename (%s)", c.ID, want)}
	}
	if base != nil {
		c.over(base)
	}
	if d := c.checkVariants(file); d != nil {
		return nil, []diag.Diagnostic{*d}
	}
	if !c.Shared && len(c.Owners) == 0 {
		line := c.Line
		if ownersNode != nil {
			line = ownersNode.Line
		}
		return nil, []diag.Diagnostic{invalid(file, "owners", line,
			"component %s: owners is required and non-empty unless shared: true; owners are declared, never inferred", c.ID)}
	}
	return c, nil
}

// over fills what c, an app's file, leaves to base b.
func (c *Component) over(b *Component) {
	baseSource, _ := b.ContractSources()
	c.baseContractFile = baseSource
	if c.Contract == nil {
		c.Contract = b.Contract
		c.contractFile = baseSource
		c.transitionLines = b.transitionLines
	}
	if c.Noun == "" {
		c.Noun = b.Noun
	}
	if c.Description == "" {
		c.Description = b.Description
	}
	if _, ok := c.lines["ruling"]; !ok && len(b.Rulings) > 0 {
		c.Rulings, c.rulingLines, c.rulingList = slices.Clone(b.Rulings), slices.Clone(b.rulingLines), b.rulingList
		c.rulingFile = cmpOr(b.rulingFile, b.File)
		c.lines["ruling"] = b.LineOf("ruling")
	}
	variantSource, _ := b.VariantSources()
	c.baseVariantsFile = variantSource
	if _, ok := c.lines["variants"]; !ok {
		c.Variants = slices.Clone(b.Variants)
		c.variantDefinitions = b.VariantDefinitions()
		c.variantsFile = variantSource
	}
	if _, ok := c.lines["figma"]; !ok {
		c.Figma = b.Figma
	}
	if _, ok := c.lines["hostedBy"]; !ok {
		c.HostedBy = b.HostedBy
	}
	if !c.sharedSet {
		c.Shared = b.Shared
	}
	toks, lines := slices.Clone(b.Tokens), slices.Clone(b.tokenLines)
	for i, t := range c.Tokens {
		if !slices.Contains(b.Tokens, t) {
			toks, lines = append(toks, t), append(lines, c.tokenLines[i])
		}
	}
	c.Tokens, c.tokenLines, c.inherited = toks, lines, len(b.Tokens)
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// parseVariants reads the variants list v, which the schema checked is a
// list of objects with a kebab-case id.
func (c *Component) parseVariants(file string, v *yaml.Node) *diag.Diagnostic {
	c.variantsFile = file
	c.variantDefinitions = []VariantDefinition{}
	for j, it := range v.Content {
		at := "variants." + strconv.Itoa(j)
		var vr Variant
		var definition VariantDefinition
		for i := 0; i+1 < len(it.Content); i += 2 {
			k, val := it.Content[i].Value, it.Content[i+1]
			switch k {
			case "id", "description":
				if !isString(val) {
					d := invalid(file, at+"."+k, val.Line, "%s.%s must be a string", at, k)
					return &d
				}
				if k == "id" {
					vr.ID = val.Value
				} else {
					vr.Description = val.Value
					definition.Description = &vr.Description
				}
			case "tokens":
				for x, t := range val.Content {
					if !isString(t) {
						d := invalid(file, at+".tokens."+strconv.Itoa(x), t.Line, "%s.tokens.%d must be a string", at, x)
						return &d
					}
					vr.Tokens = append(vr.Tokens, t.Value)
				}
				tokens := append([]string{}, vr.Tokens...)
				definition.Tokens = &tokens
			}
		}
		if slices.ContainsFunc(c.Variants, func(o Variant) bool { return o.ID == vr.ID }) {
			d := invalid(file, at+".id", it.Line, "component %s: variant %s is listed twice; each variant id is unique in the component", c.ID, vr.ID)
			return &d
		}
		definition.ID = vr.ID
		c.variantDefinitions = append(c.variantDefinitions, definition)
		c.Variants = append(c.Variants, vr)
		c.variantLines = append(c.variantLines, it.Line)
	}
	return nil
}

// checkVariants reports the first variant token the component does not
// own: a variant names which of the component's tokens it reads.
func (c *Component) checkVariants(file string) *diag.Diagnostic {
	if _, ok := c.lines["variants"]; !ok {
		return nil // the base's, checked by the base's CI
	}
	for j, vr := range c.Variants {
		for _, t := range vr.Tokens {
			if !slices.Contains(c.Tokens, t) {
				d := invalid(file, "variants."+strconv.Itoa(j)+".tokens", c.variantLines[j],
					"component %s: variant %s reads %s, which the component's tokens does not list; a variant names which of the component's own tokens it reads", c.ID, vr.ID, t)
				return &d
			}
		}
	}
	return nil
}

// ownerProblem says what is wrong with owner glob g, or "" when it is a
// valid repo-relative glob.
func ownerProblem(g string) string {
	clean := path.Clean(g)
	if path.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, "../") ||
		strings.Contains(g, `\`) || driveLetter.MatchString(g) {
		return "must be a repo-relative glob: a slash path under the project root"
	}
	if !doublestar.ValidatePattern(g) {
		return "is not a valid glob"
	}
	// Consumer paths are clean, so a glob that is not (./a, a//b, a/)
	// would match no file and silently own nothing.
	if clean != g {
		return fmt.Sprintf("is not a clean path (%s); it would never match a repo-relative file", clean)
	}
	return ""
}

// Check runs the consistency checks between the loaded components and the
// token set, with findings located at the declaring component or token:
//   - every listed token exists, has tier component and names the component;
//   - every component-tier token naming component X is in X's tokens list;
//   - every contract transition names an owned transition token.
//
// A token whose component is not in cs is skipped: either its file did not
// load (already reported) or it has none, which is not a load error (a
// consumer read of it is token-owner-violation). Findings are in
// component-id order, then token order.
func Check(cs map[string]*Component, set *tokens.Set) []diag.Diagnostic {
	if set == nil {
		return nil
	}
	var out []diag.Diagnostic
	ids := make([]string, 0, len(cs))
	for id := range cs {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		c := cs[id]
		out = append(out, c.checkTransitions(set)...)
		for i, name := range c.Tokens[c.inherited:] {
			i += c.inherited
			at, line := "tokens."+strconv.Itoa(i-c.inherited), c.tokenLines[i]
			t, ok := set.Tokens[name]
			switch {
			case !ok:
				out = append(out, invalid(c.File, at, line, "component %s: listed token %s does not exist", id, name))
			case t.Tier != Tier:
				out = append(out, invalid(c.File, at, line, "component %s: listed token %s is tier %s, not %s (%s:%d)",
					id, name, tierName(t.Tier), Tier, t.File, t.Line))
			case t.Component != id:
				owner := "no component"
				if t.Component != "" {
					owner = "component " + t.Component
				}
				out = append(out, invalid(c.File, at, line, "component %s: listed token %s belongs to %s, not %s (%s:%d)",
					id, name, owner, id, t.File, t.Line))
			}
		}
	}
	for _, name := range set.Order {
		t := set.Tokens[name]
		if t.Tier != Tier || t.Component == "" {
			continue
		}
		c, ok := cs[t.Component]
		if !ok || slices.Contains(c.Tokens, name) {
			continue
		}
		if c.Base {
			// No app file to fix: the finding is the token's.
			out = append(out, invalid(t.File, strings.Join(t.Path, "."), t.Line,
				"%s is a component-tier token of base component %s, which only the base lists; list it in %s/%s.yaml in this project (an app file over the base's)",
				name, c.ID, Dir, c.ID))
			continue
		}
		line := c.tokensLine
		if line == 0 {
			line = c.Line
		}
		out = append(out, invalid(c.File, "tokens", line,
			"component %s: %s (%s:%d) is a component-tier token of %s, but %s's tokens does not list it",
			c.ID, name, t.File, t.Line, c.ID, c.ID))
	}
	return out
}

func tierName(t string) string {
	if t == "" {
		return "unset"
	}
	return t
}
