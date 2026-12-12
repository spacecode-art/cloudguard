# CloudGuard developer entry point. CI calls these same targets (local == CI).
# Recipe lines start with ">" instead of a TAB (see .RECIPEPREFIX).
.RECIPEPREFIX := >
.DEFAULT_GOAL := help
SHELL := /bin/bash
.SHELLFLAGS := -eu -o pipefail -c

VENV    := .venv
PYTHON  := $(VENV)/bin/python
PKG     := github.com/spacecode-art/cloudguard/internal/version
VERSION ?= dev
COMMIT  := $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE    := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -X $(PKG).Version=$(VERSION) -X $(PKG).Commit=$(COMMIT) -X $(PKG).Date=$(DATE)

.PHONY: help setup lock hooks precommit fmt lint-go lint-py typecheck lint test-go test-py test build check clean

help: ## Show this help
> @grep -E '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-10s %s\n", $$1, $$2}'

setup: ## Create .venv from the hashed lockfile and install the project
> python3 -m venv $(VENV)

> $(PYTHON) -m pip install --require-hashes -r requirements-dev.lock
# Build with the hash-pinned setuptools from the lockfile, not a fresh unpinned download.
> $(PYTHON) -m pip install --no-deps --no-build-isolation -e .

lock: ## Regenerate requirements-dev.lock (exact versions + hashes)
> $(PYTHON) -m piptools compile --extra dev --generate-hashes --strip-extras \
>   --allow-unsafe --output-file requirements-dev.lock pyproject.toml

hooks: ## Install git pre-commit hooks
> $(VENV)/bin/pre-commit install

precommit: ## Run every pre-commit hook on all tracked files
> $(VENV)/bin/pre-commit run --all-files --show-diff-on-failure

fmt: ## Auto-format Go and Python
> golangci-lint fmt
> $(PYTHON) -m ruff check --fix .
> $(PYTHON) -m ruff format .

lint-go: ## Lint Go (vet, staticcheck, gosec, formatting)
> golangci-lint run ./...

lint-py: ## Lint Python (ruff incl. security rules, format check)
> $(PYTHON) -m ruff check .
> $(PYTHON) -m ruff format --check .

typecheck: ## Type-check Python (mypy strict)
> $(PYTHON) -m mypy

lint: lint-go lint-py typecheck ## Run all linters and type checks

test-go: ## Go tests with the race detector
> go test -race ./...

test-py: ## Python tests
> $(PYTHON) -m pytest

test: test-go test-py ## Run all tests

build: ## Build the Go binary into bin/ with version metadata
> go build -ldflags "$(LDFLAGS)" -o bin/cloudguard ./cmd/cloudguard

check: lint test build ## Everything CI will run

clean: ## Remove build output and tool caches
> rm -rf bin .pytest_cache .mypy_cache .ruff_cache
