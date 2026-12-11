// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Package widget declares a Starboard widget as Airframe tokens. A widget
// is a region tree in Starboard's screens.yaml whose regions pick design
// tokens for their paint (style: {surface: surface-raised}). Declaring it
// mints one semantic token per pick, an alias of the token picked, named
// <widget>-<region>-<role> and marked with the widget's ID, so the widget's
// look becomes part of the design system and can be tuned there.
//
// Airframe reads Starboard's files and writes only its own: Starboard never
// writes into the design system.
package widget

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/c65llc/airframe/internal/component"
	"github.com/c65llc/airframe/internal/format"
	"github.com/c65llc/airframe/internal/ojson"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/report"
	"github.com/c65llc/airframe/internal/tokens"
)

// Starboard's file names, and its content root when starboard.yaml names none.
const (
	starboardConfig  = "starboard.yaml"
	screensFile      = "screens.yaml"
	starboardContent = "docs/flows"
)

// Style is one paint pick of a widget region: Region's Role reads Token.
type Style struct {
	Region, Role, Token string
}

// Widget is one Starboard widget's ID, title and paint picks, in the
// order its layout lists them, each region's roles sorted.
type Widget struct {
	ID, Title string
	Styles    []Style
}

// ReadStarboard reads the widgets of the Starboard project at the root of
// fsys, in file order. It reads starboard.yaml for the content root, then
// that root's screens.yaml.
func ReadStarboard(fsys fs.FS) ([]*Widget, error) {
	cfg, err := fs.ReadFile(fsys, starboardConfig)
	if err != nil {
		return nil, fmt.Errorf("no Starboard project: %w", err)
	}
	var c struct {
		Content string `yaml:"content"`
	}
	if err := yaml.Unmarshal(cfg, &c); err != nil {
		return nil, fmt.Errorf("%s: %w", starboardConfig, err)
	}
	if c.Content == "" {
		c.Content = starboardContent
	}
	file := path.Join(path.Clean(c.Content), screensFile)
	data, err := fs.ReadFile(fsys, file)
	if err != nil {
		return nil, err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	var out []*Widget
	if len(doc.Content) == 0 {
		return out, nil
	}
	widgets := field(doc.Content[0], "widgets")
	if widgets == nil || widgets.Kind != yaml.MappingNode {
		return out, nil
	}
	for i := 0; i+1 < len(widgets.Content); i += 2 {
		id, n := widgets.Content[i].Value, widgets.Content[i+1]
		w := &Widget{ID: id}
		if t := field(n, "title"); t != nil {
			w.Title = t.Value
		}
		regions(field(n, "layout"), "", w)
		out = append(out, w)
	}
	return out, nil
}

// regions adds the style picks of the regions in seq to w. A list's item
// has no name of its own, so its picks take <list>-item.
func regions(seq *yaml.Node, item string, w *Widget) {
	if seq == nil || seq.Kind != yaml.SequenceNode {
		return
	}
	for _, r := range seq.Content {
		region(r, item, w)
	}
}

func region(r *yaml.Node, fallback string, w *Widget) {
	if r == nil || r.Kind != yaml.MappingNode || field(r, "widget") != nil {
		// An instance's picks are its own widget's, declared with it.
		return
	}
	name := fallback
	if n := field(r, "region"); n != nil {
		name = n.Value
	}
	if s := field(r, "style"); s != nil && s.Kind == yaml.MappingNode && name != "" {
		var picks []Style
		for i := 0; i+1 < len(s.Content); i += 2 {
			picks = append(picks, Style{Region: name, Role: s.Content[i].Value, Token: s.Content[i+1].Value})
		}
		slices.SortFunc(picks, func(a, b Style) int { return strings.Compare(a.Role, b.Role) })
		w.Styles = append(w.Styles, picks...)
	}
	regions(field(r, "children"), "", w)
	itemName := ""
	if name != "" {
		itemName = name + "-item"
	}
	region(field(r, "item"), itemName, w)
}

// field is mapping n's value for key, or nil.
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

// File is where widget id's tokens live in p: <content>/widgets/<id>.tokens.json.
func File(p *project.Project, id string) string {
	return path.Join(p.Config.Content, "widgets", id+".tokens.json")
}

// Minted is one token Declare writes: Name aliases Target. Component is
// the component Target belongs to when it is a component-tier token: the
// minted token is then a component token of that component too, since a
// semantic token may not read a component's.
type Minted struct {
	Name, Target, Component string
}

// ErrUnknownTokens is returned when a widget picks tokens p does not have.
var ErrUnknownTokens = errors.New("the widget picks tokens the design system does not have")

// ErrNameClash is returned when two picks of a widget would mint the same
// token, as region rows-item and list rows's item would.
var ErrNameClash = errors.New("two of the widget's picks would mint the same token")

// Declare is the token file for widget w in project p, and the tokens it
// holds. A token already in that file keeps its node (its description and
// modes, say) with its value pointed at the pick; a pick of the token's
// own name keeps the value it has, so a Starboard project that already
// reads the widget's tokens declares the same file again.
func Declare(p *project.Project, w *Widget) ([]byte, []Minted, error) {
	file := File(p, w.ID)
	var existing *ojson.Node
	if src, ok := p.Sources[file]; ok {
		n, err := ojson.Parse(src)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", file, err)
		}
		existing = n
	}
	root := object()
	// The root marks the file as the widget's, so a widget with no picks
	// is declared too.
	ext := object()
	marker := object()
	set(marker, "widget", str(w.ID))
	set(ext, tokens.Namespace, marker)
	set(root, "$extensions", ext)
	var minted []Minted
	var missing []string
	seen := map[string]bool{}
	for _, s := range w.Styles {
		name := w.ID + "-" + s.Region + "-" + s.Role
		if seen[name] {
			return nil, nil, fmt.Errorf("%w: %s; rename one of the regions named %s", ErrNameClash, name, s.Region)
		}
		seen[name] = true
		segs := []string{w.ID, s.Region, s.Role}
		old := at(existing, segs)
		target := s.Token
		if t := report.LookupToken(p.Tokens, target); t != nil {
			target = t.Name
		}
		if target == name {
			if old == nil {
				missing = append(missing, fmt.Sprintf("%s (region %s's %s): it is this widget's own token, but %s does not declare it", s.Token, s.Region, s.Role, file))
				continue
			}
			put(root, segs, old)
			minted = append(minted, Minted{Name: name, Target: aliasOf(old), Component: componentOf(p, name)})
			continue
		}
		t := p.Tokens.Tokens[target]
		if t == nil {
			missing = append(missing, fmt.Sprintf("%s (region %s's %s)", s.Token, s.Region, s.Role))
			continue
		}
		node := old
		if node == nil {
			node = object()
			set(node, "$type", str(t.Type))
			set(node, "$value", nil)
			set(node, "$description", str(fmt.Sprintf("The %s of region %s in widget %s.", s.Role, s.Region, w.ID)))
			ext := object()
			ns := object()
			set(ns, "tier", str("semantic"))
			set(ns, "widget", str(w.ID))
			set(ext, tokens.Namespace, ns)
			set(node, "$extensions", ext)
		}
		comp := ""
		if t.Tier == component.Tier && t.Component != "" {
			// A component's token is read by that component's tokens
			// alone: the widget's token joins the component.
			comp = t.Component
			if ns := at(node, []string{"$extensions", tokens.Namespace}); ns != nil {
				set(ns, "tier", str(component.Tier))
				set(ns, "component", str(comp))
			}
		}
		set(node, "$value", str("{"+target+"}"))
		put(root, segs, node)
		minted = append(minted, Minted{Name: name, Target: target, Component: comp})
	}
	if len(missing) > 0 {
		return nil, nil, fmt.Errorf("%w: %s", ErrUnknownTokens, strings.Join(missing, "; "))
	}
	return ojson.Marshal(root, "  "), minted, nil
}

