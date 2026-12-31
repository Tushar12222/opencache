# Project configuration
BINARY_NAME := opencache
MAIN_PACKAGE := ./main.go
BUILD_DIR := bin

# Default target
.DEFAULT_GOAL := help

.PHONY: help build run dev test cover fmt lint tidy clean

## help: Show available commands
help:
	@echo "Usage: make [target]"
	@echo ""
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

## build: Compile the binary
build:
	@mkdir -p $(BUILD_DIR)
	go build -ldflags="-s -w" -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PACKAGE)

## run: Build and run the application
run:
	go run .

## dev: Run with live reload (requires air)
dev:
	go run ://github.com

## test: Run all tests with race detection
test:
	go test -race -v ./...

## cover: Run tests and view coverage in browser
cover:
	go test -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

## fmt: Format Go source files
fmt:
	go fmt ./...

## lint: Run go vet and static analysis
lint:
	golangci-lint run ./...

## tidy: Clean up go.mod and go.sum
tidy:
	go mod tidy -v

## clean: Remove build artifacts and coverage files
clean:
	@rm -rf $(BUILD_DIR) coverage.out
