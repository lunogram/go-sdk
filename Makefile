SHELL := /bin/bash
.DEFAULT_GOAL := test

BIN			= $(CURDIR)/bin

GOPATH			= $(HOME)/go
GOBIN			= $(GOPATH)/bin
GO				?= GOGC=off $(shell which go)
VERSION			?= $(shell git describe --tags --always --match=v*)
SHORT_COMMIT	?= $(shell git rev-parse --short HEAD)

PATH := $(GOBIN):$(BIN):$(PATH)

# Printing
V ?= 0
Q = $(if $(filter 1,$V),,@)
M = $(shell printf "\033[34;1m▶\033[0m")

# Tools
$(BIN):
	@mkdir -p $@
$(BIN)/%: | $(BIN) ; $(info $(M) building $(@F)…)
	$Q GOBIN=$(BIN) $(GO) install $(shell $(GO) list tool | grep $(@F))

GOLANGCI_LINT = $(BIN)/golangci-lint

# Targets
.PHONY: generate
generate: | ; $(info $(M) generating spec-driven types…) @ ## Regenerate gen/ from spec/client.yaml
	$Q $(GO) generate ./...

.PHONY: lint
lint: | $(GOLANGCI_LINT) ; $(info $(M) running linters…) @ ## Run the project linters
	$Q $(GOLANGCI_LINT) run --max-issues-per-linter 10 --timeout 5m

.PHONY: test
test: | ; $(info $(M) running tests) @ ## Run all tests
	$Q $(GO) test $(PKGS) -timeout 300s -race -count 1

.PHONY: fmt
fmt: | $(EMBEDDED) ; $(info $(M) running go fmt…) @ ## Run gofmt on all source files
	$Q $(GO) fmt $(PKGS)

.PHONY: help
help:
	@grep -E '^[ a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'