// componentOf is the component of token name in p when it is a
// component-tier token, else "".
func componentOf(p *project.Project, name string) string {
	if t := p.Tokens.Tokens[name]; t != nil && t.Tier == component.Tier {
		return t.Component
	}
	return ""
}

// ErrComponent is returned when a widget's tokens would join a component
// the project cannot list them in.
var ErrComponent = errors.New("the widget picks a component's tokens")

// ComponentFiles are the component files to write so that each component
// minted's tokens join lists them: the app's components/<id>.yaml with
// the missing names added to its tokens, or, for a component of the base
// the app has no file for, a new file over it that lists them. A
// component no file declares, or a base component that is not shared
// (an app file over it needs owners, which only the app can name), is
// ErrComponent with what to do.
func ComponentFiles(p *project.Project, minted []Minted) (map[string][]byte, error) {
	byComp := map[string][]string{}
	var comps []string
	for _, m := range minted {
		if m.Component == "" {
			continue
		}
		if byComp[m.Component] == nil {
			comps = append(comps, m.Component)
		}
		byComp[m.Component] = append(byComp[m.Component], m.Name)
	}
	out := map[string][]byte{}
	for _, id := range comps {
		file := path.Join(p.Config.Content, component.Dir, id+".yaml")
		c := p.Components[id]
		var doc yaml.Node
		switch {
		case slices.Contains(p.ComponentFiles, file):
			if err := yaml.Unmarshal(p.Sources[file], &doc); err != nil || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
				return nil, fmt.Errorf("%s does not parse; run airframe lint", file)
			}
		case c == nil:
			return nil, fmt.Errorf("%w of component %s, which no component file declares: add %s listing them, or pick semantic tokens", ErrComponent, id, file)
		case c.Base && !c.Shared:
			return nil, fmt.Errorf("%w of base component %s, which is not shared: add %s with its owners in this project, then declare again", ErrComponent, id, file)
		default:
			doc = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.MappingNode, Content: []*yaml.Node{
				{Kind: yaml.ScalarNode, Value: "id"}, {Kind: yaml.ScalarNode, Value: id}}}}}
		}
		m := doc.Content[0]
		list := field(m, "tokens")
		if list == nil || list.Kind != yaml.SequenceNode {
			list = &yaml.Node{Kind: yaml.SequenceNode, Style: yaml.FlowStyle}
			m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: "tokens"}, list)
		}
		added := false
		for _, name := range byComp[id] {
			if c == nil || !slices.Contains(c.Tokens, name) {
				list.Content = append(list.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: name})
				added = true
			}
		}
		if !added {
			continue
		}
		data, err := yaml.Marshal(&doc)
		if err == nil {
			data, err = format.YAML(data)
		}
		if err != nil {
			return nil, fmt.Errorf("write %s: %w", file, err)
		}
		out[file] = data
	}
	return out, nil
}

