// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Package config loads airframe.yaml: the tiers, mode axes, platforms and
// lint severities every other part of Airframe reads.
package config

import (
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"go.yaml.in/yaml/v3"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/schema"
)

// File is the name diagnostics report the config under.
const File = "airframe.yaml"

// Config is a loaded airframe.yaml.
type Config struct {
	Version        int
	Content        string
	Tiers          map[string]Tier
	Axes           []Axis // in file order
	AccentRequired []string
	Platforms      []Platform // in file order
	Naming         map[string]string
	Lint           LintConfig
	// Gantry is the repo-relative path of the Gantry project's gantry.yaml,
	// "" when airframe.yaml does not set one (package rulingref then looks
	// for a gantry.yaml at the root).
	Gantry string
	// Comps are the design comps lint reads for patterns no component
	// models: slash globs (doublestar) under the project root, in file
	// order. Only HTML boards are read.
	Comps []string
	// Figma configures an optional offline design-variable snapshot.
	Figma *Figma
	// Extends names the pinned base project this one builds on; nil when
	// airframe.yaml has no extends block.
	Extends *Extends
}

// Figma identifies a project-relative native Figma snapshot and, when
// needed, the configured output platform to compare with it.
type Figma struct {
	Snapshot string
	Platform string
}

// Extends is the extends block: a base project pinned to one commit.
// Path is the directory of the base's airframe.yaml inside the repo, a
// clean slash path such as "app-design", or "" for the repo's root.
type Extends struct {
	Name, Repo, Commit string
	Path               string
	Overrides          []Override // in file order
	Exempt             []Exempt   // in file order
	Line               int        // line of the extends key
}

// Exempt relaxes one of the base's invariants for the app's own tokens
// whose names match Tokens (path.Match globs), for Reason.
type Exempt struct {
	Invariant, Reason string
	Tokens            []string
	Line              int // line of the list item
}

// Label names the base in a message: base "reef-ui", with its path in
// the repo when it has one (base "app-chrome" (path app-design)).
func (e *Extends) Label() string {
	if e.Path == "" {
		return fmt.Sprintf("base %q", e.Name)
	}
	return fmt.Sprintf("base %q (path %s)", e.Name, e.Path)
}

// Override records a deliberate redefinition of one base token. Reason may
// be empty at load; a later stage reports that.
type Override struct {
	Token, Reason string
	Line          int // line of the list item
}

// TokenFilter selects which tokens a platform emits. The zero value allows
// every token.
type TokenFilter struct {
	Include, Exclude []string // path.Match globs
	// Tiers, when set, names the only tiers whose tokens are emitted.
	Tiers []string
}

// Allows reports whether the platform emits token name of tier tier: its
// tier is one of Tiers (empty means any), it matches Include (empty means
// "*") and it does not match Exclude, which wins.
func (f TokenFilter) Allows(name, tier string) bool {
	if len(f.Tiers) > 0 && !slices.Contains(f.Tiers, tier) {
		return false
	}
	match := func(globs []string) bool {
		for _, g := range globs {
			if ok, _ := path.Match(g, name); ok {
				return true
			}
		}
		return false
	}
	return (len(f.Include) == 0 || match(f.Include)) && !match(f.Exclude)
}

// Tier is one layer of the token hierarchy and who may read it.
type Tier struct {
	Name       string
	ReadableBy []string
}

// Axis is one dimension a token value may vary on. A deferred axis takes its
// values from Source, a file resolved by a later stage; until then Values is
// empty.
type Axis struct {
	Name    string
	Values  []string
	Base    string // the value $value is, rendered when no attribute is set
	Source  string // path after "from ", for a deferred axis
	Binding string // "runtime" or "build"
	Group   string
	Web     WebMode
}

// Deferred reports whether the axis takes its values from a file not yet loaded.
func (a Axis) Deferred() bool { return a.Source != "" }

// WebMode says how an axis is spelled in CSS. Selectors holds the per-value
// selectors (a value maps to one or several), Attr the data attribute, and
// Also extra conditions per value such as a media query.
type WebMode struct {
	Attr      string
	Selectors map[string][]string
	Also      map[string]string
}

// Platform is one output target. Emit lists its formats; Out maps each
// format to its output path. Consumers are the globs of files that read it.
type Platform struct {
	Name      string
	Emit      []string
	Out       map[string]string
	Consumers []string
	FanOut    string         // name of the build-bound axis the emitters fan out over
	Options   map[string]any // scalars as string, bool or float64; mappings as map[string]any
	Wrappers  []Wrapper      // hand-written token wrappers, in file order
	// ExternalProperties are path.Match globs over custom-property names
	// (--radix-*) that a library or script defines, not the tokens: a
	// var() of one is foreign. Only a platform that emits css has them.
	ExternalProperties []string
	// Tokens filters which tokens the platform emits.
	Tokens TokenFilter
	// CSSDeclarations are the css option declarations: plain CSS
	// declarations (color-scheme: dark) the css emitter writes into the
	// block of a mode key, "" for the :root block, in file order.
	CSSDeclarations map[ModeKey][]Declaration
	// CSSPrefix is the css option prefix: each custom property the css
	// emitter writes is --<prefix>-<name>, so a site's tokens cannot
	// collide with a framework's (Starlight's --sl-*, a page's --accent).
	// "" writes --<name>.
	CSSPrefix string
	// PendingDeclarations are declarations keys that name an axis only a
	// base declares; Config.ResolveDeclarations moves them into
	// CSSDeclarations once the base's axes are inherited.
	PendingDeclarations []PendingDeclarations
}

// PendingDeclarations is one declarations key whose axes wait on the base:
// the key as written, where it is, and its declarations.
type PendingDeclarations struct {
	Key, Path    string
	Line         int
	Declarations []Declaration
}

// Declaration is one plain CSS declaration, property: value.
type Declaration struct{ Property, Value string }

// Wrapper declares one hand-written wrapper root on a platform: a read of
// Root.<member> in a consumer file is a token read. A Generated wrapper's
// members are the platform's generated names; otherwise Map names a
// member's token directly and Patterns derive one from the member, Map
// winning over Patterns.
type Wrapper struct {
	Root      string
	Generated bool
	Map       map[string]string
	Patterns  []WrapperPattern // in file order
}

// WrapperPattern maps every member Match matches to Token, a template whose
// {1}…{9} are replaced by Match's capture groups.
type WrapperPattern struct {
	Match *regexp.Regexp
	Token string
}

// Option returns the scalar option key as a string; ok is false when it is
// unset or not a scalar.
func (p Platform) Option(key string) (string, bool) {
	switch v := p.Options[key].(type) {
	case string:
		return v, true
	case bool, float64:
		return fmt.Sprint(v), true
	}
	return "", false
}

// defaultNaming is the spelling per emit format when naming does not set one.
var defaultNaming = map[string]string{
	"css": "--{name}", "json": "{name}", "colorsets": "{Pascal}",
	"swift": "DesignTokens.{camel}", "kotlin": "DesignTokens.{camel}", "xaml": "Design{Pascal}",
	// tokens-studio writes each token at its own path in nested groups.
	"tokens-studio": "{name}", "resolver": "{name}",
	// figma writes each token at its own path, and its code syntax from
	// the other formats' names.
	"figma": "{name}", "sketch": "{name}",
}

// FixedNaming lists the formats whose emitters do not read naming or a
// token's names yet: each accepts only its default spelling, so a custom
// one is rejected rather than silently ignored.
var FixedNaming = []string{"css", "json", "colorsets", "tokens-studio", "figma", "resolver", "storybook", "sketch"}

// FixedNamingError is the problem with spelling got for format, or "" when
// format reads custom naming or got is want, its default spelling. accepted
// is how the message shows want.
func FixedNamingError(format, got, want, accepted string) string {
	if !slices.Contains(FixedNaming, format) || got == want {
		return ""
	}
	return fmt.Sprintf("%s does not support custom naming yet; only %s is accepted", format, accepted)
}

// DefaultName is token name spelled by format's default naming template
// ("accent-ink" in colorsets is "AccentInk").
func DefaultName(format, name string) string {
	return FillNaming(defaultNaming[format], name)
}

// FillNaming fills a naming template's placeholder ({name}, {camel} or
// {Pascal}) with token name.
func FillNaming(template, name string) string {
	return strings.NewReplacer("{name}", name, "{camel}", Camel(name), "{Pascal}", Pascal(name)).Replace(template)
}

