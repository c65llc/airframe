// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package lint

import (
	"fmt"
	"maps"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/invariants"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/tokens"
)

// checksNoun is the Tally noun of the invariant rules: one check is one
// invariant evaluated in one context (for one token, where it lists many).
const checksNoun = "checks"

// The invariant kinds, as invariants.yaml spells them.
const (
	kindContrast    = "contrast"
	kindHueReserved = "hue-reserved"
	kindSameHue     = "same-hue-across-appearances"
	kindMinDim      = "min-dimension"
	kindMaxChroma   = "max-chroma"
)

// accentGroup is the forEach shorthand for every loaded `group: accent` axis.
const accentGroup = "accentGroup"

// appearanceAxis is the axis accent-flip compares across.
const appearanceAxis = "appearance"

// flipLimit is the most, in degrees, a token's hue may move between two
// appearances under same-hue-across-appearances.
const flipLimit = 1.0

// pxPerRem converts rem dimensions to px for min-dimension.
const pxPerRem = 16.0

// resolveKey memoises one Resolve for only the axes that can affect a token.
type resolveKey struct{ name, ctx string }
type resolutionAxis struct{ name, base string }

// resolutionContext projects away unrelated axes but retains every dependency
// through alias/derivation chains. Omitted choices equal their configured bases.
func (c *Context) resolutionContext(p *project.Project, name string, ctx config.Context) string {
	axes, cached := c.resolutionAxes[name]
	if !cached {
		for _, axisName := range slices.Sorted(maps.Keys(c.varies(p, name))) {
			axis := resolutionAxis{name: axisName}
			for _, configured := range p.Config.Axes {
				if configured.Name == axisName {
					axis.base = configured.Base
					break
				}
			}
			axes = append(axes, axis)
		}
		if c.resolutionAxes == nil {
			c.resolutionAxes = map[string][]resolutionAxis{}
		}
		c.resolutionAxes[name] = axes
	}
	if len(axes) == 0 {
		return ""
	}
	var key strings.Builder
	key.Grow(32 * len(axes))
	for _, axis := range axes {
		value, given := ctx[axis.name]
		if !given {
			value = axis.base
			if value == "" {
				continue
			}
		}
		if key.Len() > 0 {
			key.WriteByte('+')
		}
		key.WriteString(axis.name)
		key.WriteByte(':')
		key.WriteString(value)
	}
	return key.String()
}

// resolve is p.Tokens.Resolve memoised in c for the run; nil when the token
// does not resolve (Tokens.Check reports why).
func (c *Context) resolve(p *project.Project, name string, ctx config.Context) *tokens.Value {
	k := resolveKey{name, c.resolutionContext(p, name, ctx)}
	if v, ok := c.resolved[k]; ok {
		return v
	}
	if c.resolved == nil {
		c.resolved = map[resolveKey]*tokens.Value{}
	}
	v, err := p.Tokens.Resolve(name, ctx)
	if err != nil {
		v = nil
	}
	c.resolved[k] = v
	return v
}

// varies is the set of axes the named token's value can depend on: every
// axis a mode key mentions on it or on any token it aliases in any mode.
// It is memoised in c.
func (c *Context) varies(p *project.Project, name string) map[string]bool {
	if out, ok := c.axesOf[name]; ok {
		return out
	}
	out := map[string]bool{}
	seen := map[string]bool{name: true}
	queue := []string{name}
	for i := 0; i < len(queue); i++ {
		t := p.Tokens.Tokens[queue[i]]
		if t == nil {
			continue
		}
		for _, kv := range valuesOf(t) {
			for _, pr := range pairs(kv.key) {
				axis, _, _ := strings.Cut(pr, ":")
				out[axis] = true
			}
			for _, r := range kv.v.Refs() {
				if a := r.Target(); !seen[a] {
					seen[a] = true
					queue = append(queue, a)
				}
			}
		}
	}
	if c.axesOf == nil {
		c.axesOf = map[string]map[string]bool{}
	}
	c.axesOf[name] = out
	return out
}

// fullKey renders a context as a canonical mode key over all its axes.
func fullKey(ctx config.Context) string {
	ps := make([]string, 0, len(ctx))
	for _, axis := range slices.Sorted(maps.Keys(ctx)) {
		ps = append(ps, axis+":"+ctx[axis])
	}
	return strings.Join(ps, "+")
}

