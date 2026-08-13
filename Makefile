.DEFAULT_GOAL := build

# Go variables
GO 				?= go
GO_TOOL 		?= $(GO) tool
GO_KUSTOMIZE 	?= $(GO_TOOL) sigs.k8s.io/kustomize/kustomize/v5
GO_RELEASER 	?= $(GO_TOOL) github.com/goreleaser/goreleaser/v2
GO_LINT 		?= $(GO_TOOL) github.com/golangci/golangci-lint/v2/cmd/golangci-lint
GO_TEST 		?= $(GO_TOOL) gotest.tools/gotestsum --format pkgname
GO_GENREF		?= $(GO_TOOL) github.com/kubernetes-sigs/reference-docs/genref
GO_KIND			?= $(GO_TOOL) sigs.k8s.io/kind/cmd/kind
GO_CRDDOCS		?= $(GO_TOOL) github.com/giantswarm/crd-docs-generator

# Variables
BASE_DIR			?= $(CURDIR)

ARGS = $(foreach a,$($(subst -,_,$1)_args),$(if $(value $a),$a="$($a)"))

.PHONY: build
build: ## Build the binary file.
	$(GO_RELEASER) build --snapshot --clean

.PHONY: generate
generate: mocks ## Generate code.
	$(GO) generate ./...
	$(GO_KUSTOMIZE) build manifests/crd > $(BASE_DIR)/helm/charts/agents-operator/crds/crds.yaml

.PHONY: docs
docs: ## Generate CRD documentation.
	$(GO_CRDDOCS) --config docs/config.yml

.PHONY: mocks
mocks: ## Generate mocks.
	$(GO_TOOL) github.com/vektra/mockery/v3

.PHONY: fmt
fmt: ## Run go fmt against code.
	$(GO_TOOL) mvdan.cc/gofumpt -w .

.PHONY: vet
vet: ## Run go vet against code.
	$(GO) vet ./...

.PHONY: test
test: fmt vet ## Run tests.
	mkdir -p .test/reports
	$(GO_TEST) --junitfile .test/reports/unit-test.xml -- -race ./... -count=1 -short -cover -coverprofile .test/reports/unit-test-coverage.out

.PHONY: lint
lint: ## Run lint.
	$(GO_LINT) run --timeout 5m -c .golangci.yml

.PHONY: fix
fix: ## Run lint auto-fixes.
	$(GO_LINT) run --fix --timeout 5m -c .golangci.yml

.PHONY: kind-setup
kind-setup: ## Run kind setup.
	$(GO_KIND) create cluster --config cluster.yaml

.PHONY: clean
clean: ## Remove previous build.
	@rm -rf .test .dist
	@find . -type f -name '*.gen.go' -exec rm {} +
	@git checkout go.mod

.PHONY: help
help: ## Display this help screen.
	@grep -E '^[a-z.A-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'
