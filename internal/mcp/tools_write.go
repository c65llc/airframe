// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/c65llc/airframe/internal/component"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/format"
	"github.com/c65llc/airframe/internal/ojson"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/report"
	"github.com/c65llc/airframe/internal/schema"
	"github.com/c65llc/airframe/internal/tokens"
)

// writeTools are the write tools, in the order tools/list gives them,
// after the read tools. --read-only leaves them out and refuses them.
var writeTools = []tool{
	{
		name: "airframe_token_set", title: "Create or update a token", write: true,
		description: "Set or remove fields of one token, or create one. Call it with preview: true first. Each key of set is set to its value, and null removes it: $value, $type, $description, tier, component, widget (the Starboard widget the token was declared for), emit, retired, xaml (thickness or cornerRadius, a dimension token's XAML resource type), figma.scopes (a list of canonical Figma scope names), density.<value>, modes.<mode key> and names.<format>. A mode value goes where lint loads it: beside the token's existing value for that key, else into the project's mode file for the key, else into a new mode file where the project's layout says one goes, else inline in the token's own modes. The edit is formatted as airframe fmt formats it; it is refused, writing nothing, if the project would not load or build afterwards. A write also regenerates the outputs airframe build writes. The result lists the source files written, the outputs regenerated, the token's new recordVersion and the project's lint report. Renaming is not an edit: use airframe rename.",
		input: object([]string{"name", "set"}, map[string]any{
			"name":        str("The token name, with - or the DTCG path's . (accent-bg or accent.bg). With create, the new token's name."),
			"set":         map[string]any{"type": "object", "description": "Keys to set, such as {\"$value\": \"{gray.700}\", \"modes.appearance:dark\": \"{gray.200}\", \"$description\": null}. A null value removes the key."},
			"create":      boolean("Add a new token instead of editing one: give path (default: the name) and file."),
			"path":        str("With create: the token's DTCG path, dotted, such as gap.md for gap-md inside the gap group."),
			"file":        str("With create: the base token file it goes in, as a path from the project root under the content directory, ending .tokens.json. A new file is made."),
			"preview":     previewProperty,
			"format":      formatProperty,
			"baseVersion": baseVersionProperty,
		}),
		run: tokenSet,
	},
	{
		name: "airframe_component_set", title: "Create or update a component", write: true,
		description: "Set or remove fields of one component file, <content>/components/<id>.yaml, or create one. Call it with preview: true first. Each key of set is set to its value, and null removes it: noun, description, ruling (\"@ruling:<id>\", or a list of them), tokens, variants (a list of {id, description, tokens}, each token one the component lists), owners, implementations.<platform> (a file, or \"n/a: reason\"), hostedBy and shared. Other keys and comments stay. The file is formatted as airframe fmt formats it; the edit is refused, writing nothing, if the project would not load or build afterwards. The result lists the files written, the component's new recordVersion and the project's lint report.",
		input: object([]string{"id", "set"}, map[string]any{
			"id":          str("The component ID, its file name without .yaml, such as tab-strip."),
			"set":         map[string]any{"type": "object", "description": "Keys to set, such as {\"noun\": \"Tab strip\", \"implementations.web\": \"web/src/TabStrip.tsx\"}. A null value removes the key. Not id."},
			"create":      boolean("Add a new component file instead of editing one."),
			"preview":     previewProperty,
			"format":      formatProperty,
			"baseVersion": baseVersionProperty,
		}),
		run: componentSet,
	},
}

// --- JSON argument values ----------------------------------------------------

// bom is the UTF-8 byte order mark, which a token file may start with.
var bom = []byte{0xEF, 0xBB, 0xBF}

func isNull(raw json.RawMessage) bool { return string(bytes.TrimSpace(raw)) == "null" }

// stringValue is raw as a string, or an error naming key.
func stringValue(key string, raw json.RawMessage) (string, error) {
	var v string
	if json.Unmarshal(raw, &v) != nil {
		return "", failf("%s must be a string, or null to remove it", key)
	}
	return v, nil
}

func boolValue(key string, raw json.RawMessage) (bool, error) {
	var v bool
	if json.Unmarshal(raw, &v) != nil {
		return false, failf("%s must be true or false, or null to remove it", key)
	}
	return v, nil
}

func stringsValue(key string, raw json.RawMessage) ([]string, error) {
	var v []string
	if json.Unmarshal(raw, &v) != nil {
		return nil, failf("%s must be an array of strings, or null to remove it", key)
	}
	if v == nil {
		v = []string{}
	}
	return v, nil
}

// --- ojson editing -------------------------------------------------------------

// setField sets key in object n, in place when it is there, else last.
func setField(n *ojson.Node, key string, v *ojson.Node) {
	if _, ok := n.Fields[key]; !ok {
		n.Keys = append(n.Keys, key)
	}
	n.Fields[key] = v
}

func delField(n *ojson.Node, key string) {
	if _, ok := n.Fields[key]; !ok {
		return
	}
	delete(n.Fields, key)
	n.Keys = slices.DeleteFunc(n.Keys, func(k string) bool { return k == key })
}

func newObject() *ojson.Node {
	return &ojson.Node{Kind: ojson.Object, Fields: map[string]*ojson.Node{}}
}

// child is n's object child key, made (last) when create is set and it is
// not there; nil when it is missing or not an object.
func child(n *ojson.Node, key string, create bool) *ojson.Node {
	c, ok := n.Fields[key]
	if !ok && create {
		c = newObject()
		setField(n, key, c)
	}
	if c == nil || c.Kind != ojson.Object {
		return nil
	}
	return c
}