// Camel spells a token name in lower camel case: segments split on "-",
// every one after the first capitalised, digits kept attached
// ("accent-ink" → "accentInk", "space-4" → "space4").
func Camel(name string) string {
	segs := strings.Split(name, "-")
	for i := 1; i < len(segs); i++ {
		segs[i] = upperFirst(segs[i])
	}
	return strings.Join(segs, "")
}

// Pascal spells a token name in upper camel case ("accent-ink" →
// "AccentInk", "space-4" → "Space4").
func Pascal(name string) string { return upperFirst(Camel(name)) }

func upperFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// NamingFor returns the naming template for an emit format.
func (c *Config) NamingFor(format string) string {
	if t, ok := c.Naming[format]; ok {
		return t
	}
	return defaultNaming[format]
}

// LintConfig holds per-rule severity overrides.
type LintConfig struct {
	Rules map[string]diag.Severity
}

var defaultTiers = map[string]Tier{
	"primitive": {Name: "primitive", ReadableBy: []string{"semantic"}},
	"semantic":  {Name: "semantic", ReadableBy: []string{"component", "consumers", "emitters"}},
	"component": {Name: "component", ReadableBy: []string{"owner"}},
}

func diagnostic(rule, msg, path string, line int) diag.Diagnostic {
	return diag.Diagnostic{
		Rule: rule, Severity: diag.Error, File: File, Path: path, Line: line,
		Message: msg, Docs: diag.DocsURL(rule),
	}
}

// Load parses and validates airframe.yaml. On any diagnostic the returned
// Config is nil.
func Load(data []byte) (*Config, []diag.Diagnostic) {
	root, bad := schema.DecodeYAML(data)
	if bad != nil {
		return nil, []diag.Diagnostic{diagnostic("yaml-syntax", bad.Message, "", bad.Line)}
	}
	if ds := schema.Validate("config", &root); len(ds) > 0 {
		for i := range ds {
			ds[i].File = File
			if ds[i].Rule == schema.RuleID {
				ds[i].Rule = shapeRule(ds[i].Path)
				ds[i].Docs = diag.DocsURL(ds[i].Rule)
			}
		}
		return nil, ds
	}
	if ds := namingProblems(root.Content[0]); len(ds) > 0 {
		return nil, ds
	}
	c, err := build(root.Content[0])
	if err != nil {
		return nil, []diag.Diagnostic{diagnostic(shapeRule(err.path), err.msg, err.path, err.line)}
	}
	return c, nil
}

// shapeRule is the rule for a shape error at path: extends-invalid inside
// the extends block, so one block reports under one family of rules with
// the errors found loading the base, and schema-invalid elsewhere.
func shapeRule(path string) string {
	if path == "extends" || strings.HasPrefix(path, "extends.") {
		return "extends-invalid"
	}
	return schema.RuleID
}

type buildError struct {
	msg, path string
	line      int
}

// mapping returns the entries of a mapping node in file order.
func mapping(n *yaml.Node) (keys, vals []*yaml.Node) {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil, nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		keys = append(keys, n.Content[i])
		vals = append(vals, n.Content[i+1])
	}
	return keys, vals
}

func field(n *yaml.Node, name string) *yaml.Node {
	ks, vs := mapping(n)
	for i, k := range ks {
		if k.Value == name {
			return vs[i]
		}
	}
	return nil
}

// stringList returns a scalar as a one-element list, or a sequence's items.
func stringList(n *yaml.Node) []string {
	if n == nil {
		return nil
	}
	if n.Kind == yaml.ScalarNode {
		return []string{n.Value}
	}
	var out []string
	for _, c := range n.Content {
		out = append(out, c.Value)
	}
	return out
}

func build(root *yaml.Node) (*Config, *buildError) {
	c := &Config{Content: "design-system", Tiers: map[string]Tier{}, Lint: LintConfig{Rules: map[string]diag.Severity{}}}
	c.Version = 1
	if n := field(root, "content"); n != nil {
		// content is a directory under the project root, compared and
		// joined in its clean form.
		clean, err := underRoot("content", n.Value, "content", n.Line)
		if err != nil {
			return nil, err
		}
		c.Content = strings.TrimSuffix(clean, "/")
	}
	if n := field(root, "gantry"); n != nil {
		clean, err := underRoot("gantry", n.Value, "gantry", n.Line)
		if err != nil {
			return nil, err
		}
		if clean == "." || strings.HasSuffix(clean, "/") {
			return nil, &buildError{msg: fmt.Sprintf("gantry %q must name a gantry.yaml file, not a directory", n.Value), path: "gantry", line: n.Line}
		}
		c.Gantry = clean
	}
	if n := field(root, "figma"); n != nil {
		snapshot := field(n, "snapshot")
		clean, err := FigmaSnapshotPath(snapshot.Value)
		if err != nil {
			return nil, &buildError{msg: err.Error(), path: "figma.snapshot", line: snapshot.Line}
		}
		c.Figma = &Figma{Snapshot: clean}
		if platform := field(n, "platform"); platform != nil {
			c.Figma.Platform = platform.Value
		}
	}
	if n := field(root, "comps"); n != nil {
		for i, item := range n.Content {
			v, at := item.Value, fmt.Sprintf("comps[%d]", i)
			if _, err := underRoot("comps", v, at, item.Line); err != nil {
				return nil, err
			}
			if !doublestar.ValidatePattern(v) {
				return nil, &buildError{msg: fmt.Sprintf("comps %s is not a valid glob", v), path: at, line: item.Line}
			}
			c.Comps = append(c.Comps, v)
		}
	}

	if tn := field(root, "tiers"); tn != nil {
		ks, vs := mapping(tn)
		for i, k := range ks {
			c.Tiers[k.Value] = Tier{Name: k.Value, ReadableBy: stringList(field(vs[i], "readableBy"))}
		}
	} else {
		for k, v := range defaultTiers {
			c.Tiers[k] = v
		}
	}

	if mn := field(root, "modes"); mn != nil {
		ks, vs := mapping(mn)
		for i, k := range ks {
			a, err := buildAxis(k, vs[i])
			if err != nil {
				return nil, err
			}
			c.Axes = append(c.Axes, a)
		}
	}

	if en := field(root, "extends"); en != nil {
		x := &Extends{
			Name: field(en, "name").Value, Repo: field(en, "repo").Value,
			Commit: field(en, "commit").Value,
		}
		if n := field(en, "path"); n != nil && n.Value != "" {
			if err := checkBasePath(n.Value, n.Line); err != nil {
				return nil, err
			}
			x.Path = n.Value
		}
		ks, _ := mapping(root)
		for _, k := range ks {
			if k.Value == "extends" {
				x.Line = k.Line
			}
		}
		if on := field(en, "overrides"); on != nil {
			for _, it := range on.Content {
				x.Overrides = append(x.Overrides, Override{Token: field(it, "token").Value, Reason: field(it, "reason").Value, Line: it.Line})
			}
		}
		if xn := field(en, "exempt"); xn != nil {
			for _, it := range xn.Content {
				x.Exempt = append(x.Exempt, Exempt{Invariant: field(it, "invariant").Value, Reason: field(it, "reason").Value,
					Tokens: stringList(field(it, "tokens")), Line: it.Line})
			}
		}
		c.Extends = x
		// The base's files are read under extends/<name>/, so app files
		// there would pass for the base's.
		if n := field(root, "content"); n != nil && (c.Content == "extends" || strings.HasPrefix(c.Content, "extends/")) {
			return nil, &buildError{msg: fmt.Sprintf("content %s: content may not live under extends/ when the project extends a base", n.Value), path: "content", line: n.Line}
		}
	}

	c.AccentRequired = stringList(field(field(root, "accentGroups"), "required"))

	if pn := field(root, "platforms"); pn != nil {
		ks, vs := mapping(pn)
		for i, k := range ks {
			p, err := buildPlatform(k, vs[i], c.Axes, c.Extends != nil)
			if err != nil {
				return nil, err
			}
			for _, tier := range p.Tokens.Tiers {
				if _, ok := c.Tiers[tier]; !ok {
					return nil, &buildError{
						msg:  fmt.Sprintf("platform %s: tokens.tiers names tier %q, which tiers does not define; defined: %s", p.Name, tier, strings.Join(slices.Sorted(maps.Keys(c.Tiers)), ", ")),
						path: "platforms." + p.Name + ".tokens.tiers", line: field(field(vs[i], "tokens"), "tiers").Line,
					}
				}
			}
			c.Platforms = append(c.Platforms, p)
		}
	}

	if nn := field(root, "naming"); nn != nil {
		c.Naming = map[string]string{}
		ks, vs := mapping(nn)
		for i, k := range ks {
			c.Naming[k.Value] = vs[i].Value // checked by namingProblems
		}
	}

	ks, vs := mapping(field(field(root, "lint"), "rules"))
	for i, k := range ks {
		c.Lint.Rules[k.Value] = diag.Severity(vs[i].Value)
	}
	return c, nil
}

