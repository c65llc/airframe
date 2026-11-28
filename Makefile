# SPDX-License-Identifier: AGPL-3.0-only
# Copyright 2026 C65 LLC

SHELL := /bin/bash

.DEFAULT_GOAL := help

.PHONY: help wasm-vet wasm

help: ## Show this help message
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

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
