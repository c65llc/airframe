// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package figmarest

import (
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"unicode/utf8"
)

// PushBindings maps desired identities to observations from the selected
// Figma file's lock. Modes are keyed by desired collection, then desired mode.
type PushBindings struct {
	CollectionIDs map[string]string
	ModeIDs       map[string]map[string]string
	VariableIDs   map[string]string
}

// CollectionChange is a Variables API collection creation or update.
type CollectionChange struct {
	Action        string `json:"action"`
	ID            string `json:"id"`
	Name          string `json:"name,omitempty"`
	InitialModeID string `json:"initialModeId,omitempty"`
	Hidden        *bool  `json:"hiddenFromPublishing,omitempty"`
}

// ModeChange is a Variables API mode creation or update.
type ModeChange struct {
	Action       string `json:"action"`
	ID           string `json:"id"`
	Name         string `json:"name"`
	CollectionID string `json:"variableCollectionId"`
}

// VariableChange is a Variables API variable creation or update.
// Pointer metadata fields distinguish omitting a field from clearing it.
type VariableChange struct {
	Action       string             `json:"action"`
	ID           string             `json:"id"`
	Name         string             `json:"name,omitempty"`
	CollectionID string             `json:"variableCollectionId,omitempty"`
	ResolvedType string             `json:"resolvedType,omitempty"`
	Description  *string            `json:"description,omitempty"`
	Hidden       *bool              `json:"hiddenFromPublishing,omitempty"`
	Scopes       *[]string          `json:"scopes,omitempty"`
	CodeSyntax   *map[string]string `json:"codeSyntax,omitempty"`
}

// ValueChange sets the typed REST value of one variable's mode.
type ValueChange struct {
	VariableID string          `json:"variableId"`
	ModeID     string          `json:"modeId"`
	Value      json.RawMessage `json:"value"`
}

// PushPlan is a deterministic, non-deleting Variables REST batch and its
// identity assignments. The identity maps are local bookkeeping, not API fields.
type PushPlan struct {
	Collections   []CollectionChange           `json:"variableCollections,omitempty"`
	Modes         []ModeChange                 `json:"variableModes,omitempty"`
	Variables     []VariableChange             `json:"variables,omitempty"`
	Values        []ValueChange                `json:"variableModeValues,omitempty"`
	CollectionIDs map[string]string            `json:"-"`
	ModeIDs       map[string]map[string]string `json:"-"`
	VariableIDs   map[string]string            `json:"-"`
}

// Empty reports whether the plan would write anything remotely.
func (p *PushPlan) Empty() bool {
	return len(p.Collections)+len(p.Modes)+len(p.Variables)+len(p.Values) == 0
}

// Payload returns the exact JSON body, enforcing the provider's batch limit.
func (p *PushPlan) Payload() (json.RawMessage, error) {
	payload, err := json.Marshal(p)
	if err != nil || len(payload) > maxBatchBytes {
		return nil, fmt.Errorf("Figma push plan cannot be encoded within 4 MB. Narrow the collection selection and retry")
	}
	return payload, nil
}

// PlanPush compares a desired local projection with a validated native inventory.
// Desired IDs are stable local reference keys, including those used by aliases.
// Explicit observed bindings take precedence over matching collection, mode and
// variable names. Optional ownership selects desired collection names. The
// planner never changes remote collections, immutable types or unrelated records,
// and returns no partial plan on failure.
func PlanPush(desired, current *Inventory, bindings PushBindings, owned []string) (*PushPlan, error) {
	if desired == nil || current == nil {
		return nil, fmt.Errorf("Figma push needs the desired projection and current inventory. Read both before retrying")
	}
	if err := desired.validate(); err != nil {
		return nil, err
	}
	if err := current.validate(); err != nil {
		return nil, err
	}
	selected, err := selectedPushCollections(desired, owned)
	if err != nil {
		return nil, err
	}
	plan := &PushPlan{
		CollectionIDs: map[string]string{},
		ModeIDs:       map[string]map[string]string{},
		VariableIDs:   map[string]string{},
	}
	if len(selected) == 0 {
		return plan, nil
	}
	names := make([]string, 0, len(selected))
	for _, id := range selected {
		names = append(names, desired.Collections[id].Name)
	}
	// Apply the adapter's existing typed value, alias and selected-collection
	// validation before building any operation.
	if _, err := desired.NativeSnapshot(names); err != nil {
		return nil, err
	}
	planner := pushPlanner{plan: plan, desired: desired, current: current, bindings: bindings, occupied: currentIDs(current), matched: map[string]bool{}, ownership: owned}
	for _, id := range selected {
		if err := planner.collection(desired.Collections[id]); err != nil {
			return nil, err
		}
	}
	for _, id := range selected {
		if err := planner.variables(desired.Collections[id]); err != nil {
			return nil, err
		}
	}
	for _, id := range selected {
		if err := planner.values(desired.Collections[id]); err != nil {
			return nil, err
		}
	}
	if _, err := plan.Payload(); err != nil {
		return nil, err
	}
	return plan, nil
}

