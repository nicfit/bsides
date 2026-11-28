include help.Makefile
include go.Makefile
SHELL := /usr/bin/env bash
.DEFAULT_GOAL := build

GO_BUILD := cmd/*.go:Bsides
GO_TESTS := ./...

##@ Main project targets
help: _help  ## Show Makefile help
.PHONY: help

all: go-all lint  ## Complete build and test
.PHONY: all

build: go-build  ## Build project (this is the default target)
.PHONY: build

test: go-test  ## Test project
test-coverage: ## Test project and show code coverage results.
test-coverage: go-test-coverage
.PHONY: test test-coverage

clean: go-clean  ## Clean build artifacts
clean-dist: clean  ## Clean all artifacts
	@rm -rf bin
.PHONY: clean clean-dist

lint: go-lint  ## Run code linter
lint-fix: go-lint-fix  ## Run code linter and make fixes were possible
.PHONY: lint lint-fix

update-deps:  ## Update all go.mod dependencies
	go get -u ./...
	go mod tidy
.PHONY: update-deps
