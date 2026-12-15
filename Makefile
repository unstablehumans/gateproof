# GateProof local development helpers.
#
#   make web        build the CLI, the SPA, docs and gpweb, then run the trusted
#                   loopback Web service against REPO (see README.md,
#                   "Trusted Web assessment").
#   make web-mock   run the Web dev server with the synthetic mock API.
#   make cli        build the gateproof CLI.
#
# Gates run natively with your account's permissions. Build artifacts and
# the generated policy land in the gitignored bin/ directory. The generated
# policy carries no credentials: for private repositories write a policy by
# hand and keep it, with its credentials, outside this repository (see
# README.md).

ADDRESS ?= 127.0.0.1:8800
REPO ?= https://github.com/unstablehumans/gateproof.git
SESSION_SECONDS ?= 1800
REPORT_RETENTION_SECONDS ?= 86400
WORKERS ?= 1
PENDING ?= 2
SCENARIO_WORKERS ?= 1

GO := $(shell command -v go 2>/dev/null)
GOPATH_FIRST := $(word 1,$(shell $(GO) env GOPATH 2>/dev/null))
GOLANGCI := $(GOPATH_FIRST)/bin/golangci-lint
PNPM := $(shell command -v pnpm 2>/dev/null)

CLI := bin/gateproof
GPWEB := bin/gpweb
POLICY := bin/web-policy.json

.DEFAULT_GOAL := help

.PHONY: help cli web web-build web-mock check-tools

help:
	@echo "GateProof local development"
	@echo ""
	@echo "  make web         Build CLI, SPA, help and gpweb, run the trusted loopback service on $(ADDRESS)"
	@echo "  make cli         Build the gateproof CLI to $(CLI)"
	@echo "  make web-build   Build the SPA and help under web/dist"
	@echo "  make web-mock    Run the web dev server with the mock API on 127.0.0.1:5173"
	@echo ""
	@echo "Variables (override with NAME=value):"
	@echo "  REPO=$(REPO)"
	@echo "  ADDRESS=$(ADDRESS)"
	@echo "  SESSION_SECONDS=$(SESSION_SECONDS)  REPORT_RETENTION_SECONDS=$(REPORT_RETENTION_SECONDS)  WORKERS=$(WORKERS)  PENDING=$(PENDING)"
	@echo "  SCENARIO_WORKERS=$(SCENARIO_WORKERS)  (scenarios executing at once per assessment, 1-8)"

cli:
	@test -n "$(GO)" || { echo "error: go not found on PATH"; exit 1; }
	@mkdir -p bin
	$(GO) build -o $(CLI) ./cmd/gateproof
	@$(CLI) version

check-tools:
	@test -n "$(GO)" || { echo "error: go not found on PATH"; exit 1; }
	@test -x "$(GOLANGCI)" || { echo "error: golangci-lint not found at $(GOLANGCI)"; echo "       install pinned tools with: go install tool"; exit 1; }
	@test -n "$(PNPM)" || { echo "error: pnpm not found - see web/README.md (Setup)"; exit 1; }

web-build:
	@test -n "$(PNPM)" || { echo "error: pnpm not found - see web/README.md (Setup)"; exit 1; }
	cd web && pnpm install --frozen-lockfile && pnpm build
	cd docs/site && pnpm install --frozen-lockfile && pnpm build:package
	cp -R docs/site/build-package web/dist/docs

web: cli check-tools web-build
	@mkdir -p bin
	$(GO) build -o $(GPWEB) ./cmd/gpweb
	@if curl -so /dev/null --max-time 2 "http://$(ADDRESS)/" 2>/dev/null; then \
		echo "error: something already listens on http://$(ADDRESS)/ - stop it first"; exit 1; \
	fi
	@printf '{"address":"$(ADDRESS)","assets":"$(CURDIR)/web/dist","go":"$(GO)","repositories":[{"url":"$(REPO)"}],"commands":[{"program":"go","path":"$(GO)","arguments":["vet","./..."]},{"program":"golangci-lint","path":"$(GOLANGCI)","arguments":["run"]}],"workers":$(WORKERS),"pending":$(PENDING),"session_seconds":$(SESSION_SECONDS),"report_retention_seconds":$(REPORT_RETENTION_SECONDS),"scenario_workers":$(SCENARIO_WORKERS)}' > $(POLICY)
	@echo ""
	@echo "  Web UI:   http://$(ADDRESS)/"
	@echo "  CLI:      $(CLI) - view a downloaded report offline: $(CLI) report <file.json>"
	@echo "  Policy:   $(POLICY)"
	@echo "  Tip: open the address in a private/incognito window; cookies on 127.0.0.1 span ports."
	@echo "  Stop with Ctrl+C."
	@echo ""
	$(GPWEB) < $(POLICY)

web-mock:
	@test -n "$(PNPM)" || { echo "error: pnpm not found - see web/README.md (Setup)"; exit 1; }
	@echo ""
	@echo "  Mock Web UI: http://127.0.0.1:5173/ (synthetic inputs only, no source contacted)"
	@echo "  Optional cases: GATEPROOF_MOCK_CASE=success|baseline|failure|timeout|queue|unavailable|stale|lost|logs|expiry"
	@echo "  Stop with Ctrl+C."
	@echo ""
	cd web && pnpm dev:mock
