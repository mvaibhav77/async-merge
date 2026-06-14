APP_NAME=async-merge
DRIVER_NAME=git-async-driver
LDFLAGS="-s -w"

.PHONY: all build build-opt test clean tidy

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

clean:
	@echo "🧹 Cleaning up binaries..."
	rm -f $(APP_NAME) $(DRIVER_NAME)

tidy:
	@echo "📚 Tidying dependencies..."
	go mod tidy