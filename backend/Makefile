SHELL := sh
BIN := $(CURDIR)/bin
ENV_FILE ?= ../.env

-include $(ENV_FILE)
export

export GOBIN := $(BIN)

ifeq ($(OS),Windows_NT)
EXE := .exe
endif

.PHONY: run build tools fmt fmt-check vet lint test tidy

run:
	go run ./cmd/app

build:
	go build -o "bin/studio$(EXE)" ./cmd/app

tools:
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0

fmt:
	gofmt -w .

fmt-check:
	@files="$$(gofmt -l .)" || exit $$?; \
	if [ -n "$$files" ]; then printf '%s\n' "$$files"; exit 1; fi

vet:
	go vet ./...

lint:
	"$(BIN)/golangci-lint$(EXE)" run ./...

test:
	go test -race -timeout 5m ./...

tidy:
	go mod tidy
