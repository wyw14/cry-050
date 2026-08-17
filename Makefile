# Number of build instances to keep in `make`.
KEEP_BUILDS ?= 3

GO ?= go
GOFLAGS ?= -trimpath
WEB_NPM ?= npm
WEB_DIR ?= web

.PHONY: all build test test-race vet fmt tidy web web-install web-build web-test clean seed run

all: fmt vet test web-build

build:
	$(GO) build $(GOFLAGS) ./...

test:
	$(GO) test ./...

test-race:
	$(GO) test -race ./...

vet:
	$(GO) vet ./...

fmt:
	@out=$$(gofmt -l . 2>&1) && if [ -n "$$out" ]; then echo "$$out"; exit 1; fi

tidy:
	$(GO) mod tidy

run:
	$(GO) run ./cmd/server

seed:
	$(GO) run ./scripts/seed

web-install:
	cd $(WEB_DIR) && $(WEB_NPM) install

web-build: web-install
	cd $(WEB_DIR) && $(WEB_NPM) run build

web-test: web-install
	cd $(WEB_DIR) && $(WEB_NPM) run test -- --run

web: web-test web-build

clean:
	rm -rf $(WEB_DIR)/node_modules $(WEB_DIR)/dist var
