.PHONY: build run test clean install dev

BINARY_NAME=zfs-status-panel
BUILD_DIR=build

build:
	go build -o $(BUILD_DIR)/$(BINARY_NAME) .

run:
	go run .

test:
	go test -v ./...

clean:
	rm -rf $(BUILD_DIR)
	go clean

install: build
	sudo cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/

dev:
	nix develop

format:
	go fmt ./...

lint:
	golangci-lint run

deps:
	go mod tidy
	go mod download

.DEFAULT_GOAL := build