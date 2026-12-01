VERSION  := 1.25
BIN_DIR  := bin
BIN_NAME := ranga-$(VERSION)

EXE      ?= $(BIN_DIR)/$(BIN_NAME)

GCFLAGS  := -gcflags="all=-B"
LDFLAGS  := -ldflags="-s -w -X main.version=$(VERSION)"

NET_DIR  := internal/evaluate/nnue/weights
NET_BIN  := $(NET_DIR)/net.bin
NET_META := $(NET_DIR)/NET

EVALFILE ?=

SHA      := $(shell command -v sha256sum >/dev/null 2>&1 && echo sha256sum || echo shasum -a 256)

.DEFAULT_GOAL := help

.PHONY: help net build run bench test cover race clean docker linux windows mac

help:
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  %-15s %s\n", $$1, $$2}'

net: ## download/verify NNUE weights
	@mkdir -p $(NET_DIR)
ifneq ($(EVALFILE),)
	cp "$(EVALFILE)" $(NET_BIN)
else
	@. ./$(NET_META); \
	have=""; \
	if [ -f $(NET_BIN) ]; then have=$$($(SHA) $(NET_BIN) | cut -d' ' -f1); fi; \
	if [ "$$have" = "$$sha256" ]; then exit 0; fi; \
	echo "fetching net $$sha256"; \
	curl -fL -o $(NET_BIN).tmp "$$url" || { rm -f $(NET_BIN).tmp; echo "download failed"; exit 1; }; \
	got=$$($(SHA) $(NET_BIN).tmp | cut -d' ' -f1); \
	if [ "$$got" != "$$sha256" ]; then rm -f $(NET_BIN).tmp; echo "checksum mismatch: got $$got"; exit 1; fi; \
	mv $(NET_BIN).tmp $(NET_BIN)
endif

build: net ## Build engine binary
	@mkdir -p $(dir $(EXE))
	CGO_ENABLED=0 go build $(GCFLAGS) $(LDFLAGS) -o $(EXE) ./cmd
	chmod +x $(EXE)

run: build ## Build and run engine binary
	./$(EXE)

bench: build ## Run built-in benchmark
	./$(EXE) bench

test: net ## Run unit tests
	go test ./...

cover: net ## Run unit tests and view coverage report
	go test -coverprofile=cover.out ./...
	go tool cover -html=cover.out

race: net ## Run tests with race detection
	go test --race ./...

clean: ## Remove binary and caches
	rm -rf $(BIN_DIR)/$(BIN_NAME)
	go clean -cache -testcache

docker: net ## Build via Docker and export the binary
	docker build --build-arg VERSION=$(VERSION) --target exporter --output ./$(BIN_DIR) .

define cross_build
	env CGO_ENABLED=0 GOOS=$(1) GOARCH=$(2) go build $(GCFLAGS) -ldflags="-s -w -X 'main.version=$(VERSION)'" -o $(BIN_DIR)/$(BIN_NAME)-$(1)-$(2)$(3) ./cmd
endef

linux: net ## Cross-compile for linux/amd64
	$(call cross_build,linux,amd64,)

windows: net ## Cross-compile for windows/amd64
	$(call cross_build,windows,amd64,.exe)

mac: net ## Cross-compile for darwin/arm64
	$(call cross_build,darwin,arm64,)
