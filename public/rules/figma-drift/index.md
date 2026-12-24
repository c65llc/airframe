---
title: "figma-drift"
description: "A committed Figma variable snapshot differs from Airframe's exported variables in a mode context, or the snapshot cannot be checked."
---

# figma-drift

<p class="rule-meta" data-rule-severity="warn" data-rule-since="v0.28.0">Default severity: <strong>warn</strong> · since v0.28.0</p>

A committed Figma variable snapshot differs from Airframe's exported variables in a mode context, or the snapshot cannot be checked.

## Why

Airframe and Figma can change independently. A downloaded snapshot makes the
comparison deterministic and allows the lint gate to run offline. The rule uses
the configured Figma platform's filters, mode projection and native comparison
tolerances. Missing and extra variables, changed literal or alias values, and
unresolvable snapshot inputs have named findings. With no snapshot, lint says
that the rule did not apply.

## Fix

Review the named variable and context in the design and the Airframe token.
Refresh the committed native DTCG export from Figma if Airframe is authoritative,
or import and review the intended design change. Never silence a finding by
editing the generated projection alone. If multiple platforms emit Figma, select
one explicitly in `figma.platform`.

## Example

```yaml
figma:
  snapshot: snapshots/figma
  platform: design
```

The snapshot may name a native JSON mode file or an unzipped collection folder
containing the mode JSON files. Lint reports the path it read and how many
variable contexts it examined.
