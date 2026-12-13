# Documentation code keyboard verification

- **Related:** #250
- **Status:** Full website gate and rendered focus inspection passed; CI/review required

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

Full `CI=1 make site` passed at 3560b81d860b131857e7d5fb269d4873490e035e:
production CLI/WASM/PWA/site builds, CSP/link/live-tree/unit/content checks and
all 128 browser cases, including native reverse-Tab/ArrowRight in both themes.
The light and dark 480px screenshots were inspected: the code remains scrollable
and its existing renderer focus appearance is visible. The following update
changes only this verification record; production/test sources remain identical.
Cross-browser and assistive-technology limits above remain unverified.

Main subsequently introduced the shared browser coordinator (#218), changing
test runners/package scripts but no production website or browser-test sources.
The merge at 6d438ec7362481a0392af429112b59eabd32b6e0 passed all ten
coordinator process/ownership tests. The page/code sources remain identical to
the full 3560b81 site gate; current-head CI still runs the complete site suite.
