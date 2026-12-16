# Airframe suite workspace verification

- **Status:** Live
- **Date:** 2026-12-16
- **Related:** [UIJIG #37](https://github.com/c65llc/ui-jig/issues/37)

The Mac workspace uses byte-identical shared chrome and controls. Its
adapter indexes the open project's own records and derives persistence
and health from the native host and app model.

The shared tests cover command ranking, keyboard mappings and inspector
behavior. The native tests verify fixed suite application identities,
Git HEAD parsing and command permissions on the local main window.
Cross-app record jumps, editor details and published marketing are
tracked as later acceptance steps.

The pane regression tests close the desktop Inspector and Agent views, then
verify that selecting a token or preparing a review request reopens the
corresponding pane.
Search tests also check that opening a token result reveals its Inspector
and that a project switch clears results from the previous project while
the new catalog loads.
A mounted AppShell regression verifies that the Inspector opens when a token
result changes views in Presentation and that intervening navigation discards
the earlier pane request.

Airframe rebinds its consumed color aliases inside the workspace, including
the toolbar, group boxes, and search field. A stylesheet regression checks
the workspace declarations so they cannot retain the root palette.
