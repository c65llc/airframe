// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package tokens

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/c65llc/airframe/internal/color"
	"github.com/c65llc/airframe/internal/ojson"
)

// Derive is a relative colour: an OKLCH colour computed from another
// colour token's, as CSS relative colour syntax computes one
// (oklch(from var(--brand) calc(l - 0.08) c h)). It is written
//
//	{"colorSpace": "oklch", "from": "{brand.500}",
//	 "components": ["l - 0.08", "c", "h + 30"], "alpha": "alpha * 0.5"}
//
// and held on a Value whose Alias is the source's name, so every alias
// check (unknown source, type mismatch, cycles) and every walk of the alias
// graph covers it. Each channel is a number or an expression over the
// source's channels l, c, h and alpha; an omitted alpha keeps the source's.
// Resolve applies it to the source's colour in the same context.
type Derive struct {
	// From is the source as written, "{group.token}".
	From  string
	exprs [4]*expr // L, C, H, alpha; alpha nil when omitted
}

// channelNames are the source's channels as an expression names them, in
// Derive.exprs order.
var channelNames = [4]string{"l", "c", "h", "alpha"}

// Apply computes the derived colour from src: each channel's expression
// over src's channels, rounded to 6 decimal places, then lightness and
// alpha clamped to [0, 1], chroma to at least 0 and hue wrapped into
// [0, 360). A channel that is not a
// finite number (a division by zero, say) is an error.
func (d *Derive) Apply(src color.OKLCH) (color.OKLCH, error) {
	env := [4]float64{src.L, src.C, src.H, src.Alpha}
	var out [4]float64
	for i, e := range d.exprs {
		if e == nil {
			out[i] = src.Alpha
			continue
		}
		v := e.eval(env)
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return color.OKLCH{}, fmt.Errorf("%s = %s is not a finite number for the source oklch(%s %s %s / %s)",
				channelNames[i], e, fmtNum(src.L), fmtNum(src.C), fmtNum(src.H), fmtNum(src.Alpha))
		}
		out[i] = v
	}
	h := math.Mod(round6(out[2]), 360)
	if h < 0 {
		h += 360
	}
	return color.OKLCH{
		L:     math.Min(1, math.Max(0, round6(out[0]))),
		C:     math.Max(0, round6(out[1])),
		H:     h,
		Alpha: math.Min(1, math.Max(0, round6(out[3]))),
	}, nil
}

// round6 rounds v to 6 decimal places, finer than any output writes, so
// arithmetic leaves no binary noise (0.7000000000000001) in the tokens
// JSON, which writes a colour's channels as they are.
func round6(v float64) float64 {
	r := math.Round(v*1e6) / 1e6
	if r == 0 {
		return 0 // never -0
	}
	return r
}

// Components is the derivation's channels as a token file writes them: a
// number for a constant, else the expression's canonical text. alpha is
// nil when the derivation keeps the source's alpha.
func (d *Derive) Components() (lch [3]any, alpha any) {
	for i := range 3 {
		lch[i] = d.exprs[i].dtcg()
	}
	if d.exprs[3] != nil {
		alpha = d.exprs[3].dtcg()
	}
	return lch, alpha
}

// CSS is the derivation in CSS relative colour syntax, reading its source
// as source (a var() reference, say): oklch(from <source> L C H[ / A]).
func (d *Derive) CSS(source string) string {
	parts := make([]string, 3)
	for i := range 3 {
		parts[i] = d.exprs[i].css()
	}
	s := "oklch(from " + source + " " + strings.Join(parts, " ")
	if d.exprs[3] != nil {
		s += " / " + d.exprs[3].css()
	}
	return s + ")"
}

// String is the derivation as one line, for messages and equality.
func (d *Derive) String() string {
	lch, alpha := d.Components()
	s := fmt.Sprintf("from %s [%v, %v, %v]", d.From, lch[0], lch[1], lch[2])
	if alpha != nil {
		s += fmt.Sprintf(" alpha %v", alpha)
	}
	return s
}

