// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package figmarest

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPushPlanCreatesCollectionsModesAndCrossCollectionAliases(t *testing.T) {
	desired := pushFixture()
	current := &Inventory{Collections: map[string]Collection{}, Variables: map[string]Variable{}}
	plan, err := PlanPush(desired, current, PushBindings{}, nil)
	require.NoError(t, err)
	require.Len(t, plan.Collections, 2)
	require.Len(t, plan.Modes, 3)
	require.Len(t, plan.Variables, 2)
	require.Len(t, plan.Values, 3)
	for _, collection := range plan.Collections {
		assert.Equal(t, "CREATE", collection.Action)
		assert.NotEmpty(t, collection.InitialModeID)
	}
	aliasValue := map[string]string{}
	require.NoError(t, json.Unmarshal(plan.Values[2].Value, &aliasValue))
	assert.Equal(t, "VARIABLE_ALIAS", aliasValue["type"])
	assert.Equal(t, plan.VariableIDs["primitive"], aliasValue["id"])
	first, err := plan.Payload()
	require.NoError(t, err)
	second, err := PlanPush(pushFixture(), current, PushBindings{}, nil)
	require.NoError(t, err)
	other, err := second.Payload()
	require.NoError(t, err)
	assert.Equal(t, first, other)
	assert.NotContains(t, string(first), "variableIds")
}

func TestPushPlanUpdatesByStoredIdentityAndSkipsUnchangedValues(t *testing.T) {
	desired := pushFixture()
	current := pushFixture()
	// Native IDs stand in for values recorded in a previously observed lock.
	old := current.Variables["primitive"]
	old.Name = "previous-name"
	old.Values["base"] = json.RawMessage(`7`)
	current.Variables["primitive"] = old
	plan, err := PlanPush(desired, current, PushBindings{VariableIDs: map[string]string{"primitive": "primitive"}}, nil)
	require.NoError(t, err)
	require.Empty(t, plan.Collections)
	require.Empty(t, plan.Modes)
	require.Len(t, plan.Variables, 1)
	assert.Equal(t, "UPDATE", plan.Variables[0].Action)
	assert.Equal(t, "primitive", plan.Variables[0].ID)
	assert.Equal(t, "space", plan.Variables[0].Name)
	assert.Empty(t, plan.Variables[0].ResolvedType)
	require.Len(t, plan.Values, 1)
	assert.JSONEq(t, `8`, string(plan.Values[0].Value))

	noop, err := PlanPush(desired, desired, PushBindings{}, nil)
	require.NoError(t, err)
	assert.True(t, noop.Empty())
}

func TestPushPlanRefusesUnavailableIdentityAndOutsideOwnershipAliases(t *testing.T) {
	desired := pushFixture()
	current := pushFixture()
	for _, test := range []struct {
		name     string
		bindings PushBindings
		owned    []string
		want     string
	}{
		{"missing locked variable", PushBindings{VariableIDs: map[string]string{"primitive": "missing"}}, nil, "identity"},
		{"alias excluded by ownership", PushBindings{}, []string{"Theme"}, "alias target"},
		{"missing collection", PushBindings{}, []string{"Missing"}, "selected collection"},
	} {
		t.Run(test.name, func(t *testing.T) {
			plan, err := PlanPush(desired, current, test.bindings, test.owned)
			require.ErrorContains(t, err, test.want)
			assert.Nil(t, plan)
		})
	}
	old := current.Variables["primitive"]
	old.Type = "STRING"
	old.Values["base"] = json.RawMessage(`"8"`)
	current.Variables["primitive"] = old
	_, err := PlanPush(desired, current, PushBindings{}, nil)
	require.ErrorContains(t, err, "resolved type")
}

func pushFixture() *Inventory {
	return &Inventory{
		Collections: map[string]Collection{
			"project-primitives": {ID: "project-primitives", Name: "Primitives", DefaultModeID: "base", Modes: []Mode{{ID: "base", Name: "Value"}}, VariableIDs: []string{"primitive"}},
			"project-theme":      {ID: "project-theme", Name: "Theme", DefaultModeID: "light", Modes: []Mode{{ID: "light", Name: "Light"}, {ID: "dark", Name: "Dark"}}, VariableIDs: []string{"semantic"}},
		},
		Variables: map[string]Variable{
			"primitive": {ID: "primitive", Name: "space", CollectionID: "project-primitives", Type: "FLOAT", Values: map[string]json.RawMessage{"base": json.RawMessage(`8`)}},
			"semantic":  {ID: "semantic", Name: "gap", CollectionID: "project-theme", Type: "FLOAT", Values: map[string]json.RawMessage{"light": json.RawMessage(`12`), "dark": json.RawMessage(`{"type":"VARIABLE_ALIAS","id":"primitive"}`)}},
		},
	}
}

