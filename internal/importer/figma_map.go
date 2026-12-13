// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package importer

import (
	"fmt"
	"slices"
	"strings"

	"github.com/c65llc/airframe/internal/config"
	"github.com/c65llc/airframe/internal/tokens"
)

type figmaReference struct{ Collection, Name string }
type figmaMappingOptions struct {
	// Identities is the selected Figma file's variable ID to token index.
	// Lock decoding and file selection belong to the caller; IDs from
	// different Figma files must never be combined into this index.
	Identities map[string]string
	Names      map[figmaReference]string
	Modes      map[figmaReference]config.ModeKey
	Tiers      map[figmaReference]string
}
type figmaMappedVariable struct {
	Source                                      figmaVariable
	Collection, File, Token, Alias, Tier, Match string
	Mode, Context                               config.ModeKey
	TierInferred                                bool
}
type figmaMapping struct{ Records []figmaMappedVariable }

// mapFigma prepares source-to-token/context records without changing the
// source or project. Value conversion and contextual graph validation must
// succeed later, before a mapping is offered as a writable import plan.
func mapFigma(cfg *config.Config, existing *tokens.Set, document *figmaDocument, options figmaMappingOptions) (*figmaMapping, error) {
	if cfg == nil || document == nil {
		return nil, &FigmaError{Problem: "mapping needs a loaded project config and native export"}
	}
	known := map[string]*tokens.Token{}
	if existing != nil {
		known = existing.Tokens
	}
	result := &figmaMapping{}
	modeCounts := map[string]int{}
	aliasVariables := map[figmaReference]bool{}
	for _, mode := range document.Modes {
		modeCounts[mode.Collection]++
		for _, variable := range mode.Variables {
			reference := figmaReference{mode.Collection, variable.Name}
			if variable.Alias != nil {
				aliasVariables[reference] = true
			}
		}
	}
	names := map[figmaReference]string{}
	claims := map[string]figmaReference{}
	identities := map[string]figmaReference{}
	variableIDs := map[figmaReference]string{}
	cells := map[struct {
		name string
		mode config.ModeKey
	}]bool{}
	for _, mode := range document.Modes {
		context, err := figmaMapMode(cfg, mode, modeCounts[mode.Collection], options.Modes)
		if err != nil {
			return nil, err
		}
		selector := figmaSelector(cfg, context)
		for _, variable := range mode.Variables {
			reference := figmaReference{mode.Collection, variable.Name}
			fail := func(problem string) (*figmaMapping, error) {
				return nil, &FigmaError{File: mode.File, Token: variable.Name, Problem: problem}
			}
			id := variable.Metadata.VariableID
			if id != "" {
				if previous, ok := identities[id]; ok && previous != reference {
					return fail("variable ID " + id + " belongs to more than one source variable; correct the identity metadata")
				}
				if previous := variableIDs[reference]; previous != "" && previous != id {
					return fail("variable ID changes between modes; export the same variable in every mode")
				}
				identities[id] = reference
				variableIDs[reference] = id
			}
			name, match := "", "name"
			if locked, ok := options.Identities[id]; id != "" && ok {
				if known[locked] == nil {
					return fail("locked token " + locked + " no longer exists; fix the selected Figma lock mapping")
				}
				name, match = locked, "lock"
			} else if web := figmaWebName(variable.Metadata.CodeSyntax["WEB"]); web != "" {
				name, match = web, "WEB"
			} else if explicit, ok := options.Names[reference]; ok {
				name, match = explicit, "explicit"
			} else {
				name = strings.ReplaceAll(variable.Name, "/", "-")
			}
			if len(name) > figmaPathByteLimit {
				return fail("mapped token name exceeds4096 bytes; choose a shorter canonical name")
			}
			if !tokens.ValidName(name) {
				return fail(fmt.Sprintf("mapped token name %q is invalid; supply an explicit lowercase kebab-case name", name))
			}
			if previous, ok := names[reference]; ok && previous != name {
				return fail("variable maps to different token names across modes; fix its identity or WEB metadata")
			}
			if previous, ok := claims[name]; ok && previous != reference {
				return fail("more than one source variable maps to token " + name + "; supply distinct explicit names")
			}
			names[reference], claims[name] = name, reference
			cell := struct {
				name string
				mode config.ModeKey
			}{name, selector}
			if cells[cell] {
				return fail("more than one source value maps to token " + name + " in mode " + string(selector) + "; correct the mode mapping")
			}
			cells[cell] = true
			tier, inferred := "", false
			if explicit, ok := options.Tiers[reference]; ok {
				tier = explicit
			} else if token := known[name]; token != nil {
				tier = token.Tier
			} else if aliasVariables[reference] {
				tier, inferred = "semantic", true
			} else {
				tier, inferred = "primitive", true
			}
			if _, ok := cfg.Tiers[tier]; !ok {
				return fail("tier " + tier + " is not configured; supply a tier mapping from airframe.yaml")
			}
			result.Records = append(result.Records, figmaMappedVariable{Source: variable, Collection: mode.Collection, File: mode.File, Token: name, Tier: tier, Match: match, Mode: selector, Context: context, TierInferred: inferred})
		}
	}
	if len(result.Records) == 0 {
		return nil, &FigmaError{Problem: "no variables to map; select a collection export containing variables"}
	}
	// Resolve references after every name has been claimed, so native
	// collection import order never affects alias identity.
	for index := range result.Records {
		record := &result.Records[index]
		if alias := record.Source.Alias; alias != nil {
			target := names[figmaReference{alias.Collection, alias.Name}]
			if target == "" {
				// Airframe's export writes a combined collection's folder
				// with an ASCII x, while aliases name the collection itself.
				target = names[figmaReference{figmaASCIIFolder(alias.Collection), alias.Name}]
			}
			if target == "" && record.Source.Metadata.AliasData != nil {
				id := record.Source.Metadata.AliasData.VariableID
				if locked, ok := options.Identities[id]; id != "" && ok {
					if known[locked] == nil {
						return nil, &FigmaError{File: record.File, Token: record.Source.Name, Problem: "locked token " + locked + " no longer exists; fix the selected Figma lock mapping"}
					}
					target = locked
				}
			}
			if target == "" {
				candidate, explicit := options.Names[figmaReference{alias.Collection, alias.Name}]
				if !explicit {
					candidate = strings.ReplaceAll(alias.Name, "/", "-")
				}
				if known[candidate] != nil {
					target = candidate
				}
			}
			if target == "" {
				return nil, &FigmaError{File: record.File, Token: record.Source.Name, Problem: "alias target " + alias.Collection + "/" + alias.Name + " is missing; include its collection or supply its existing token"}
			}
			record.Alias = target
		}
	}
	return result, nil
}

