// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

// Package extract reads a design comp, an HTML board, and lists the visual
// patterns it repeats: each class used on two or more elements whose style
// rules set how it looks, with the properties those rules set and the
// token each one reads. It recognises the kinds of pattern a design system
// models as components (chips, pills, buttons, nav items, toolbars and the
// like) by the class name, so lint can say which have no component yet.
//
// A board is read as written, not rendered: properties come from rules in
// its <style> blocks whose selector ends in the class itself, and a value
// is matched to a token only through var(--name). Image comps cannot be
// read this way and are left to people.
package extract

import (
	"bytes"
	"errors"
	"fmt"
	"html"
	"io/fs"
	"maps"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/css"
)

// MinUses is how many elements must carry a class for it to be a pattern.
const MinUses = 2

// Pattern is one repeated class. Kind is the component kind its name says
// ("" when it names none). Line is the line of its first use.
type Pattern struct {
	Class string `json:"class"`
	Kind  string `json:"kind"`
	Uses  int    `json:"uses"`
	Line  int    `json:"line"`
	Props []Prop `json:"props"`
}

// Prop is one property a pattern's rules set, as written last. Tokens
// are the Airframe tokens the value reads through var(), by token name
// (a css prefix taken off); Unknown lists custom properties it reads that
// are not tokens, as the CSS names them (without "--").
type Prop struct {
	Name    string   `json:"name"`
	Value   string   `json:"value"`
	Tokens  []string `json:"tokens,omitempty"`
	Unknown []string `json:"unknown,omitempty"`
}

// Hardcoded reports whether the value reads no custom property at all.
func (p Prop) Hardcoded() bool { return len(p.Tokens) == 0 && len(p.Unknown) == 0 }

// visual are the properties that make a pattern look like itself.
var visual = map[string]bool{
	"background": true, "background-color": true, "color": true,
	"border": true, "border-color": true, "border-width": true, "border-style": true, "border-radius": true,
	"border-top": true, "border-bottom": true, "border-left": true, "border-right": true,
	"padding": true, "padding-block": true, "padding-inline": true,
	"padding-top": true, "padding-bottom": true, "padding-left": true, "padding-right": true,
	"height": true, "min-height": true, "width": true, "min-width": true, "gap": true,
	"font": true, "font-family": true, "font-size": true, "font-weight": true, "line-height": true,
	"letter-spacing": true, "text-transform": true, "text-decoration": true, "box-shadow": true, "outline": true,
}

// Kinds maps each word a class name may contain to the component kind it
// names. Words are the class's parts split on "-" and "_".
var Kinds = map[string]string{
	"chip": "chip", "pill": "pill", "badge": "badge", "tag": "tag",
	"button": "button", "btn": "button",
	"nav": "nav", "navbar": "nav", "sidebar": "nav",
	"tab": "tab", "tabs": "tab",
	"toolbar": "toolbar", "topbar": "toolbar", "appbar": "toolbar",
	"menu": "menu", "card": "card", "avatar": "avatar",
	"input": "input", "field": "input", "search": "input",
	"toggle": "toggle", "switch": "toggle", "checkbox": "checkbox",
}

// KindOf is the component kind class names, or "". The last word that
// names a kind wins: nav-button is a button.
func KindOf(class string) string {
	kind := ""
	for _, w := range strings.FieldsFunc(strings.ToLower(class), func(r rune) bool { return r == '-' || r == '_' }) {
		if k, ok := Kinds[w]; ok {
			kind = k
		}
	}
	return kind
}

// KindsIn is every component kind the words of names name, such as a
// component's ID and noun: "tab-bar" and "Filter chip" name tab and chip.
func KindsIn(names []string) map[string]bool {
	out := map[string]bool{}
	for _, n := range names {
		for _, w := range strings.FieldsFunc(strings.ToLower(n), func(r rune) bool {
			return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
		}) {
			if k, ok := Kinds[w]; ok {
				out[k] = true
			}
		}
	}
	return out
}

// TokenOf is the token a custom property name (without "--") stands for,
// and whether it stands for one.
type TokenOf func(property string) (token string, ok bool)

// Board lists the patterns in the HTML board src, sorted by class.
// tokenOf resolves the custom properties it reads to the project's tokens. Problems are things in the board extract could not
// read, such as malformed CSS; they never stop it.
func Board(src []byte, tokenOf TokenOf) (patterns []Pattern, problems []string) {
	return BoardWithSheets(src, tokenOf, nil)
}

// SheetLoader reads the stylesheet a board's <link rel="stylesheet"> names.
type SheetLoader func(href string) ([]byte, error)

