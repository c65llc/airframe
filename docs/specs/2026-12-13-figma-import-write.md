# Root-confined Figma import persistence

Preview from the actual project root, reading its bounded identity lock. Bind the
preview to that root. Apply must freshly replan and check the reviewed version,
require explicit force for existing canonical files, reject unsafe write paths,
and stage canonical and identity changes before renaming. Derived output failure
must retain its cause and report which files were already written. The filesystem
provides no multi-file transaction or compare-and-swap against external writers.

Tests precede implementation: force refusal, stale native/source/lock previews,
root mismatch, unsafe paths and partial output failure. Run race tests and the
full Go gate before publication. CLI, app and agent authorization remain separate.
