// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

/**
 * Match a printable desktop shortcut within the view that received the event.
 * Text inputs, selects and editable content keep their own keyboard behavior.
 */
export function matchesDesktopShortcut(event: KeyboardEvent, key: string, shift = false): boolean {
  if (event.defaultPrevented || event.repeat || event.isComposing ||
      event.altKey || event.ctrlKey || event.metaKey || event.shiftKey !== shift) return false;
  if (!(event.target instanceof Element) || event.target.closest(
    "input:not([type=checkbox]):not([type=radio]), textarea, select, [contenteditable]:not([contenteditable=false]), [role=textbox]",
  )) return false;
  return event.key.toLowerCase() === key.toLowerCase();
}