// BoardWithSheets is Board, also reading each linked stylesheet through
// load, in document order with the <style> blocks, as a browser cascades
// them. A sheet load cannot read, or every sheet when load is nil, is a
// problem: the patterns are then incomplete, and extract says so rather
// than look whole.
func BoardWithSheets(src []byte, tokenOf TokenOf, load SheetLoader) (patterns []Pattern, problems []string) {
	doc := scan(src)
	props := map[string]map[string]css.Prop{} // class -> property -> last value
	for _, st := range doc.styles {
		text, where := st.text, func(l int) string { return fmt.Sprintf("line %d", st.line+l-1) }
		if st.href != "" {
			if load == nil {
				problems = append(problems, fmt.Sprintf("line %d: the stylesheet %s is not read", st.line, st.href))
				continue
			}
			data, err := load(st.href)
			if err != nil {
				problems = append(problems, fmt.Sprintf("line %d: the stylesheet %s is not read: %v", st.line, st.href, err))
				continue
			}
			text, where = string(data), func(l int) string { return fmt.Sprintf("%s line %d", st.href, l) }
		}
		sheet, ds := css.Parse("board", []byte(text))
		for _, d := range ds {
			switch d.Rule {
			case css.RuleSyntax:
				problems = append(problems, fmt.Sprintf("%s: %s", where(d.Line), d.Message))
			case css.RuleUnsupportedAtRule:
				if holdsNoRules(d.Message) {
					continue
				}
				// Rules inside it (an @layer, say) are skipped, so the
				// patterns may be incomplete: say so rather than look whole.
				problems = append(problems, fmt.Sprintf("%s: %s, so the rules inside it are not read", where(d.Line), d.Message))
			}
		}
		for _, r := range sheet.Rules {
			if len(r.Media) > 0 {
				continue // the board's base look, not its breakpoints
			}
			for _, sel := range r.Selectors {
				cls, ok := subject(sel)
				if !ok {
					continue
				}
				for _, pr := range r.Props {
					if !visual[pr.Name] {
						continue
					}
					if props[cls] == nil {
						props[cls] = map[string]css.Prop{}
					}
					props[cls][pr.Name] = pr
				}
			}
		}
	}
	for _, cls := range slices.Sorted(maps.Keys(doc.uses)) {
		u := doc.uses[cls]
		if u.count < MinUses || len(props[cls]) == 0 {
			continue
		}
		pt := Pattern{Class: cls, Kind: KindOf(cls), Uses: u.count, Line: u.line}
		for _, name := range slices.Sorted(maps.Keys(props[cls])) {
			pt.Props = append(pt.Props, measure(name, props[cls][name].Value, tokenOf))
		}
		patterns = append(patterns, pt)
	}
	return patterns, problems
}

// varRef is a var() reference; CSS function names ignore case, custom
// property names do not.
var varRef = regexp.MustCompile(`(?i)var\(\s*--([A-Za-z0-9_-]+)`)

// unquoted is value with its quoted strings blanked: "var(--x)" in a
// font-family is a name, not a reference.
func unquoted(value string) string {
	out := []byte(value)
	var quote byte
	for i := 0; i < len(out); i++ {
		c := out[i]
		switch {
		case quote == 0 && (c == '"' || c == '\''):
			quote = c
		case quote != 0 && c == '\\' && i+1 < len(out):
			out[i], out[i+1] = ' ', ' '
			i++
		case quote != 0 && c == quote:
			quote = 0
		case quote != 0:
			out[i] = ' '
		}
	}
	return string(out)
}

func measure(name, value string, tokenOf TokenOf) Prop {
	p := Prop{Name: name, Value: value}
	for _, m := range varRef.FindAllStringSubmatch(unquoted(value), -1) {
		if token, ok := tokenOf(m[1]); ok {
			p.Tokens = append(p.Tokens, token)
		} else {
			p.Unknown = append(p.Unknown, m[1])
		}
	}
	return p
}

// subjectClass is a selector whose last compound is a class, optionally
// after a type: ".chip", "button.chip", ".row > .chip".
var subjectClass = regexp.MustCompile(`(?:^|[\s>+~])[a-zA-Z0-9]*\.(-?[_a-zA-Z][_a-zA-Z0-9-]*)$`)

// subject is the class a selector styles, when its last compound is one
// class (and perhaps a type) with no pseudo-class or attribute.
func subject(sel string) (string, bool) {
	m := subjectClass.FindStringSubmatch(strings.TrimSpace(sel))
	if m == nil {
		return "", false
	}
	return m[1], true
}

type use struct{ count, line int }

// style is a <style> block's text, or a linked stylesheet's href.
type style struct {
	text, href string
	line       int
}

type document struct {
	uses   map[string]use
	styles []style
}

