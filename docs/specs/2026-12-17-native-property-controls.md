# Embedded native property authoring proof

Part of #310; follows #342. Extend the existing integration-only component
Preview message with bounded semantic property actions. Actions use labelled
controls for add/name/type/enum members/minimum/remove, never arbitrary selectors,
scripts or writes. Preserve project/edit sequence ownership and explicit Apply /
File Save semantics. Production hosts do not enable this test hook.

Verify the actual VS Code webview authors an inherited contract: add/rename an
enum property, edit its members/default, coherently edit depth minimum/default,
Preview/Apply/save/reopen, refuse invalid proposals without buffer/disk writes,
remove the property and restore shared inheritance. Compare both native exports,
all unrelated files and immutable base bytes. Read Apply availability from the
actual button so generated diff wording cannot impersonate a refusal.

This proves embedded form delivery, not a new native widget implementation or
Corten runtime propagation. Actual Corten dogfood plus structured state/event
controls and full environment/assistive-technology acceptance remain open.
