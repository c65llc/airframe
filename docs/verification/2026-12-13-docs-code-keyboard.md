# Documentation code keyboard verification

- **Related:** #250
- **Status:** Local website and integration checks passed; refreshed CI/review required

CI axe checks found unfocusable scrolling shell/YAML blocks on /start/. A direct
probe of the installed Expressive Code 0.44.4 renderer failed because both pre
elements lacked tabIndex. The configured AST hook makes both focusable without
changing code, framing, overflow, existing focus styles or Copy controls.

Full `CI=1 make site` passed at 3560b81d860b131857e7d5fb269d4873490e035e:
production CLI/WASM/PWA/site builds, CSP/link/live-tree/unit/content checks and
all 128 browser cases. Two responsive light/dark cases verify explicit portable
focusability, native reverse Tab from Copy to code, and native ArrowRight scrolling.
Both 480px screenshots were inspected; scrolling code and visible focus remain.
Firefox/Safari and assistive-technology audits were not performed.

Main's shared browser coordinator (#218) changed test runners, with no production
website or browser-test changes. Its integration at
6d438ec7362481a0392af429112b59eabd32b6e0 passed all ten coordinator tests.
All GitHub checks, including CI Gate and the full site suite, then passed at
23a92cfdcbd0be82e379de4a6f61b025b0f1ae99 with a clean exact-head bot review.

The subsequent main integration at d31e1be1a1f64934bdabd87333aac55cdc513983
adds only #236's Figma importer changes and their tests/docs. `go vet ./...`,
`go test ./...`, and `make wasm-vet design-check` all passed. The website tree is
byte-identical to 23a92cf (verified with git diff). This record changes no tested
code. Refreshed exact-head CI and automated review remain mandatory before merge.

The initial attempt to run `make ci` exited because this repository has no such
target; the explicit checks above are the checks actually executed. No dependency,
lockfile, CI configuration or generated output changed. No full local site rerun
is claimed for d31e1be; the existing website proof and current-head CI cover it.
