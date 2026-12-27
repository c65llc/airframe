---
title: "component-unruled"
description: "A component, or a retired treatment's ruling, does not answer to a ruled Gantry ruling: it is missing, malformed, unknown or not ruled."
---

# component-unruled

<p class="rule-meta" data-rule-severity="error" data-rule-since="v0.7.0">Default severity: <strong>error</strong> · since v0.7.0</p>

A component, or a retired treatment's ruling, does not answer to a ruled Gantry ruling: it is missing, malformed, unknown or not ruled.

## Why

A component with no ruling is not in the system. `ruling: "@ruling:<id>"` names the design decision a component answers to, so nobody ships a box the design never agreed to. When the repository has a Gantry project (a `gantry.yaml` next to `airframe.yaml`, or the one the `gantry:` key names), the reference is resolved against its `rulings/<id>.md` front matter: the ruling must exist and its `status` must be `ruled`. When that `gantry.yaml` extends a Gantry base, the base's rulings count too, read from the copy `gantry extends vendor` keeps in `.gantry/base/<name>/`; a ruling of the project's own wins over a base ruling with the same id. A `proposed` ruling is not yet ruled, and a `superseded` one names the ruling that replaced it. With no Gantry project the check is syntax only, and lint says so: the rule's tally line reads `component-unruled  N components and retired treatments (note: rulings checked for syntax only: no gantry.yaml to resolve them against)`, and the gate's check for it carries the same `note`, so a clean run does not read as every ruling resolved. A component that lists several rulings (`ruling: ["@ruling:a", "@ruling:b"]`) has each checked on its own, and a finding names the one at fault by its index (`ruling.1`). A `retired.yaml` entry's optional `ruling` is checked the same way, and a ruling record that cannot be read is reported here, at the record. Every `.md` file directly in `rulings/` is a ruling record, as it is to Gantry, so a `README.md` there is reported too.

## Fix

Add the component's ruling, or correct its spelling (`@ruling:` then a-z, 0-9 and `-`). Point a superseded ruling at its replacement, rule a proposed one in Gantry, or fix the ruling record the finding names. Keep notes that are not rulings, such as a README, out of `rulings/`.

## Example

```yaml
# design-system/components/tabstrip.yaml
id: tabstrip
ruling: "@ruling:old-tabs"   # component-unruled: superseded by tab-strip
tokens: [tabstrip-h]
owners: [web/src/tabstrip/**]
```