func selectedPushCollections(desired *Inventory, owned []string) ([]string, error) {
	selected := []string{}
	names := map[string]bool{}
	for _, id := range slices.Sorted(maps.Keys(desired.Collections)) {
		collection := desired.Collections[id]
		if len(owned) > 0 && !slices.Contains(owned, collection.Name) {
			continue
		}
		if collection.Remote || collection.Deleted || collection.Extension {
			return nil, fmt.Errorf("selected collection %q is not an ordinary local collection. Adjust the projection and retry", collection.Name)
		}
		selected = append(selected, id)
		names[collection.Name] = true
	}
	for _, name := range owned {
		if !names[name] {
			return nil, fmt.Errorf("selected collection %q is absent from the project projection. Select an emitted collection", name)
		}
	}
	return selected, nil
}

type pushPlanner struct {
	plan             *PushPlan
	desired, current *Inventory
	bindings         PushBindings
	occupied         map[string]bool
	matched          map[string]bool
	ownership        []string
	serial           int
}

func currentIDs(inventory *Inventory) map[string]bool {
	ids := map[string]bool{}
	for id, collection := range inventory.Collections {
		ids[id] = true
		for _, mode := range collection.Modes {
			ids[mode.ID] = true
		}
	}
	for id := range inventory.Variables {
		ids[id] = true
	}
	return ids
}

func (p *pushPlanner) temporary(kind string) string {
	for {
		p.serial++
		id := fmt.Sprintf("airframe_%s_%d", kind, p.serial)
		if !p.occupied[id] {
			p.occupied[id] = true
			return id
		}
	}
}

func (p *pushPlanner) collection(desired Collection) error {
	actual, err := p.matchCollection(desired)
	if err != nil {
		return err
	}
	id := actual.ID
	initial := ""
	if id == "" {
		id, initial = p.temporary("collection"), p.temporary("mode")
		p.plan.Collections = append(p.plan.Collections, CollectionChange{Action: "CREATE", ID: id, Name: desired.Name, InitialModeID: initial, Hidden: &desired.Hidden})
	} else {
		change := CollectionChange{Action: "UPDATE", ID: id}
		if actual.Name != desired.Name {
			change.Name = desired.Name
		}
		if actual.Hidden != desired.Hidden {
			change.Hidden = &desired.Hidden
		}
		if change.Name != "" || change.Hidden != nil {
			p.plan.Collections = append(p.plan.Collections, change)
		}
	}
	p.plan.CollectionIDs[desired.ID] = id
	p.plan.ModeIDs[desired.ID] = map[string]string{}
	newModes := len(actual.Modes)
	usedModes := map[string]bool{}
	for _, mode := range desired.Modes {
		modeID, change, err := p.matchMode(desired, mode, actual, id, initial)
		if err != nil {
			return err
		}
		if usedModes[modeID] {
			return fmt.Errorf("collection %q maps multiple desired modes to one native identity. Correct its mode bindings", desired.Name)
		}
		usedModes[modeID] = true
		p.plan.ModeIDs[desired.ID][mode.ID] = modeID
		if change != nil {
			if !utf8.ValidString(change.Name) || utf8.RuneCountInString(change.Name) > 40 {
				return fmt.Errorf("mode %q in %q must have at most 40 characters for a Figma Variables write. Shorten the mode name and retry", mode.Name, desired.Name)
			}
			p.plan.Modes = append(p.plan.Modes, *change)
			if change.Action == "CREATE" {
				newModes++
			}
		}
	}
	if actual.ID == "" {
		newModes++ // the API creates the initial mode with the collection
	}
	if newModes > 40 {
		return fmt.Errorf("collection %q would exceed 40 modes. Reduce its modes before retrying", desired.Name)
	}
	return nil
}

