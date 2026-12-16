# Native contract assignment validation

- **Status:** Proposed
- **Date:** 2026-12-15
- **Related:** #297, c65llc/corten#4, c65llc/corten#9

Export an additive, Corten-independent Swift and Kotlin assignment resolver for
runtime hosts. Existing typed constructors and preset APIs stay source-compatible.
The resolver accepts a complete ordered assignment list: absence restores authored
defaults, a typed preset applies before explicit values, and explicit defaults remain
present in the caller-owned list. Return a fresh record; refuse the whole request
before a host mutates native views.

Support exactly the schema's boolean, integer, string and enum property types.
Reject duplicate/unknown properties, wrong types, invalid enum members, integers
outside the shared exact JSON range (±9007199254740991), and authored minimum
violations. Match identifiers and enum strings exactly, including UTF-8 identity
on Swift; preserve arbitrary text. Errors name the component, property, stable
reason code and corrective next step, without echoing assigned text.

Shared helper types live in ComponentContracts.State, an already-reserved component
name. Assignment is a name/value record; Value is a tagged native value; Failure
provides typed refusal details. The ordered list avoids Swift Dictionary's canonical
Unicode key equivalence. Environment token resolution remains the host's existing
boundary, before this API; no token/number property types or Corten imports.

Execute generated Swift and Kotlin consumers against shared valid/refused cases,
including default restoration, presets, explicit values, Unicode, duplicates and
integer boundaries. Export proof does not establish UI authoring or actual Corten
row propagation: those need separate edit/preview/save/reopen and running-app proof.