// parseRelative reads n, a colour object with "from", as a derived value.
func parseRelative(n *ojson.Node, path string) (*Value, *shapeErr) {
	if h, has := n.Fields["hex"]; has {
		return nil, bad(h, path+".hex", "hex is not allowed with from: a relative colour's value depends on its source")
	}
	if e := keys(n, path, "colorSpace", "from", "components", "alpha"); e != nil {
		return nil, e
	}
	// from is OKLCH-only: its channels are OKLCH's whatever space the
	// source was written in (an srgb source is OKLCH once read).
	const space = `colorSpace must be "oklch": a relative colour's channels are OKLCH's l, c and h, whatever its source was written in`
	if cs, ok := n.Fields["colorSpace"]; !ok {
		return nil, bad(n, path, space)
	} else if cs.Kind != ojson.String || cs.Str != "oklch" {
		return nil, bad(cs, path+".colorSpace", space)
	}
	from := n.Fields["from"]
	var m []string
	if from.Kind == ojson.String {
		m = aliasRE.FindStringSubmatch(from.Str)
	}
	if m == nil {
		return nil, bad(from, path+".from", `from must name a colour token as "{group.token}"`)
	}
	segs := strings.Split(m[1], ".")
	if slices.Contains(segs, "") {
		return nil, bad(from, path+".from", "from %q has an empty path segment", from.Str)
	}
	d := &Derive{From: from.Str}
	comps, ok := n.Fields["components"]
	if !ok || comps.Kind != ojson.Array || len(comps.Items) != 3 {
		at := n
		if ok {
			at = comps
		}
		return nil, bad(at, path+".components", "components must be [L, C, H], each a number or an expression over l, c, h and alpha")
	}
	for i, it := range comps.Items {
		e, err := channel(it)
		if err != "" {
			return nil, bad(it, fmt.Sprintf("%s.components[%d]", path, i), "%s", err)
		}
		d.exprs[i] = e
	}
	if a, has := n.Fields["alpha"]; has {
		e, err := channel(a)
		if err != "" {
			return nil, bad(a, path+".alpha", "%s", err)
		}
		d.exprs[3] = e
	}
	return &Value{Alias: strings.Join(segs, "-"), Derive: d, Line: n.Line}, nil
}

// channel reads one channel of a relative colour: a number or an
// expression string. err is "" when it reads.
func channel(n *ojson.Node) (*expr, string) {
	if v, ok := number(n); ok {
		return &expr{op: opNum, num: v}, ""
	}
	if n.Kind != ojson.String {
		return nil, "a channel must be a number or an expression string over l, c, h and alpha"
	}
	e, err := parseExpr(n.Str)
	if err != nil {
		return nil, fmt.Sprintf("expression %q: %v", n.Str, err)
	}
	return e, ""
}

// The expression operators; a binary operator is its own character.
const (
	opNum = 'n' // a number
	opVar = 'v' // a source channel
	opNeg = 'u' // unary minus
	opFn  = 'f' // min, max, clamp or calc
)

// expr is one node of a channel expression.
type expr struct {
	op   byte
	num  float64
	ch   int // opVar: the index into channelNames
	fn   string
	args []*expr
}

func (e *expr) eval(env [4]float64) float64 {
	switch e.op {
	case opNum:
		return e.num
	case opVar:
		return env[e.ch]
	case opNeg:
		return -e.args[0].eval(env)
	case opFn:
		v := e.args[0].eval(env)
		switch e.fn {
		case "min":
			for _, a := range e.args[1:] {
				v = math.Min(v, a.eval(env))
			}
		case "max":
			for _, a := range e.args[1:] {
				v = math.Max(v, a.eval(env))
			}
		case "clamp":
			v = math.Max(v, math.Min(e.args[1].eval(env), e.args[2].eval(env)))
		}
		return v
	}
	a, b := e.args[0].eval(env), e.args[1].eval(env)
	switch e.op {
	case '+':
		return a + b
	case '-':
		return a - b
	case '*':
		return a * b
	}
	return a / b
}

// prec is e's binding strength, for printing it with as few parentheses
// as keep its meaning.
func (e *expr) prec() int {
	switch e.op {
	case '+', '-':
		return 1
	case '*', '/', opNeg: // a negation prints as -1 * x
		return 2
	}
	return 3
}

// String is e's canonical text: spaced operators, as CSS calc() needs.
func (e *expr) String() string {
	switch e.op {
	case opNum:
		return fmtNum(e.num)
	case opVar:
		return channelNames[e.ch]
	case opNeg:
		// CSS reads -c as a name, not a negation, so negate by -1.
		return "-1 * " + e.args[0].wrap(e.args[0].prec() < 3)
	case opFn:
		args := make([]string, len(e.args))
		for i, a := range e.args {
			args[i] = a.String()
		}
		return e.fn + "(" + strings.Join(args, ", ") + ")"
	}
	l, r := e.args[0], e.args[1]
	return l.wrap(l.prec() < e.prec()) + " " + string(e.op) + " " + r.wrap(r.prec() <= e.prec())
}

func (e *expr) wrap(paren bool) string {
	if paren {
		return "(" + e.String() + ")"
	}
	return e.String()
}

// dtcg is e as a token file writes a channel: a number for a constant.
func (e *expr) dtcg() any {
	if e.op == opNum {
		return e.num
	}
	return e.String()
}

// css is e as a channel of CSS relative colour syntax: a bare number or
// channel, else in calc().
func (e *expr) css() string {
	if e.op == opNum || e.op == opVar {
		return e.String()
	}
	return "calc(" + e.String() + ")"
}

