# css declarations on inherited mode axes: verification

Site dogfood gap 5: the Airframe site extends the ui-jig site-design base,
which declares the appearance axis, but its css platform's
`options.declarations` key `appearance:dark` was refused ("unknown axis")
unless the site restated `modes:`.

- New test `TestDeclarationsNameAnInheritedAxis` failed first with that
  schema-invalid, then passes: the key resolves to the inherited axis, and
  a key naming an axis neither project declares is still schema-invalid
  with the same message, path and line as before.
- `go test ./...` passes; `go vet` and gofmt clean.
