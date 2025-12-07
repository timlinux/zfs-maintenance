.PHONY: build run test clean install dev format lint deps pre-commit-install pre-commit-run coverage security nix-build

BINARY_NAME=zfs-status-panel
BUILD_DIR=build

build:
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) .

nix-build:
	nix run .#build

run:
	go run .

test:
	go test -v ./...

coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

clean:
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html
	go clean

install: build
	sudo cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/

dev:
	nix develop

format:
	go fmt ./...
	nixpkgs-fmt flake.nix

lint:
	golangci-lint run

deps:
	go mod tidy
	go mod download

# Pre-commit related targets
pre-commit-install:
	pre-commit install
	pre-commit install --hook-type commit-msg

pre-commit-run:
	pre-commit run --all-files

pre-commit-update:
	pre-commit autoupdate

# Security checks
security:
	gosec ./...
	trivy fs .

# Documentation checks
docs-check:
	scripts/check-links.sh

# Git configuration
git-config:
	git config commit.template .gitmessage
	git config core.editor "${EDITOR:-vim}"

# Setup development environment
setup: pre-commit-install git-config
	@echo "Development environment setup complete!"
	@echo "Run 'make pre-commit-run' to test all hooks"

.DEFAULT_GOAL := build