func jsonNode(raw json.RawMessage) (*ojson.Node, error) {
	n, err := ojson.Parse(raw)
	if err != nil {
		return nil, failf("a value in set is not valid JSON")
	}
	return n, nil
}

func stringNode(s string) *ojson.Node { return &ojson.Node{Kind: ojson.String, Str: s} }

// --- airframe_token_set --------------------------------------------------------

// tokenKeys lists exact supported keys; densityKey, modesKey and
// namesKey take a suffix. figma.scopes uses the nested Figma extension.
var tokenKeys = []string{"$value", "$type", "$description", "tier", "component", "widget", "emit", "retired", "xaml", "figma.scopes"}

const (
	densityKey = "density."
	modesKey   = "modes."
	namesKey   = "names."
)

// checkTokenKey validates one key of set and its value, before anything is
// read.
func checkTokenKey(name, key string, raw json.RawMessage) error {
	switch {
	case key == "name" || key == "path":
		return failf("a token's name is its path, so renaming it is not an edit: run `airframe rename %s <new-name>`, which also rewrites every alias and consumer read", name)
	case key == "$value" && isNull(raw):
		return failf("$value cannot be removed: every token has one. To retire the token, set retired: true")
	case key == "$value":
		_, err := jsonNode(raw)
		return err
	case isNull(raw):
	case key == "retired":
		_, err := boolValue(key, raw)
		return err
	case key == "emit" || key == "figma.scopes":
		_, err := stringsValue(key, raw)
		return err
	case slices.Contains(tokenKeys, key), strings.HasPrefix(key, namesKey):
		if _, err := stringValue(key, raw); err != nil {
			return err
		}
	}
	for _, prefix := range []string{densityKey, modesKey, namesKey} {
		if key == prefix {
			what := map[string]string{densityKey: "a density value, such as density.compact", modesKey: "a mode key, such as modes.appearance:dark", namesKey: "an emit format, such as names.swift"}[prefix]
			return failf("%q needs %s", key, what)
		}
		if strings.HasPrefix(key, prefix) {
			return nil
		}
	}
	if !slices.Contains(tokenKeys, key) {
		return failf("unknown key %q; set takes $value, $type, $description, tier, component, widget, emit, retired, xaml, figma.scopes (a list of canonical Figma scope names), density.<value>, modes.<mode key> and names.<format>", key)
	}
	return nil
}

// tokenEdit is one token_set in progress: the token files it has parsed
// and changed.
type tokenEdit struct {
	p      *project.Project
	name   string
	path   []string
	file   string                 // the token's base file
	docs   map[string]*ojson.Node // every file read, by path
	modes  map[string]string      // each token file's root mode key, "" for a base file
	wantIn []config.ModeKey       // mode keys the edit sets, which the edited project must have
}

// doc is file parsed, or a new object for a file that does not exist.
func (e *tokenEdit) doc(file string) (*ojson.Node, error) {
	if d, ok := e.docs[file]; ok {
		return d, nil
	}
	d := newObject()
	if src, ok := e.p.Sources[file]; ok {
		var err error
		if d, err = ojson.Parse(bytes.TrimPrefix(src, bom)); err != nil || d.Kind != ojson.Object {
			return nil, voiced("a token file the edit needs does not parse; run lint for details",
				"a token file the edit needs does not parse; airframe_lint reports why: fix it, then retry")
		}
	}
	e.docs[file] = d
	return d, nil
}

// rootMode is the canonical mode key at the root of token file src, or ""
// for a base file (or one whose mode does not parse).
func rootMode(cfg *config.Config, src []byte) string {
	d, err := ojson.Parse(bytes.TrimPrefix(src, bom))
	if err != nil || d.Kind != ojson.Object {
		return ""
	}
	x := child(d, "$extensions", false)
	if x == nil {
		return ""
	}
	ns := child(x, tokens.Namespace, false)
	if ns == nil || ns.Fields["mode"] == nil || ns.Fields["mode"].Kind != ojson.String {
		return ""
	}
	k, err := cfg.ParseModeKey(ns.Fields["mode"].Str)
	if err != nil {
		return ""
	}
	return string(k)
}

// node is the token's node in file, walking its path; with create, the
// groups on the way are made. A token where a group is wanted is an
// error.
func (e *tokenEdit) node(file string, create bool) (*ojson.Node, error) {
	n, err := e.doc(file)
	if err != nil {
		return nil, err
	}
	for i, key := range e.path {
		c, ok := n.Fields[key]
		if !ok {
			if !create {
				return nil, nil
			}
			c = newObject()
			setField(n, key, c)
		}
		if c.Kind != ojson.Object {
			return nil, failf("%s in that file is not an object, so the token cannot go there", strings.Join(e.path[:i+1], "."))
		}
		if _, isToken := c.Fields["$value"]; isToken && i < len(e.path)-1 {
			return nil, failf("%s is a token, so it cannot hold %s", strings.Join(e.path[:i+1], "."), e.name)
		}
		n = c
	}
	return n, nil
}

// aloneAt is a token's mode values given alone and its path in the file.
type aloneAt struct {
	node *ojson.Node
	path []string
}

