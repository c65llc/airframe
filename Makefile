# SPDX-License-Identifier: AGPL-3.0-only
# Copyright 2026 C65 LLC

SHELL := /bin/bash

.DEFAULT_GOAL := help

.PHONY: help build wasm-vet wasm web-node web-install web-test web-e2e site

help: ## Show this help message
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Build the CLI to bin/airframe
	go build -o bin/airframe ./cmd/airframe

# The js/wasm entry point builds only for GOOS=js, so the plain `go vet`
# never sees it.
wasm-vet: ## go vet the WebAssembly entry point for GOOS=js GOARCH=wasm
	GOOS=js GOARCH=wasm go vet ./cmd/airframe-wasm/...

WASM_DIST := web/core/dist

# wasm_exec.js is the JavaScript half of Go's js/wasm ABI, so it is copied
# from the very toolchain that builds airframe.wasm, never vendored.
wasm: ## Build web/core/dist/airframe.wasm and copy the matching wasm_exec.js
	@mkdir -p $(WASM_DIST)
	GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o $(WASM_DIST)/airframe.wasm ./cmd/airframe-wasm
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
web-test: build wasm web-install ## Lint, build and test the web/ workspace
	cd web && pnpm lint
	cd web && pnpm build
	cd web && pnpm test

# Playwright against `vite preview` of web/app's production build, on
# Chromium, WebKit and Firefox (a CI job installs them with --with-deps).
web-e2e: web-test ## Run web/app's Playwright tests
	cd web/app && pnpm exec playwright install chromium webkit firefox
	cd web/app && pnpm e2e

# The website (airframe.c65llc.com), as ci.yml's site job (site.yml) runs
# it: the PWA is built first because the site publishes it at /app/, and the
# checks compare the site with bin/airframe. pnpm runs inside website/, whose
# node is website/.nvmrc's (the same major as web/'s). The e2e server listens
# on 4203; AIRFRAME_SITE_E2E_PORT picks another port.
site: build wasm web-install ## Build airframe.c65llc.com into website/dist and run its checks and Playwright tests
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
	bash website/scripts/live-tree.sh --dry-run website/dist
	cd website && pnpm e2e