func TestPushPlanCreatesAndUpdatesExplicitMetadata(t *testing.T) {
	current := pushFixture()
	desired := pushFixture()
	variable := desired.Variables["primitive"]
	variable.Description = "spacing"
	variable.Hidden = true
	variable.Scopes = []string{}
	variable.CodeSyntax = map[string]string{"WEB": "--space"}
	desired.Variables["primitive"] = variable

	plan, err := PlanPush(desired, current, PushBindings{}, nil)
	require.NoError(t, err)
	require.Len(t, plan.Variables, 1)
	change := plan.Variables[0]
	require.NotNil(t, change.Description)
	assert.Equal(t, "spacing", *change.Description)
	require.NotNil(t, change.Hidden)
	assert.True(t, *change.Hidden)
	require.NotNil(t, change.Scopes)
	assert.Empty(t, *change.Scopes)
	require.NotNil(t, change.CodeSyntax)
	assert.Equal(t, map[string]string{"WEB": "--space"}, *change.CodeSyntax)
	payload, err := plan.Payload()
	require.NoError(t, err)
	assert.Contains(t, string(payload), `"scopes":[]`)

	variable.CodeSyntax["WEB"] = "changed after planning"
	assert.Equal(t, "--space", (*change.CodeSyntax)["WEB"])

	current.Variables["primitive"] = variable
	variable.Description = ""
	variable.Hidden = false
	variable.CodeSyntax = map[string]string{}
	desired.Variables["primitive"] = variable
	plan, err = PlanPush(desired, current, PushBindings{}, nil)
	require.NoError(t, err)
	payload, err = plan.Payload()
	require.NoError(t, err)
	assert.Contains(t, string(payload), `"description":""`)
	assert.Contains(t, string(payload), `"hiddenFromPublishing":false`)
	assert.Contains(t, string(payload), `"codeSyntax":{}`)
}

func TestPushPlanRenamesRecordedCollectionAndModeAndAddsMissingMode(t *testing.T) {
	desired, current := pushFixture(), pushFixture()
	c := current.Collections["project-theme"]
	c.Name = "Old theme"
	c.Modes[0].Name = "Old light"
	c.Modes = c.Modes[:1]
	current.Collections[c.ID] = c
	v := current.Variables["semantic"]
	delete(v.Values, "dark")
	current.Variables[v.ID] = v
	bindings := PushBindings{CollectionIDs: map[string]string{"project-theme": "project-theme"}, ModeIDs: map[string]map[string]string{"project-theme": {"light": "light"}}}
	plan, err := PlanPush(desired, current, bindings, nil)
	require.NoError(t, err)
	require.Len(t, plan.Collections, 1)
	assert.Equal(t, CollectionChange{Action: "UPDATE", ID: "project-theme", Name: "Theme"}, plan.Collections[0])
	require.Len(t, plan.Modes, 2)
	assert.Equal(t, ModeChange{Action: "UPDATE", ID: "light", Name: "Light", CollectionID: "project-theme"}, plan.Modes[0])
	assert.Equal(t, "CREATE", plan.Modes[1].Action)
	require.Len(t, plan.Values, 1)
	assert.Equal(t, plan.Modes[1].ID, plan.Values[0].ModeID)
}