// find lists the token's mode values given alone (nodes with no $value)
// in file, with their paths there. It matches by token name, as the
// parser does, so nodes under other paths that join to the same name
// (gray-50 for gray.50) are found too, every one of them; unlike node,
// other tokens on the way are no error, since nothing will be made.
func (e *tokenEdit) find(file string) ([]aloneAt, error) {
	d, err := e.doc(file)
	if err != nil {
		return nil, err
	}
	var out []aloneAt
	var walk func(n *ojson.Node, path []string)
	walk = func(n *ojson.Node, path []string) {
		for _, k := range n.Keys {
			c := n.Fields[k]
			if strings.HasPrefix(k, "$") || c.Kind != ojson.Object {
				continue
			}
			cp := append(slices.Clone(path), k)
			if !tokens.IsToken(c) {
				walk(c, cp)
				continue
			}
			if c.Fields["$value"] == nil && strings.Join(cp, "-") == e.name {
				out = append(out, aloneAt{c, cp})
			}
		}
	}
	walk(d, nil)
	return out, nil
}

// prune removes the token's node from file when it holds nothing, and
// every group on its path that it leaves empty.
func (e *tokenEdit) prune(file string) { e.prunePath(file, e.path) }

// prunePath is prune for the token's node at path in file.
func (e *tokenEdit) prunePath(file string, path []string) {
	d := e.docs[file]
	chain := []*ojson.Node{d}
	for _, key := range path {
		n := child(chain[len(chain)-1], key, false)
		if n == nil {
			return
		}
		chain = append(chain, n)
	}
	for i := len(chain) - 1; i > 0 && len(chain[i].Keys) == 0; i-- {
		delField(chain[i-1], path[i-1])
	}
}

// ext is node's Airframe extension object, made when create is set.
func ext(node *ojson.Node, create bool) *ojson.Node {
	x := child(node, "$extensions", create)
	if x == nil {
		return nil
	}
	return child(x, tokens.Namespace, create)
}

// tidyExt removes an emptied extension object, and an emptied
// $extensions.
func tidyExt(node *ojson.Node) {
	x := child(node, "$extensions", false)
	if x == nil {
		return
	}
	if ns := child(x, tokens.Namespace, false); ns != nil {
		for _, k := range []string{"density", "modes", "names", "figma"} {
			if c := child(ns, k, false); c != nil && len(c.Keys) == 0 {
				delField(ns, k)
			}
		}
		if len(ns.Keys) == 0 {
			delField(x, tokens.Namespace)
		}
	}
	if len(x.Keys) == 0 {
		delField(node, "$extensions")
	}
}

// setIn sets key in obj to raw, or removes it for null.
func setIn(obj *ojson.Node, key string, raw json.RawMessage) error {
	if isNull(raw) {
		delField(obj, key)
		return nil
	}
	v, err := jsonNode(raw)
	if err != nil {
		return err
	}
	setField(obj, key, v)
	return nil
}

// apply sets one key on the token's node in its base file.
func (e *tokenEdit) apply(node *ojson.Node, key string, raw json.RawMessage) error {
	switch {
	case strings.HasPrefix(key, "$"):
		return setIn(node, key, raw)
	case strings.HasPrefix(key, modesKey):
		return e.mode(node, strings.TrimPrefix(key, modesKey), raw)
	case strings.HasPrefix(key, densityKey), strings.HasPrefix(key, namesKey), key == "figma.scopes":
		group, sub, _ := strings.Cut(key, ".")
		if group == "density" {
			// A density value given alone elsewhere is edited where it is.
			if mk, err := e.p.Config.ParseModeKey("density:" + sub); err == nil && mk != "" {
				if done, err := e.setAlone(mk, raw); done || err != nil {
					return err
				}
			}
		}
		if isNull(raw) {
			if ns := ext(node, false); ns != nil {
				if c := child(ns, group, false); c != nil {
					delField(c, sub)
				}
			}
			return nil
		}
		return setIn(child(ext(node, true), group, true), sub, raw)
	}
	if isNull(raw) {
		if ns := ext(node, false); ns != nil {
			delField(ns, key)
		}
		return nil
	}
	return setIn(ext(node, true), key, raw)
}

// setOwnMode sets or removes the value for mk in node's own modes, or its
// density shorthand, where node already gives one; done says it did.
func (e *tokenEdit) setOwnMode(node *ojson.Node, mk config.ModeKey, raw json.RawMessage) (done bool, err error) {
	ns := ext(node, false)
	if ns == nil {
		return false, nil
	}
	if modes := child(ns, "modes", false); modes != nil {
		for _, written := range modes.Keys {
			if pk, err := e.p.Config.ParseModeKey(written); err == nil && pk == mk {
				return true, setIn(modes, written, raw)
			}
		}
	}
	if axis, value, ok := strings.Cut(string(mk), ":"); ok && axis == "density" && !strings.Contains(value, "+") {
		if density := child(ns, "density", false); density != nil && density.Fields[value] != nil {
			return true, setIn(density, value, raw)
		}
	}
	return false, nil
}

// setAlone sets or removes the value for mk where the token's mode values
// are given alone, with no $value, in any base file and under any path
// that joins to its name: lint loads them there. done says it found one
// that gives mk.
func (e *tokenEdit) setAlone(mk config.ModeKey, raw json.RawMessage) (done bool, err error) {
	for _, f := range e.p.TokenFiles {
		if e.modes[f] != "" || e.p.IsBase(f) {
			continue
		}
		found, err := e.find(f)
		if err != nil {
			return false, err
		}
		for _, at := range found {
			if done, err := e.setOwnMode(at.node, mk, raw); done || err != nil {
				tidyExt(at.node)
				e.prunePath(f, at.path)
				return true, err
			}
		}
	}
	return false, nil
}

