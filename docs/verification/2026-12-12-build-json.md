# JSON build report verification

Part of #144. CLI tests were written first and failed because build rejected --json. The new path uses the existing build operations and records structured data directly, preserving the text path for existing callers.

Tests cover identical Figma skip names/reasons in text and JSON, sorted changed paths, --platform, --check without writes, unchanged deterministic reports, load errors, a failing Figma emitter alongside a successful CSS emitter, operational read failures, removal of owned stale colorsets and a failed report stream. All list fields remain arrays and stdout contains one report.

The full CLI suite checks existing init/extends/build text behavior. Exact commits and executed gates are recorded in the PR. Native permission-denied cleanup failures across all operating systems are not manually reproduced; existing filesystem boundaries remain responsible for confinement and safe removal. No Figma UI import or plugin/REST behavior is newly verified by this CLI reporting feature.
