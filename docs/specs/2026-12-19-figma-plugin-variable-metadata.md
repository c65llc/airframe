# Figma plugin variable metadata and alias preflight

Part of #146. Build on the merged native value and identity planning modules.
Before mutation, combine each collection's mode cells into one variable with
a single global metadata record. Description, scopes (including an absent
scope list), code syntax and publishing visibility must agree in every mode.
Convert the native file's STROKE and numeric FONT_STYLE spellings to their
Plugin API names. Validate scopes against the Plugin API variable type;
duration and easing use the motion types without applying unsupported
technology picker scopes. Accept only WEB, ANDROID and iOS code syntax names.

A cross-mode alias is valid only when no combination of independent collection
mode selections contains a cycle. Use the union graph to accept acyclic
inventories in linear time. A union cycle may be harmless when its edges occur
in different modes of the same collection. In that case evaluate actual
collections' mode products, bounded to 4,096 combinations and 8 million
variable-context evaluations before scheduling any write.

- [Figma variable scope](https://developers.figma.com/docs/plugins/api/VariableScope/)
- [Figma code syntax](https://developers.figma.com/docs/plugins/api/properties/Variable-setvariablecodesyntax/)
- [Motion variable types](https://developers.figma.com/docs/plugins/updates/2026/08/05/version-1-update-133/)
