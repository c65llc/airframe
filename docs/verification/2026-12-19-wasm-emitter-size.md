# WebAssembly emitter size

Related #149 and #163.

Code Connect's local gate measured 12,003,983 raw bytes; Storybook PR #393's
CI measured 12,009,752 raw bytes. Both violated the existing 12,000,000-byte
ceiling, and the workspace cancelled the concurrently running plugin tests.

Compiled the identical current-main source with both compiler configurations:

| Build | Raw bytes | Brotli bytes |
| --- | ---: | ---: |
| Existing config-only inlining setting | 11,974,974 | 2,220,630 |
| Config and emitter inlining disabled | 11,669,605 | 2,161,717 |

The Makefile change applies only to the WebAssembly compilation and retains
all emitter code. The 12 MB raw and 2.3 MB Brotli thresholds remain in the
existing test. Native compilation flags and product behavior are unchanged.
The full web-core parity, browser responsiveness and repository gates verify
the change before merge.
