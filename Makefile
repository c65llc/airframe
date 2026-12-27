# SPDX-License-Identifier: AGPL-3.0-only
# Copyright 2026 C65 LLC

SHELL := /bin/bash

.DEFAULT_GOAL := help

.PHONY: help build app-chrome-check design-check wasm-vet wasm web-node web-install web-test web-e2e vscode-test vscode-package desktop-cli desktop-app desktop-test desktop-bundle site

help: ## Show this help message
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

# On Windows the CLI is bin/airframe.exe: with -o, go build adds no .exe,
# and Windows will not run a file without one (Git Bash, which runs the
# recipes, still finds it as bin/airframe).
build: ## Build the CLI to bin/airframe (bin/airframe.exe on Windows)
	go build -o bin/airframe$(shell go env GOEXE) ./cmd/airframe

# The app's chrome (web/app/airframe.yaml) extends the app-design base
# (app-design/) by path, checked with this checkout's CLI.
app-chrome-check: build ## Check the app's chrome tokens: lint, and web/app/src/generated/chrome.css current
	bin/airframe --root web/app lint --strict
	bin/airframe --root web/app build --check

# app-design/ is also the suite's Gantry base (its chrome rulings) and
# Starboard base (its shell widgets), each linted as its own project.
design-check: build app-chrome-check ## Check the website's tokens and rulings (ui-jig site-design), the shared app chrome (app-design/ and the app's), design rulings and screen flows, and app-design's shared rulings and widgets
	bin/airframe --root website lint --strict
	bin/airframe --root website build --check
	gantry --dir website lint --strict
	bin/airframe --root app-design lint
	gantry lint --strict
	gantry --dir app-design lint --strict
	starboard lint --strict
	starboard --dir app-design lint --strict

# The js/wasm entry point builds only for GOOS=js, so the plain `go vet`
# never sees it. The second check keeps git out of airframe.wasm: the
# browser cannot run it, and it cost the build its size budget (#32).
# internal/refdiff and internal/mcp/mcpgit hold it apart from the packages
# the bridge links. The third keeps out the JSON Schema library and
# golang.org/x/text, which together cost about 1.4 MB raw: internal/schema
# has its own evaluator, and only its differential test imports them.
#
# airframe.wasm is built with GOEXPERIMENT=nojsonv2: encoding/json is then
# Go's classic implementation, not the one over encoding/json/v2, which
# cost about 0.96 MB raw and 160 kB with brotli (#31). The fourth check
# keeps json/v2 out, and the packages the bridge links are tested again
# with that encoding/json, so the core the hosts run is the one tested.
# Their JSON is the same either way; the one wording that differed, a
# token file's syntax error, is internal/ojson's own (checkSyntax).
# internal/config and internal/emit are built without inlining, which would
# cost about 0.3 MB raw: they read settings and write text, and call nothing
# in a loop where a call's cost would show.
WASM_ENV := GOOS=js GOARCH=wasm GOEXPERIMENT=nojsonv2

wasm-vet: ## go vet the WebAssembly entry point for GOOS=js GOARCH=wasm, check it links no git, no JSON Schema library and no json/v2, and test what it links with its encoding/json
	$(WASM_ENV) go vet ./cmd/airframe-wasm/...
	@! $(WASM_ENV) go list -deps ./cmd/airframe-wasm | grep -E '^(os/exec|.*/internal/gitfs)$$' \
		|| { echo "airframe.wasm links the packages above; keep git behind internal/refdiff and internal/mcp/mcpgit" >&2; exit 1; }
	@! $(WASM_ENV) go list -deps ./cmd/airframe-wasm | grep -E '^(github\.com/santhosh-tekuri/|golang\.org/x/text/)' \
		|| { echo "airframe.wasm links the packages above; internal/schema validates with its own evaluator, and they are for its tests only" >&2; exit 1; }
	@! $(WASM_ENV) go list -deps ./cmd/airframe-wasm | grep -E '^encoding/json/(v2|jsontext)$$' \
		|| { echo "airframe.wasm links json/v2; build it with GOEXPERIMENT=nojsonv2 (WASM_ENV)" >&2; exit 1; }
	GOEXPERIMENT=nojsonv2 go test $$($(WASM_ENV) go list -deps -f '{{if not .Standard}}{{.ImportPath}}{{end}}' ./cmd/airframe-wasm | grep '^github.com/c65llc/airframe/internal/')

WASM_DIST := web/core/dist

# wasm_exec.js is the JavaScript half of Go's js/wasm ABI, so it is copied
# from the very toolchain that builds airframe.wasm, never vendored.