func figmaMapMode(cfg *config.Config, mode figmaMode, count int, explicit map[figmaReference]config.ModeKey) (config.ModeKey, error) {
	fail := func(problem string, cause error) (config.ModeKey, error) {
		return "", &FigmaError{File: mode.File, Problem: mode.Collection + "/" + mode.Name + ": " + problem, Cause: cause}
	}
	if key, ok := explicit[figmaReference{mode.Collection, mode.Name}]; ok {
		canonical, err := cfg.ParseModeKey(string(key))
		if err != nil {
			return fail("invalid explicit mode mapping; name configured axes and values", err)
		}
		return canonical, nil
	}
	// Value is the native neutral mode; its collection name does not
	// turn it into an axis value. An explicit mapping above still wins.
	if count == 1 && mode.Name == "Value" {
		return "", nil
	}
	collectionParts := figmaCollectionAxes(mode.Collection)
	values := strings.Split(mode.Name, " + ")
	if len(collectionParts) == len(values) {
		pairs := make([]string, 0, len(values))
		for index, part := range collectionParts {
			axisName := ""
			for _, axis := range cfg.Axes {
				if strings.EqualFold(part, axis.Name) {
					if axisName != "" {
						return fail("ambiguous collection axis; supply an explicit mode mapping", nil)
					}
					axisName = axis.Name
				}
			}
			if axisName == "" {
				pairs = nil
				break
			}
			pairs = append(pairs, axisName+":"+values[index])
		}
		if len(pairs) > 0 {
			key, err := cfg.ParseModeKey(strings.Join(pairs, "+"))
			if err != nil {
				return fail("mode does not name configured axis values; supply an explicit mode mapping", err)
			}
			return key, nil
		}
	}
	return fail("cannot map mode; supply an explicit collection/mode mapping to configured axis values", nil)
}

// figmaSelector removes base constraints for canonical default/mode values;
// Context still retains every source axis for the later equivalence proof.
func figmaSelector(cfg *config.Config, key config.ModeKey) config.ModeKey {
	pairs := []string{}
	context := key.Context()
	for _, axis := range cfg.Axes {
		value, ok := context[axis.Name]
		if !ok {
			continue
		}
		base := axis.Base
		if base == "" && len(axis.Values) > 0 {
			base = axis.Values[0]
		}
		if value != base {
			pairs = append(pairs, axis.Name+":"+value)
		}
	}
	// Preserve the canonical ordering without parsing a second time.
	slices.Sort(pairs)
	return config.ModeKey(strings.Join(pairs, "+"))
}

// figmaWebName accepts only the canonical name expression; arbitrary Dev
// Mode code and CSS fallback expressions leave explicit/name mapping usable.
func figmaWebName(syntax string) string {
	if strings.HasPrefix(syntax, "var(--") && strings.HasSuffix(syntax, ")") {
		name := strings.TrimSuffix(strings.TrimPrefix(syntax, "var(--"), ")")
		if tokens.ValidName(name) {
			return name
		}
	}
	return ""
}

// figmaCollectionAxes splits a combined collection's name into its axes:
// on " × " as Figma names it, or on " x " as Airframe's export writes its
// folder (Go module zips refuse ×). A name that splits on neither is one
// part. The collection keeps its name as read; only axis matching uses
// the split.
func figmaCollectionAxes(collection string) []string {
	if parts := strings.Split(collection, " × "); len(parts) > 1 {
		return parts
	}
	return strings.Split(collection, " x ")
}

// figmaASCIIFolder is the folder Airframe's export writes collection in.
func figmaASCIIFolder(collection string) string {
	return strings.ReplaceAll(collection, " × ", " x ")
}
