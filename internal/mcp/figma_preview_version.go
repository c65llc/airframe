// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package mcp

import (
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	hashing "hash"
	"maps"
	"slices"
	"strconv"

	"github.com/c65llc/airframe/internal/importer"
)

type figmaVersionHash struct{ hashing.Hash }

func newFigmaVersionHash(domain string) *figmaVersionHash {
	result := &figmaVersionHash{sha256.New()}
	result.frame([]byte(domain))
	return result
}
func (v *figmaVersionHash) frame(data []byte) {
	var length [8]byte
	binary.BigEndian.PutUint64(length[:], uint64(len(data)))
	// SHA256 Write cannot fail. Framing keeps arbitrary file/option bytes distinct.
	_, _ = v.Write(length[:])
	_, _ = v.Write(data)
}
func (v *figmaVersionHash) files(section string, files map[string][]byte) {
	v.frame([]byte(section))
	v.frame([]byte(strconv.Itoa(len(files))))
	for _, name := range slices.Sorted(maps.Keys(files)) {
		v.frame([]byte(name))
		v.frame(files[name])
	}
}
func (v *figmaVersionHash) record(value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return &importer.FigmaError{Problem: "cannot encode the import preview version", Cause: err, NextStep: "prepare the preview again before applying changes"}
	}
	v.frame(data)
	return nil
}
func (v *figmaVersionHash) version() string { return "sha256:" + hex.EncodeToString(v.Sum(nil)) }

type figmaVersionChoice struct{ Collection, Name, Value []byte }

func figmaReferenceChoices[V ~string](choices map[importer.FigmaReference]V) []figmaVersionChoice {
	refs := slices.Collect(maps.Keys(choices))
	slices.SortFunc(refs, func(a, b importer.FigmaReference) int {
		if order := cmp.Compare(a.Collection, b.Collection); order != 0 {
			return order
		}
		return cmp.Compare(a.Name, b.Name)
	})
	result := make([]figmaVersionChoice, 0, len(refs))
	for _, ref := range refs {
		result = append(result, figmaVersionChoice{[]byte(ref.Collection), []byte(ref.Name), []byte(choices[ref])})
	}
	return result
}

type figmaVersionNamedChoice struct{ Name, Value, Unit []byte }

func figmaIdentityChoices(choices map[string]string) []figmaVersionNamedChoice {
	result := make([]figmaVersionNamedChoice, 0, len(choices))
	for _, name := range slices.Sorted(maps.Keys(choices)) {
		result = append(result, figmaVersionNamedChoice{Name: []byte(name), Value: []byte(choices[name])})
	}
	return result
}
func figmaTypeChoices(choices map[string]importer.FigmaTypeChoice) []figmaVersionNamedChoice {
	result := make([]figmaVersionNamedChoice, 0, len(choices))
	for _, name := range slices.Sorted(maps.Keys(choices)) {
		choice := choices[name]
		result = append(result, figmaVersionNamedChoice{[]byte(name), []byte(choice.Type), []byte(choice.Unit)})
	}
	return result
}

func sealFigmaImportVersion(plan *FigmaImportPlan, input string, options FigmaImportOptions, paths []string) error {
	selected := make([][]byte, 0, len(paths))
	for _, path := range paths {
		selected = append(selected, []byte(path))
	}
	intent := newFigmaVersionHash("airframe-figma-import-intent-v1")
	intent.frame([]byte(input))
	choices := struct {
		Platform, FileKey, Lock []byte
		Paths                   [][]byte
		Names, Modes, Tiers     []figmaVersionChoice
		Types, Identities       []figmaVersionNamedChoice
	}{[]byte(options.Platform), []byte(options.FileKey), options.IdentityLock, selected, figmaReferenceChoices(options.Values.Names), figmaReferenceChoices(options.Values.Modes), figmaReferenceChoices(options.Values.Tiers), figmaTypeChoices(options.Values.Types), figmaIdentityChoices(options.Values.Identities)}
	if err := intent.record(choices); err != nil {
		return err
	}
	if options.Styles != nil && len(options.Styles.Effects)+len(options.Styles.Text) > 0 {
		if err := intent.record(options.Styles); err != nil {
			return err
		}
	}
	plan.intentVersion = intent.version()
	version, err := figmaImportResultVersion(plan)
	if err != nil {
		return err
	}
	plan.PlanVersion, plan.sealedVersion = version, version
	return nil
}

func figmaImportResultVersion(plan *FigmaImportPlan) (string, error) {
	version := newFigmaVersionHash("airframe-figma-import-preview-v1")
	version.frame([]byte(plan.intentVersion))
	version.files("current", plan.Edit.Current)
	version.files("sources", plan.Edit.Sources)
	version.files("outputs", plan.Edit.Outputs)
	version.frame(plan.Edit.Lint)
	report := struct {
		FileKey, Refused, RecordVersion string
		Findings                        []importer.FigmaMetadataFinding
		AdditionalFindings              int
		Proof                           *importer.FigmaValueProof
	}{plan.FileKey, plan.Edit.Refused, plan.Edit.RecordVersion, plan.Findings, plan.AdditionalFindings, plan.Proof}
	if err := version.record(report); err != nil {
		return "", err
	}
	if plan.StyleProof != nil {
		if err := version.record(plan.StyleProof); err != nil {
			return "", err
		}
	}
	version.frame([]byte(strconv.Itoa(len(plan.Mappings))))
	for _, mapping := range plan.Mappings {
		if err := version.record(mapping); err != nil {
			return "", err
		}
	}
	return version.version(), nil
}

// CheckFigmaImportVersion checks a freshly replanned proposal against the version
// returned by an earlier reviewed preview. Empty/mismatched versions, fabricated
// plans and mutated result data return a FigmaError with a recovery step. It reads
// no files and grants no write access. For example, re-run PlanFigmaImport with
// current source/native bytes, then pass its result and the reviewed PlanVersion
// immediately before a root-confined apply. Never reuse an old plan as a replan.
func CheckFigmaImportVersion(fresh *FigmaImportPlan, expected string) error {
	fail := func(problem string) error {
		return &importer.FigmaError{Problem: problem, NextStep: "review a fresh import preview and use its returned plan version"}
	}
	if expected == "" {
		return fail("an import plan version is required before applying changes")
	}
	if fresh == nil || fresh.Edit == nil || fresh.sealedVersion == "" || fresh.intentVersion == "" {
		return fail("the import preview is unavailable")
	}
	if fresh.PlanVersion != fresh.sealedVersion || expected != fresh.sealedVersion {
		return fail("the import preview no longer matches the planned files")
	}
	current, err := figmaImportResultVersion(fresh)
	if err != nil {
		return err
	}
	if current != fresh.sealedVersion {
		return fail("the import preview data changed after planning")
	}
	return nil
}
