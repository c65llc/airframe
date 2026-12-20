# Sketch format probe verification

- **Related:** #167, #168, #169
- **Status:** Format-146 JSON validation, real 2026.4.2 CLI open/save/render

Sketch's official format package 6.5.0 defines document format 146. The signed
Mac release 2026.4.2 (238559), downloaded from the vendor's December 7 release,
reports current format 197 when it saves these probes. Signature verification
identified `com.bohemiancoding.sketch3` and Developer ID `WUGMZZ5K46`.

The generator produces three original, synthetic archives. Repeating the
run yields identical bytes for each archive. All four JSON entries in each
portable ZIP validate with the actual official Draft 7 schemas using the
existing Go schema test library. The current CLI's `migrate` command opened
and saved all three files, and the stored copies report version 197 and the
actual app version 2026.4.2. Each contains the original swatch, shared text
style and shared layer style. Light and dark libraries have different document
IDs and exactly matching resource IDs, retained through native migration.
The rectangle retains its `sharedStyleID` and color `swatchID`. The current
CLI reported no duplicates in any identity pool of the probe document.

The native frame renderer opened the portable source document and returned a
124 × 84 PNG at 1×. The signed CLI's current flag help lists `export frames`
and its `export artboards` alias, along with the exact item/format/scale/output
arguments. The actual render and the portable and native archives are retained
in [the fixtures](../specs/fixtures/sketch/README.md).

![Actual Sketch CLI frame render](../specs/fixtures/sketch/probe-frame.png)

The published schema predates the introduction of Stacks. The modern migrated
fixed frame is a `group`, including the native sizing and individual-padding
fields. The modern Stack-specific serialization, editor inspection without
repair prompts, and interactive library replacement remain unverified. The
frame PNG is renderer output, not an editor screenshot. No paid account was
used. The spec and fixtures establish the portable library subset without
claiming those remaining acceptance criteria.