// scan reads the board's <style> blocks and every element's classes. It
// is a tolerant scanner, not an HTML parser: comments, attribute values and
// the text of <script>, <textarea> and <title> are skipped correctly, which
// is all a board needs.
func scan(src []byte) document {
	doc := document{uses: map[string]use{}}
	lower := asciiLower(src)
	line := func(i int) int { return 1 + bytes.Count(src[:i], []byte("\n")) }
	for i := 0; i < len(src); {
		lt := bytes.IndexByte(src[i:], '<')
		if lt < 0 {
			break
		}
		i += lt
		if bytes.HasPrefix(src[i:], []byte("<!--")) {
			end := bytes.Index(src[i+4:], []byte("-->"))
			if end < 0 {
				break
			}
			i += 4 + end + 3
			continue
		}
		name, attrs, end := tag(src, i)
		if end < 0 {
			break
		}
		at := i
		i = end
		switch name {
		case "", "/":
			continue
		case "link":
			// A sheet for some media only is a breakpoint, not the base look;
			// a disabled or alternate sheet does not apply until chosen.
			_, disabled := attrs["disabled"]
			rel := attrs["rel"]
			if hasToken(rel, "stylesheet") && !hasToken(rel, "alternate") && !disabled &&
				strings.TrimSpace(attrs["href"]) != "" && baseMedia(attrs["media"]) {
				doc.styles = append(doc.styles, style{href: strings.TrimSpace(html.UnescapeString(attrs["href"])), line: line(at)})
			}
		case "style", "script", "textarea", "title":
			c := endTag(lower[i:], name)
			if name == "style" {
				doc.styles = append(doc.styles, style{text: string(src[i : i+c]), line: line(i)})
			}
			i += c
		}
		seen := map[string]bool{}
		for _, cls := range classList(attrs["class"]) {
			if seen[cls] {
				continue // one element is one use, however often it names the class
			}
			seen[cls] = true
			u := doc.uses[cls]
			if u.count == 0 {
				u.line = line(at)
			}
			u.count++
			doc.uses[cls] = u
		}
	}
	return doc
}

// classList splits a class attribute value the way a browser does: character
// references decoded first, then split on ASCII whitespace only (so a
// decoded no-break space stays part of a class name).
func classList(v string) []string {
	return strings.FieldsFunc(html.UnescapeString(v), func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\n' || r == '\f' || r == '\r'
	})
}

// descriptorAtRules hold descriptors or frames, never a class rule, so
// skipping one loses no pattern.
var descriptorAtRules = []string{"@font-face", "@keyframes", "@property", "@counter-style", "@page", "@font-feature-values", "@font-palette-values", "@view-transition"}

// holdsNoRules reports whether an unsupported at-rule diagnostic names one
// of descriptorAtRules, vendor prefix aside.
func holdsNoRules(msg string) bool {
	f := strings.Fields(msg) // "the at-rule @name is not supported"
	if len(f) < 3 {
		return false
	}
	name := strings.ToLower(f[2])
	if strings.HasPrefix(name, "@-") {
		if i := strings.Index(name[2:], "-"); i >= 0 {
			name = "@" + name[2+i+1:]
		}
	}
	return slices.Contains(descriptorAtRules, name)
}

// hasToken reports whether the space-separated list v holds tok, ignoring
// ASCII case, as rel does.
func hasToken(v, tok string) bool {
	return slices.ContainsFunc(classList(v), func(t string) bool { return strings.EqualFold(t, tok) })
}

// baseMedia reports whether a link's media attribute applies to every
// screen with no condition: absent or empty, or a list holding all or
// screen (only screen too).
func baseMedia(m string) bool {
	if strings.TrimSpace(m) == "" {
		return true
	}
	for _, q := range strings.Split(strings.ToLower(m), ",") {
		f := strings.Fields(q)
		if len(f) > 0 && f[0] == "only" {
			f = f[1:]
		}
		if len(f) == 1 && (f[0] == "all" || f[0] == "screen") {
			return true
		}
	}
	return false
}

// LocalSheets loads a board's linked stylesheets from fsys: a relative href
// from the board's folder, and a root-relative one (/x.css) from the
// board's folder too, as for a board exported, or a site built, with its
// assets beside it. A remote or data: href is not read.
func LocalSheets(fsys fs.FS, board string) SheetLoader {
	return func(href string) ([]byte, error) {
		name, err := SheetPath(board, href)
		if err != nil {
			return nil, err
		}
		// As lint's other reads, a symlink is never followed, on the
		// sheet or any folder above it, so no link leads out of the
		// project. fs.Lstat is fs.Stat on an FS that cannot read links.
		parts := strings.Split(name, "/")
		for i := 1; i <= len(parts); i++ {
			at := strings.Join(parts[:i], "/")
			if info, err := fs.Lstat(fsys, at); err == nil && info.Mode()&fs.ModeSymlink != 0 {
				return nil, fmt.Errorf("%s is a symlink; not followed", at)
			}
		}
		return fs.ReadFile(fsys, name)
	}
}

