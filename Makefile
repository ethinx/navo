BINARY ?= navo
SERVER_BINARY ?= navo-server
PKG ?= ./cmd/navo
SERVER_PKG ?= ./cmd/navo-server
GO ?= go

.PHONY: all build build-server test fmt clean

all: build

build:
	$(GO) build -o $(BINARY) $(PKG)

build-server:
	$(GO) build -o $(SERVER_BINARY) $(SERVER_PKG)

test:
	$(GO) test ./...

fmt:
	$(GO) fmt ./...

clean:
	rm -f $(BINARY) $(SERVER_BINARY)