func object() *ojson.Node { return &ojson.Node{Kind: ojson.Object, Fields: map[string]*ojson.Node{}} }

func str(s string) *ojson.Node { return &ojson.Node{Kind: ojson.String, Str: s} }

// set sets key on object n, keeping its place when it has one.
func set(n *ojson.Node, key string, v *ojson.Node) {
	if _, ok := n.Fields[key]; !ok {
		n.Keys = append(n.Keys, key)
	}
	n.Fields[key] = v
}

// at is the node at segs below n, or nil.
func at(n *ojson.Node, segs []string) *ojson.Node {
	for _, s := range segs {
		if n == nil || n.Kind != ojson.Object {
			return nil
		}
		n = n.Fields[s]
	}
	if n == nil || n.Kind != ojson.Object {
		return nil
	}
	return n
}

// put puts v at segs below root, making the groups on the way.
func put(root *ojson.Node, segs []string, v *ojson.Node) {
	n := root
	for _, s := range segs[:len(segs)-1] {
		next := n.Fields[s]
		if next == nil {
			next = object()
			set(n, s, next)
		}
		n = next
	}
	set(n, segs[len(segs)-1], v)
}

// aliasOf is the token a node's $value aliases, or its $value as written.
func aliasOf(n *ojson.Node) string {
	v := n.Fields["$value"]
	if v == nil || v.Kind != ojson.String {
		return ""
	}
	return strings.TrimSuffix(strings.TrimPrefix(v.Str, "{"), "}")
}
