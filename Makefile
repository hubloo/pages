.DEFAULT_GOAL := help
SHELL := /bin/bash

SHA ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo dev)
# The version of the binary: X.Y.Z for a release, the short commit otherwise.
VERSION ?= $(SHA)
LDFLAGS = -s -w -X github.com/hubloo/pages/pkg/version.Version=$(VERSION) -X github.com/hubloo/pages/pkg/version.Commit=$(SHA)
# The linter CI installs prebuilt replaces the `go tool` build of go.mod there.
GOLANGCI_LINT ?= go tool golangci-lint

.PHONY: help
help: ## List targets
	@grep -hE '^[a-zA-Z0-9_-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'

.PHONY: install
install: ## Install the JS dependencies and the git hooks
	pnpm install

.PHONY: build
build: ## Build pages into bin/
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/pages .

.PHONY: lint
lint: lint-go ## Lint everything and check the formatting
	pnpm exec oxfmt --check

.PHONY: lint-go
lint-go: ## Lint and check the formatting of Go
	$(GOLANGCI_LINT) run ./...
	$(GOLANGCI_LINT) fmt --diff ./...

.PHONY: fmt
fmt: ## Format everything
	$(GOLANGCI_LINT) fmt ./...
	pnpm exec oxfmt

.PHONY: test
test: ## Run the tests with the race detector and the coverage threshold
	scripts/coverage.sh
