// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package emit

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/project"
)

//go:embed storybook-runtime.ts
var storybookRuntime string

var (
	storybookClass     = regexp.MustCompile(`^\.([A-Za-z_-][A-Za-z0-9_-]*)`)
	storybookAttribute = regexp.MustCompile(`^\[(data-[A-Za-z0-9_-]+)(?:\s*=\s*(?:'([^'\\\r\n]*)'|"([^"\\\r\n]*)"|([A-Za-z0-9_-]+)))?\]`)
)

type storybookAction struct {
	Attributes map[string]string `json:"attributes"`
	Classes    []string          `json:"classes"`
	// Presence names the attributes whose selector matches any value.
	Presence []string `json:"presence,omitempty"`
}

func emptyStorybookAction() storybookAction {
	return storybookAction{Attributes: map[string]string{}, Classes: []string{}}
}

// Storybook emits the framework-neutral toolbar globals and preview decorator.
// Unsupported selectors and media contexts remain visible in limitations;
// no arbitrary selector is interpreted as a script or DOM attribute name.
func Storybook(p *project.Project, pl config.Platform) (map[string][]byte, error) {
	destination := outPath(p, pl, "storybook")
	if extension := path.Ext(destination); extension != ".ts" && extension != ".mts" && extension != ".tsx" {
		return nil, &configError{path: "platforms." + pl.Name + ".out.storybook", msg: "Storybook output must be a TypeScript module; choose a .ts, .mts or .tsx path"}
	}
	if _, exists := p.Sources[destination]; exists {
		return nil, &configError{path: "platforms." + pl.Name + ".out.storybook", msg: "Storybook output would overwrite Airframe source " + destination + "; choose a separate generated module"}
	}
	globals, initial, modes := &object{}, &object{}, &object{}
	alternatives := []storybookAction{}
	limitations := []string{}
	for _, axis := range p.Config.Axes {
		if axis.Deferred() || len(axis.Values) == 0 {
			limitations = append(limitations, axis.Name+": axis has no loaded values")
			continue
		}
		base := storybookBase(axis)
		globals.set(axis.Name, map[string]any{"description": "Airframe " + axis.Name, "toolbar": map[string]any{"title": axis.Name, "items": axis.Values, "dynamicTitle": true}})
		initial.set(axis.Name, base)
		plans, others, warnings, err := storybookAxis(axis)
		if err != nil {
			return nil, err
		}
		modes.set(axis.Name, plans)
		alternatives = append(alternatives, others...)
		limitations = append(limitations, warnings...)
	}
	var b strings.Builder
	b.WriteString("// " + header(p) + "\n\n")
	for _, field := range []struct {
		declaration string
		value       any
	}{
		{"export const globalTypes", globals},
		{"export const initialGlobals", initial},
		{"export const limitations", limitations},
		{"const modeActions: Record<string, Record<string, ModeAction>>", modes},
		{"const modeAlternatives: ModeAction[]", alternatives},
	} {
		data, err := json.MarshalIndent(field.value, "", "  ")
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(&b, "%s = %s;\n\n", field.declaration, data)
	}
	b.WriteString(storybookRuntime)
	return map[string][]byte{destination: []byte(b.String())}, nil
}

func storybookBase(axis config.Axis) string {
	if axis.Base != "" {
		return axis.Base
	}
	return axis.Values[0]
}

type storybookMedia struct {
	value    string
	compound string
}

// storybookAxis is the action that selects each value, and the actions of the
// other supported selectors for it. Those are never applied, but a page that
// starts with one would otherwise keep its mode whatever the toolbar says.
func storybookAxis(axis config.Axis) (map[string]storybookAction, []storybookAction, []string, error) {
	plans := make(map[string]storybookAction, len(axis.Values))
	var alternatives []storybookAction
	var limitations []string
	var media []storybookMedia
	base := storybookBase(axis)
	for _, value := range axis.Values {
		plans[value] = emptyStorybookAction()
		if axis.Web.Attr == "" && len(axis.Web.Selectors[value]) == 0 {
			if value != base {
				limitations = append(limitations, axis.Name+":"+value+": has no web selector")
			}
			continue
		}
		choices, err := options(axis, value)
		if err != nil {
			return nil, nil, nil, err
		}
		found := false
		for _, choice := range choices {
			if len(choice.media) != 0 {
				media = append(media, storybookMedia{value, choice.compound})
				continue
			}
			action, ok := storybookCompound(choice.compound)
			switch {
			case !ok:
			case found:
				alternatives = append(alternatives, action)
			default:
				plans[value] = action
				found = true
			}
		}
		if !found {
			limitations = append(limitations, axis.Name+":"+value+": requires a supported root selector or browser media emulation")
		}
	}
	for _, fallback := range media {
		if !storybookSuppressMedia(axis, fallback, plans) {
			limitations = append(limitations, axis.Name+":"+fallback.value+": media fallback may remain active in other toolbar modes; emulate it in the browser")
		}
	}
	return plans, alternatives, limitations, nil
}

// storybookSuppressMedia recognizes the explicit guard used by CSS's web.also
// and by an authored media selector. Other media queries depend on the browser.
func storybookSuppressMedia(axis config.Axis, media storybookMedia, plans map[string]storybookAction) bool {
	compound, ok := strings.CutPrefix(media.compound, ":not(")
	if !ok || !strings.HasSuffix(compound, ")") {
		return false
	}
	compound = strings.TrimSuffix(compound, ")")
	match := storybookAttribute.FindStringSubmatch(compound)
	if match == nil || match[0] != compound {
		return false
	}
	name, guard := storybookAttributeValue(match)
	presence := !strings.Contains(compound, "=")
	if presence && name != axis.Web.Attr {
		return false
	}
	if !presence && guard != storybookBase(axis) {
		return false
	}
	all := true
	for _, value := range axis.Values {
		if value == media.value {
			continue
		}
		action := plans[value]
		if prior, exists := action.Attributes[name]; exists {
			if !presence && prior != guard {
				all = false
			}
			continue
		}
		if presence {
			action.Attributes[name] = value
		} else {
			action.Attributes[name] = guard
		}
	}
	return all
}

func storybookAttributeValue(match []string) (string, string) {
	return strings.ToLower(match[1]), match[2] + match[3] + match[4]
}

// storybookCompound compiles only positive root classes and data attributes.
// A partial parse never authorizes part of an unsupported selector.
func storybookCompound(compound string) (storybookAction, bool) {
	action := emptyStorybookAction()
	for compound != "" {
		if class := storybookClass.FindStringSubmatch(compound); class != nil {
			if !slices.Contains(action.Classes, class[1]) {
				action.Classes = append(action.Classes, class[1])
			}
			compound = strings.TrimPrefix(compound, class[0])
			continue
		}
		attribute := storybookAttribute.FindStringSubmatch(compound)
		if attribute == nil {
			return storybookAction{}, false
		}
		name, value := storybookAttributeValue(attribute)
		if prior, exists := action.Attributes[name]; exists && prior != value {
			return storybookAction{}, false
		}
		action.Attributes[name] = value
		if !strings.Contains(attribute[0], "=") && !slices.Contains(action.Presence, name) {
			action.Presence = append(action.Presence, name)
		}
		compound = strings.TrimPrefix(compound, attribute[0])
	}
	return action, true
}
