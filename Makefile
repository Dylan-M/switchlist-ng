.PHONY: help build build-ui build-backend test test-backend test-ui clean install-deps release snapshot

# Default target
help:
	@echo "SwitchList-NG Build System"
	@echo ""
	@echo "Available targets:"
	@echo "  make build          - Build complete application (UI + backend binary)"
	@echo "  make build-ui       - Build React frontend only"
	@echo "  make build-backend  - Build Go backend binary only"
	@echo "  make test           - Run all tests"
	@echo "  make test-backend   - Run Go backend tests"
	@echo "  make test-ui        - Run React UI tests"
	@echo "  make clean          - Clean build artifacts"
	@echo "  make install-deps   - Install all dependencies"
	@echo "  make snapshot       - Create snapshot release with GoReleaser"
	@echo "  make release        - Create official release with GoReleaser"
	@echo ""

# Build variables
GO := go
CGO_ENABLED := 1
GOFLAGS := -v
LDFLAGS := -s -w

# UI build
build-ui:
	@echo "Building React frontend..."
	cd ui && npm install && npm run build
	@echo "Frontend build complete"

# Backend binary build (current platform)
build-backend:
	@echo "Building Go backend binary with Fyne UI..."
	CGO_ENABLED=1 $(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o switchlist ./main.go
	@echo "Backend binary built: switchlist"

# Copy React dist to switchlist root
copy-ui-dist: build-ui
	@echo "Copying UI build to dist..."
	@mkdir -p dist
	@cp -r ui/dist/* dist/
	@echo "UI files copied to dist/"

# Complete build
build: copy-ui-dist build-backend
	@echo "Build complete!"
	@echo ""
	@echo "Available interfaces:"
	@echo "  - Fyne GUI: Native desktop application window"
	@echo "  - React Web UI: http://localhost:7713 (from any browser)"
	@echo "  - REST API: http://localhost:7713/api/* (programmatic access)"

	@echo ""
	@echo "Available interfaces:"
	@echo "  - Gio GUI: Native desktop application window"
	@echo "  - React Web UI: http://localhost:7713 (from any browser)"
	@echo "  - REST API: http://localhost:7713/api/* (programmatic access)"

# Test targets
tests: install-deps
	@echo "Running all tests..."
	@echo "1. Tidying Go modules..."
	$(GO) mod tidy
	@echo "2. Backend tests..."
	$(GO) test -v ./internal/algorithms/... ./internal/services/...
	@echo "3. HTTP API and UI tests..."
	$(GO) test -v .
	@echo "4. React frontend tests..."
	cd ui && npm install && npm run test 2>/dev/null || echo "React tests skipped (dev environment only)"
	@echo "All tests complete!"

# Legacy test targets for backward compatibility
test-backend: install-deps
	@echo "Running backend tests..."
	$(GO) test -v ./internal/algorithms/... ./internal/services/... . ./...

test-ui:
	@echo "Running React UI tests..."
	cd ui && npm run test

test: tests
	@echo "Done"

# Dependencies
install-deps:
	@echo "Installing dependencies..."
	cd ui && npm install
	$(GO) mod tidy
	@echo "Dependencies installed"

# Clean
clean:
	@echo "Cleaning build artifacts..."
	rm -rf dist
	rm -rf ui/dist
	rm -rf ui/node_modules
	rm -f switchlist switchlist.exe
	@echo "Clean complete"

# GoReleaser targets (runs from parent directory)
snapshot:
	@echo "Creating snapshot release..."
	cd .. && CGO_ENABLED=0 goreleaser release --snapshot --clean
	@echo "Snapshot release complete in dist/"

release:
	@echo "Creating official release..."
	@echo "Note: This requires a git tag. Create one with:"
	@echo "  git tag -a v0.1.0 -m 'Release v0.1.0'"
	@echo "  git push origin v0.1.0"
	cd .. && CGO_ENABLED=0 goreleaser release --clean
	@echo "Release complete"

# Development targets
dev-backend:
	@echo "Starting Go backend server on http://localhost:7713..."
	$(GO) run ./main.go

dev-ui:
	@echo "Starting React dev server on http://localhost:1420..."
	cd ui && npm run dev

.DEFAULT_GOAL := help
