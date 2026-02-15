.PHONY: build test test-single lint install clean fmt vet

BINARY_NAME := ghs
BUILD_DIR := bin
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-X github.com/nyaran/ghs/cmd.Version=$(VERSION)"

build:
	go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) .

test:
	go test ./...

test-verbose:
	go test -v ./...

# 使い方: make test-single RUN=TestSaveSession PKG=./internal/session
test-single:
	go test -v -run $(RUN) $(PKG)

lint:
	golangci-lint run

install:
	go install $(LDFLAGS) .

clean:
	rm -rf $(BUILD_DIR)
	go clean

fmt:
	go fmt ./...
	goimports -w .

vet:
	go vet ./...
