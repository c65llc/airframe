# Documentation code keyboard verification

- **Related:** #250
- **Status:** Renderer regression red/green; full website verification pending

The current-head CI axe check failed on scrolling shell/YAML blocks on /start/.
A direct probe of the installed Expressive Code 0.44.4 engine (with its default
framing plugins) also failed: both rendered pre elements lacked tabIndex. With
the configured AST plugin, the same engine produces tabIndex=0 for both blocks.
The queued duplicate baseline browser build was superseded before it started;
no local baseline browser result is claimed.

Two responsive light/dark browser cases verify explicit portable focusability,
native reverse Tab from Copy to code, and native ArrowRight scrolling. Their
production-page screenshots and the complete website accessibility/CSP/content
gate remain pending. Firefox/Safari and assistive-technology audits are not
claimed. The hook preserves code content, framing, overflow and Copy controls.
No dependency, lockfile, CI configuration or generated output is changed.
