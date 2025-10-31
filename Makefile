# Check to see if we can use ash, in Alpine images, or default to BASH.
SHELL_PATH = /bin/ash
SHELL = $(if $(wildcard $(SHELL_PATH)),/bin/ash,/bin/bash)

# ==============================================================================
# Go Installation
#
#    You need to have Go version 1.25 to run this code.
#
#    https://go.dev/dl/

# ==============================================================================
# Define dependencies

GOLANG          := golang:1.25
ALPINE          := alpine:3.22

BASE_IMAGE_NAME := localhost/urlshortener
VERSION         := 0.0.1
URLSHORTENER_IMAGE := $(BASE_IMAGE_NAME)/urlshortener:$(VERSION)

# ==============================================================================
# Install dependencies

dev-gotooling:
	go install honnef.co/go/tools/cmd/staticcheck@latest
	go install golang.org/x/vuln/cmd/govulncheck@latest
	go install golang.org/x/tools/cmd/goimports@latest

# ==============================================================================
# Building containers

build: urlshortener

urlshortener:
	docker build \
		-f zarf/docker/dockerfile.urlshortener \
		-t $(URLSHORTENER_IMAGE) \
		--build-arg BUILD_REF=$(VERSION) \
		--build-arg BUILD_DATE=$(shell date -u +"%Y-%m-%dT%H:%M:%SZ") \
		.

# ==============================================================================
# Running tests within the local computer

test-only:
	CGO_ENABLED=0 go test -count=1 ./...

test-race:
	CGO_ENABLED=1 go test -race -count=1 ./...

lint:
	CGO_ENABLED=0 go vet ./...
	staticcheck -checks=all ./...

vuln-check:
	govulncheck ./...

test: test-only lint vuln-check

# ==============================================================================
# Modules support

tidy:
	go mod tidy

deps-list:
	go list -m -u -mod=readonly all

deps-upgrade:
	go get -u -v ./...
	go mod tidy

# ==============================================================================
# Local development

build-binaries:
	go build -ldflags "-X main.build=`git rev-parse --short HEAD`" -o bin/urlshortener ./api/cmd/services/urlshortener
	go build -o bin/logfmt ./api/cmd/tooling/logfmt

run:
	go run api/cmd/services/urlshortener/main.go

run-formatted: build-binaries
	./bin/urlshortener 2>&1 | ./bin/logfmt -service=urlshortener

run-help:
	go run api/cmd/services/urlshortener/main.go --help

# ==============================================================================
# Help command

help:
	@echo "Usage: make <command>"
	@echo ""
	@echo "Commands:"
	@echo "  dev-gotooling     Install Go tooling"
	@echo "  build             Build the urlshortener container"
	@echo "  build-binaries    Build urlshortener and logfmt binaries"
	@echo "  urlshortener      Build the urlshortener container"
	@echo "  test-only         Run tests without race detection"
	@echo "  test-race         Run tests with race detection"
	@echo "  lint              Run linting tools"
	@echo "  vuln-check        Run vulnerability check"
	@echo "  test              Run all tests and checks"
	@echo "  tidy              Tidy go modules"
	@echo "  deps-list         List module dependencies"
	@echo "  deps-upgrade      Upgrade dependencies"
	@echo "  run               Run the urlshortener service locally"
	@echo "  run-formatted     Run urlshortener with formatted logs"
	@echo "  run-help          Show help for the urlshortener service"
	@echo "  help              Show this help message"