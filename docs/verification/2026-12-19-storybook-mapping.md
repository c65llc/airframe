# Component Storybook mapping verification

- **Related:** #162
- **Status:** Component input and shared report layer

Failing-first component tests validate all four accepted frameworks, the
export/custom-element spelling, clean CSF file paths, rejection of unsuitable
framework or file declarations, and repo-local inheritance semantics. The new
mapping validator has 100% statement coverage under focused Go race tests.
The CLI test checks text and versioned JSON reporting before and after canonical
formatting. Go vet, changed-line static analysis, and documentation tests pass.

The web workspace's production WASM, core, browser and VS Code builds and
workspace lint/typecheck pass. The new worker, browser component page and
installed editor regressions cover the common report and the unsaved local
component mapping. Full browser and installed editor results are recorded for
the exact PR head after the gate finishes.

Story generation, edited-file staging, opt-in mapping lint, and actual
Storybook fixture build/Vitest validation remain subsequent work for #162.
