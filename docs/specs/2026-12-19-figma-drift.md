# Offline Figma snapshot drift

- **Related:** #148

Airframe compares the Figma variables it actually exports against a committed
native DTCG snapshot. The comparison uses the existing import reader, mode and
name mapping, native type conversion and the export projection's color and
numeric tolerances. Each reported difference identifies a canonical token,
mode context and source location. A changed alias target is also a difference;
a shared alias whose target value changed reports the target and dependent
values. Missing variables and extra variables are explicit findings.

Compare only supported, emitted variables, after the configured Figma platform's
filters and options. If there is no configured Figma platform, use the same
default projection as `airframe export figma`. An ambiguous choice of multiple
Figma platforms requires selecting a platform in the snapshot configuration or
CLI. A malformed, inaccessible or empty configured snapshot produces a finding
with the input path and next step. Lint without a configured snapshot explicitly
reports the rule as not applicable.

`figma.snapshot` is a project-relative native mode file or collection folder.
The snapshot is read offline; the comparison never talks to a remote service or
changes project files. A bounded reader and bounded context/alias traversal
prevent unbounded comparison work. All hosts must discover the same snapshot
files through their existing scope protocol without giving them access outside
the chosen project root. Native export documents in a configured snapshot
folder are separate from authored token sources.

`airframe figma diff [--snapshot FILE]` prints the same comparison in text,
JSON or Markdown. Its exit status distinguishes agreement, differences and
invalid input. Lint uses the `figma-drift` warn-level rule and records the
snapshot it read in its findings or scan tally. The existing shared lint core
also serves the web and editor hosts. Future plugin and REST snapshots must
adapt to the same native comparison model before claiming support.
