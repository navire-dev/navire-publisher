.PHONY: all test race vet lint vuln cov clean

GO=go
VERSION_PACKAGE := github.com/navire-dev/navire-publisher/go/internal/version
VERSION ?= dev
GO_CACHE ?= $(HOME)/.cache/go/build
LINT_CACHE ?= $(HOME)/.cache/golangci-lint

all: vuln lint test race vet

test:
	@echo "🧪 Running tests..."
	@GOCACHE=$(GO_CACHE) $(GO) test -count=1 ./...

race:
	@echo "🧪 Running race tests..."
	@GOCACHE=$(GO_CACHE) $(GO) test -race -count=1 ./...

vet:
	@echo "🔎 Running go vet..."
	@GOCACHE=$(GO_CACHE) $(GO) vet ./...

vuln:
	@echo "🔍 Running vulnerability scan..."
	@govulncheck ./...
	@echo $?

lint:
	@echo "Running linters..."
	@GOCACHE=$(GO_CACHE) GOLANGCI_LINT_CACHE=$(LINT_CACHE) golangci-lint run --config .golangci.yml

clean:
	@echo "🧹 Cleaning binaries and coverage..."
	@rm -rf bin coverage.out coverage.html

cov:
	@echo "🧪 Running tests with coverage..."
	@$(GO) test ./... -covermode=atomic -coverprofile=coverage.out
	@$(GO) tool cover -func=coverage.out | tail -n1
	@$(GO) tool cover -html=coverage.out -o coverage.html