// mode sets or removes the token's value for mode key k (as written). The
// value goes where lint loads it: where the token already has one for the
// key (its own modes or density, its mode values given alone in another
// base file, or a mode file); else the one token file
// whose root mode is the key; else a new file beside the other values'
// files of the same axis, when they are all <dir>/<value>.tokens.json in
// one directory; else inline, in the token's own modes. More than one
// file holding the key is refused. The tool's post-load check refuses a
// value that does not load for the key where it was put.
func (e *tokenEdit) mode(node *ojson.Node, k string, raw json.RawMessage) error {
	mk, err := e.p.Config.ParseModeKey(k)
	if err != nil || mk == "" {
		hint := "mode keys look like axis:value, such as appearance:dark"
		if v, ok := e.densityValue(k); ok {
			hint = "a density value is density.<value>, such as density." + v
		}
		return failf("modes.%s: not a mode key of this project; %s, from the axes airframe.yaml declares", k, hint)
	}
	remove := isNull(raw)
	if !remove {
		e.wantIn = append(e.wantIn, mk)
	}
	// The token's own modes, then its density shorthand.
	if done, err := e.setOwnMode(node, mk, raw); done || err != nil {
		return err
	}
	if done, err := e.setAlone(mk, raw); done || err != nil {
		return err
	}
	// The mode files that hold the key.
	var holders []string
	for _, f := range e.p.TokenFiles {
		if e.modes[f] == string(mk) && !e.p.IsBase(f) {
			holders = append(holders, f)
		}
	}
	for _, f := range holders {
		n, err := e.node(f, false)
		if err != nil {
			return err
		}
		if n != nil && n.Fields["$value"] != nil {
			err := setIn(n, "$value", raw)
			e.prune(f)
			return err
		}
	}
	switch {
	case remove:
		return nil // nothing to remove, like every other null
	case len(holders) > 1:
		return failf("more than one token file holds mode %s, so there is no one place for a new value; add it by hand to the file you mean", mk)
	case len(holders) == 1:
		n, err := e.node(holders[0], true)
		if err != nil {
			return err
		}
		return setIn(n, "$value", raw)
	}
	file, ok := e.newModeFile(mk)
	if !ok {
		// No file for the key, and no layout for one: the token's own
		// modes, which the loader always reads.
		return setIn(child(ext(node, true), "modes", true), string(mk), raw)
	}
	d, err := e.doc(file)
	if err != nil {
		return err
	}
	ns := newObject()
	setField(ns, "mode", stringNode(string(mk)))
	x := newObject()
	setField(x, tokens.Namespace, ns)
	setField(d, "$extensions", x)
	e.modes[file] = string(mk)
	n, err := e.node(file, true)
	if err != nil {
		return err
	}
	return setIn(n, "$value", raw)
}

// densityValue reports whether k, a modes key that is not a mode key,
// names density (its axis, a value of it, or density.<value> misspelt),
// and the value to show in density.<value>.
func (e *tokenEdit) densityValue(k string) (string, bool) {
	for _, a := range e.p.Config.Axes {
		if a.Name != "density" {
			continue
		}
		v := strings.TrimLeft(strings.TrimPrefix(k, "density"), ".:")
		if slices.Contains(a.Values, v) {
			return v, true
		}
		if k == "density" && len(a.Values) > 0 {
			return a.Values[0], true
		}
	}
	return "", false
}

// newModeFile is where a new mode file for the one-axis key mk goes: beside
// the files of the axis's other values, when every one of them is
// <dir>/<value>.tokens.json in one directory. ok is false when the layout
// does not say.
func (e *tokenEdit) newModeFile(mk config.ModeKey) (string, bool) {
	axis, value, _ := strings.Cut(string(mk), ":")
	if mk.Pairs() != 1 {
		return "", false
	}
	dir := ""
	for _, f := range e.p.TokenFiles {
		m := e.modes[f]
		if e.p.IsBase(f) {
			continue
		}
		a, v, _ := strings.Cut(m, ":")
		if m == "" || a != axis || strings.Contains(m, "+") {
			continue
		}
		if path.Base(f) != v+".tokens.json" || (dir != "" && path.Dir(f) != dir) {
			return "", false
		}
		dir = path.Dir(f)
	}
	if dir == "" {
		return "", false
	}
	file := path.Join(dir, value+".tokens.json")
	if _, exists := e.p.Sources[file]; exists {
		return "", false
	}
	return file, true
}

// tokenFile checks create's file argument: a base token file under the
// content directory.
func tokenFile(p *project.Project, cfgModes map[string]string, file string) (string, error) {
	if file == "" {
		return "", failf("file is required with create: the base token file, such as %s/tokens/semantic.tokens.json", path.Clean(p.Config.Content))
	}
	clean, err := projectFile("file", file)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(clean, path.Clean(p.Config.Content)+"/") || !strings.HasSuffix(clean, ".tokens.json") {
		return "", failf("file %q must be a token file under the content directory: <content>/…/<name>.tokens.json, where the loader reads it", file)
	}
	if cfgModes[clean] != "" {
		return "", failf("file %q is a mode file; a new token goes in a base token file, and its mode values after", file)
	}
	return clean, nil
}

// TokenSetArgs are airframe_token_set's arguments for the edit itself:
// the tool's preview, format and baseVersion shape what it returns and
// whether it writes.
type TokenSetArgs struct {
	Name   string                     `json:"name"`
	Set    map[string]json.RawMessage `json:"set"`
	Create bool                       `json:"create"`
	Path   string                     `json:"path"`
	File   string                     `json:"file"`
}

