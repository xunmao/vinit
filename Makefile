# Makefile for vinit project
.DEFAULT_GOAL := all

.PHONY: build fmt vet clean all

# Build the project
build:
	go build -o vinit .

# Format the Go source files
fmt:
	go fmt ./...

# Vet the Go source files
vet:
	go vet ./...

# Run all checks (fmt, vet) and build
all: fmt vet build

# Clean build artifacts if any
clean:
	go clean