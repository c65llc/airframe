# Keyboard access to documentation code

- **Related:** #250

Scrollable code examples use the browser's native focus and scrolling. Expressive
Code must emit tabindex=0 on pre elements, including framed terminal and YAML
blocks, so keyboard access works across browsers. Keep the existing Starlight
focus appearance, responsive overflow, code text and Copy controls. Use the
renderer’s existing HTML AST hook; no dependency or generated-output commits.

Verify native reverse Tab from Copy reaches the code and ArrowRight scrolls it
in light/dark responsive pages, then pass the complete site accessibility/CSP
and content checks. Existing axe rules remain required.