// shownKey is the part of ctx a finding names: the iterated axes the
// tokens involved actually vary on, as a canonical mode key.
func shownKey(ctx config.Context, iterated []string, vary ...map[string]bool) config.ModeKey {
	shown := config.Context{}
	for _, axis := range iterated {
		for _, v := range vary {
			if v[axis] {
				shown[axis] = ctx[axis]
			}
		}
	}
	return config.ModeKey(fullKey(shown))
}

// at is " at <key>", or "" for the empty key.
func at(k config.ModeKey) string {
	if k == "" {
		return ""
	}
	return " at " + string(k)
}

func num(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

func deg(d float64) string { return fmt.Sprintf("%.1f°", d) }

// checks tallies an invariant rule's evaluations and the files they read.
type checks struct {
	files map[string]bool
	n     int
}

func (k *checks) add(files ...string) {
	if k.files == nil {
		k.files = map[string]bool{}
	}
	for _, f := range files {
		k.files[f] = true
	}
	k.n++
}

func (k *checks) tally() diag.Tally {
	return diag.Tally{Files: len(k.files), Items: k.n, Noun: checksNoun}
}

// ofKind lists p's invariants of kind, in file order.
func ofKind(p *project.Project, kind string) []invariants.Invariant {
	var out []invariants.Invariant
	for _, inv := range p.Invariants {
		if inv.Kind == kind {
			out = append(out, inv)
		}
	}
	return out
}

func notApplicable(kind string) diag.Tally {
	return diag.Tally{Noun: checksNoun, NotApplicable: "no " + kind + " invariants declared"}
}

// badInvariant is a schema-invalid finding at inv's entry in
// invariants.yaml: an invariant the rules cannot compute.
func badInvariant(p *project.Project, inv invariants.Invariant, format string, a ...any) diag.Diagnostic {
	return diag.Diagnostic{
		Rule: "schema-invalid", Severity: diag.Error, File: inv.File, Path: inv.ID, Line: inv.Line,
		Message: fmt.Sprintf("invariant %q", inv.ID) + fmt.Sprintf(format, a...),
	}
}

// emptySelector is a schema-invalid finding at inv's entry for a selector
// (min-dimension match, hue-reserved only, max-chroma match and only) that picks no token: a typo'd
// absolute, never a not-applicable one.
func emptySelector(p *project.Project, inv invariants.Invariant, msg string) diag.Diagnostic {
	return diag.Diagnostic{
		Rule: "schema-invalid", Severity: diag.Error, File: inv.File, Path: inv.ID, Line: inv.Line, Message: msg,
	}
}

// finding is invariant inv's finding on token t, the other tokens it
// compares t with in also. Invariant findings are not token-exemptible: an
// invariant is the design system's own absolute. The finding is filed at t,
// unless the app cannot edit what that would point at: when inv is an
// extended base's, or t is a base token, it is filed at inv's entry in its
// invariants.yaml instead (a virtual path for a base invariant, which is
// how Run knows to keep it an error), and names the app's part in the
// failure where it has one.
func finding(p *project.Project, rule string, inv invariants.Invariant, t *tokens.Token, msg string, also ...*tokens.Token) diag.Diagnostic {
	if !p.IsBase(inv.File) && !p.IsBase(t.File) {
		return diag.Diagnostic{Rule: rule, Severity: diag.Error, File: t.File, Path: jsonPath(t), Line: t.Line, Message: msg}
	}
	if part := appPart(p, append([]*tokens.Token{t}, also...)); part != "" {
		msg += "; " + part
	}
	return diag.Diagnostic{Rule: rule, Severity: diag.Error, File: inv.File, Path: inv.ID, Line: inv.Line, Message: msg}
}

// appPart names where the app enters a finding on ts: each app token at
// its declaration, and each base token an app override changed at the app
// values that override it. It is "" when every token is the base's alone.
func appPart(p *project.Project, ts []*tokens.Token) string {
	var parts []string
	seen := map[string]bool{}
	for _, t := range ts {
		if seen[t.Name] {
			continue
		}
		seen[t.Name] = true
		if !p.IsBase(t.File) {
			parts = append(parts, fmt.Sprintf("%s is declared at %s:%d", t.Name, t.File, t.Line))
			continue
		}
		if !t.Overridden {
			continue
		}
		var at []string
		_, vs := t.Values()
		for _, v := range vs {
			if f := p.Tokens.FileOf(v); f != "" && !p.IsBase(f) {
				at = append(at, fmt.Sprintf("%s:%d", f, v.Line))
			}
		}
		if len(at) == 0 {
			parts = append(parts, t.Name+" is overridden by the app")
			continue
		}
		parts = append(parts, fmt.Sprintf("%s is overridden at %s", t.Name, strings.Join(at, ", ")))
	}
	if len(parts) == 0 {
		return ""
	}
	return "app side: " + strings.Join(parts, "; ")
}

// expandForEach replaces accentGroup with every loaded accent axis and
// drops repeats; err names an axis that is unknown or not loaded, or says
// accentGroup expands to nothing (it would iterate no accent at all).
func expandForEach(cfg *config.Config, names []string) ([]string, error) {
	var out []string
	for _, n := range names {
		if n == accentGroup {
			accents := accentAxes(cfg, false)
			if len(accents) == 0 {
				return nil, fmt.Errorf("%s names no loaded accent axis", accentGroup)
			}
			for _, a := range accents {
				if !slices.Contains(out, a.Name) {
					out = append(out, a.Name)
				}
			}
			continue
		}
		if !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out, cfg.CheckAxes(out)
}

// loadedAxes names every axis whose values are loaded, in config order.
func loadedAxes(cfg *config.Config) []string {
	var out []string
	for _, a := range cfg.Axes {
		if !a.Deferred() {
			out = append(out, a.Name)
		}
	}
	return out
}

// colorToken returns the named colour token, or a reason it cannot be used
// as role (fg, bg, tokens).
func colorToken(p *project.Project, role, name string) (*tokens.Token, string) {
	t := p.Tokens.Tokens[name]
	switch {
	case t == nil:
		return nil, fmt.Sprintf(": %s names unknown token %q", role, name)
	case t.Type != "color":
		return nil, fmt.Sprintf(": %s %q is a %s token, not a color", role, name, t.Type)
	}
	return t, ""
}

// badGlobs is the first malformed pattern among globs, or "".
func badGlobs(globs ...string) string {
	for _, g := range globs {
		if _, err := path.Match(g, ""); err != nil {
			return g
		}
	}
	return ""
}

func matchesAny(name string, globs []string) bool {
	for _, g := range globs {
		if ok, _ := path.Match(g, name); ok {
			return true
		}
	}
	return false
}

func asColor(v *tokens.Value) (color.OKLCH, bool) {
	if v == nil {
		return color.OKLCH{}, false
	}
	c, ok := v.Lit.(color.OKLCH)
	return c, ok
}

// valuePair dedupes findings that the same resolved values produce in many
// contexts.
type valuePair struct {
	name string
	a, b *tokens.Value
}

// contrastCheck is one contrast invariant evaluated in one context: fg
// over its background, each token resolved to a colour there. vals holds
// fg's value, then each background layer's, bottom first. bg is the
// background composited (color.Stack). When the bottom layer is
// translucent, open is its alpha and ratio is 0: there is no opaque
// background to measure on.
type contrastCheck struct {
	ctx   config.Context
	vals  []*tokens.Value
	bg    color.RGB
	ratio float64
	open  float64
}

// translucent reports whether the check's bottom layer is translucent.
func (e contrastCheck) translucent() bool { return e.open > 0 }

// key identifies the check's resolved values, to dedupe findings the same
// values produce in many contexts.
func (e contrastCheck) key() string {
	var b strings.Builder
	for _, v := range e.vals {
		fmt.Fprintf(&b, "%p;", v)
	}
	return b.String()
}

// contrastChecks evaluates the contrast invariant inv in every context over
// its forEach axes where its tokens all resolve to colours, in Contexts
// order. bad is the schema-invalid finding for an invariant that cannot be
// evaluated, which then has no checks; fg is its foreground, bg its
// background layers bottom first (one, unless bg is a stack), and axes its
// expanded forEach. Each layer is composited over the one below in
// gamma-encoded sRGB, as browsers do, and fg over the result. Lint and the
// contrast matrix share it, so both read the same ratios.
func contrastChecks(p *project.Project, c *Context, inv invariants.Invariant) (fg *tokens.Token, bg []*tokens.Token, axes []string, out []contrastCheck, bad *diag.Diagnostic) {
	if inv.FG == "" || len(inv.BG) == 0 || inv.Min <= 0 {
		d := badInvariant(p, inv, " (%s) needs fg, bg and a min above 0", inv.Kind)
		return nil, nil, nil, nil, &d
	}
	fg, why := colorToken(p, "fg", inv.FG)
	for _, name := range inv.BG {
		if why != "" {
			break
		}
		var t *tokens.Token
		if t, why = colorToken(p, "bg", name); why == "" {
			bg = append(bg, t)
		}
	}
	if why != "" {
		d := badInvariant(p, inv, "%s", why)
		return nil, nil, nil, nil, &d
	}
	axes, err := expandForEach(p.Config, inv.ForEach)
	if err != nil {
		d := badInvariant(p, inv, ": forEach: %v", err)
		return nil, nil, nil, nil, &d
	}
	all := append([]*tokens.Token{fg}, bg...)
	for _, ctx := range p.Config.Contexts(axes) {
		e := contrastCheck{ctx: ctx, vals: make([]*tokens.Value, len(all))}
		lits := make([]color.OKLCH, len(all))
		ok := true
		for i, t := range all {
			e.vals[i] = c.resolve(p, t.Name, ctx)
			if lits[i], ok = asColor(e.vals[i]); !ok {
				break
			}
		}
		if !ok {
			continue
		}
		if bottom := lits[1]; !bottom.Opaque() {
			e.open = math.Max(bottom.Alpha, 1e-9) // fully transparent is still open
		} else {
			e.bg = color.Stack(lits[1:]...)
			e.ratio = color.ContrastOn(lits[0], e.bg)
		}
		out = append(out, e)
	}
	return fg, bg, axes, out, nil
}

// onText names a contrast invariant's background as its finding does:
// the layer fg sits on first, then each layer under it ("fill-selected
// over bg-sidebar"), so a single token is just its name.
func onText(bg []*tokens.Token) string {
	names := make([]string, len(bg))
	for i, t := range bg {
		names[len(bg)-1-i] = t.Name
	}
	return strings.Join(names, " over ")
}

// translucentText says why a check whose bottom layer is translucent has
// no ratio, for the finding and the matrix's problem.
func translucentText(bg []*tokens.Token, alpha float64) string {
	a := num(math.Round(alpha*1000) / 1000)
	if len(bg) == 1 {
		return fmt.Sprintf("%s is translucent (alpha %s) with nothing under it", bg[0].Name, a)
	}
	return fmt.Sprintf("the bottom layer %s is translucent (alpha %s)", bg[0].Name, a)
}

// ruleContrastBelow checks each contrast invariant in every context over
// its forEach axes: fg over its background, composited when that is a
// stack, must reach min. A background whose bottom layer is translucent in
// some context has nothing opaque to measure on there, which is a finding
// too.
func ruleContrastBelow(p *project.Project, c *Context) ([]diag.Diagnostic, diag.Tally) {
	const id = "contrast-below"
	invs := ofKind(p, kindContrast)
	if len(invs) == 0 {
		return nil, notApplicable(kindContrast)
	}
	var out []diag.Diagnostic
	var k checks
	for _, inv := range invs {
		fg, bg, axes, evaluated, bad := contrastChecks(p, c, inv)
		if bad != nil {
			out = append(out, *bad)
			continue
		}
		vary := []map[string]bool{c.varies(p, fg.Name)}
		files := []string{inv.File, fg.File}
		for _, t := range bg {
			vary = append(vary, c.varies(p, t.Name))
			files = append(files, t.File)
		}
		on := onText(bg)
		seen := map[string]bool{}
		for _, e := range evaluated {
			k.add(files...)
			if (!e.translucent() && e.ratio >= inv.Min) || seen[e.key()] {
				continue
			}
			seen[e.key()] = true
			where := at(shownKey(e.ctx, axes, vary...))
			var msg string
			switch {
			case e.translucent() && len(bg) == 1:
				msg = fmt.Sprintf("%s: %s on %s: %s%s, so there is no opaque background to measure on; list the surface under it first, as in bg: [<surface>, %s] (min %s)",
					inv.ID, fg.Name, on, translucentText(bg, e.open), where, bg[0].Name, num(inv.Min))
			case e.translucent():
				msg = fmt.Sprintf("%s: %s on %s: %s%s, so the stack has no opaque background to measure on; the first bg layer must be opaque (min %s)",
					inv.ID, fg.Name, on, translucentText(bg, e.open), where, num(inv.Min))
			case len(bg) > 1:
				msg = fmt.Sprintf("%s: %s on %s is %s%s, composited to %s (min %s)",
					inv.ID, fg.Name, on, RatioText(e.ratio), where, e.bg.Hex(), num(inv.Min))
			default:
				msg = fmt.Sprintf("%s: %s on %s is %s%s (min %s)",
					inv.ID, fg.Name, on, RatioText(e.ratio), where, num(inv.Min))
			}
			out = append(out, finding(p, id, inv, fg, msg, bg...))
		}
	}
	return out, k.tally()
}

// RatioText writes a contrast ratio as contrast-below's finding does: two
// decimal places, then ":1".
func RatioText(ratio float64) string { return fmt.Sprintf("%.2f:1", ratio) }

// ContrastCell is one cell of the contrast matrix: a declared contrast
// invariant, fg over bg, in one context over its forEach axes, with the
// ratio contrast-below measures there, and that ratio as its finding
// writes it (RatioText). Context is the canonical mode key of the iterated
// axes, "" for an invariant with no forEach. BG is the layer fg sits on:
// the only one, or the top of a stack. For a stack, Stack lists every
// layer bottom first and Composite is the background they composite to,
// as #rrggbb. Problem says why a cell has no ratio (its bottom layer is
// translucent there); such a cell has ratio 0 and does not pass.
type ContrastCell struct {
	Invariant string   `json:"invariant"`
	FG        string   `json:"fg"`
	BG        string   `json:"bg"`
	Stack     []string `json:"stack,omitempty"`
	Composite string   `json:"composite,omitempty"`
	Context   string   `json:"context"`
	Ratio     float64  `json:"ratio"`
	RatioText string   `json:"ratioText"`
	Min       float64  `json:"min"`
	Pass      bool     `json:"pass"`
	Problem   string   `json:"problem,omitempty"`
	// Reads is every token the pair's colours come from here, through their
	// aliases; only MatrixWithRepairs gives it.
	Reads  []string        `json:"reads,omitempty"`
	Repair *ContrastRepair `json:"repair,omitempty"`
}

// OnText names the cell's background as its contrast-below finding does:
// bg, or for a stack each layer from the top down, joined by " over ".
func (c ContrastCell) OnText() string {
	if len(c.Stack) == 0 {
		return c.BG
	}
	names := slices.Clone(c.Stack)
	slices.Reverse(names)
	return strings.Join(names, " over ")
}

// Matrix is every declared contrast invariant of p evaluated in each of
// its contexts, in invariants.yaml order and then Contexts order, by the
// evaluation contrast-below runs. An invariant lint finds schema-invalid
// has no cells, nor does a context where a token does not resolve to a
// colour. It is never nil.
func Matrix(p *project.Project) []ContrastCell { return contrastMatrix(p, false) }

// MatrixWithRepairs adds a suggestion to failing cells where an opaque
// backdrop supports WCAG contrast and a passing value is possible: the
// nearest passing lightness and, for a token whose tier reads others, the
// nearest passing one to alias. It also gives each cell the tokens it reads.
func MatrixWithRepairs(p *project.Project) []ContrastCell { return contrastMatrix(p, true) }

func contrastMatrix(p *project.Project, repairs bool) []ContrastCell {
	out := []ContrastCell{}
	if p == nil || p.Tokens == nil {
		return out
	}
	c := &Context{}
	for _, inv := range ofKind(p, kindContrast) {
		fg, bg, axes, evaluated, bad := contrastChecks(p, c, inv)
		if bad != nil {
			continue
		}
		var stack []string
		if len(bg) > 1 {
			for _, t := range bg {
				stack = append(stack, t.Name)
			}
		}
		for _, e := range evaluated {
			shown := config.Context{}
			for _, a := range axes {
				shown[a] = e.ctx[a]
			}
			cell := ContrastCell{
				Invariant: inv.ID, FG: fg.Name, BG: bg[len(bg)-1].Name, Stack: stack, Context: fullKey(shown),
				Ratio: e.ratio, RatioText: RatioText(e.ratio), Min: inv.Min, Pass: e.ratio >= inv.Min,
			}
			if repairs {
				names := []string{fg.Name}
				for _, t := range bg {
					names = append(names, t.Name)
				}
				cell.Reads = readsOf(p, names, e.ctx)
			}
			if e.translucent() {
				cell.RatioText, cell.Pass, cell.Problem = "", false, translucentText(bg, e.open)
			} else {
				if stack != nil {
					cell.Composite = e.bg.Hex()
				}
				if repairs && !cell.Pass {
					foreground, _ := asColor(e.vals[0])
					cell.Repair = nearestPassingLightness(foreground, e.bg, inv.Min)
					if cell.Repair != nil {
						cell.Repair.setContext(p, fg.Name, e.ctx)
						cell.Repair.Alias = nearestPassingAlias(p, c, fg, foreground, e.bg, inv.Min, e.ctx)
					}
				}
			}
			out = append(out, cell)
		}
	}
	return out
}

// ruleHueReserved checks each hue-reserved invariant in every context: a
// chromatic colour within tolerance of the reserved hue must belong to a
// token whose name matches an `only` glob.
func ruleHueReserved(p *project.Project, c *Context) ([]diag.Diagnostic, diag.Tally) {
	const id = "hue-reserved"
	invs := ofKind(p, kindHueReserved)
	if len(invs) == 0 {
		return nil, notApplicable(kindHueReserved)
	}
	var out []diag.Diagnostic
	var k checks
	axes := loadedAxes(p.Config)
	contexts := p.Config.Contexts(axes)
	for _, inv := range invs {
		if !inv.Has["hue"] || len(inv.Only) == 0 || inv.Tolerance <= 0 {
			out = append(out, badInvariant(p, inv, " (%s) needs hue, only and a tolerance above 0", inv.Kind))
			continue
		}
		if g := badGlobs(inv.Only...); g != "" {
			out = append(out, badInvariant(p, inv, ": only: bad pattern %q", g))
			continue
		}
		only := strings.Join(inv.Only, ", ")
		selected := false
		eachToken(p, func(t *tokens.Token) {
			if t.Type != "color" {
				return
			}
			allowed := matchesAny(t.Name, inv.Only)
			selected = selected || allowed
			seen := map[*tokens.Value]bool{}
			for _, ctx := range contexts {
				v := c.resolve(p, t.Name, ctx)
				if v == nil {
					continue
				}
				k.add(inv.File, t.File)
				lit, ok := asColor(v)
				if allowed || !ok || color.Achromatic(lit) || seen[v] ||
					color.HueDistance(lit.H, inv.Hue) > inv.Tolerance ||
					aliasesAllowed(p, t.Name, ctx, inv.Only) || c.baseExempt(p, id, inv, t) {
					continue
				}
				seen[v] = true
				out = append(out, finding(p, id, inv, t, fmt.Sprintf("%s: %s has hue %s%s, within %s of reserved hue %s (only %s)",
					inv.ID, t.Name, deg(lit.H), at(shownKey(ctx, axes, c.varies(p, t.Name))),
					deg(inv.Tolerance), deg(inv.Hue), only)))
			}
		})
		if !selected {
			out = append(out, emptySelector(p, inv, fmt.Sprintf("%s: only [%s] selects no tokens", inv.ID, only)))
		}
	}
	return out, k.tally()
}

// aliasesAllowed reports whether token name reaches, through its aliases
// in ctx, a token whose name matches an only glob: color-error aliasing
// status-error is status-error's colour, which only allows.
func aliasesAllowed(p *project.Project, name string, ctx config.Context, only []string) bool {
	for range len(p.Tokens.Tokens) { // a cycle does not resolve, so ends sooner
		v, _ := p.Tokens.ValueFor(name, ctx)
		if v == nil || v.Alias == "" {
			return false
		}
		if name = v.Alias; matchesAny(name, only) {
			return true
		}
	}
	return false
}

// baseExempt reports whether the app exempts its own token t from base
// invariant inv (extends.exempt), and records the exemption if so.
func (c *Context) baseExempt(p *project.Project, rule string, inv invariants.Invariant, t *tokens.Token) bool {
	if p.Config.Extends == nil || p.IsBase(t.File) || !p.IsBase(inv.File) {
		return false
	}
	for _, x := range p.Config.Extends.Exempt {
		if x.Invariant == inv.ID && matchesAny(t.Name, x.Tokens) {
			c.exemptions = append(c.exemptions, Exemption{Rule: rule, File: t.File, Line: t.Line, Marker: "extends.exempt", Reason: x.Reason})
			return true
		}
	}
	return false
}

// ruleAccentFlip checks each same-hue-across-appearances invariant: for
// every context over its forEach axes, each listed token's hue may move at
// most flipLimit between any two appearances. Achromatic values are skipped.
func ruleAccentFlip(p *project.Project, c *Context) ([]diag.Diagnostic, diag.Tally) {
	const id = "accent-flip"
	invs := ofKind(p, kindSameHue)
	if len(invs) == 0 {
		return nil, notApplicable(kindSameHue)
	}
	var appearance []string
	for _, a := range p.Config.Axes {
		if a.Name == appearanceAxis && !a.Deferred() {
			appearance = a.Values
		}
	}
	var out []diag.Diagnostic
	var k checks
	for _, inv := range invs {
		if len(inv.Tokens) == 0 {
			out = append(out, badInvariant(p, inv, " (%s) needs tokens", inv.Kind))
			continue
		}
		if len(appearance) < 2 {
			out = append(out, badInvariant(p, inv, ": %s needs an %s axis with values", inv.Kind, appearanceAxis))
			continue
		}
		var ts []*tokens.Token
		why := ""
		for _, name := range inv.Tokens {
			t, w := colorToken(p, "tokens", name)
			if w != "" {
				why = w
				break
			}
			ts = append(ts, t)
		}
		if why != "" {
			out = append(out, badInvariant(p, inv, "%s", why))
			continue
		}
		axes, err := expandForEach(p.Config, inv.ForEach)
		if err != nil {
			out = append(out, badInvariant(p, inv, ": forEach: %v", err))
			continue
		}
		axes = slices.DeleteFunc(axes, func(a string) bool { return a == appearanceAxis })
		seen := map[valuePair]bool{}
		for _, base := range p.Config.Contexts(axes) {
			per := make([]config.Context, len(appearance))
			for i, v := range appearance {
				per[i] = maps.Clone(base)
				per[i][appearanceAxis] = v
			}
			for _, t := range ts {
				for i := range appearance {
					for j := i + 1; j < len(appearance); j++ {
						va := c.resolve(p, t.Name, per[i])
						vb := c.resolve(p, t.Name, per[j])
						ca, ok1 := asColor(va)
						cb, ok2 := asColor(vb)
						if !ok1 || !ok2 {
							continue
						}
						k.add(inv.File, t.File)
						d := color.HueDistance(ca.H, cb.H)
						if color.Achromatic(ca) || color.Achromatic(cb) || d <= flipLimit || seen[valuePair{t.Name, va, vb}] {
							continue
						}
						seen[valuePair{t.Name, va, vb}] = true
						out = append(out, finding(p, id, inv, t, fmt.Sprintf("%s: %s is %s in %s:%s and %s in %s:%s%s, %s apart (max %s)",
							inv.ID, t.Name, deg(ca.H), appearanceAxis, appearance[i], deg(cb.H), appearanceAxis, appearance[j],
							at(shownKey(base, axes, c.varies(p, t.Name))), deg(d), deg(flipLimit))))
					}
				}
			}
		}
	}
	return out, k.tally()
}

// ruleDimensionBelow checks each min-dimension invariant in every context:
// a dimension its match glob selects must resolve to at least min px (a
// rem is pxPerRem).
func ruleDimensionBelow(p *project.Project, c *Context) ([]diag.Diagnostic, diag.Tally) {
	return eachBound(p, c, "dimension-below", kindMinDim, "dimension", "match ", inDensities, func(inv invariants.Invariant) ([]string, string) {
		if inv.Match == "" || inv.Min <= 0 {
			return nil, "needs match and a min above 0"
		}
		for _, d := range inv.Densities {
			if !slices.ContainsFunc(p.Config.Axes, func(a config.Axis) bool { return a.Name == "density" && slices.Contains(a.Values, d) }) {
				return nil, "lists density " + strconv.Quote(d) + ", which is not a value of the density mode axis"
			}
		}
		return []string{inv.Match}, ""
	}, func(inv invariants.Invariant, v *tokens.Value) string {
		dim, ok := v.Lit.(tokens.Dim)
		size, shown := dim.V, num(dim.V)+"px"
		if dim.Unit == "rem" {
			size = dim.V * pxPerRem
			shown = num(math.Round(size*100)/100) + "px (" + num(dim.V) + "rem)"
		}
		if !ok || size >= inv.Min {
			return ""
		}
		return "is " + shown + "%s (min " + num(inv.Min) + "px)"
	})
}

// inDensities says whether a min-dimension invariant covers ctx: every
// context, unless its densities lists the density values it holds in.
// A project with no density axis has no density to leave out.
func inDensities(inv invariants.Invariant, ctx config.Context) bool {
	d, ok := ctx["density"]
	return len(inv.Densities) == 0 || !ok || slices.Contains(inv.Densities, d)
}

// ruleChromaAbove checks each max-chroma invariant in every context: a
// colour token its match glob or any of its only globs selects must
// resolve to an OKLCH chroma of at most max, so "chrome colours have no
// hue" is stated as max: 0.
func ruleChromaAbove(p *project.Project, c *Context) ([]diag.Diagnostic, diag.Tally) {
	return eachBound(p, c, "chroma-above", kindMaxChroma, "color", "", nil, func(inv invariants.Invariant) ([]string, string) {
		globs := slices.Clone(inv.Only)
		if inv.Match != "" {
			globs = append([]string{inv.Match}, globs...)
		}
		if len(globs) == 0 || !inv.Has["max"] || inv.Max < 0 {
			return nil, "needs match or only, and a max of 0 or more"
		}
		return globs, ""
	}, func(inv invariants.Invariant, v *tokens.Value) string {
		// The epsilon absorbs float noise, so chroma 0.02 meets max: 0.02.
		if lit, ok := asColor(v); ok && lit.C > inv.Max+1e-9 {
			return "has chroma " + num(math.Round(lit.C*10000)/10000) + "%s (max " + num(inv.Max) + ")"
		}
		return ""
	})
}

// eachBound runs the invariants of kind that bound one token at a time:
// selectors returns an invariant's name globs, or why it cannot be
// checked; test returns a finding's text for a value of a selected token
// of type typ that breaks the bound (%s marks where the context goes), or
// "". label names the selector in messages ("match ", or "" for several).
// include, when not nil, says which contexts an invariant covers.
// Each selected token is checked in every context; a value breaking the
// bound in many contexts is reported once.
func eachBound(p *project.Project, c *Context, id, kind, typ, label string,
	include func(invariants.Invariant, config.Context) bool,
	selectors func(invariants.Invariant) ([]string, string),
	test func(invariants.Invariant, *tokens.Value) string) ([]diag.Diagnostic, diag.Tally) {
	invs := ofKind(p, kind)
	if len(invs) == 0 {
		return nil, notApplicable(kind)
	}
	var out []diag.Diagnostic
	var k checks
	axes := loadedAxes(p.Config)
	contexts := p.Config.Contexts(axes)
	for _, inv := range invs {
		globs, why := selectors(inv)
		if why != "" {
			out = append(out, badInvariant(p, inv, " (%s) %s", inv.Kind, why))
			continue
		}
		if g := badGlobs(globs...); g != "" {
			out = append(out, badInvariant(p, inv, ": %sbad pattern %q", strings.Replace(label, " ", ": ", 1), g))
			continue
		}
		selected := false
		eachToken(p, func(t *tokens.Token) {
			if t.Type != typ || !matchesAny(t.Name, globs) {
				return
			}
			selected = true
			seen := map[*tokens.Value]bool{}
			for _, ctx := range contexts {
				if include != nil && !include(inv, ctx) {
					continue
				}
				v := c.resolve(p, t.Name, ctx)
				if v == nil || v.Alias != "" {
					continue
				}
				k.add(inv.File, t.File)
				msg := test(inv, v)
				if msg == "" || seen[v] || c.baseExempt(p, id, inv, t) {
					continue
				}
				seen[v] = true
				out = append(out, finding(p, id, inv, t, inv.ID+": "+t.Name+" "+
					fmt.Sprintf(msg, at(shownKey(ctx, axes, c.varies(p, t.Name))))))
			}
		})
		if !selected {
			out = append(out, emptySelector(p, inv, fmt.Sprintf("%s: %s%s selects no tokens", inv.ID, label, strings.Join(globs, ", "))))
		}
	}
	return out, k.tally()
}
