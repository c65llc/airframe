// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package report

import (
	"maps"
	"slices"

	"github.com/c65llc/airframe/internal/component"
	"github.com/c65llc/airframe/internal/consumer"
	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/rulingref"
)

// Ruling statuses show reports besides rulingref's own four.
const (
	StatusUnchecked  = "unchecked"  // no Gantry project to resolve against
	StatusMissing    = "missing"    // the Gantry project has no such ruling
	StatusUnreadable = "unreadable" // the ruling's record did not read
	StatusMalformed  = "malformed"  // not @ruling:<id>
)

// Ruling is a component's ruling as show reports it.
type Ruling struct {
	Ref    string `json:"ref"`
	Status string `json:"status"`
	// SupersededBy is a superseded ruling's replacement, omitted when empty.
	SupersededBy string `json:"supersededBy,omitempty"`
	// Noun is what the ruling rules on, omitted when its record does not say.
	Noun string `json:"noun,omitempty"`
	// Nearest is the reference to the ruling with the closest name, for a
	// missing one; omitted when none is close.
	Nearest string `json:"nearest,omitempty"`
}

// Variant is one of a component's variants as show reports it; Tokens is
// never nil.
type Variant struct {
	ID          string   `json:"id"`
	Description string   `json:"description"`
	Tokens      []string `json:"tokens"`
}

// ComponentToken is one token a component owns.
type ComponentToken struct {
	Name string `json:"name"`
	Tier string `json:"tier"`
}

// ConsumerFile is a consumer file that reads the component's tokens.
type ConsumerFile struct {
	File       string `json:"file"`
	References int    `json:"references"`
}

// Component is a component as show reports it. Every list is sorted and
// non-nil, so the JSON keys and shapes are stable.
type Component struct {
	File                  string                      `json:"file,omitempty"`
	Inherited             bool                        `json:"inherited,omitempty"`
	ContractInheritedFrom string                      `json:"contractInheritedFrom,omitempty"`
	ContractIsOverride    bool                        `json:"contractIsOverride,omitempty"`
	Contract              *component.Contract         `json:"contract,omitempty"`
	ID                    string                      `json:"id"`
	Noun                  string                      `json:"noun"`
	Description           string                      `json:"description"`
	Figma                 string                      `json:"figma,omitempty"`
	Storybook             *component.StorybookMapping `json:"storybook,omitempty"`
	// Ruling is the first of Rulings (with an empty ref when there are
	// none), kept for readers of the one-ruling form.
	Ruling          Ruling                    `json:"ruling"`
	Rulings         []Ruling                  `json:"rulings"`
	Variants        []Variant                 `json:"variants"`
	Shared          bool                      `json:"shared"`
	HostedBy        string                    `json:"hostedBy"`
	Hosts           []string                  `json:"hosts"`
	Tokens          []ComponentToken          `json:"tokens"`
	Owners          []string                  `json:"owners"`
	Implementations map[string]string         `json:"implementations"`
	Consumers       map[string][]ConsumerFile `json:"consumers"`

	// Unchecked says why the ruling was not resolved; text output only.
	Unchecked string `json:"-"`

	VariantsInheritedFrom string `json:"variantsInheritedFrom,omitempty"`
	VariantsIsOverride    bool   `json:"variantsIsOverride,omitempty"`
	// VariantDefinitions preserves omissions and order; nil means no declaration.
	VariantDefinitions *[]component.VariantDefinition `json:"variantDefinitions,omitempty"`
}

// DescribeComponent gathers what show reports about c. The error is the
// consumer scan's I/O failure.
func DescribeComponent(p *project.Project, c *component.Component) (Component, error) {
	return describeComponent(p, c, func() (consumer.Result, error) { return consumer.Scan(p) })
}