# Keep shared internal packages out of duplicated inlined WASM bodies. The
# portable Sketch archive writer increases the linked binary, so use the
# bounded internal inlining policy for WASM only. The native CLI keeps its
# normal compiler settings and the web gate enforces size and performance.
# Optimize the linked module with the same pinned Binaryen pass used by
# Gantry. Keep the browser's existing raw-size and execution budgets.
wasm: web-install ## Build and optimize airframe.wasm and copy the matching wasm_exec.js
	@mkdir -p $(WASM_DIST)
	@set -e; \
	raw="$(WASM_DIST)/airframe.raw.wasm"; \
	trap 'rm -f "$$raw"' EXIT; \
	$(WASM_ENV) go build -trimpath -gcflags="github.com/c65llc/airframe/internal/...=-l" -ldflags="-s -w" -o "$$raw" ./cmd/airframe-wasm; \
	(cd web && pnpm exec wasm-opt \
	  --enable-bulk-memory --enable-nontrapping-float-to-int --enable-mutable-globals --enable-sign-ext \
	  -O1 ../"$$raw" -o ../$(WASM_DIST)/airframe.wasm)
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" $(WASM_DIST)/wasm_exec.js

# These targets run pnpm from inside web/: corepack picks the pnpm version
# from the packageManager field of the package.json nearest the working
# directory, so there it is web/package.json's pin. `pnpm -C web …` from the
# root, as docs/guides/app.md writes its commands, runs whatever pnpm is the
# default there; the guide says so, and that it must then be the pinned one.
# The node major web/ needs, from web/.nvmrc; web-install refuses another
# before pnpm does something confusing with it.
WEB_NODE_MAJOR = $(firstword $(subst ., ,$(shell cat web/.nvmrc)))

web-node: ## Check that node is the major version web/.nvmrc names
	@have="$$(node -p 'process.versions.node.split(".")[0]' 2>/dev/null)"; \
	if [ "$$have" != "$(WEB_NODE_MAJOR)" ]; then \
		echo "web/ needs node $(WEB_NODE_MAJOR) (web/.nvmrc), not $${have:-none}; run fnm use (or nvm use) in web/" >&2; \
		exit 1; \
	fi

web-install: web-node ## Install web/ dependencies from the committed lockfile
	cd web && pnpm install --frozen-lockfile

# The core tests compare the bundle against the CLI, so they need
# bin/airframe as well as the bundle.
web-test: ## Lint, build and test the web/ workspace
	node scripts/browser-gate.mjs -- $(MAKE) browser-web-test

browser-web-test: build wasm web-install
	cd web && pnpm lint
	cd web && pnpm build
	cd web/app && pnpm build:embed
	cd web && pnpm test

# Playwright against `vite preview` of web/app's production build, on
# Chromium, WebKit and Firefox (a CI job installs them with --with-deps).
web-e2e: ## Run web/app's Playwright tests
	node scripts/browser-gate.mjs -- $(MAKE) browser-web-e2e

browser-web-e2e: web-test
	cd web/app && pnpm exec playwright install chromium webkit firefox
	cd web/app && pnpm e2e

# The VS Code extension's integration suites (ported from Gantry's), in
# VS Code 1.105.0, which @vscode/test-electron downloads into
# web/vscode/.vscode-test/ once. They compare hovers with bin/airframe, so
# they need it as well as the bundle. Each suite opens its own workspace,
# built fresh from testdata/ (the perf one generated); AIRFRAME_SUITES=a,b
# runs only those. On Linux CI it runs under xvfb-run; macOS needs no
# display server.
vscode-test: ## Build web/vscode and run its integration tests in VS Code 1.105.0
	node scripts/browser-gate.mjs -- $(MAKE) browser-vscode-test

browser-vscode-test: build wasm web-install
	cd web/vscode && pnpm run test:integration

# The extension as web/vscode/airframe-vscode-$(VERSION).vsix, with its
# SHA-256 in web/vscode/airframe-vscode.sha256 (a line `sha256sum -c`
# reads). release.yml passes the tag without its v; `vsce package
# <version>` stamps it into the .vsix without touching the committed
# package.json. --no-dependencies: esbuild bundles everything. The root
# LICENSE is copied in (gitignored) so the .vsix carries it.
# scripts/check-vsix.sh checks the result.
VERSION ?= 0.0.0-dev
vscode-package: wasm web-install ## Package web/vscode as airframe-vscode-$(VERSION).vsix, with its SHA-256
	node --test scripts/vscode-release.test.mjs
	rm -f web/vscode/airframe-vscode-*.vsix web/vscode/airframe-vscode.sha256
	cd web/vscode && pnpm run build
	cp LICENSE web/vscode/LICENSE
	@manifest_version="$$(node scripts/vscode-release.mjs version "$(VERSION)")" || exit 1; \
	flags=(); if [[ "$(VERSION)" == *-* ]]; then flags+=(--pre-release); fi; \
	cd web/vscode && pnpm exec vsce package "$$manifest_version" "$${flags[@]}" --no-dependencies --no-update-package-json --no-git-tag-version --out "airframe-vscode-$(VERSION).vsix"
	cd web/vscode && (sha256sum airframe-vscode-$(VERSION).vsix 2>/dev/null || shasum -a 256 airframe-vscode-$(VERSION).vsix) > airframe-vscode.sha256