func TestPushPlanRefusesUnsafeNativeMatches(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*Inventory, *Inventory, *PushBindings)
		want   string
	}{
		{"remote collection", func(_ *Inventory, c *Inventory, _ *PushBindings) {
			v := c.Collections["project-theme"]
			v.Remote = true
			c.Collections[v.ID] = v
			variable := c.Variables["semantic"]
			variable.Remote = true
			c.Variables[variable.ID] = variable
		}, "unavailable"},
		{"missing collection identity", func(_ *Inventory, _ *Inventory, b *PushBindings) {
			b.CollectionIDs = map[string]string{"project-theme": "gone"}
		}, "recorded identity"},
		{"conflicting collection identity", func(_ *Inventory, _ *Inventory, b *PushBindings) {
			b.CollectionIDs = map[string]string{"project-theme": "project-primitives"}
		}, "collides"},
		{"missing mode identity", func(_ *Inventory, _ *Inventory, b *PushBindings) {
			b.ModeIDs = map[string]map[string]string{"project-theme": {"light": "gone"}}
		}, "recorded identity"},
		{"conflicting mode identity", func(_ *Inventory, _ *Inventory, b *PushBindings) {
			b.ModeIDs = map[string]map[string]string{"project-theme": {"light": "dark"}}
		}, "conflicting"},
		{"different default mode", func(_ *Inventory, c *Inventory, _ *PushBindings) {
			v := c.Collections["project-theme"]
			v.DefaultModeID = "dark"
			c.Collections[v.ID] = v
		}, "different native default"},
		{"different collection for variable", func(_ *Inventory, _ *Inventory, b *PushBindings) {
			b.VariableIDs = map[string]string{"primitive": "semantic"}
		}, "conflicting recorded"},
		{"desired local collection is unavailable", func(d *Inventory, _ *Inventory, _ *PushBindings) {
			v := d.Collections["project-theme"]
			v.Remote = true
			d.Collections[v.ID] = v
			variable := d.Variables["semantic"]
			variable.Remote = true
			d.Variables[variable.ID] = variable
		}, "ordinary local"},
		{"invalid desired default", func(d *Inventory, _ *Inventory, _ *PushBindings) {
			v := d.Collections["project-theme"]
			v.DefaultModeID = "gone"
			d.Collections[v.ID] = v
		}, "matching default"},
		{"invalid current default", func(_ *Inventory, c *Inventory, _ *PushBindings) {
			v := c.Collections["project-theme"]
			v.DefaultModeID = "gone"
			c.Collections[v.ID] = v
		}, "matching default"},
		{"remote variable identity", func(d *Inventory, c *Inventory, b *PushBindings) {
			v := d.Variables["primitive"]
			v.Name = "new-name"
			d.Variables[v.ID] = v
			c.Variables["remote"] = Variable{ID: "remote", Remote: true}
			b.VariableIDs = map[string]string{"primitive": "remote"}
		}, "unavailable"},
	} {
		t.Run(test.name, func(t *testing.T) {
			desired, current := pushFixture(), pushFixture()
			bindings := PushBindings{}
			test.change(desired, current, &bindings)
			plan, err := PlanPush(desired, current, bindings, nil)
			require.ErrorContains(t, err, test.want)
			assert.Nil(t, plan)
		})
	}
	_, err := PlanPush(nil, pushFixture(), PushBindings{}, nil)
	require.ErrorContains(t, err, "desired projection")
	empty, err := PlanPush(&Inventory{Collections: map[string]Collection{}, Variables: map[string]Variable{}}, pushFixture(), PushBindings{}, nil)
	require.NoError(t, err)
	assert.True(t, empty.Empty())
}

func TestPushPlanRefusesAnOversizedPayload(t *testing.T) {
	plan := &PushPlan{Values: []ValueChange{{VariableID: "var", ModeID: "mode", Value: json.RawMessage(`"` + strings.Repeat("a", maxBatchBytes) + `"`)}}}
	_, err := plan.Payload()
	require.ErrorContains(t, err, "4 MB")
}

func TestPushPlanUsesTheExactBatchWithTheRecordedTransport(t *testing.T) {
	desired, current := pushFixture(), pushFixture()
	old := current.Variables["primitive"]
	old.Name = "original"
	old.Values["base"] = json.RawMessage(`7`)
	current.Variables["primitive"] = old
	modeCollection := current.Collections["project-theme"]
	modeCollection.Modes = modeCollection.Modes[:1]
	current.Collections[modeCollection.ID] = modeCollection
	semantic := current.Variables["semantic"]
	delete(semantic.Values, "dark")
	current.Variables[semantic.ID] = semantic
	plan, err := PlanPush(desired, current, PushBindings{VariableIDs: map[string]string{"primitive": "primitive"}}, nil)
	require.NoError(t, err)
	payload, err := plan.Payload()
	require.NoError(t, err)
	calls := 0
	client := localClient(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/v1/files/DesignKey/variables", r.URL.Path)
		assert.Equal(t, testToken, r.Header.Get("X-Figma-Token"))
		got, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		assert.Equal(t, []byte(payload), got)
		assert.NotContains(t, string(got), testToken)
		_, _ = io.WriteString(w, `{"status":200,"error":false,"meta":{"tempIdToRealId":{}}}`)
	})
	_, err = client.ApplyVariables(context.Background(), "DesignKey", payload)
	require.NoError(t, err)
	assert.Equal(t, 1, calls)
}