// fmtNum is v in plain decimal, never an exponent (CSS reads no exponent
// in every position).
func fmtNum(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// fnArity is each function's argument count; -1 is one or more.
var fnArity = map[string]int{"min": -1, "max": -1, "clamp": 3, "calc": 1}

// exprParser reads one channel expression:
//
//	sum     = product {("+" | "-") product}
//	product = unary {("*" | "/") unary}
//	unary   = "-" unary | "+" unary | primary
//	primary = number | channel | name "(" sum {"," sum} ")" | "(" sum ")"
type exprParser struct {
	s   string
	pos int
}

func parseExpr(s string) (*expr, error) {
	p := &exprParser{s: s}
	e, err := p.sum()
	if err != nil {
		return nil, err
	}
	if p.skip(); p.pos < len(p.s) {
		return nil, fmt.Errorf("unexpected %q at column %d", p.s[p.pos:p.pos+1], p.pos+1)
	}
	return e, nil
}

func (p *exprParser) skip() {
	for p.pos < len(p.s) && (p.s[p.pos] == ' ' || p.s[p.pos] == '\t') {
		p.pos++
	}
}

// peek is the next character after spaces, or 0 at the end.
func (p *exprParser) peek() byte {
	if p.skip(); p.pos < len(p.s) {
		return p.s[p.pos]
	}
	return 0
}

func (p *exprParser) sum() (*expr, error) {
	e, err := p.product()
	for err == nil {
		op := p.peek()
		if op != '+' && op != '-' {
			break
		}
		p.pos++
		var r *expr
		if r, err = p.product(); err == nil {
			e = &expr{op: op, args: []*expr{e, r}}
		}
	}
	return e, err
}

func (p *exprParser) product() (*expr, error) {
	e, err := p.unary()
	for err == nil {
		op := p.peek()
		if op != '*' && op != '/' {
			break
		}
		p.pos++
		var r *expr
		if r, err = p.unary(); err == nil {
			e = &expr{op: op, args: []*expr{e, r}}
		}
	}
	return e, err
}

func (p *exprParser) unary() (*expr, error) {
	switch p.peek() {
	case '+':
		p.pos++
		return p.unary()
	case '-':
		p.pos++
		e, err := p.unary()
		if err != nil {
			return nil, err
		}
		if e.op == opNum {
			return &expr{op: opNum, num: -e.num}, nil
		}
		return &expr{op: opNeg, args: []*expr{e}}, nil
	}
	return p.primary()
}

func (p *exprParser) primary() (*expr, error) {
	c := p.peek()
	start := p.pos
	switch {
	case c == 0:
		return nil, fmt.Errorf("expected a number, a channel (l, c, h, alpha) or ( at the end")
	case c == '(':
		p.pos++
		e, err := p.sum()
		if err != nil {
			return nil, err
		}
		if p.peek() != ')' {
			return nil, p.expected(")")
		}
		p.pos++
		return e, nil
	case c == '.' || (c >= '0' && c <= '9'):
		for p.pos < len(p.s) && (p.s[p.pos] == '.' || (p.s[p.pos] >= '0' && p.s[p.pos] <= '9')) {
			p.pos++
		}
		v, err := strconv.ParseFloat(p.s[start:p.pos], 64)
		if err != nil {
			return nil, fmt.Errorf("%q at column %d is not a number", p.s[start:p.pos], start+1)
		}
		return &expr{op: opNum, num: v}, nil
	case c >= 'a' && c <= 'z':
		for p.pos < len(p.s) && p.s[p.pos] >= 'a' && p.s[p.pos] <= 'z' {
			p.pos++
		}
		name := p.s[start:p.pos]
		if i := slices.Index(channelNames[:], name); i >= 0 {
			return &expr{op: opVar, ch: i}, nil
		}
		arity, ok := fnArity[name]
		if !ok {
			return nil, fmt.Errorf("unknown name %q at column %d; use l, c, h, alpha, min, max, clamp or calc", name, start+1)
		}
		if p.peek() != '(' {
			return nil, p.expected("( after " + name)
		}
		p.pos++
		e := &expr{op: opFn, fn: name}
		for {
			a, err := p.sum()
			if err != nil {
				return nil, err
			}
			e.args = append(e.args, a)
			if p.peek() != ',' {
				break
			}
			p.pos++
		}
		if p.peek() != ')' {
			return nil, p.expected(")")
		}
		p.pos++
		if arity >= 0 && len(e.args) != arity {
			return nil, fmt.Errorf("%s takes %d argument(s), not %d", name, arity, len(e.args))
		}
		if name == "calc" {
			return e.args[0], nil
		}
		return e, nil
	}
	return nil, fmt.Errorf("unexpected %q at column %d", string(c), start+1)
}

func (p *exprParser) expected(what string) error {
	if p.pos >= len(p.s) {
		return fmt.Errorf("expected %s at the end", what)
	}
	return fmt.Errorf("expected %s at column %d, not %q", what, p.pos+1, p.s[p.pos:p.pos+1])
}
