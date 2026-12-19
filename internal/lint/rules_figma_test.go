// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

package lint

import (
	"testing"

	"github.com/c65llc/airframe/internal/diag"
	"github.com/c65llc/airframe/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const driftTokens = `{"gap":{"$type":"number","$value":4,"$extensions":{"com.c65llc.airframe":{"tier":"primitive"}}}}`
const driftSnapshotMode = `{"gap":{"$type":"number","$value":4},"$extensions":{"com.figma.modeName":"Value"}}`

func driftFixture(snapshot string) project.MemFS {
	return project.MemFS{"airframe.yaml": "version: 1\ncontent: ds\n" + snapshot, "ds/gap.tokens.json": driftTokens, "snapshot/Primitives/Value.tokens.json": driftSnapshotMode}
}

func TestFigmaDriftRuleTalliesConfiguredSnapshot(t *testing.T) {
	files := driftFixture("figma:\n  snapshot: snapshot\n")
	res := lintFS(t, files, Options{})
	assert.Empty(t, byRule(res.Diagnostics, "figma-drift"))
	tally := tallyOf(res, "figma-drift")
	assert.Empty(t, tally.NotApplicable)
	assert.Equal(t, 1, tally.Items)
	assert.Equal(t, 1, tally.Files)
	assert.Contains(t, tally.Note, "snapshot")

	files["snapshot/Primitives/Value.tokens.json"] = `{"gap":{"$type":"number","$value":5},"extra":{"$type":"number","$value":1},"$extensions":{"com.figma.modeName":"Value"}}`
	findings := byRule(lintFS(t, files, Options{}).Diagnostics, "figma-drift")
	require.Len(t, findings, 2)
	for _, finding := range findings {
		assert.Equal(t, diag.Warn, finding.Severity)
		assert.Equal(t, "snapshot/Primitives/Value.tokens.json", finding.File)
		assert.Contains(t, finding.Message, finding.Token)
	}
	for _, finding := range byRule(lintFS(t, files, Options{Strict: true}).Diagnostics, "figma-drift") {
		assert.Equal(t, diag.Error, finding.Severity)
	}
}

func TestFigmaDriftRuleNeverHidesMissingOrMalformedSnapshot(t *testing.T) {
	files := driftFixture("")
	res := lintFS(t, files, Options{})
	assert.Contains(t, tallyOf(res, "figma-drift").NotApplicable, "no figma.snapshot")
	assert.Empty(t, byRule(res.Diagnostics, "figma-drift"))
	files["airframe.yaml"] += "figma:\n  snapshot: missing\n"
	res = lintFS(t, files, Options{})
	finding := byRule(res.Diagnostics, "figma-drift")
	require.Len(t, finding, 1)
	assert.Contains(t, finding[0].Message, "missing")
	assert.Empty(t, tallyOf(res, "figma-drift").NotApplicable)
	files["airframe.yaml"] = "version: 1\ncontent: ds\nfigma:\n  snapshot: snapshot\n  platform: unknown\n"
	finding = byRule(lintFS(t, files, Options{}).Diagnostics, "figma-drift")
	require.Len(t, finding, 1)
	assert.Contains(t, finding[0].Message, "unknown")
}

func TestFigmaSnapshotInsideContentIsNotAuthoredTokenSource(t *testing.T) {
	files := driftFixture("figma:\n  snapshot: ds/snapshot\n")
	files["ds/snapshot/Primitives/Value.tokens.json"] = driftSnapshotMode
	p, diagnostics, err := project.Load(files)
	require.NoError(t, err)
	require.Empty(t, diagnostics)
	assert.Equal(t, []string{"ds/gap.tokens.json"}, p.TokenFiles)
}

func TestFigmaDriftHonorsReasonedTokenExemptions(t *testing.T) {
	files := driftFixture("figma:\n  snapshot: snapshot\n")
	files["ds/gap.tokens.json"] = `{"gap":{"$type":"number","$value":4,"$extensions":{"com.c65llc.airframe":{"tier":"primitive","exempt":{"figma-drift":"approved design divergence"}}}}}`
	files["snapshot/Primitives/Value.tokens.json"] = `{"gap":{"$type":"number","$value":5},"extra":{"$type":"number","$value":1},"$extensions":{"com.figma.modeName":"Value"}}`
	res := lintFS(t, files, Options{Strict: true})
	findings := byRule(res.Diagnostics, "figma-drift")
	require.Len(t, findings, 1)
	assert.Equal(t, "extra", findings[0].Token)
	assert.Equal(t, diag.Error, findings[0].Severity)
	assert.Equal(t, []Exemption{{Rule: "figma-drift", File: "ds/gap.tokens.json", Line: 1, Marker: "exempt", Reason: "approved design divergence"}}, res.Exemptions)

	files["snapshot/Primitives/Value.tokens.json"] = driftSnapshotMode
	res = lintFS(t, files, Options{})
	assert.Empty(t, byRule(res.Diagnostics, "figma-drift"))
	assert.Empty(t, res.Exemptions, "do not report exemptions that suppressed no finding")

	files["airframe.yaml"] = "version: 1\ncontent: ds\nfigma:\n  snapshot: missing\n"
	res = lintFS(t, files, Options{})
	assert.Len(t, byRule(res.Diagnostics, "figma-drift"), 1)
	assert.Empty(t, res.Exemptions, "snapshot failures have no token exemption")
}

func TestFigmaDriftEmptyExemptionReasonDoesNotSuppress(t *testing.T) {
	files := driftFixture("figma:\n  snapshot: snapshot\n")
	files["ds/gap.tokens.json"] = `{"gap":{"$type":"number","$value":4,"$extensions":{"com.c65llc.airframe":{"tier":"primitive","exempt":{"figma-drift":" "}}}}}`
	files["snapshot/Primitives/Value.tokens.json"] = `{"gap":{"$type":"number","$value":5},"$extensions":{"com.figma.modeName":"Value"}}`
	res := lintFS(t, files, Options{})
	assert.Len(t, byRule(res.Diagnostics, "figma-drift"), 1)
	assert.Len(t, byRule(res.Diagnostics, "exemption-without-reason"), 1)
	assert.Empty(t, res.Exemptions)
}