func buildAxis(key, n *yaml.Node) (Axis, *buildError) {
	name := key.Value
	at := "modes." + name
	a := Axis{Name: name, Binding: "runtime"}
	if v := field(n, "values"); v != nil {
		if v.Kind == yaml.ScalarNode {
			a.Source = strings.TrimPrefix(v.Value, "from ")
		} else {
			a.Values = stringList(v)
			for _, it := range v.Content {
				if it.Value == "attr" || it.Value == "also" {
					return a, &buildError{
						msg:  fmt.Sprintf("axis %s: value %s is reserved (web.%s spells the axis, not a value)", name, it.Value, it.Value),
						path: at + ".values", line: it.Line,
					}
				}
			}
		}
	}
	if b := field(n, "binding"); b != nil {
		a.Binding = b.Value
	}
	if g := field(n, "group"); g != nil {
		a.Group = g.Value
	}
	var alsoNode *yaml.Node
	selNodes := map[string]*yaml.Node{}
	if w := field(n, "web"); w != nil {
		a.Web = WebMode{Selectors: map[string][]string{}, Also: map[string]string{}}
		// notValue is a web key that should name one of the axis's
		// values and does not. A deferred axis's values are not loaded,
		// so its keys cannot be checked yet.
		notValue := func(k *yaml.Node, key string) *buildError {
			if a.Deferred() || slices.Contains(a.Values, k.Value) {
				return nil
			}
			return &buildError{
				msg:  fmt.Sprintf("%s is not a value of %s", key, name),
				path: key, line: k.Line,
			}
		}
		ks, vs := mapping(w)
		for i, k := range ks {
			switch k.Value {
			case "attr":
				a.Web.Attr = vs[i].Value
			case "also":
				alsoNode = vs[i]
				aks, avs := mapping(vs[i])
				for j, ak := range aks {
					if err := notValue(ak, at+".web.also."+ak.Value); err != nil {
						return a, err
					}
					a.Web.Also[ak.Value] = avs[j].Value
				}
			default:
				if err := notValue(k, at+".web."+k.Value); err != nil {
					return a, err
				}
				a.Web.Selectors[k.Value] = stringList(vs[i])
				selNodes[k.Value] = vs[i]
			}
		}
	}

	// The bare-:root value, if any, is the base: CSS cannot tell it from
	// "attribute unset". It must be that value's only selector.
	rootValue := ""
	for _, v := range slices.Sorted(maps.Keys(a.Web.Selectors)) {
		sels := a.Web.Selectors[v]
		if !slices.ContainsFunc(sels, isBareRoot) {
			continue
		}
		if len(sels) > 1 {
			return a, &buildError{
				msg:  fmt.Sprintf("modes.%s.web.%s: a bare :root must be the value's only selector (it is the base, the render when no attribute is set)", name, v),
				path: at + ".web." + v, line: selNodes[v].Line,
			}
		}
		if rootValue != "" {
			return a, &buildError{
				msg:  fmt.Sprintf("modes.%s.web: %s and %s are both bare :root; an axis has one base", name, rootValue, v),
				path: at + ".web." + v, line: selNodes[v].Line,
			}
		}
		rootValue = v
	}
	a.Base = rootValue
	if b := field(n, "base"); b != nil {
		switch {
		case !a.Deferred() && !slices.Contains(a.Values, b.Value):
			return a, &buildError{
				msg:  fmt.Sprintf("axis %s: base %s is not one of its values", name, b.Value),
				path: at + ".base", line: b.Line,
			}
		case rootValue != "" && rootValue != b.Value:
			return a, &buildError{
				msg:  fmt.Sprintf("axis %s: base %s disagrees with %s, whose only web selector is bare :root", name, b.Value, rootValue),
				path: at + ".base", line: b.Line,
			}
		}
		a.Base = b.Value
	}
	if a.Base == "" && !a.Deferred() {
		return a, &buildError{
			msg:  fmt.Sprintf("axis %s needs a base: value — the value rendered when no attribute is set", name),
			path: at, line: key.Line,
		}
	}

	if alsoNode != nil {
		// The also media condition is a fallback for while the attribute
		// is unset, so it needs the attribute, and every non-base value
		// must be spelled by it: an explicit selector would bypass the
		// :not([attr]) the fallback depends on.
		if a.Web.Attr == "" {
			return a, &buildError{
				msg:  fmt.Sprintf("axis %s: web also needs the axis's web attr, so the fallback can apply only while it is unset", name),
				path: at + ".web.also", line: alsoNode.Line,
			}
		}
		for _, v := range slices.Sorted(maps.Keys(a.Web.Selectors)) {
			if v != rootValue {
				return a, &buildError{
					msg:  fmt.Sprintf("axis %s: with web also, %s must be spelled by the attr (%s), not an explicit selector", name, v, a.Web.Attr),
					path: at + ".web." + v, line: selNodes[v].Line,
				}
			}
		}
	}
	return a, nil
}

