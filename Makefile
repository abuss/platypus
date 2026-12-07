BIN_DIR ?= $(HOME)/.local/bin

.PHONY: install demos
install:
	GOBIN=$(BIN_DIR) go install -ldflags "-X main.version=$(shell git describe --tags --abbrev=0 2>/dev/null)" ./cmd/tie

DEMOS := $(wildcard docs/demos/*.demo)

demos:
	go build -o tie ./cmd/tie
	swiftc -O -o /tmp/tie-demo-drive docs/demos/drive.swift
	rm -f /tmp/tie-demo-grid
	for demo in $(DEMOS); do /tmp/tie-demo-drive $$demo || exit 1; done
	go run ./docs/demos/shrink docs/media/*.gif
