BINARY  := interlock
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -ldflags "-X main.version=$(VERSION)"
GO      ?= go
PREFIX  ?= $(HOME)/.local

PLATFORMS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64

.PHONY: build install uninstall test vet clean dist

build: ## Build the binary for the host platform
	$(GO) build $(LDFLAGS) -o $(BINARY) .

install: build ## Build and install to $(PREFIX)/bin
	install -d "$(PREFIX)/bin"
	install -m 0755 $(BINARY) "$(PREFIX)/bin/$(BINARY)"
	@echo "installed $(VERSION) -> $(PREFIX)/bin/$(BINARY)"

uninstall: ## Remove the installed binary
	rm -f "$(PREFIX)/bin/$(BINARY)"

test: build ## Run the built-in attack corpus
	./$(BINARY) test

vet: ## Static checks
	$(GO) vet ./...

clean: ## Remove build artifacts
	rm -f $(BINARY)
	rm -rf dist

dist: ## Cross-compile release binaries into dist/
	@mkdir -p dist
	@for p in $(PLATFORMS); do \
	  os=$${p%/*}; arch=$${p#*/}; \
	  echo "  building $$os/$$arch"; \
	  GOOS=$$os GOARCH=$$arch CGO_ENABLED=0 $(GO) build $(LDFLAGS) -o dist/$(BINARY)-$$os-$$arch . || exit 1; \
	done
	@echo "artifacts:"; ls -1 dist
