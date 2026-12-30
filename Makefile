VERSION  := 1.26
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
	@printf "\n\033[1mUsage:\033[0m make \033[36m<target>\033[0m\n\n"
	@grep -hE '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "} \
		{printf "  \033[2m%2d.\033[0m \033[36m%-15s\033[0m %s\n", NR, $$1, $$2}'
	@echo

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

build: net ## build engine binary
	@mkdir -p $(dir $(EXE))
	CGO_ENABLED=0 go build $(GCFLAGS) $(LDFLAGS) -o $(EXE) ./cmd
	chmod +x $(EXE)

run: build ## build and run engine binary
	./$(EXE)

bench: build ## run built-in benchmark
	./$(EXE) bench

test: net ## run unit tests
	go test ./...

cover: net ## run unit tests and view coverage report
	go test -coverprofile=cover.out ./...
	go tool cover -html=cover.out

race: net ## run tests with race detection
	go test --race ./...

clean: ## remove binary and caches
	rm -rf $(BIN_DIR)/$(BIN_NAME)
	go clean -cache -testcache

docker: net ## build via Docker and export the binary
	docker build --build-arg VERSION=$(VERSION) --target exporter --output ./$(BIN_DIR) .

define cross_build
	env CGO_ENABLED=0 GOOS=$(1) GOARCH=$(2) go build $(GCFLAGS) -ldflags="-s -w -X 'main.version=$(VERSION)'" -o $(BIN_DIR)/$(BIN_NAME)-$(1)-$(2)$(3) ./cmd
endef

linux: net ## cross-compile for linux/amd64
	$(call cross_build,linux,amd64,)

windows: net ## cross-compile for windows/amd64
	$(call cross_build,windows,amd64,.exe)

mac: net ## cross-compile for darwin/arm64
	$(call cross_build,darwin,arm64,)
