APP_NAME=async-merge
DRIVER_NAME=git-async-driver
LDFLAGS="-s -w"

BASE_FILE ?= testFiles/base.ts
LOCAL_FILE ?= testFiles/local.ts
MASTER_FILE ?= testFiles/master.ts

.PHONY: all build build-opt test run run-dev clean tidy reset-local

all: tidy build test

build:
	@echo "🔨 Building CLI and Git Driver..."
	go build -o $(APP_NAME) ./cmd/async-merge
	go build -o $(DRIVER_NAME) ./cmd/git-driver

build-opt:
	@echo "📦 Building optimized production binaries..."
	go build -ldflags=$(LDFLAGS) -o $(APP_NAME) ./cmd/async-merge
	go build -ldflags=$(LDFLAGS) -o $(DRIVER_NAME) ./cmd/git-driver

test:
	@echo "🧪 Running test suite..."
	go test ./internal/... -v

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