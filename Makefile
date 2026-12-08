GO ?= go

.PHONY: all build check test fmt vet export

all: check

build:
	$(GO) run ./cmd/befundbuild build

export:
	$(GO) run ./cmd/befundbuild export

check: vet test
	$(GO) run ./cmd/befundbuild check

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	gofmt -l -w .
