# Sketch resource libraries

Airframe can write `.sketch` documents containing colour variables and shared
styles for the selected token modes. The documents use the published portable
Sketch file format. `airframe build --check` detects missing or changed output.

## Configure a platform

```yaml
platforms:
  sketch:
    emit: [sketch]
    out: design-system/sketch/
    options:
      sketch:
        projectID: com.example.design-system
        axes: [appearance]
        primitives: false
```

Choose a permanent `projectID` for the design system. Keep it identical when
moving the project between machines or folders. Resource IDs derive from this
identity, the resource kind and the token path. Renaming a token or changing the
project ID changes its resource ID.

The default axes select `appearance` when it is loaded. Each combination of
selected values produces one document. Set `axes: []` for a base-only library.
Other axes use their configured base values. The platform's token filter applies
as for other emitters. With no explicit `out`, the documents are written under
`<content>/generated/sketch/`.

## Resources and modes

| Token type | Sketch resource |
|---|---|
| `color` | Colour variable, grouped by token path |
| `typography` | Shared text style |
| `shadow` | Shared layer style with drop and inner shadows |
| `border` | Shared layer style with a border |

The default colour selection includes semantic and component tokens. Set
`primitives: true` to include primitive colour variables too. Colour values
are mapped into sRGB and style references to emitted colour variables bind
using their stable swatch IDs. Typography uses the first font family and
records an explicit note when alternatives exist. Sketch's portable layer
style cannot represent every Airframe border style. The manifest records
unsupported representations, colour mappings and skipped tokens. Retired
tokens are excluded.

With light and dark appearance, `airframe build` writes
`library-appearance=light.sketch`, `library-appearance=dark.sketch` and
`manifest.json`. The manifest identifies each resource, mode and fixed axis.
Resource IDs match across mode libraries, while the documents have different IDs.

The free Sketch CLI can validate generated documents without an editor account.
See [the compatibility spec](../specs/2026-12-19-sketch.md) for the tested
format and verification boundaries. Interactive library switching in the
licensed editor remains to be verified.