func (p *pushPlanner) matchCollection(desired Collection) (Collection, error) {
	var actual Collection
	locked := p.bindings.CollectionIDs[desired.ID]
	if locked != "" {
		actual = p.current.Collections[locked]
		if actual.ID != locked {
			return Collection{}, fmt.Errorf("collection %q has a missing recorded identity. Refresh the identity lock", desired.Name)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(p.current.Collections)) {
		other := p.current.Collections[id]
		if !strings.EqualFold(other.Name, desired.Name) {
			continue
		}
		if other.ID != id || other.Remote || other.Deleted || other.Extension {
			return Collection{}, fmt.Errorf("collection name %q belongs to an unavailable native collection. Select a distinct local collection", desired.Name)
		}
		if actual.ID != "" && actual.ID != id {
			return Collection{}, fmt.Errorf("collection name %q collides with another native identity. Rename it or correct the lock", desired.Name)
		}
		actual = other
	}
	if actual.ID != "" {
		if len(p.ownership) > 0 && !slices.Contains(p.ownership, actual.Name) {
			return Collection{}, fmt.Errorf("collection %q resolves to a name outside the configured ownership. Review the ownership and recorded identity", desired.Name)
		}
		if actual.Remote || actual.Deleted || actual.Extension || p.matched[actual.ID] {
			return Collection{}, fmt.Errorf("collection %q has an unavailable or repeated native identity. Select distinct local collections", desired.Name)
		}
		p.matched[actual.ID] = true
	}
	return actual, nil
}

func (p *pushPlanner) matchMode(collection Collection, mode Mode, actual Collection, collectionID, initial string) (string, *ModeChange, error) {
	locked := p.bindings.ModeIDs[collection.ID][mode.ID]
	var found Mode
	for _, candidate := range actual.Modes {
		if candidate.ID == locked || strings.EqualFold(candidate.Name, mode.Name) {
			if found.ID != "" && found.ID != candidate.ID {
				return "", nil, fmt.Errorf("mode %q in %q has conflicting name and identity. Correct its binding", mode.Name, collection.Name)
			}
			found = candidate
		}
	}
	if locked != "" && found.ID != locked {
		return "", nil, fmt.Errorf("mode %q in %q has a missing recorded identity. Refresh its lock", mode.Name, collection.Name)
	}
	if mode.ID == collection.DefaultModeID {
		if actual.ID == "" {
			return initial, &ModeChange{Action: "UPDATE", ID: initial, Name: mode.Name, CollectionID: collectionID}, nil
		}
		if found.ID != actual.DefaultModeID {
			return "", nil, fmt.Errorf("collection %q has a different native default mode. Align the collection before retrying", collection.Name)
		}
	}
	if found.ID == "" {
		id := p.temporary("mode")
		return id, &ModeChange{Action: "CREATE", ID: id, Name: mode.Name, CollectionID: collectionID}, nil
	}
	if found.Name != mode.Name {
		return found.ID, &ModeChange{Action: "UPDATE", ID: found.ID, Name: mode.Name, CollectionID: collectionID}, nil
	}
	return found.ID, nil, nil
}

func (p *pushPlanner) variables(collection Collection) error {
	actualCollection := p.current.Collections[p.plan.CollectionIDs[collection.ID]]
	byName := map[string]Variable{}
	for _, id := range actualCollection.VariableIDs {
		variable := p.current.Variables[id]
		if !variable.Deleted {
			byName[variable.Name] = variable
		}
	}
	count := len(actualCollection.VariableIDs)
	for _, key := range slices.Sorted(slices.Values(collection.VariableIDs)) {
		desired := p.desired.Variables[key]
		if desired.Deleted {
			continue
		}
		actual := byName[desired.Name]
		if locked := p.bindings.VariableIDs[key]; locked != "" {
			bound := p.current.Variables[locked]
			if bound.ID != locked || actual.ID != "" && actual.ID != locked {
				return fmt.Errorf("variable %q has a missing or conflicting recorded identity. Refresh the identity lock", desired.Name)
			}
			actual = bound
		}
		if actual.ID == "" {
			id := p.temporary("variable")
			change := variableMetadata(desired, Variable{})
			change.Action, change.ID, change.Name, change.CollectionID, change.ResolvedType = "CREATE", id, desired.Name, p.plan.CollectionIDs[collection.ID], desired.Type
			p.plan.Variables = append(p.plan.Variables, change)
			p.plan.VariableIDs[key] = id
			count++
			continue
		}
		if actual.Remote || actual.Deleted || actual.CollectionID != actualCollection.ID || p.matched[actual.ID] {
			return fmt.Errorf("variable %q has an unavailable or repeated native identity. Select distinct variables in their original collection", desired.Name)
		}
		if actual.Type != desired.Type {
			return fmt.Errorf("variable %q has a different immutable resolved type. Choose a compatible variable or correct the binding", desired.Name)
		}
		p.matched[actual.ID] = true
		p.plan.VariableIDs[key] = actual.ID
		change := variableMetadata(desired, actual)
		if actual.Name != desired.Name {
			change.Name = desired.Name
		}
		if change.Name != "" || change.Description != nil || change.Hidden != nil || change.Scopes != nil || change.CodeSyntax != nil {
			change.Action, change.ID = "UPDATE", actual.ID
			p.plan.Variables = append(p.plan.Variables, change)
		}
	}
	if count > 5000 {
		return fmt.Errorf("collection %q would exceed 5000 variables. Reduce its contents before retrying", collection.Name)
	}
	return nil
}

func variableMetadata(desired, actual Variable) VariableChange {
	var change VariableChange
	if desired.Description != actual.Description {
		change.Description = &desired.Description
	}
	if desired.Hidden != actual.Hidden {
		change.Hidden = &desired.Hidden
	}
	if desired.Scopes != nil && (actual.Scopes == nil || !slices.Equal(slices.Sorted(slices.Values(desired.Scopes)), slices.Sorted(slices.Values(actual.Scopes)))) {
		scopes := slices.Clone(desired.Scopes)
		change.Scopes = &scopes
	}
	if desired.CodeSyntax != nil && (actual.CodeSyntax == nil || !maps.Equal(desired.CodeSyntax, actual.CodeSyntax)) {
		syntax := maps.Clone(desired.CodeSyntax)
		change.CodeSyntax = &syntax
	}
	return change
}

func (p *pushPlanner) values(collection Collection) error {
	for _, key := range slices.Sorted(slices.Values(collection.VariableIDs)) {
		id := p.plan.VariableIDs[key]
		if id == "" {
			continue
		}
		desired, actual := p.desired.Variables[key], p.current.Variables[id]
		for _, mode := range collection.Modes {
			modeID := p.plan.ModeIDs[collection.ID][mode.ID]
			value := desired.Values[mode.ID]
			if alias := aliasID(value); alias != "" {
				target := p.plan.VariableIDs[alias]
				if target == "" {
					return fmt.Errorf("variable %q has an alias target outside the push plan. Include its collection", desired.Name)
				}
				value, _ = json.Marshal(map[string]string{"type": "VARIABLE_ALIAS", "id": target})
			}
			if equalRESTValue(desired.Type, value, actual.Values[modeID]) {
				continue
			}
			p.plan.Values = append(p.plan.Values, ValueChange{VariableID: id, ModeID: modeID, Value: slices.Clone(value)})
		}
	}
	return nil
}

func equalRESTValue(kind string, desired, actual json.RawMessage) bool {
	if alias := aliasID(desired); alias != "" {
		return alias == aliasID(actual)
	}
	left, validLeft := nativeLiteral(kind, desired)
	right, validRight := nativeLiteral(kind, actual)
	return validLeft && validRight && reflect.DeepEqual(left, right)
}
