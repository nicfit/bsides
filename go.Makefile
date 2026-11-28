# The `go` command used
GO ?= go
# Standard operating system and architecture variable that are used for build and test.
GOOS ?=
GOARCH ?=
# A space-separated list of <in-files>:<out-file> pairs to build from `go-build`
# The targets are removed from `go-clean`
GO_BUILD ?=
GO_BUILD_OPTS ?=
GO_BUILD_DIR ?= ./bin
# A space-separated list of targets to pass to `go test`
GO_TESTS ?=
# The command to run for `make go-test`
GO_TEST_CMD ?= $(GO) test
GO_TEST_COVERAGE ?= coverage.out
GO_TEST_OPTS ?= -coverprofile=$(GO_TEST_COVERAGE) -count=1
# Tools installed go-install-tool settings.
GO_TOOL_DIR ?= $(GO_BUILD_DIR)
# The version of `golangci-lint` it install IFF the lint targets are called
GOLANGCI_LINT_VERSION ?= latest
###############################################################################
SHELL := /usr/bin/env bash

##@ Golang Makefile targets
go-all: go-clean go-build go-test  ## Build and test all Go objects
.PHONY: go-all

go-build:  ## Build all objects defined by GO_BUILD
	@for plan in $(GO_BUILD); do \
		IFS=':' read -ra cmd <<< "$$plan" ;\
		echo "Building $${cmd[1]}..." ;\
		GOOS=$(GOOS) GOARCH=$(GOARCH) $(GO) build $(GO_BUILD_OPTS) -o $(GO_BUILD_DIR)/$${cmd[1]} $${cmd[0]} ;\
	done
.PHONY: go-build

go-test: ## Test all objects defined by GO_TESTS
	@GOOS=$(GOOS) GOARCH=$(GOARCH) $(GO_TEST_CMD) $(GO_TEST_OPTS) $(GO_TESTS)
go-test-coverage: go-test  ## Run go-test and use `go tool` to view coverage
	@$(GO) tool cover -html=$(GO_TEST_COVERAGE)
.PHONY: go-test go-test-coverage

go-clean:  ## Clean all objects defined by GO_BUILD
	@for plan in $(GO_BUILD); do \
		IFS=':' read -ra cmd <<< "$$plan" ;\
		if [ -f "$(GO_BUILD_DIR)/$${cmd[1]}" ]; then \
	    	echo "Cleaning $${cmd[1]}..." ;\
			rm -f "$(GO_BUILD_DIR)/$${cmd[1]}" ;\
		fi;\
	done
	@if [ -d "$(GO_BUILD_DIR)" ] && [[ -z "$$(ls -A '$(GO_BUILD_DIR)')" ]]; then \
	    echo "Removing empty $(GO_BUILD_DIR)...";\
	    rmdir "$(GO_BUILD_DIR)";\
	fi
	@rm -f "$(GO_TEST_COVERAGE)"
.PHONY: go-clean

## Golang tools: linting
go-lint: golangci-lint
	$(GOLANGCI_LINT) version
	$(GOLANGCI_LINT) run
go-lint-fix: golangci-lint
	$(GOLANGCI_LINT) run --fix
.PHONY: go-lint go-lint-fix

GOLANGCI_LINT := $(GO_TOOL_DIR)/golangci-lint-$(GOLANGCI_LINT_VERSION)
golangci-lint: $(GOLANGCI_LINT)
$(GOLANGCI_LINT):
	$(call go-install-tool,$(GOLANGCI_LINT),github.com/golangci/golangci-lint/v2/cmd/golangci-lint,$(GOLANGCI_LINT_VERSION))
PHONY: golangci-lint

# go-install-tool will 'go install' any package with custom target and name of binary, if it doesn't exist
# $1 - target path with name of binary (ideally with version)
# $2 - package url which can be installed
# $3 - specific version of package
define go-install-tool
@[ -f "$(1)" ] || { \
set -e; \
package=$(2)@$(3) ;\
echo "Downloading $${package}" ;\
[ -d "$(GO_TOOL_DIR)" ] || mkdir -p "$(GO_TOOL_DIR)" ;\
GOBIN=$$(realpath $(GO_TOOL_DIR)) $(GO) install $${package} ;\
mv "$$(echo "$(1)" | sed "s/-$(3)$$//")" $(1) ;\
}
endef