func TestPushPlanMaintainsOwnershipAndTreatsScopesAsASet(t *testing.T) {
	desired, current := pushFixture(), pushFixture()
	variable := desired.Variables["primitive"]
	variable.Scopes = []string{"GAP", "WIDTH_HEIGHT"}
	desired.Variables[variable.ID] = variable
	variable = current.Variables["primitive"]
	variable.Scopes = []string{"WIDTH_HEIGHT", "GAP"}
	current.Variables[variable.ID] = variable
	plan, err := PlanPush(desired, current, PushBindings{}, []string{"Primitives"})
	require.NoError(t, err)
	assert.True(t, plan.Empty())
	c := current.Collections["project-primitives"]
	c.Name = "Previously owned"
	current.Collections[c.ID] = c
	_, err = PlanPush(desired, current, PushBindings{CollectionIDs: map[string]string{"project-primitives": "project-primitives"}}, []string{"Primitives"})
	require.ErrorContains(t, err, "outside the configured ownership")
}

func TestPushPlanPreservesCollectionPublishingVisibility(t *testing.T) {
	desired, current := pushFixture(), pushFixture()
	collection := desired.Collections["project-theme"]
	collection.Hidden = true
	desired.Collections[collection.ID] = collection
	empty := &Inventory{Collections: map[string]Collection{}, Variables: map[string]Variable{}}
	created, err := PlanPush(desired, empty, PushBindings{}, nil)
	require.NoError(t, err)
	createdPayload, err := created.Payload()
	require.NoError(t, err)
	var body struct {
		Collections []CollectionChange `json:"variableCollections"`
	}
	require.NoError(t, json.Unmarshal(createdPayload, &body))
	require.Len(t, body.Collections, 2)
	assert.Equal(t, "Theme", body.Collections[1].Name)
	require.NotNil(t, body.Collections[1].Hidden)
	assert.True(t, *body.Collections[1].Hidden)
	require.NotNil(t, body.Collections[0].Hidden)
	assert.False(t, *body.Collections[0].Hidden)
	updated, err := PlanPush(desired, current, PushBindings{}, nil)
	require.NoError(t, err)
	payload, err := updated.Payload()
	require.NoError(t, err)
	assert.JSONEq(t, `{"variableCollections":[{"action":"UPDATE","id":"project-theme","hiddenFromPublishing":true}]}`, string(payload))
	current.Collections[collection.ID] = collection
	collection.Hidden = false
	desired.Collections[collection.ID] = collection
	updated, err = PlanPush(desired, current, PushBindings{}, nil)
	require.NoError(t, err)
	payload, err = updated.Payload()
	require.NoError(t, err)
	assert.JSONEq(t, `{"variableCollections":[{"action":"UPDATE","id":"project-theme","hiddenFromPublishing":false}]}`, string(payload))
}

func TestPushPlanEnforcesWriteSpecificModeNameLimit(t *testing.T) {
	for _, kind := range []string{"initial mode", "created mode", "renamed mode"} {
		t.Run(kind, func(t *testing.T) {
			desired, current := pushFixture(), pushFixture()
			collection := desired.Collections["project-theme"]
			mode := 1
			bindings := PushBindings{}
			switch kind {
			case "initial mode":
				mode = 0
				current = &Inventory{Collections: map[string]Collection{}, Variables: map[string]Variable{}}
			case "created mode":
				old := current.Collections[collection.ID]
				old.Modes = old.Modes[:1]
				current.Collections[old.ID] = old
				variable := current.Variables["semantic"]
				delete(variable.Values, "dark")
				current.Variables[variable.ID] = variable
			case "renamed mode":
				bindings.ModeIDs = map[string]map[string]string{collection.ID: {"dark": "dark"}}
			}
			collection.Modes[mode].Name = strings.Repeat("a", 41)
			desired.Collections[collection.ID] = collection
			plan, err := PlanPush(desired, current, bindings, nil)
			require.ErrorContains(t, err, "40 characters")
			assert.Nil(t, plan)
			collection.Modes[mode].Name = strings.Repeat("é", 40)
			desired.Collections[collection.ID] = collection
			plan, err = PlanPush(desired, current, bindings, nil)
			require.NoError(t, err)
			assert.False(t, plan.Empty())
		})
	}
}
