.DEFAULT_GOAL := all
.PHONY: all help build test test-short bench cover fmt vet lint check tidy example run clean

all: build vet test ## Build, vet and test (default)

help: ## List the available targets
	@awk -F ':.*## ' '/^[a-z-]+:.*## / { printf "  %-12s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

build: ## Compile the library and the example
	go build ./...

test: ## Run every test, listing each one (never cached)
	go test -v -count=1 -timeout 60s .

test-short: ## Run the tests with summary output only
	go test -timeout 60s ./...

bench: ## Measure rendering speed for 1,000 and 10,000 rows
	go test -run '^$$' -bench . -benchmem .

cover: ## Run the tests and write coverage.html
	go test -count=1 -timeout 60s -coverprofile=coverage.out .
	go tool cover -func=coverage.out | tail -1
	go tool cover -html=coverage.out -o coverage.html

fmt: ## Format the code
	gofmt -w .

vet: ## Run go vet
	go vet ./...

lint: ## Run golangci-lint (must be installed separately)
	golangci-lint run

check: ## Verify formatting, vet and test, without changing files
	@test -z "$$(gofmt -l .)" || { echo "Run 'make fmt' on:"; gofmt -l .; exit 1; }
	go vet ./...
	go test -count=1 -timeout 60s ./...

tidy: ## Update go.mod and go.sum
	go mod tidy

example: ## Run the example program
	go run ./example

run: example ## Same as example

clean: ## Remove generated files
	rm -f coverage.out coverage.html