// prepared is an edit made in memory, ready for the pipeline: the project
// it was made on, the formatted files it changed, and plan's check and
// versionOf.
type prepared struct {
	p         *project.Project
	changed   map[string][]byte
	check     func(*project.Project) string
	versionOf func(*project.Project) string
}

// planned runs the pipeline for e, linting it even when it is refused.
func (e prepared) planned(fsys fs.FS) (*Plan, error) {
	return plan(fsys, "", e.p, e.changed, e.check, e.versionOf, true)
}

// PlanTokenSet is airframe_token_set's edit on the project in fsys,
// computed and not written, as a preview computes it.
func PlanTokenSet(fsys fs.FS, a TokenSetArgs) (*Plan, error) {
	e, err := prepareTokenSet(fsys, "", a, "")
	if err != nil {
		return nil, err
	}
	return e.planned(fsys)
}

func tokenSet(s *server, raw json.RawMessage) (toolResult, error) {
	var a struct {
		TokenSetArgs
		Preview     bool   `json:"preview"`
		Format      string `json:"format"`
		BaseVersion string `json:"baseVersion"`
	}
	if err := decodeArgs(raw, &a); err != nil {
		return toolResult{}, err
	}
	if err := checkFormat(a.Preview, a.Format); err != nil {
		return toolResult{}, err
	}
	dir, err := s.absDir()
	if err != nil {
		return toolResult{}, err
	}
	e, err := prepareTokenSet(s.fsys, dir, a.TokenSetArgs, a.BaseVersion)
	if err != nil {
		return toolResult{}, forMCP(err)
	}
	return s.commit(e.p, e.changed, a.Preview, a.Format, e.check, e.versionOf)
}

// prepareTokenSet makes the edit a in memory, refusing it when the token
// changed since baseVersion (an empty one skips the check).
func prepareTokenSet(fsys fs.FS, dir string, a TokenSetArgs, baseVersion string) (prepared, error) {
	return prepareTokenSetWith(fsys, dir, a, baseVersion, nil)
}

// prepareTokenSetWith shares documents only for a computed batch preview.
func prepareTokenSetWith(fsys fs.FS, dir string, a TokenSetArgs, baseVersion string, shared *tokenBatchState) (prepared, error) {
	switch {
	case a.Name == "":
		return prepared{}, failf("name is required: the token name, such as accent-bg")
	case len(a.Set) == 0:
		return prepared{}, failf("set is empty: pass the keys to set, such as {\"$value\": \"{gray.700}\"}")
	case !a.Create && (a.Path != "" || a.File != ""):
		return prepared{}, failf("path and file go with create: true; an existing token stays where it is")
	case a.Create && baseVersion != "":
		return prepared{}, failf("baseVersion is for edits: a new token has no version yet, so leave it out with create: true")
	}
	keys := slices.Sorted(keysOf(a.Set))
	for _, k := range keys {
		if err := checkTokenKey(a.Name, k, a.Set[k]); err != nil {
			return prepared{}, err
		}
	}
	if a.Create && a.Set["$value"] == nil {
		return prepared{}, failf("a new token needs $value in set")
	}
	var err error
	state := shared
	if state == nil {
		var p *project.Project
		p, _, err = loadIn(fsys, dir)
		if err != nil {
			return prepared{}, err
		}
		state = newTokenBatchState(p)
	}
	p, modes := state.p, state.modes
	e := &tokenEdit{p: p, docs: state.docs, modes: modes}
	t := report.LookupToken(p.Tokens, a.Name)
	now := ""
	if t != nil {
		now = tokenVersion(p, t)
	}
	if err := checkBase(baseVersion, now, "token "+a.Name); err != nil {
		return prepared{}, err
	}
	var node *ojson.Node
	switch {
	case a.Create && t != nil:
		return prepared{}, failf("token %q already exists; leave create out to edit it", a.Name)
	case a.Create:
		if !tokens.ValidName(a.Name) {
			return prepared{}, failf("%q is not a valid token name: lowercase words joined by -, such as surface-raised", a.Name)
		}
		e.name, e.path = a.Name, []string{a.Name}
		if a.Path != "" {
			e.path = strings.Split(a.Path, ".")
			if got := strings.Join(e.path, "-"); got != a.Name {
				return prepared{}, failf("path %q names token %q, not %q", a.Path, got, a.Name)
			}
		}
		if e.file, err = tokenFile(p, modes, a.File); err != nil {
			return prepared{}, err
		}
		parent, err := e.parent()
		if err != nil {
			return prepared{}, err
		}
		if _, taken := parent.Fields[e.path[len(e.path)-1]]; taken {
			return prepared{}, failf("something is already at path %s in that file", strings.Join(e.path, "."))
		}
		node = newObject()
		setField(parent, e.path[len(e.path)-1], node)
	case t != nil && t.Layer == tokens.LayerBase:
		return prepared{}, failf("token %s belongs to %s, which this project extends and cannot edit; change it there, then run airframe extends update", a.Name, p.Base.Name)
	case t == nil:
		return prepared{}, voiced(fmt.Sprintf("unknown token %q; find finds tokens, and create: true adds one", a.Name),
			fmt.Sprintf("unknown token %q; airframe_find finds tokens, and create: true adds one", a.Name))
	default:
		e.name, e.path, e.file = t.Name, t.Path, t.File
		if node, err = e.node(t.File, false); err != nil {
			return prepared{}, err
		}
		if node == nil {
			return prepared{}, voiced("a token file the edit needs does not parse; run lint for details",
				"a token file the edit needs does not parse; airframe_lint reports why: fix it, then retry")
		}
	}
	for _, k := range keys {
		if err := e.apply(node, k, a.Set[k]); err != nil {
			return prepared{}, err
		}
	}
	tidyExt(node)
	var changed map[string][]byte
	if shared == nil {
		changed, err = formattedTokenDocuments(e.docs)
		if err != nil {
			return prepared{}, err
		}
	}
	name, want := e.name, e.wantIn
	check := func(np *project.Project) string {
		nt := np.Tokens.Tokens[name]
		if nt == nil {
			return "refused: the token would not load where it would be written; nothing was written"
		}
		for _, k := range want {
			if nt.Modes[k] == nil {
				return fmt.Sprintf("refused: the %s value would not load where it would be written; nothing was written", k)
			}
		}
		return ""
	}
	return prepared{p, changed, check, func(np *project.Project) string {
		if nt := np.Tokens.Tokens[name]; nt != nil {
			return tokenVersion(np, nt)
		}
		return ""
	}}, nil
}

