// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package wasmbridge

import (
	"encoding/json"
	"errors"

	"github.com/c65llc/airframe/internal/project"
	"github.com/c65llc/airframe/internal/treatment"
)

// RetireTreatmentResult is retireTreatment's value: retired.yaml with
// the treatment added (File and its text in Files) and the uses lint's
// retired-used will then report. A retirement the CLI refuses has
// Refused (its message, which is empty when the project would no longer
// load) and Diagnostics, and no files.
type RetireTreatmentResult struct {
	File        string            `json:"file"`
	Files       map[string]string `json:"files"`
	Uses        []treatment.Use   `json:"uses"`
	Refused     *string           `json:"refused,omitempty"`
	Diagnostics json.RawMessage   `json:"diagnostics"`
}

// runRetireTreatment is `airframe retire --treatment` planned over files.
// Refusals are values, as the CLI prints them and exits 1; only bad
// arguments and I/O are errors.
func runRetireTreatment(f Files, req treatment.Request) (any, error) {
	m, err := f.fs("files")
	if err != nil {
		return nil, err
	}
	res := RetireTreatmentResult{Files: map[string]string{}, Uses: []treatment.Use{}, Diagnostics: lintReport(nil)}
	refuse := func(msg string, ds json.RawMessage) (any, error) {
		res.Refused = &msg
		res.Diagnostics = ds
		return res, nil
	}
	p, ds, err := project.LoadWith(m, baseSource, "")
	if err != nil {
		return nil, err
	}
	if p == nil || hasErrors(ds) {
		return refuse("the project does not load cleanly; fix it first", lintReport(ds))
	}
	pl, err := treatment.Retire(p, req)
	var r *treatment.Refusal
	if errors.As(err, &r) {
		return refuse(r.Msg, lintReport(r.Diagnostics))
	}
	if err != nil {
		return nil, err
	}
	res.File, res.Files, res.Uses = pl.File, stringsOf(pl.Files), pl.Uses
	return res, nil
}