// SheetPath is the path from the project root of the stylesheet a board's
// href names, as LocalSheets reads it: a relative href from the board's
// folder, a root-relative one from the board's folder too, any query or
// fragment dropped. A remote or data: href, one that is not a valid URL
// path, and one that leads outside the project are errors.
func SheetPath(board, href string) (string, error) {
	lower := strings.ToLower(href)
	if strings.Contains(lower, "://") || strings.HasPrefix(lower, "//") || strings.HasPrefix(lower, "data:") {
		return "", errors.New("only a file in the project is read")
	}
	if i := strings.IndexAny(href, "?#"); i >= 0 {
		href = href[:i]
	}
	href, err := url.PathUnescape(href)
	if err != nil {
		return "", fmt.Errorf("its path is not a valid URL path: %w", err)
	}
	name := path.Join(path.Dir(board), strings.TrimPrefix(href, "/"))
	if !fs.ValidPath(name) {
		return "", errors.New("it is outside the project")
	}
	return name, nil
}

// LinkedSheets are the hrefs of the stylesheets the board src links and
// BoardWithSheets would load, in document order: what a host must read
// beside the board for extract to see the whole of it.
func LinkedSheets(src []byte) []string {
	var hrefs []string
	for _, st := range scan(src).styles {
		if st.href != "" {
			hrefs = append(hrefs, st.href)
		}
	}
	return hrefs
}

// endTag is the offset in lower of the end tag </name, followed by
// whitespace, '/', '>' or the end of input (so </scripture> does not end a
// <script>), or len(lower) when there is none.
func endTag(lower []byte, name string) int {
	closer := []byte("</" + name)
	for at := 0; ; {
		c := bytes.Index(lower[at:], closer)
		if c < 0 {
			return len(lower)
		}
		end := at + c + len(closer)
		if end == len(lower) || strings.IndexByte(" \t\n\r\f/>", lower[end]) >= 0 {
			return at + c
		}
		at = end
	}
}

// asciiLower lowercases ASCII letters only, so every byte stays where it
// was: bytes.ToLower can change the length of a non-ASCII letter (İ), and
// the scanner indexes src with offsets found in the lowered copy.
func asciiLower(src []byte) []byte {
	out := make([]byte, len(src))
	for i, b := range src {
		if 'A' <= b && b <= 'Z' {
			b += 'a' - 'A'
		}
		out[i] = b
	}
	return out
}

// tag reads the tag starting at src[i] ('<'): its lowercased name ("/" for
// an end tag, "" for <!doctype> and the like), its attributes, and the
// index just past its '>' (-1 when it never closes).
func tag(src []byte, i int) (string, map[string]string, int) {
	j := i + 1
	if j < len(src) && (src[j] == '/' || src[j] == '!' || src[j] == '?') {
		end := bytes.IndexByte(src[j:], '>')
		if end < 0 {
			return "", nil, -1
		}
		if src[j] == '/' {
			return "/", nil, j + end + 1
		}
		return "", nil, j + end + 1
	}
	start := j
	for j < len(src) && isNameByte(src[j]) {
		j++
	}
	if j == start {
		return "", nil, start // a '<' in text, such as "a < b"
	}
	name := strings.ToLower(string(src[start:j]))
	attrs := map[string]string{}
	for j < len(src) {
		for j < len(src) && (isSpace(src[j]) || src[j] == '/') {
			j++
		}
		if j >= len(src) {
			return "", nil, -1
		}
		if src[j] == '>' {
			return name, attrs, j + 1
		}
		ks := j
		for j < len(src) && !isSpace(src[j]) && src[j] != '=' && src[j] != '>' && src[j] != '/' {
			j++
		}
		key := strings.ToLower(string(src[ks:j]))
		for j < len(src) && isSpace(src[j]) {
			j++
		}
		if j >= len(src) || src[j] != '=' {
			attrs[key] = ""
			continue
		}
		j++
		for j < len(src) && isSpace(src[j]) {
			j++
		}
		if j >= len(src) {
			return "", nil, -1
		}
		if q := src[j]; q == '"' || q == '\'' {
			end := bytes.IndexByte(src[j+1:], q)
			if end < 0 {
				return "", nil, -1
			}
			attrs[key] = string(src[j+1 : j+1+end])
			j += end + 2
			continue
		}
		vs := j
		for j < len(src) && !isSpace(src[j]) && src[j] != '>' {
			j++
		}
		attrs[key] = string(src[vs:j])
	}
	return "", nil, -1
}

func isNameByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-'
}

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f' }