// parent is the group a new token goes in, made as needed; a token there
// cannot hold another.
func (e *tokenEdit) parent() (*ojson.Node, error) {
	whole := e.path
	e.path = whole[:len(whole)-1]
	defer func() { e.path = whole }()
	n, err := e.node(e.file, true)
	if err == nil && len(e.path) > 0 && n.Fields["$value"] != nil {
		return nil, failf("%s is a token, so it cannot hold %s", strings.Join(e.path, "."), e.name)
	}
	return n, err
}

// keysOf is the keys of m, for sorting.
func keysOf[V any](m map[string]V) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}

// --- airframe_component_set ----------------------------------------------------

// componentID is a new component's ID: lowercase words joined by -.
var componentID = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// componentKeyOrder is the order a component's keys take when added, as
// the spec writes a component file.
var componentKeyOrder = []string{"id", "noun", "description", "ruling", "tokens", "variants", "owners", "hostedBy", "implementations", "shared", "contract"}

// componentKeys lists what set takes, for an unknown key's message.
const componentKeys = "noun, description, ruling, tokens, variants, owners, implementations.<platform>, hostedBy, shared and contract"

func componentRank(key string) int {
	k, _, _ := strings.Cut(key, ".")
	return slices.Index(componentKeyOrder, k)
}

// componentValue validates one key of set and returns its value, nil for a
// removal.
func componentValue(key string, raw json.RawMessage) (any, error) {
	if key == "id" {
		return nil, failf("a component's ID is its file name, so it cannot be set; create a new component instead")
	}
	k, sub, dotted := strings.Cut(key, ".")
	switch {
	case dotted && ((k != "implementations" && k != "contract") || sub == ""):
		return nil, failf("unknown key %q; set takes %s", key, componentKeys)
	case componentRank(key) < 0:
		return nil, failf("unknown key %q; set takes %s", key, componentKeys)
	case isNull(raw):
		return nil, nil
	case k == "contract":
		if err := validateContractJSONMembers(raw, key, false); err != nil {
			return nil, failf("%s must be an object, or null to remove it: %v", key, err)
		}
		var v map[string]any
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.UseNumber()
		if decoder.Decode(&v) != nil || v == nil {
			return nil, failf("%s must be an object, or null to remove it", key)
		}
		return contractProposalNumbers(v, key)
	case k == "tokens" || k == "owners":
		return stringsValue(key, raw)
	case k == "ruling":
		// One ruling is the string form; a list is kept a list.
		if v, err := stringValue(key, raw); err == nil {
			return v, nil
		}
		v, err := stringsValue(key, raw)
		if err != nil {
			return nil, failf("ruling must be \"@ruling:<id>\" or a list of them, or null to remove it")
		}
		return v, nil
	case k == "variants":
		const shape = "variants must be a list of {id, description, tokens} objects, or null to remove it"
		// Optional pointers preserve empty values, but JSON null must not become omission.
		var records []map[string]json.RawMessage
		if json.Unmarshal(raw, &records) != nil {
			return nil, failf(shape)
		}
		for index, record := range records {
			for _, field := range []string{"description", "tokens"} {
				if isNull(record[field]) {
					return nil, failf("variants.%d.%s cannot be null; omit the field to remove it", index, field)
				}
			}
		}
		var v []componentVariant
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if dec.Decode(&v) != nil {
			return nil, failf(shape)
		}
		return v, nil
	case k == "shared":
		return boolValue(key, raw)
	case k == "implementations" && !dotted:
		var v map[string]string
		if json.Unmarshal(raw, &v) != nil {
			return nil, failf("implementations must be an object of platform to file (or \"n/a: reason\"), or null to remove it")
		}
		return v, nil
	}
	return stringValue(key, raw)
}

// componentVariant is one variants item as set takes it and the file
// holds it: omitted fields stay absent; explicit empty values stay present.
type componentVariant struct {
	ID          string    `json:"id" yaml:"id"`
	Description *string   `json:"description,omitempty" yaml:"description,omitempty"`
	Tokens      *[]string `json:"tokens,omitempty" yaml:"tokens,omitempty,flow"`
}

// pair is the index of key's key node in mapping m, or -1.
func pair(m *yaml.Node, key string) int {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return i
		}
	}
	return -1
}