# The desktop app (web/desktop, ported from Gantry's): Tauri embeds
# web/app's desktop build, web/app/dist-desktop (AIRFRAME_DESKTOP=1: no
# source maps, manifest or service worker), when the Rust compiles
# (tauri::generate_context!), so the PWA is built (with web/core, through
# pnpm's `...`) before any cargo command. The Rust is pinned in Cargo.lock:
# --locked.
DESKTOP_CRATE := web/desktop/src-tauri/Cargo.toml

# The airframe CLI the app carries (bundle.externalBin), which the menu's
# Install Command Line Tools… puts on PATH, built for this machine at
# VERSION.
desktop-cli: ## Build the CLI the desktop app carries into web/desktop/src-tauri/binaries
	sh scripts/build-desktop-cli.sh $(VERSION)

desktop-app: wasm web-install desktop-cli
	cd web && pnpm --filter "@c65llc/airframe-app..." build
	cd web/app && AIRFRAME_DESKTOP=1 pnpm exec vite build
	sh scripts/check-desktop-bundles.sh --app web/app/dist-desktop

desktop-test: desktop-app ## Test the desktop app: cargo test and clippy in web/desktop/src-tauri, then the desktop host's Vitest in web/app
	cargo test --locked --manifest-path $(DESKTOP_CRATE)
	cargo clippy --locked --manifest-path $(DESKTOP_CRATE) --all-targets -- -D warnings
	cd web/app && pnpm exec vitest run test/unit/host-desktop.test.ts test/unit/desktop-messages.test.ts test/unit/external-links.test.ts

# One bundle kind (BUNDLES: dmg, nsis or appimage) at VERSION (bare, no v),
# which overrides tauri.conf.json's version for this build only, so a
# release commits no version bump. The bundle lands in
# web/desktop/src-tauri/target/release/bundle/; unsigned. release.yml and
# CI's desktop-bundle job run this, then scripts/check-desktop-bundles.sh on
# the bundle; it runs the script itself on the app the bundle wraps
# (--exe), as desktop-app does on the page it embeds (--app).
BUNDLES ?= dmg
DESKTOP_EXE := web/desktop/src-tauri/target/release/airframe-desktop$(if $(filter Windows_NT,$(OS)),.exe,)
desktop-bundle: desktop-app ## Build one desktop bundle, unsigned: make desktop-bundle BUNDLES=dmg|nsis|appimage VERSION=x.y.z
	cd web/desktop && pnpm tauri build --bundles $(BUNDLES) --config '{"version":"$(VERSION)"}'
	sh scripts/check-desktop-bundles.sh --exe $(DESKTOP_EXE)

# The website (airframe.uijig.com), as ci.yml's site job (site.yml) runs
# it: the PWA is built first because the site publishes it at /app/, and the
# checks compare the site with bin/airframe. pnpm runs inside website/, whose
# node is website/.nvmrc's (the same major as web/'s). The e2e server listens
# on 4203; AIRFRAME_SITE_E2E_PORT picks another port.
site: ## Build airframe.uijig.com into website/dist and run its checks and Playwright tests
	node scripts/browser-gate.mjs -- $(MAKE) browser-site

browser-site: build wasm web-install
	cd web && pnpm build
	cd website && pnpm install --frozen-lockfile
	cd website && pnpm exec playwright install chromium
	cd website && pnpm build
	bash website/scripts/test-csp-postbuild.sh
	bash website/scripts/test-check-links.sh
	bash website/scripts/test-live-tree.sh
	cd website && pnpm test:unit
	node website/scripts/site-check.mjs
	node website/scripts/check-links.mjs
	bash website/scripts/live-tree.sh --dry-run website
	cd website && pnpm e2e

.PHONY: browser-web-test browser-web-e2e browser-vscode-test browser-site

.PHONY: merge-queue-check
merge-queue-check: ## Verify merge-group events and routing
	node --test scripts/merge-queue.test.mjs

.PHONY: browser-gate-check
browser-gate-check: ## Verify shared resource lifecycle and module coverage
	cd web && node --test --experimental-test-coverage --test-coverage-include=../scripts/browser-queue.mjs --test-coverage-lines=95 ../scripts/browser-gate.test.mjs
