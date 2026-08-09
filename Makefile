APP_NAME=async-merge
DRIVER_NAME=git-async-driver
LDFLAGS="-s -w"

BASE_FILE ?= testFiles/base.ts
LOCAL_FILE ?= testFiles/local.ts
MASTER_FILE ?= testFiles/master.ts

.PHONY: all build build-opt test test-unit test-integration test-e2e test-all smoke-git-driver run run-dev clean tidy reset-local reset-debounce

all: tidy build test

build:
	@echo "🔨 Building CLI and Git Driver..."
	go build -o $(APP_NAME) ./cmd/async-merge
	go build -o $(DRIVER_NAME) ./cmd/git-driver

build-opt:
	@echo "📦 Building optimized production binaries..."
	go build -ldflags=$(LDFLAGS) -o $(APP_NAME) ./cmd/async-merge
	go build -ldflags=$(LDFLAGS) -o $(DRIVER_NAME) ./cmd/git-driver

# Default CI suite: unit + offline integration (no live API / real mergiraf).
test: test-unit test-integration

test-unit:
	@echo "🧪 Unit tests (./internal/...)"
	go test ./internal/... -count=1

test-integration:
	@echo "🧪 Integration tests (offline RunWith + mocked LLM/mergiraf)"
	go test ./test/integration/... -count=1

# Opt-in black-box CLI E2E (build tags). Uses fake mergiraf on PATH + httptest Groq.
test-e2e:
	@echo "🧪 E2E tests (black-box CLI)"
	go test -tags=e2e ./test/e2e/... -count=1 -timeout 120s

test-all: test test-e2e

# Dev-only: real Git merge driver + mergiraf + live LLM (loads .env if present).
# Not wired into make test / CI.
smoke-git-driver: build
	@echo "🔥 Dev smoke: Git merge driver (live)"
	@bash scripts/smoke-git-driver.sh

run: build
	@echo "🚀 Running async-merge on test files..."
	./$(APP_NAME) $(BASE_FILE) $(LOCAL_FILE) $(MASTER_FILE)

reset-debounce:
	rm -rf $(HOME)/.cache/async-merge/debounce/

reset-local:
	@echo "♻️  Restoring pristine testFiles/local.ts from old-local.ts..."
	cp testFiles/old-local.ts testFiles/local.ts

run-dev: reset-local
	@echo "🚀 Live running async-merge..."
	go run ./cmd/async-merge $(BASE_FILE) $(LOCAL_FILE) $(MASTER_FILE)

clean:
	@echo "🧹 Cleaning up binaries..."
	rm -f $(APP_NAME) $(DRIVER_NAME)

tidy:
	@echo "📚 Tidying dependencies..."
	go mod tidy