// setYAML sets key in mapping m to v (a removal when v is nil). A
// replaced list or map keeps the flow or block style it had, and a
// replaced value keeps the comments it had.
func setYAML(m *yaml.Node, key string, v any) error {
	i := pair(m, key)
	if v == nil {
		if i >= 0 {
			m.Content = slices.Delete(m.Content, i, i+2)
		}
		return nil
	}
	var n yaml.Node
	if err := n.Encode(v); err != nil {
		return err
	}
	if i >= 0 {
		old := m.Content[i+1]
		if old.Kind == n.Kind && n.Kind != yaml.ScalarNode {
			n.Style = old.Style
		}
		// The comments on the old value are the person's: keep them.
		n.HeadComment, n.LineComment, n.FootComment = old.HeadComment, old.LineComment, old.FootComment
		m.Content[i+1] = &n
		return nil
	}
	m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: key}, &n)
	return nil
}

// Validate before map decoding can discard duplicate members. UseNumber keeps
// numeric tokens intact; precision qualification happens after this syntax pass.
func validateContractJSONMembers(raw json.RawMessage, fieldPath string, shouldMatchArguments bool) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := validateContractJSONValue(decoder, fieldPath, shouldMatchArguments); err != nil {
		return err
	}
	if _, err := decoder.Token(); err != io.EOF {
		if err != nil {
			return failf("%s: cannot read JSON: %v; fix this JSON input and preview again", fieldPath, err)
		}
		return failf("%s: more than one JSON value; remove trailing data and preview again", fieldPath)
	}
	return nil
}

func readContractJSONToken(decoder *json.Decoder, fieldPath string) (json.Token, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, failf("%s: cannot read JSON: %v; fix this JSON input and preview again", fieldPath, err)
	}
	return token, nil
}

func validateContractJSONValue(decoder *json.Decoder, fieldPath string, shouldMatchArguments bool) error {
	token, err := readContractJSONToken(decoder, fieldPath)
	if err != nil {
		return err
	}
	switch token {
	case json.Delim('{'):
		seen := map[string]struct{}{}
		for decoder.More() {
			member, err := readContractJSONToken(decoder, fieldPath)
			if err != nil {
				return err
			}
			name := fmt.Sprint(member)
			identity := name
			if shouldMatchArguments {
				// Match the typed decoder's argument aliases before it can merge sets.
				for _, argument := range []string{"id", "set", "create", "preview", "format", "baseVersion"} {
					if strings.EqualFold(name, argument) {
						identity = argument
						break
					}
				}
			}
			if _, exists := seen[identity]; exists {
				if shouldMatchArguments {
					return failf("%s: duplicate argument %q after case matching; supply each argument once and preview again", fieldPath, identity)
				}
				return failf("%s: duplicate JSON member %q; give each member a unique name and preview again", fieldPath, name)
			}
			seen[identity] = struct{}{}
			if err := validateContractJSONValue(decoder, fieldPath+"."+name, false); err != nil {
				return err
			}
		}
	case json.Delim('['):
		for index := 0; decoder.More(); index++ {
			if err := validateContractJSONValue(decoder, fieldPath+"["+strconv.Itoa(index)+"]", false); err != nil {
				return err
			}
		}
	default:
		return nil
	}
	_, err = readContractJSONToken(decoder, fieldPath)
	return err
}

// Keep original JSON numbers until qualification; decoding straight into any
// would erase the authored precision before the YAML source guard can inspect it.
func contractProposalNumbers(value any, at string) (any, error) {
	switch node := value.(type) {
	case map[string]any:
		for _, key := range slices.Sorted(keysOf(node)) {
			converted, err := contractProposalNumbers(node[key], at+"."+key)
			if err != nil {
				return nil, err
			}
			node[key] = converted
		}
	case []any:
		for index, item := range node {
			converted, err := contractProposalNumbers(item, at+"["+strconv.Itoa(index)+"]")
			if err != nil {
				return nil, err
			}
			node[index] = converted
		}
	case json.Number:
		decoded, err := node.Float64()
		if err != nil {
			return nil, failf("%s: cannot decode number: %v; fix this numeric input and preview again", at, err)
		}
		if !schema.NumberRoundTrips(node.String(), decoded) {
			return nil, failf("%s loses numeric precision before native export; choose a number that round-trips unchanged and preview again", at)
		}
		return decoded, nil
	}
	return value, nil
}

// ComponentSetArgs are airframe_component_set's arguments for the edit
// itself, as TokenSetArgs are airframe_token_set's.
type ComponentSetArgs struct {
	ID     string                     `json:"id"`
	Set    map[string]json.RawMessage `json:"set"`
	Create bool                       `json:"create"`
}

// PlanComponentSet is airframe_component_set's edit on the project in
// fsys, computed and not written, as a preview computes it.
func PlanComponentSet(fsys fs.FS, a ComponentSetArgs) (*Plan, error) {
	e, err := prepareComponentSet(fsys, "", a, "")
	if err != nil {
		return nil, err
	}
	return e.planned(fsys)
}

