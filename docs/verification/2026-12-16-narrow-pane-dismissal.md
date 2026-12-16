# Narrow pane verification

Issue #319. Browser plugin not available; used the repository Playwright projects
against the production build, including its CSP. No dependencies or CI jobs added.

Flow: component edit → resize to 390×844 → dismiss the overlay with a real pointer
click → main focus restored → edit text → Preview → Save → persisted host source.

- Baseline Chromium test failed because the overlay had no reachable close button.
- Full web build/lint/unit gate: passed (578 app tests plus workspace suites).
- Focused pane-dismissal and existing shell regressions: 48 passed across Chromium,
  WebKit and Firefox; zero skipped, flaky or unexpected results. Includes Axe.
- Initial full-page Axe found the project menu obscuring the first navigation
  target in all three browsers. Native toolbar scrolling and retained control
  widths fixed this without disabling or filtering accessibility checks.
- Shared AppShell and its matching manifest entry updated identically in Airframe,
  Starboard and Gantry isolated worktrees; unrelated newer Gantry manifest entries
  are preserved; sibling validation remains separate.

Evidence is under /private/tmp/corten-buildout.8CY781/native-contract-validation:
`narrow-full-web-test.log`, `narrow-e2e-results.json` and
`narrow-rendered-evidence/` (wide, close control and saved narrow screenshots).
Screenshots are manual evidence, not locally regenerated snapshot baselines.

Not verified: packaged native desktop windows, native file pickers, or the minimum
constraint feature (it is a separate dependent layer). No full-suite E2E claim.

## Review correction: project-menu clipping

Automated review identified the whole-toolbar scrollport clipping its absolutely
positioned project dropdown. The new regression failed with Close Project at
viewport intersection ratio zero. Scrolling now belongs to a controls-only
wrapper beside ProjectMenu; wide layout uses display: contents. The shared
AppShell implementation and matching manifest entry remain identical. The added
regression opens and pointer-activates Close Project at 900px and 390px.

The corrected full web gate and 51 focused three-browser checks passed, with zero
skipped/flaky/unexpected cases. Existing dismissal/focus/edit/Save/Axe assertions
remain unchanged. Evidence: narrow-menu-red.json, narrow-menu-fixed-gates.log and
narrow-e2e-results.json. Sibling gates run independently before publishing.

## Review correction: pending download panel

The controls scrollport also clipped the read-only host's pending-changes panel.
A real folder-input/edit/queue regression first failed with the download button
outside the viewport. At narrow widths only, the panel now uses a fixed position
below the toolbar (including the existing studio inset). Wide layout and existing
Escape/outside-click behavior remain unchanged.

The full web gate and 54 focused checks passed with zero skipped, flaky or
unexpected cases. Pending tests use the actual read-only file host, assert the
download button is fully inside both 900px and 390px viewports, dismiss with Escape
and download with a real pointer. All three browser engines additionally passed
the rendered-evidence run; inspected screenshots show the panel and download
control clear of the toolbar clip. Screenshots are evidence, not baselines.

Evidence: airframe-pending-rendered.json and pending-rendered-evidence/ under
/private/tmp/corten-buildout.8CY781/native-contract-validation.
Not verified: packaged native desktop or native filesystem pickers.