// Components is show --component's report for every component of p, by
// ID. The consumers are scanned once, and only when a component owns a
// token. The error is the scan's I/O failure.
func Components(p *project.Project) ([]Component, error) {
	var (
		scanned bool
		res     consumer.Result
		err     error
	)
	scan := func() (consumer.Result, error) {
		if !scanned {
			scanned = true
			res, err = consumer.Scan(p)
		}
		return res, err
	}
	out := []Component{}
	for _, id := range slices.Sorted(maps.Keys(p.Components)) {
		c, err := describeComponent(p, p.Components[id], scan)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

// describeComponent is DescribeComponent with the consumer scan scan.
func describeComponent(p *project.Project, c *component.Component, scan func() (consumer.Result, error)) (Component, error) {
	s := Component{
		File: c.File, Inherited: c.Base,
		Contract: c.Contract, Storybook: c.Storybook,
		ID: c.ID, Noun: c.Noun, Description: c.Description, Figma: c.Figma, Shared: c.Shared, HostedBy: c.HostedBy,
		Rulings:         []Ruling{},
		Variants:        []Variant{},
		Hosts:           []string{},
		Tokens:          []ComponentToken{},
		Owners:          slices.Sorted(slices.Values(c.Owners)),
		Implementations: map[string]string{},
		Consumers:       map[string][]ConsumerFile{},
	}
	if source, base := c.ContractSources(); p.IsBase(base) {
		s.ContractInheritedFrom = p.Base.Name
		s.ContractIsOverride = !p.IsBase(source)
	}
	if definitions := c.VariantDefinitions(); definitions != nil {
		s.VariantDefinitions = &definitions
	}
	if source, base := c.VariantSources(); p.IsBase(base) {
		s.VariantsInheritedFrom = p.Base.Name
		s.VariantsIsOverride = !p.IsBase(source)
	}
	if s.Owners == nil {
		s.Owners = []string{}
	}
	maps.Copy(s.Implementations, c.Implementations)
	for _, v := range c.Variants {
		s.Variants = append(s.Variants, Variant{ID: v.ID, Description: v.Description, Tokens: append([]string{}, v.Tokens...)})
	}
	for _, id := range slices.Sorted(maps.Keys(p.Components)) {
		if p.Components[id].HostedBy == c.ID {
			s.Hosts = append(s.Hosts, id)
		}
	}
	owned := map[string]bool{}
	for _, n := range slices.Sorted(slices.Values(c.Tokens)) {
		st := ComponentToken{Name: n}
		if p.Tokens != nil && p.Tokens.Tokens[n] != nil {
			st.Tier = p.Tokens.Tokens[n].Tier
		}
		s.Tokens = append(s.Tokens, st)
		owned[n] = true
	}
	s.resolveRuling(p, c.Rulings)
	if p.Tokens == nil || len(owned) == 0 {
		return s, nil
	}
	res, err := scan()
	if err != nil {
		return s, err
	}
	counts := map[string]map[string]int{}
	for _, r := range res.Refs {
		if r.Token == "" || !owned[r.Token] {
			continue
		}
		if counts[r.Platform] == nil {
			counts[r.Platform] = map[string]int{}
		}
		counts[r.Platform][r.File]++
	}
	for pl, files := range counts {
		for _, f := range slices.Sorted(maps.Keys(files)) {
			s.Consumers[pl] = append(s.Consumers[pl], ConsumerFile{File: f, References: files[f]})
		}
	}
	return s, nil
}

// resolveRuling sets each ruling's status from the Gantry project, when
// there is one, and Ruling to the first.
func (s *Component) resolveRuling(p *project.Project, refs []string) {
	var (
		ix       *rulingref.Index
		ds       []diag.Diagnostic
		resolved bool
	)
	for _, ref := range refs {
		r := Ruling{Ref: ref}
		m := rulingref.RefRE.FindStringSubmatch(ref)
		if m == nil {
			r.Status = StatusMalformed
			s.Rulings = append(s.Rulings, r)
			continue
		}
		if !resolved && p.FS != nil {
			ix, ds = rulingref.Resolve(p.FS, p.Config)
		}
		resolved = true
		if ix == nil {
			r.Status = StatusUnchecked
			s.Unchecked = "no gantry.yaml"
			if len(ds) > 0 {
				s.Unchecked = "gantry.yaml did not load"
			}
			s.Rulings = append(s.Rulings, r)
			continue
		}
		id := m[1]
		status, by, found := ix.Lookup(id)
		switch {
		case found:
			r.Status, r.SupersededBy, r.Noun = status, by, ix.Noun(id)
		case ix.Unreadable(id):
			r.Status = StatusUnreadable
		default:
			r.Status = StatusMissing
			if near := ix.Nearest(id); near != "" {
				r.Nearest = "@ruling:" + near
			}
		}
		s.Rulings = append(s.Rulings, r)
	}
	if len(s.Rulings) > 0 {
		s.Ruling = s.Rulings[0]
	} else {
		s.Ruling = Ruling{Status: StatusMalformed}
	}
}