func componentSet(s *server, raw json.RawMessage) (toolResult, error) {
	if len(bytes.TrimSpace(raw)) > 0 && !isNull(raw) {
		if err := validateContractJSONMembers(raw, "arguments", true); err != nil {
			return toolResult{}, forMCP(err)
		}
	}
	var a struct {
		ComponentSetArgs
		Preview     bool   `json:"preview"`
		Format      string `json:"format"`
		BaseVersion string `json:"baseVersion"`
	}
	if err := decodeArgs(raw, &a); err != nil {
		return toolResult{}, err
	}
	if err := checkFormat(a.Preview, a.Format); err != nil {
		return toolResult{}, err
	}
	dir, err := s.absDir()
	if err != nil {
		return toolResult{}, err
	}
	e, err := prepareComponentSet(s.fsys, dir, a.ComponentSetArgs, a.BaseVersion)
	if err != nil {
		return toolResult{}, forMCP(err)
	}
	return s.commit(e.p, e.changed, a.Preview, a.Format, e.check, e.versionOf)
}

// prepareComponentSet makes the edit a in memory, refusing it when the
// component changed since baseVersion (an empty one skips the check).
func prepareComponentSet(fsys fs.FS, dir string, a ComponentSetArgs, baseVersion string) (prepared, error) {
	switch {
	case a.ID == "":
		return prepared{}, failf("id is required: the component ID, such as tab-strip")
	case len(a.Set) == 0:
		return prepared{}, failf("set is empty: pass the keys to set, such as {\"noun\": \"Tab strip\"}")
	case !componentID.MatchString(a.ID):
		return prepared{}, failf("invalid component ID %q: lowercase words joined by -, such as tab-strip", a.ID)
	case a.Create && baseVersion != "":
		return prepared{}, failf("baseVersion is for edits: a new component has no version yet, so leave it out with create: true")
	}
	keys := slices.SortedFunc(keysOf(a.Set), func(x, y string) int {
		if d := componentRank(x) - componentRank(y); d != 0 {
			return d
		}
		return strings.Compare(x, y)
	})
	values := map[string]any{}
	for _, k := range keys {
		v, err := componentValue(k, a.Set[k])
		if err != nil {
			return prepared{}, err
		}
		values[k] = v
	}
	p, _, err := loadIn(fsys, dir)
	if err != nil {
		return prepared{}, err
	}
	file := path.Join(path.Clean(p.Config.Content), "components", a.ID+".yaml")
	exists := slices.Contains(p.ComponentFiles, file)
	if err := checkBase(baseVersion, fileVersion(p, file, exists), "component "+a.ID); err != nil {
		return prepared{}, err
	}
	var doc yaml.Node
	switch {
	case a.Create && exists:
		return prepared{}, failf("component %q already exists; leave create out to edit it", a.ID)
	case a.Create:
		doc = yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}}}
		_ = setYAML(doc.Content[0], "id", a.ID) // a string always encodes
	case !exists:
		return prepared{}, failf("unknown component %q; pass create: true to add one", a.ID)
	default:
		if yaml.Unmarshal(p.Sources[file], &doc) != nil || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
			return prepared{}, voiced("the component file does not parse; run lint for details",
				"the component file does not parse; airframe_lint reports why: fix it, then retry")
		}
	}
	m := doc.Content[0]
	// A contract is replaced as a whole by an app's first local declaration.
	// Seed its effective inherited record before patching one field, so the
	// unedited properties, states and events keep their generated APIs.
	if pair(m, "contract") < 0 && slices.ContainsFunc(keys, func(key string) bool { return strings.HasPrefix(key, "contract.") }) {
		if existing := p.Components[a.ID]; existing != nil && existing.Contract != nil {
			if err := setYAML(m, "contract", existing.Contract); err != nil {
				return prepared{}, failf("the inherited contract cannot be copied; check the component and retry")
			}
			m.Content[pair(m, "contract")+1].Style = 0
		}
	}
	for _, k := range keys {
		target, key := m, k
		parent, sub, nested := strings.Cut(k, ".")
		if nested {
			target, key = nil, sub
			if i := pair(m, parent); i >= 0 && m.Content[i+1].Kind == yaml.MappingNode {
				target = m.Content[i+1]
			} else if values[k] != nil {
				if err := setYAML(m, parent, map[string]string{}); err != nil {
					return prepared{}, err
				}
				target = m.Content[pair(m, parent)+1]
				target.Style = 0
			}
			if target == nil {
				continue // removing from a map that is not there
			}
		}
		if err := setYAML(target, key, values[k]); err != nil {
			return prepared{}, failf("the edited component file cannot be written in canonical form; check the values you set")
		}
	}
	if i := pair(m, "tokens"); a.Create && i >= 0 && m.Content[i+1].Kind == yaml.SequenceNode {
		// A new file lists its tokens on one line, as the fixtures and the
		// skills write them.
		m.Content[i+1].Style = yaml.FlowStyle
	}
	for _, parent := range []string{"implementations", "contract"} {
		if i := pair(m, parent); i >= 0 && m.Content[i+1].Kind == yaml.MappingNode && len(m.Content[i+1].Content) == 0 {
			m.Content = slices.Delete(m.Content, i, i+2)
		}
	}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return prepared{}, failf("the edited component file cannot be written in canonical form; check the values you set")
	}
	_ = enc.Close()
	data, err := format.YAML(buf.Bytes())
	if err != nil {
		return prepared{}, failf("the edited component file cannot be written in canonical form; check the values you set")
	}
	id := a.ID
	return prepared{p, map[string][]byte{file: data}, nil, func(np *project.Project) string {
		if c := np.Components[id]; c != nil {
			return componentVersion(np, c)
		}
		return ""
	}}, nil
}

// fileVersion is the version of the component file, "" when there is none.
func fileVersion(p *project.Project, file string, exists bool) string {
	if !exists {
		return ""
	}
	return componentVersion(p, &component.Component{File: file})
}
