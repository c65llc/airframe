// SPDX-License-Identifier: AGPL-3.0-only
// Copyright 2026 C65 LLC

/**
 * Make rendered code keyboard reachable across browsers, retaining native scrolling.
 * @returns {object} An Expressive Code plugin for its rendered-block AST hook.
 */
export function keyboardCodeBlocks() {
  return {
    name: "airframe-keyboard-code",
    hooks: {
      postprocessRenderedBlock({ renderData }) {
        const visit = (node) => {
          if (node.type !== "element") return;
          // Browsers differ in whether scrolling containers join the tab order automatically.
          if (node.tagName === "pre") node.properties.tabIndex = 0;
          for (const child of node.children) visit(child);
        };
        visit(renderData.blockAst);
      },
    },
  };
}
