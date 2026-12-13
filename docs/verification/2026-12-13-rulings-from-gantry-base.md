# Rulings from a Gantry base: verification

A component in a project whose `gantry.yaml` extends a Gantry base could
not answer to a base ruling: `component-unruled` said the ruling did not
exist, because only the project's own `rulings/` was read. Found porting
the Airframe website onto ui-jig's site-design base (its `site-button`
component answers to the base ruling `site-button`).

Red: `TestResolveReadsTheVendoredBase` failed on `site-button` before the
change. Green: `go test ./internal/rulingref/ ./internal/lint/` and
`go test ./...` pass. The base is read from the vendored copy
(`.gantry/base/<name>/`, written by `gantry extends vendor`), never from
the network; a project's own ruling wins over a base ruling with the same
id; an extends whose copy is missing adds nothing (Gantry's lint reports
the missing copy). No dependencies, lockfiles or CI configuration changed.

Review follow-ups: a vendored base `gantry.yaml` that is a symlink is
refused like the project's own (`TestResolveRefusesASymlinkedBaseConfig`),
and the PWA/desktop host scope names the base's `gantry.yaml` and reads its
ruling records (`TestScopeReadsTheVendoredGantryBase`: lint of what the
host reads equals lint of the whole folder, with no `component-unruled`).
Both tests failed before the change; `go test ./...` passes.
