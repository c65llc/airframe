# DTCG resolver import verification

Related #158.

- The app-design resolver is exported in memory and imported into a new
  project. The round-trip test compares every selected token's path, type,
  tier, widget and component ownership, the complete widget inventory, axis
  defaults and every effective DTCG value in each mode combination.
- Independent source-set merges are compared with the imported token graph
  before the plan is returned. Both conflicting inventories and invalid
  references return an empty plan.
- Local references, inline sets, fixed axes, combined selections, duplicate
  JSON keys, cycles, unsafe paths, and invalid modifier defaults are exercised.
- CLI tests exercise preview, initial writes, an existing target, an explicit
  force preview and invalid-input write refusal.

The import supports Airframe's DTCG value model. External resolver consumers,
group inheritance and property-level JSON Pointer token values have not been
verified. Unsupported input is surfaced rather than silently approximated.