// checkBasePath rejects an extends.path that is not a clean, relative
// slash path inside the base's repo: absolute, with a "." or ".." segment,
// an empty segment or a trailing slash, a backslash, or a drive letter.
// "." is refused too: the repo's root is written by leaving path out.
func checkBasePath(v string, line int) *buildError {
	clean := path.Clean(v)
	switch {
	case clean == ".":
		return &buildError{msg: fmt.Sprintf("extends.path %q names the repo's root; leave path out for a base at the root", v), path: "extends.path", line: line}
	case strings.Contains(v, `\`) || driveLetter.MatchString(v) || path.IsAbs(v) ||
		clean != v || clean == ".." || strings.HasPrefix(clean, "../"):
		return &buildError{msg: fmt.Sprintf("extends.path %q must be a clean slash path inside the base's repo, relative to its root, such as app-design", v), path: "extends.path", line: line}
	}
	return nil
}

func isBareRoot(s string) bool { return strings.TrimSpace(s) == ":root" }

var driveLetter = regexp.MustCompile(`^[A-Za-z]:`)

// underRoot cleans v, a project-relative slash path the config names under
// key (keeping a trailing slash, which marks a directory output), and
// rejects one that could leave the project root: absolute, with a
// ".." escaping it, with a backslash, or with a drive-letter prefix.
func underRoot(key, v, at string, line int) (string, *buildError) {
	clean := path.Clean(v)
	if path.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, "../") ||
		strings.Contains(v, `\`) || driveLetter.MatchString(v) {
		return "", &buildError{
			msg:  fmt.Sprintf("%s %s must be a slash path under the project root", key, v),
			path: at, line: line,
		}
	}
	// An output must be written somewhere: "", "." and "./" name the
	// root itself; content, unlike out, may be the root.
	if key == "out" && clean == "." {
		return "", &buildError{
			msg:  fmt.Sprintf("out %q: out must name a file or directory under the root", v),
			path: at, line: line,
		}
	}
	if strings.HasSuffix(v, "/") && clean != "." {
		clean += "/"
	}
	return clean, nil
}

// FigmaSnapshotPath validates a native mode file or collection directory
// under the project root and returns its clean slash path.
func FigmaSnapshotPath(value string) (string, error) {
	clean, problem := underRoot("figma.snapshot", value, "figma.snapshot", 0)
	if problem != nil {
		return "", fmt.Errorf("%s", problem.msg)
	}
	clean = strings.TrimSuffix(clean, "/")
	if clean == "." || strings.ContainsRune(clean, 0) {
		return "", fmt.Errorf("figma.snapshot must name a native mode file or collection folder under the project root")
	}
	return clean, nil
}

// outUnderRoot is underRoot for format's out on p. Every format but
// colorsets (a catalog folder) and tokens-studio (a folder of token sets,
// unless options.singleFile makes it one file) writes one file, so its
// out may not end in "/", and the only placeholder it may hold is p's
// fanOut axis.
func outUnderRoot(p Platform, format, v, at string, line int) (string, *buildError) {
	clean, err := underRoot("out", v, at, line)
	if err != nil {
		return "", err
	}
	if format == "tokens-studio" {
		single, _ := p.Option("singleFile")
		if clean == "." {
			return "", &buildError{msg: fmt.Sprintf("out %q must name a folder or file under the root; tokens-studio does not write the root itself", v), path: at, line: line}
		}
		if single == "true" && strings.HasSuffix(clean, "/") {
			return "", &buildError{msg: fmt.Sprintf("out %s must name a file, not a directory; tokens-studio with singleFile writes one file", v), path: at, line: line}
		}
	} else if format == "figma" || format == "sketch" {
		if clean == "." {
			return "", &buildError{msg: fmt.Sprintf("out %q must name a folder under the root; %s does not write the root itself", v, format), path: at, line: line}
		}
	} else if format == "resolver" && !strings.HasSuffix(clean, ".resolver.json") {
		return "", &buildError{msg: fmt.Sprintf("out %s must name a .resolver.json file", v), path: at, line: line}
	} else if format != "colorsets" && strings.HasSuffix(clean, "/") {
		return "", &buildError{msg: fmt.Sprintf("out %s must name a file, not a directory; %s writes one file", v, format), path: at, line: line}
	}
	if err := outPlaceholders(p, format, clean, at, line); err != nil {
		return "", err
	}
	return clean, nil
}

// fanOutFormats are the emit formats that write one output set per value
// of the platform's fanOut axis, filling {axis} in their out path. css and
// json write one file that carries every mode, so they fill nothing.
var fanOutFormats = []string{"swift", "colorsets", "kotlin", "xaml"}

// outPlaceholders refuses a brace in format's out that is not the fanOut
// placeholder of a format that fans out. The emitters fill only that one,
// so any other {x}, or a stray brace, would be written literally: a file
// named {x}.css.
func outPlaceholders(p Platform, format, out, at string, line int) *buildError {
	rest, why := out, ""
	switch {
	case p.FanOut == "":
		why = fmt.Sprintf("platform %s has no fanOut axis", p.Name)
	case !slices.Contains(fanOutFormats, format):
		why = fmt.Sprintf("%s writes one file and does not fan out", format)
	default:
		rest = strings.ReplaceAll(out, "{"+p.FanOut+"}", "")
		why = fmt.Sprintf("the only one is {%s}, the fanOut axis", p.FanOut)
	}
	if !strings.ContainsAny(rest, "{}") {
		return nil
	}
	// Name the first placeholder-shaped part, or the first stray brace when
	// there is none.
	bad := placeholder.FindString(rest)
	if bad == "" {
		bad = "a stray " + string(rest[strings.IndexAny(rest, "{}")])
	}
	return &buildError{msg: fmt.Sprintf("platform %s: %s out %s: %s is not a placeholder; %s", p.Name, format, out, bad, why), path: at, line: line}
}

// Formats are the emit formats airframe.yaml may name, each built by an
// emitter: css, json, swift, colorsets, kotlin, xaml, tokens-studio
// (a Tokens Studio folder, which Penpot reads too) and figma (a folder
// Figma's variables import reads), resolver (DTCG sets and modifiers), Storybook and Sketch.
var Formats = []string{"css", "json", "swift", "colorsets", "kotlin", "xaml", "tokens-studio", "figma", "resolver", "storybook", "sketch"}

func buildPlatform(key, n *yaml.Node, axes []Axis, inherits bool) (Platform, *buildError) {
	p := Platform{Name: key.Value, Emit: stringList(field(n, "emit")), Consumers: stringList(field(n, "consumers"))}
	// A consumers glob is read from its fixed base down, so that base must
	// stay under the root: a host lists it, and an untrusted project must
	// not name a directory outside itself.
	if c := field(n, "consumers"); c != nil {
		items := []*yaml.Node{c}
		if c.Kind == yaml.SequenceNode {
			items = c.Content
		}
		for _, it := range items {
			base, _ := doublestar.SplitPattern(it.Value)
			if _, err := underRoot("consumers glob "+strconv.Quote(it.Value)+": its directory", base, "platforms."+p.Name+".consumers", it.Line); err != nil {
				return p, err
			}
		}
	}
	if e := field(n, "emit"); e != nil {
		items := []*yaml.Node{e}
		if e.Kind == yaml.SequenceNode {
			items = e.Content
		}
		for _, it := range items {
			if !slices.Contains(Formats, it.Value) {
				return p, &buildError{
					msg: fmt.Sprintf("platform %s: unknown emit format %s; known: %s",
						p.Name, it.Value, strings.Join(Formats, ", ")),
					path: "platforms." + p.Name + ".emit", line: it.Line,
				}
			}
		}
	}
	if f := field(n, "fanOut"); f != nil {
		at := "platforms." + p.Name + ".fanOut"
		i := slices.IndexFunc(axes, func(a Axis) bool { return a.Name == f.Value })
		switch {
		case i < 0 || axes[i].Deferred():
			why := "is not a loaded axis"
			if i >= 0 {
				why = "is a deferred axis, whose values are not loaded"
			}
			return p, &buildError{msg: fmt.Sprintf("platform %s: fanOut %s %s; it must name a build-bound axis", p.Name, f.Value, why), path: at, line: f.Line}
		case axes[i].Binding != "build":
			return p, &buildError{msg: fmt.Sprintf("platform %s: fanOut %s is %s-bound; it must name a build-bound axis", p.Name, f.Value, axes[i].Binding), path: at, line: f.Line}
		}
		p.FanOut = f.Value
	}
	if o := field(n, "options"); o != nil {
		p.Options = decodeMap(o)
		if err := checkOptions(&p, o, axes, inherits); err != nil {
			return p, err
		}
	} else if slices.Contains(p.Emit, "kotlin") {
		return p, &buildError{msg: fmt.Sprintf("platform %s: options.package is required for kotlin", p.Name),
			path: "platforms." + p.Name + ".options.package", line: key.Line}
	} else if slices.Contains(p.Emit, "sketch") {
		return p, &buildError{msg: "options.sketch.projectID is required for a Sketch platform", path: "platforms." + p.Name + ".options.sketch.projectID", line: key.Line}
	}
	if e := field(n, "externalProperties"); e != nil {
		ps, err := buildExternalProperties(p, e)
		if err != nil {
			return p, err
		}
		p.ExternalProperties = ps
	}
	if t := field(n, "tokens"); t != nil {
		for _, k := range []string{"include", "exclude"} {
			v := field(t, k)
			if v == nil {
				continue
			}
			for _, it := range v.Content {
				if _, err := path.Match(it.Value, ""); err != nil {
					return p, &buildError{
						msg:  fmt.Sprintf("platform %s: tokens.%s glob %q: %v", p.Name, k, it.Value, err),
						path: "platforms." + p.Name + ".tokens." + k, line: it.Line,
					}
				}
			}
			if k == "include" {
				p.Tokens.Include = stringList(v)
			} else {
				p.Tokens.Exclude = stringList(v)
			}
		}
		if v := field(t, "tiers"); v != nil {
			p.Tokens.Tiers = stringList(v)
		}
	}
	if w := field(n, "wrappers"); w != nil {
		ws, err := buildWrappers(p.Name, w)
		if err != nil {
			return p, err
		}
		p.Wrappers = ws
	}
	if o := field(n, "out"); o != nil {
		p.Out = map[string]string{}
		if o.Kind == yaml.ScalarNode {
			if len(p.Emit) != 1 {
				return p, &buildError{
					msg:  fmt.Sprintf("platform %s: a scalar out needs exactly one emit format, found %d", p.Name, len(p.Emit)),
					path: "platforms." + p.Name + ".out", line: o.Line,
				}
			}
			clean, err := outUnderRoot(p, p.Emit[0], o.Value, "platforms."+p.Name+".out", o.Line)
			if err != nil {
				return p, err
			}
			p.Out[p.Emit[0]] = clean
		} else {
			ks, vs := mapping(o)
			for i, k := range ks {
				if !slices.Contains(p.Emit, k.Value) {
					return p, &buildError{
						msg: fmt.Sprintf("platform %s: out names %s, which is not one of its emit formats (%s)",
							p.Name, k.Value, strings.Join(p.Emit, ", ")),
						path: "platforms." + p.Name + ".out." + k.Value, line: k.Line,
					}
				}
				clean, err := outUnderRoot(p, k.Value, vs[i].Value, "platforms."+p.Name+".out."+k.Value, vs[i].Line)
				if err != nil {
					return p, err
				}
				p.Out[k.Value] = clean
			}
		}
	}
	return p, nil
}

// decodeMap decodes a mapping node: scalars as string, bool or float64,
// nested mappings as map[string]any, sequences as []any.
func decodeMap(n *yaml.Node) map[string]any {
	out := map[string]any{}
	ks, vs := mapping(n)
	for i, k := range ks {
		out[k.Value] = decodeValue(vs[i])
	}
	return out
}

func decodeValue(n *yaml.Node) any {
	switch n.Kind {
	case yaml.MappingNode:
		return decodeMap(n)
	case yaml.SequenceNode:
		out := make([]any, 0, len(n.Content))
		for _, c := range n.Content {
			out = append(out, decodeValue(c))
		}
		return out
	}
	var v any
	if n.Tag == "!!bool" || n.Tag == "!!float" || n.Tag == "!!int" {
		if n.Decode(&v) == nil {
			switch x := v.(type) {
			case bool:
				return x
			case int:
				return float64(x)
			case float64:
				return x
			}
		}
	}
	return n.Value
}

// formatOptions lists, per emit format, the options its emitter reads, in
// the order a diagnostic lists them. json and swift read none: swift
// takes its colours from the colorsets catalog, whose emitter reads gamut.
var formatOptions = map[string][]string{
	"css":       {"declarations", "prefix"},
	"colorsets": {"gamut", "accentColor"},
	"kotlin":    {"package", "sharedOut", "colorSpace", "gamut", "material3Scheme"},
	"xaml":      {"gamut", "highContrast"},
	// tokens-studio: profile tokens-studio or penpot, and singleFile.
	"tokens-studio": {"profile", "singleFile"},
	// figma: modeLimit, remBase, publishPrimitives and fonts
	// (docs/specs/2026-12-12-figma.md §12).
	"figma":  {"modeLimit", "remBase", "publishPrimitives", "fonts"},
	"sketch": {"sketch"},
}

// checkOptions validates p's options by the formats p emits, not by its
// name. An option no emitted format reads would be silently ignored, so it
// is refused; then each format that reads options checks the ones it
// knows. An option two formats read (gamut) must suit both.
func checkOptions(p *Platform, o *yaml.Node, axes []Axis, inherits bool) *buildError {
	var known, takers []string
	for _, f := range Formats {
		if _, ok := formatOptions[f]; ok {
			takers = append(takers, f)
		}
		if slices.Contains(p.Emit, f) {
			for _, k := range formatOptions[f] {
				if !slices.Contains(known, k) {
					known = append(known, k)
				}
			}
		}
	}
	ks, _ := mapping(o)
	for _, k := range ks {
		if slices.Contains(known, k.Value) {
			continue
		}
		at := "platforms." + p.Name + ".options." + k.Value
		if len(known) == 0 {
			emits := "none"
			if len(p.Emit) > 0 {
				emits = strings.Join(p.Emit, ", ")
			}
			return &buildError{msg: fmt.Sprintf("platform %s: option %s is not read by any format it emits (%s); only %s take options",
				p.Name, k.Value, emits, strings.Join(takers, ", ")), path: at, line: k.Line}
		}
		return &buildError{msg: fmt.Sprintf("platform %s: unknown option %s; known: %s", p.Name, k.Value, strings.Join(known, ", ")), path: at, line: k.Line}
	}
	if slices.Contains(p.Emit, "css") {
		if err := checkCSSOptions(p, o, axes, inherits); err != nil {
			return err
		}
	}
	if slices.Contains(p.Emit, "colorsets") {
		if err := checkColorsetsOptions(*p, o); err != nil {
			return err
		}
	}
	if slices.Contains(p.Emit, "kotlin") {
		if err := checkKotlinOptions(*p, o); err != nil {
			return err
		}
	}
	if slices.Contains(p.Emit, "xaml") {
		if err := checkXAMLOptions(*p, o); err != nil {
			return err
		}
	}
	if slices.Contains(p.Emit, "tokens-studio") {
		if err := checkTokensStudioOptions(*p, o); err != nil {
			return err
		}
	}
	if slices.Contains(p.Emit, "figma") {
		if err := checkFigmaOptions(*p, o); err != nil {
			return err
		}
	}
	if slices.Contains(p.Emit, "sketch") {
		if _, err := p.SketchOptions(); err != nil {
			return &buildError{msg: err.Error(), path: "platforms." + p.Name + ".options.sketch", line: o.Line}
		}
	}
	return nil
}

// checkFigmaOptions validates the figma options of a platform that emits
// it; checkOptions has already refused unknown keys.
func checkFigmaOptions(p Platform, o *yaml.Node) *buildError {
	base := "platforms." + p.Name + ".options."
	ks, vs := mapping(o)
	for i, k := range ks {
		v := vs[i]
		switch k.Value {
		case "modeLimit":
			if n, err := strconv.Atoi(v.Value); v.Kind != yaml.ScalarNode || v.ShortTag() != "!!int" || err != nil || n < 1 {
				return &buildError{msg: fmt.Sprintf("platform %s: modeLimit must be a whole number of at least 1", p.Name), path: base + "modeLimit", line: v.Line}
			}
		case "remBase":
			f, err := strconv.ParseFloat(v.Value, 64)
			if v.Kind != yaml.ScalarNode || (v.ShortTag() != "!!int" && v.ShortTag() != "!!float") || err != nil || f <= 0 {
				return &buildError{msg: fmt.Sprintf("platform %s: remBase must be a number above 0", p.Name), path: base + "remBase", line: v.Line}
			}
		case "publishPrimitives":
			if v.Kind != yaml.ScalarNode || v.ShortTag() != "!!bool" {
				return &buildError{msg: fmt.Sprintf("platform %s: publishPrimitives must be true or false", p.Name), path: base + "publishPrimitives", line: v.Line}
			}
		case "fonts":
			if v.Kind != yaml.MappingNode {
				return &buildError{msg: fmt.Sprintf("platform %s: fonts must map token names to font families", p.Name), path: base + "fonts", line: v.Line}
			}
			fks, fvs := mapping(v)
			for j, fk := range fks {
				if fv := fvs[j]; fv.Kind != yaml.ScalarNode || fv.ShortTag() != "!!str" || strings.TrimSpace(fv.Value) == "" {
					return &buildError{msg: fmt.Sprintf("platform %s: fonts.%s must be a font family name", p.Name, fk.Value), path: base + "fonts." + fk.Value, line: fv.Line}
				}
			}
		}
	}
	return nil
}

// TokensStudioProfiles are the values of the tokens-studio format's
// profile option: what Tokens Studio reads, the default, or what Penpot,
// which reads the same files, accepts.
var TokensStudioProfiles = []string{"tokens-studio", "penpot"}

// checkTokensStudioOptions validates the tokens-studio options of a
// platform that emits it; checkOptions has already refused unknown keys.
func checkTokensStudioOptions(p Platform, o *yaml.Node) *buildError {
	base := "platforms." + p.Name + ".options."
	ks, vs := mapping(o)
	for i, k := range ks {
		v := vs[i]
		switch k.Value {
		case "profile":
			if v.Kind != yaml.ScalarNode || v.ShortTag() != "!!str" || !slices.Contains(TokensStudioProfiles, v.Value) {
				return &buildError{msg: fmt.Sprintf("platform %s: profile %s is not one of %s", p.Name, v.Value, strings.Join(TokensStudioProfiles, ", ")),
					path: base + "profile", line: v.Line}
			}
		case "singleFile":
			if v.Kind != yaml.ScalarNode || v.ShortTag() != "!!bool" {
				return &buildError{msg: fmt.Sprintf("platform %s: singleFile must be true or false", p.Name), path: base + "singleFile", line: v.Line}
			}
		}
	}
	return nil
}

// cssProperty is a plain CSS property name: not a custom property, which
// is the tokens' to declare.
var cssProperty = regexp.MustCompile(`^-?[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

// cssPrefix is a css prefix option: a token-name-like word.
var cssPrefix = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

// checkCSSOptions validates the css options of a platform that emits css
// and sets p.CSSDeclarations; checkOptions has already refused unknown
// keys. declarations maps "base" (the :root block) or a mode key to the
// plain declarations written into that key's blocks, and prefix the
// custom properties' prefix. In a project that inherits (extends a base),
// a key naming an axis this file does not declare may name one of the
// base's: it waits in p.PendingDeclarations for ResolveDeclarations, once
// the base's axes are in.
func checkCSSOptions(p *Platform, o *yaml.Node, axes []Axis, inherits bool) *buildError {
	if pre := field(o, "prefix"); pre != nil {
		if pre.Kind != yaml.ScalarNode || pre.ShortTag() != "!!str" || !cssPrefix.MatchString(pre.Value) {
			return &buildError{msg: fmt.Sprintf("platform %s: prefix must be lowercase letters, digits and single hyphens, starting with a letter (site writes --site-<name>)", p.Name),
				path: "platforms." + p.Name + ".options.prefix", line: pre.Line}
		}
		p.CSSPrefix = pre.Value
	}
	d := field(o, "declarations")
	if d == nil {
		return nil
	}
	at := "platforms." + p.Name + ".options.declarations"
	if d.Kind != yaml.MappingNode {
		return &buildError{msg: fmt.Sprintf("platform %s: declarations must map base or a mode key (appearance:dark) to CSS declarations", p.Name), path: at, line: d.Line}
	}
	cfg := &Config{Axes: axes}
	out := map[ModeKey][]Declaration{}
	var pending []PendingDeclarations
	ks, vs := mapping(d)
	for i, k := range ks {
		kat := at + "." + k.Value
		var key ModeKey
		deferred := false
		if k.Value != "base" {
			mk, err := cfg.ParseModeKey(k.Value)
			if err != nil && inherits && namesUndeclaredAxis(cfg, k.Value) {
				deferred = true
			} else if err != nil || mk == "" {
				why := "it is empty"
				if err != nil {
					why = err.Error()
				}
				return &buildError{msg: fmt.Sprintf("platform %s: declarations key %q is not base or a mode key: %s", p.Name, k.Value, why), path: kat, line: k.Line}
			}
			if !deferred {
				if err := checkDeclarationKey(cfg, p.Name, k.Value, mk, kat, k.Line); err != nil {
					return err
				}
			}
			key = mk
		}
		if _, dup := out[key]; dup && !deferred {
			return &buildError{msg: fmt.Sprintf("platform %s: declarations key %s names the same block as an earlier key", p.Name, k.Value), path: kat, line: k.Line}
		}
		if vs[i].Kind != yaml.MappingNode || len(vs[i].Content) == 0 {
			return &buildError{msg: fmt.Sprintf("platform %s: declarations.%s must map CSS properties to values, such as color-scheme: dark", p.Name, k.Value), path: kat, line: vs[i].Line}
		}
		pks, pvs := mapping(vs[i])
		for j, pk := range pks {
			pat := kat + "." + pk.Value
			if !cssProperty.MatchString(pk.Value) {
				return &buildError{msg: fmt.Sprintf("platform %s: %q is not a CSS property name; declarations hold plain properties such as color-scheme, and custom properties are tokens", p.Name, pk.Value), path: pat, line: pk.Line}
			}
			v := strings.TrimSpace(pvs[j].Value)
			if pvs[j].Kind != yaml.ScalarNode || pvs[j].ShortTag() == "!!null" || v == "" || strings.ContainsAny(v, ";{}") {
				return &buildError{msg: fmt.Sprintf("platform %s: %s's value must be one CSS value, with no ; { or }", p.Name, pk.Value), path: pat, line: pvs[j].Line}
			}
			if deferred {
				continue
			}
			out[key] = append(out[key], Declaration{Property: pk.Value, Value: v})
		}
		if deferred {
			pd := PendingDeclarations{Key: k.Value, Path: kat, Line: k.Line}
			for j, pk := range pks {
				pd.Declarations = append(pd.Declarations, Declaration{Property: pk.Value, Value: strings.TrimSpace(pvs[j].Value)})
			}
			pending = append(pending, pd)
		}
	}
	p.CSSDeclarations = out
	p.PendingDeclarations = pending
	return nil
}

// checkDeclarationKey refuses a declarations key that names the :root
// block's mode (its axes' base values), which belongs under base.
func checkDeclarationKey(cfg *Config, platform, key string, mk ModeKey, at string, line int) *buildError {
	if ax, v, ok := cfg.BasePair(mk); ok {
		return &buildError{msg: fmt.Sprintf("platform %s: declarations key %s names %s's base value %s, which is the :root block; write it under base", platform, key, ax, v), path: at, line: line}
	}
	return nil
}

// namesUndeclaredAxis reports whether some axis:value part of key names an
// axis cfg does not declare, so that a base may yet supply it.
func namesUndeclaredAxis(cfg *Config, key string) bool {
	for _, part := range strings.Split(key, "+") {
		name, _, ok := strings.Cut(strings.TrimSpace(part), ":")
		if !ok {
			return false
		}
		if _, known := cfg.axis(strings.TrimSpace(name)); !known {
			return true
		}
	}
	return false
}

// ResolveDeclarations parses each platform's pending declarations keys
// against c's axes, which by now include the base's inherited ones, and
// moves them into CSSDeclarations. A key that still names no axis, names
// the :root block, or names a block an earlier key does is a
// schema-invalid diagnostic, as it would have been in Load.
func (c *Config) ResolveDeclarations() []diag.Diagnostic {
	for i := range c.Platforms {
		p := &c.Platforms[i]
		for _, pd := range p.PendingDeclarations {
			mk, err := c.ParseModeKey(pd.Key)
			if err != nil {
				return []diag.Diagnostic{diagnostic(schema.RuleID, fmt.Sprintf("platform %s: declarations key %q is not base or a mode key: %s", p.Name, pd.Key, err.Error()), pd.Path, pd.Line)}
			}
			if be := checkDeclarationKey(c, p.Name, pd.Key, mk, pd.Path, pd.Line); be != nil {
				return []diag.Diagnostic{diagnostic(schema.RuleID, be.msg, be.path, be.line)}
			}
			if _, dup := p.CSSDeclarations[mk]; dup {
				return []diag.Diagnostic{diagnostic(schema.RuleID, fmt.Sprintf("platform %s: declarations key %s names the same block as an earlier key", p.Name, pd.Key), pd.Path, pd.Line)}
			}
			if p.CSSDeclarations == nil {
				p.CSSDeclarations = map[ModeKey][]Declaration{}
			}
			p.CSSDeclarations[mk] = pd.Declarations
		}
		p.PendingDeclarations = nil
	}
	return nil
}

var colorsetsGamuts = []string{"css-color-4", "clip-p3"}

// checkColorsetsOptions validates the colorsets options of a platform that
// emits colorsets; checkOptions has already refused unknown keys.
func checkColorsetsOptions(p Platform, o *yaml.Node) *buildError {
	ks, vs := mapping(o)
	for i, k := range ks {
		at := "platforms." + p.Name + ".options." + k.Value
		switch k.Value {
		case "gamut":
			if !slices.Contains(colorsetsGamuts, vs[i].Value) {
				return &buildError{msg: fmt.Sprintf("platform %s: gamut %s is not one of %s", p.Name, vs[i].Value, strings.Join(colorsetsGamuts, ", ")), path: at, line: vs[i].Line}
			}
		case "accentColor":
			if vs[i].Kind != yaml.ScalarNode || vs[i].Value == "" {
				return &buildError{msg: fmt.Sprintf("platform %s: accentColor must be a non-empty string", p.Name), path: at, line: vs[i].Line}
			}
		}
	}
	return nil
}

// KotlinKeywords are Kotlin's hard keywords: a package segment may not be
// one, and an emitted member that is one is wrapped in backticks.
var KotlinKeywords = []string{
	"as", "break", "class", "continue", "do", "else", "false", "for", "fun", "if", "in",
	"interface", "is", "null", "object", "package", "return", "super", "this", "throw",
	"true", "try", "typealias", "typeof", "val", "var", "when", "while",
}

// Material3Roles is the parameter list of material3 1.3's lightColorScheme,
// in declaration order: the order Platform.Material3Roles and the emitter use.
var Material3Roles = []string{
	"primary", "onPrimary", "primaryContainer", "onPrimaryContainer", "inversePrimary",
	"secondary", "onSecondary", "secondaryContainer", "onSecondaryContainer",
	"tertiary", "onTertiary", "tertiaryContainer", "onTertiaryContainer",
	"background", "onBackground", "surface", "onSurface", "surfaceVariant", "onSurfaceVariant",
	"surfaceTint", "inverseSurface", "inverseOnSurface", "error", "onError",
	"errorContainer", "onErrorContainer", "outline", "outlineVariant", "scrim",
	"surfaceBright", "surfaceContainer", "surfaceContainerHigh", "surfaceContainerHighest",
	"surfaceContainerLow", "surfaceContainerLowest", "surfaceDim",
}

// KotlinPackage is the kotlin package option ("" when unset).
func (p Platform) KotlinPackage() string {
	s, _ := p.Options["package"].(string)
	return s
}

// Material3Roles returns the material3Scheme mapping as (role, token) pairs
// in Material3Roles order; nil when the option is unset.
func (p Platform) Material3Roles() [][2]string {
	m, ok := p.Options["material3Scheme"].(map[string]any)
	if !ok {
		return nil
	}
	var out [][2]string
	for _, role := range Material3Roles {
		if tok, ok := m[role].(string); ok {
			out = append(out, [2]string{role, tok})
		}
	}
	return out
}

var (
	kotlinColorSpaces = []string{"srgb", "display-p3"}
	kotlinGamuts      = []string{"css-color-4", "clip"}
	kotlinIdent       = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

// checkKotlinOptions validates the kotlin options of a platform that emits
// kotlin; checkOptions has already refused unknown keys.
func checkKotlinOptions(p Platform, o *yaml.Node) *buildError {
	base := "platforms." + p.Name + ".options."
	bad := func(key string, line int, format string, a ...any) *buildError {
		return &buildError{msg: fmt.Sprintf("platform %s: %s", p.Name, fmt.Sprintf(format, a...)), path: base + key, line: line}
	}
	ks, vs := mapping(o)
	hasPkg := false
	for i, k := range ks {
		v := vs[i]
		switch k.Value {
		case "package":
			hasPkg = true
			if v.Kind != yaml.ScalarNode || v.ShortTag() != "!!str" || v.Value == "" {
				return bad("package", v.Line, "package must be a string: a non-empty dotted Kotlin package")
			}
			for _, seg := range strings.Split(v.Value, ".") {
				if !kotlinIdent.MatchString(seg) {
					return bad("package", v.Line, "package %s: segment %q is not a valid identifier", v.Value, seg)
				}
				if slices.Contains(KotlinKeywords, seg) {
					return bad("package", v.Line, "package %s: segment %q is a Kotlin keyword", v.Value, seg)
				}
			}
		case "sharedOut":
			if v.Kind != yaml.ScalarNode || v.ShortTag() != "!!str" || v.Value == "" {
				return bad("sharedOut", v.Line, "sharedOut must be a string: a non-empty path")
			}
			clean, err := underRoot("sharedOut", v.Value, base+"sharedOut", v.Line)
			if err != nil {
				return err
			}
			switch {
			case clean == ".":
				return bad("sharedOut", v.Line, "sharedOut %q must name a file under the root", v.Value)
			case strings.HasSuffix(clean, "/"):
				return bad("sharedOut", v.Line, "sharedOut %s must name a file, not a directory", v.Value)
			case p.FanOut != "" && strings.Contains(v.Value, "{"+p.FanOut+"}"):
				return bad("sharedOut", v.Line, "sharedOut %s contains {%s}; the shared file is written once, so it cannot fan out", v.Value, p.FanOut)
			case strings.ContainsAny(v.Value, "{}"):
				return bad("sharedOut", v.Line, "sharedOut %s may not contain { or }; the shared file is written once, to a literal path", v.Value)
			}
			// Store the cleaned path (p.Options is buildPlatform's map):
			// the emitter writes it, and Build's cross-platform collision
			// check compares it with every other output path.
			p.Options["sharedOut"] = clean
		case "colorSpace":
			if v.Kind != yaml.ScalarNode || v.ShortTag() != "!!str" {
				return bad("colorSpace", v.Line, "colorSpace must be a string, one of %s", strings.Join(kotlinColorSpaces, ", "))
			}
			if !slices.Contains(kotlinColorSpaces, v.Value) {
				return bad("colorSpace", v.Line, "colorSpace %s is not one of %s", v.Value, strings.Join(kotlinColorSpaces, ", "))
			}
		case "gamut":
			if v.Kind != yaml.ScalarNode || v.ShortTag() != "!!str" {
				return bad("gamut", v.Line, "gamut must be a string, one of %s", strings.Join(kotlinGamuts, ", "))
			}
			if !slices.Contains(kotlinGamuts, v.Value) {
				return bad("gamut", v.Line, "gamut %s is not one of %s", v.Value, strings.Join(kotlinGamuts, ", "))
			}
		case "material3Scheme":
			if v.Kind != yaml.MappingNode {
				return bad("material3Scheme", v.Line, "material3Scheme maps Material 3 roles to tokens, as in { primary: accent }")
			}
			rks, rvs := mapping(v)
			if len(rks) == 0 {
				return bad("material3Scheme", v.Line, "material3Scheme maps Material 3 roles to tokens, as in { primary: accent }; it has no roles")
			}
			for j, rk := range rks {
				if !slices.Contains(Material3Roles, rk.Value) {
					return bad("material3Scheme."+rk.Value, rk.Line, "material3Scheme role %s is not a Material 3 ColorScheme role", rk.Value)
				}
				if rvs[j].Kind != yaml.ScalarNode || rvs[j].ShortTag() != "!!str" || rvs[j].Value == "" {
					return bad("material3Scheme."+rk.Value, rvs[j].Line, "material3Scheme role %s must be a string naming a token", rk.Value)
				}
			}
		}
	}
	if !hasPkg {
		return &buildError{msg: fmt.Sprintf("platform %s: options.package is required for kotlin", p.Name), path: base + "package", line: o.Line}
	}
	return nil
}

// SystemColors are the WinUI high-contrast system colours a highContrast
// option may map a token to.
var SystemColors = []string{
	"SystemColorWindowTextColor", "SystemColorWindowColor", "SystemColorHighlightColor",
	"SystemColorHighlightTextColor", "SystemColorHotlightColor", "SystemColorGrayTextColor",
	"SystemColorButtonFaceColor", "SystemColorButtonTextColor",
}

// HighContrast returns the highContrast mapping as (token, system colour)
// pairs sorted by token; nil when the option is unset.
func (p Platform) HighContrast() [][2]string {
	m, ok := p.Options["highContrast"].(map[string]any)
	if !ok {
		return nil
	}
	var out [][2]string
	for _, tok := range slices.Sorted(maps.Keys(m)) {
		if sys, ok := m[tok].(string); ok {
			out = append(out, [2]string{tok, sys})
		}
	}
	return out
}

var xamlGamuts = []string{"css-color-4", "clip-srgb"}

// checkXAMLOptions validates the xaml options of a platform that emits
// xaml; checkOptions has already refused unknown keys.
func checkXAMLOptions(p Platform, o *yaml.Node) *buildError {
	base := "platforms." + p.Name + ".options."
	bad := func(key string, line int, format string, a ...any) *buildError {
		return &buildError{msg: fmt.Sprintf("platform %s: %s", p.Name, fmt.Sprintf(format, a...)), path: base + key, line: line}
	}
	ks, vs := mapping(o)
	for i, k := range ks {
		v := vs[i]
		switch k.Value {
		case "gamut":
			if v.Kind != yaml.ScalarNode || v.ShortTag() != "!!str" {
				return bad("gamut", v.Line, "gamut must be a string, one of %s", strings.Join(xamlGamuts, ", "))
			}
			if !slices.Contains(xamlGamuts, v.Value) {
				return bad("gamut", v.Line, "gamut %s is not one of %s", v.Value, strings.Join(xamlGamuts, ", "))
			}
		case "highContrast":
			if v.Kind != yaml.MappingNode {
				return bad("highContrast", v.Line, "highContrast maps token names to WinUI system colours, as in { ink: SystemColorWindowTextColor }")
			}
			tks, tvs := mapping(v)
			if len(tks) == 0 {
				return bad("highContrast", v.Line, "highContrast maps token names to WinUI system colours, as in { ink: SystemColorWindowTextColor }; it has no tokens")
			}
			for j, tk := range tks {
				tv := tvs[j]
				if tv.Kind != yaml.ScalarNode || tv.ShortTag() != "!!str" {
					return bad("highContrast."+tk.Value, tv.Line, "highContrast token %s must be a string, one of %s", tk.Value, strings.Join(SystemColors, ", "))
				}
				if !slices.Contains(SystemColors, tv.Value) {
					return bad("highContrast."+tk.Value, tv.Line, "highContrast token %s: %s is not one of %s", tk.Value, tv.Value, strings.Join(SystemColors, ", "))
				}
			}
		}
	}
	return nil
}

var (
	wrapperRoot   = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)*$`)
	wrapperMember = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	wrapperGroup  = regexp.MustCompile(`\{(\d+)\}`)
)

// isString is a plain YAML string scalar: not a number, bool, null or
// timestamp that JSON validation would see as (or turn into) a string.
func isString(n *yaml.Node) bool { return n.Kind == yaml.ScalarNode && n.ShortTag() == "!!str" }

// buildExternalProperties reads and checks a platform's externalProperties.
// The schema has already checked it is a list of strings each starting
// with "--"; each must also be a valid path.Match glob, and the platform
// must emit css, the only format whose references they describe.
func buildExternalProperties(p Platform, n *yaml.Node) ([]string, *buildError) {
	at := "platforms." + p.Name + ".externalProperties"
	if !slices.Contains(p.Emit, "css") {
		return nil, &buildError{msg: fmt.Sprintf("platform %s: externalProperties name CSS custom properties, but platform %s does not emit css", p.Name, p.Name), path: at, line: n.Line}
	}
	var out []string
	for i, e := range n.Content {
		if !isString(e) || !strings.HasPrefix(e.Value, "--") { // the schema checks both
			return nil, &buildError{msg: fmt.Sprintf("platform %s: externalProperties entry must be a string starting with --", p.Name), path: fmt.Sprintf("%s.%d", at, i), line: e.Line}
		}
		if _, err := path.Match(e.Value, ""); err != nil {
			return nil, &buildError{msg: fmt.Sprintf("platform %s: externalProperties entry %q is not a valid glob: %v", p.Name, e.Value, err), path: fmt.Sprintf("%s.%d", at, i), line: e.Line}
		}
		out = append(out, e.Value)
	}
	return out, nil
}

// buildWrappers reads and checks a platform's wrappers list. The schema has
// already checked its structure: a list of mappings with known keys of the
// right JSON types.
func buildWrappers(platform string, n *yaml.Node) ([]Wrapper, *buildError) {
	base := "platforms." + platform + ".wrappers."
	bad := func(at string, line int, format string, a ...any) *buildError {
		return &buildError{msg: fmt.Sprintf("platform %s: %s", platform, fmt.Sprintf(format, a...)), path: base + at, line: line}
	}
	var out []Wrapper
	roots := map[string]bool{}
	for i, e := range n.Content {
		at := fmt.Sprint(i)
		var w Wrapper
		rn, gn, mn, pn := field(e, "root"), field(e, "generated"), field(e, "map"), field(e, "patterns")
		if rn == nil { // the schema requires it
			return nil, bad(at, e.Line, "wrapper needs a root")
		}
		if !isString(rn) {
			return nil, bad(at+".root", rn.Line, "wrapper root must be a string")
		}
		if !wrapperRoot.MatchString(rn.Value) {
			return nil, bad(at+".root", rn.Line, "wrapper root %q must be dotted identifiers, as in AppTheme.spacing", rn.Value)
		}
		if roots[rn.Value] {
			return nil, bad(at+".root", rn.Line, "wrapper root %s is declared twice", rn.Value)
		}
		roots[rn.Value] = true
		w.Root = rn.Value

		if gn != nil {
			if gn.Kind != yaml.ScalarNode || gn.ShortTag() != "!!bool" {
				return nil, bad(at+".generated", gn.Line, "generated must be a boolean")
			}
			if gn.Value != "true" {
				return nil, bad(at+".generated", gn.Line, "generated may only be true; omit it for a wrapper with map or patterns")
			}
			w.Generated = true
		}
		if w.Generated == (mn != nil || pn != nil) {
			return nil, bad(at, e.Line, "wrapper %s must have exactly one shape: generated: true, or at least one of map and patterns", w.Root)
		}

		if mn != nil {
			ks, vs := mapping(mn)
			if len(ks) == 0 {
				return nil, bad(at+".map", mn.Line, "wrapper %s: map has no members", w.Root)
			}
			w.Map = map[string]string{}
			for j, k := range ks {
				// The scanner only ever matches identifier members.
				if !wrapperMember.MatchString(k.Value) {
					return nil, bad(at+".map."+k.Value, k.Line, "wrapper %s: map member %q must be an identifier ([A-Za-z_][A-Za-z0-9_]*)", w.Root, k.Value)
				}
				if !isString(vs[j]) || vs[j].Value == "" {
					return nil, bad(at+".map."+k.Value, vs[j].Line, "wrapper %s: map member %s must be a non-empty string naming a token", w.Root, k.Value)
				}
				w.Map[k.Value] = vs[j].Value
			}
		}

		if pn != nil {
			if len(pn.Content) == 0 {
				return nil, bad(at+".patterns", pn.Line, "wrapper %s: patterns has no entries", w.Root)
			}
			for j, pe := range pn.Content {
				pat := fmt.Sprintf("%s.patterns.%d", at, j)
				m, tok := field(pe, "match"), field(pe, "token")
				if m == nil || tok == nil { // the schema requires both
					return nil, bad(pat, pe.Line, "wrapper %s: a pattern needs match and token", w.Root)
				}
				if !isString(m) {
					return nil, bad(pat+".match", m.Line, "wrapper %s: match must be a string", w.Root)
				}
				re, err := regexp.Compile(m.Value)
				if err != nil {
					return nil, bad(pat+".match", m.Line, "wrapper %s: match %q does not compile under RE2: %v", w.Root, m.Value, err)
				}
				if !isString(tok) || tok.Value == "" {
					return nil, bad(pat+".token", tok.Line, "wrapper %s: token must be a non-empty string template", w.Root)
				}
				for _, g := range wrapperGroup.FindAllStringSubmatch(tok.Value, -1) {
					if g[1] == "0" || len(g[1]) > 1 || int(g[1][0]-'0') > re.NumSubexp() {
						return nil, bad(pat+".token", tok.Line, "wrapper %s: token %s uses %s, but match %s has %d capture group(s); {1}…{9} name groups that exist",
							w.Root, tok.Value, g[0], m.Value, re.NumSubexp())
					}
				}
				w.Patterns = append(w.Patterns, WrapperPattern{Match: re, Token: tok.Value})
			}
		}
		out = append(out, w)
	}
	return out, nil
}

var placeholder = regexp.MustCompile(`\{[^{}]*\}`)

// namingProblems reports every bad naming entry, not just the first: a key
// that is not an emit format, a template checkNaming rejects, and a custom
// template for a FixedNaming format.
func namingProblems(root *yaml.Node) []diag.Diagnostic {
	var ds []diag.Diagnostic
	ks, vs := mapping(field(root, "naming"))
	for i, k := range ks {
		at := "naming." + k.Value
		if !slices.Contains(Formats, k.Value) {
			ds = append(ds, diagnostic("schema-invalid", fmt.Sprintf("naming key %q is not an emit format; known: %s",
				k.Value, strings.Join(Formats, ", ")), at, k.Line))
			continue
		}
		if err := checkNaming(k.Value, vs[i]); err != nil {
			ds = append(ds, diagnostic("schema-invalid", err.msg, err.path, err.line))
			continue
		}
		if msg := FixedNamingError(k.Value, vs[i].Value, defaultNaming[k.Value], defaultNaming[k.Value]); msg != "" {
			ds = append(ds, diagnostic("schema-invalid", "naming "+k.Value+": "+msg, at, vs[i].Line))
		}
	}
	return ds
}

// checkNaming requires exactly one of {name}, {camel}, {Pascal} and no other
// placeholder.
func checkNaming(format string, v *yaml.Node) *buildError {
	n := 0
	for _, m := range placeholder.FindAllString(v.Value, -1) {
		switch m {
		case "{name}", "{camel}", "{Pascal}":
			n++
		default:
			return &buildError{msg: fmt.Sprintf("naming %s: unknown placeholder %s; use {name}, {camel} or {Pascal}", format, m), path: "naming." + format, line: v.Line}
		}
	}
	if n != 1 {
		return &buildError{msg: fmt.Sprintf("naming %s: %q must contain exactly one of {name}, {camel}, {Pascal}", format, v.Value), path: "naming." + format, line: v.Line}
	}
	return nil
}

// AdapterNames are the consumer adapters, the names a retired.yaml spelling
// is keyed by: "cs" is the C# adapter. The consumer package pins its
// adapters to this list.
var AdapterNames = []string{"css", "swift", "kotlin", "xaml", "cs"}

// WebCSSPrefix is the css prefix of the first platform that emits css, or
// "" when none does or it sets no prefix: the names Figma's WEB code
// syntax uses, written by the Figma emitter and read back by the importer.
func (c *Config) WebCSSPrefix() string {
	for _, pl := range c.Platforms {
		if slices.Contains(pl.Emit, "css") {
			return pl.CSSPrefix
		}
	}
	return ""
}
