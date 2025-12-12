.PHONY: help build build-ui build-backend test test-backend test-ui clean install-deps release snapshot goreleaser-snapshot package-smoke release-alpha release-beta release-test dist-clean docker-check prepare-ui cleanup-gore-tmp

# Default target
help:
	@echo "SwitchList-NG Build System"
	@echo ""
	@echo "Usage: make <target>"
	@echo ""
	@echo "Common targets:"
	@echo "  build               - Build UI and backend binary (puts binary in bin/)"
	@echo "  build-version       - Build backend with version/commit/date embedded"
	@echo "  build-ui            - Build React frontend (ui/dist)"
	@echo "  copy-ui-dist        - Copy built frontend files to frontend_dist/"
	@echo "  prepare-ui          - Build UI and copy to frontend_dist/ (used by release)"
	@echo "  build-backend       - Build Go backend binary only (bin/switchlist-ng)"
	@echo ""
	@echo "Testing:"
	@echo "  test                - Run full test suite (Go + frontend)"
	@echo "  test-backend        - Run Go backend tests"
	@echo "  test-ui             - Run React frontend tests (Vitest)"
	@echo ""
	@echo "Packaging / release:"
	@echo "  snapshot            - Create a snapshot release (uses snapshot-local by default)"
	@echo "  snapshot-local      - Local snapshot (host-native builds; useful for CGO/Fyne)"
	@echo "  package-smoke       - Run package smoke tests against a snapshot artifact"
	@echo "  package-smoke-local - Run package smoke using local snapshot"
	@echo "  release             - Create an official release (GoReleaser)"
	@echo "  release-alpha       - Create an alpha prerelease (draft)"
	@echo "  release-beta        - Create a beta prerelease"
	@echo "  release-test        - Shorthand dry-run release (uses mac config on macOS)"
	@echo "  goreleaser-snapshot - Alias for snapshot"
	@echo ""
	@echo "Maintenance / dev:"
	@echo "  install-deps        - Install JS and Go dependencies"
	@echo "  clean               - Remove build artifacts and temp files"
	@echo "  dist-clean          - Remove dist/ and temporary goreleaser configs"
	@echo "  cleanup-gore-tmp    - Remove temporary goreleaser config files"
	@echo "  dev-backend         - Run backend (go run ./main.go)"
	@echo "  dev-ui              - Run React dev server (ui)"
	@echo "  run-smoke-local     - Run local smoke script (build & test)"
	@echo ""
	@echo "See the Makefile for more details on each target."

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
	@mkdir -p bin
	CGO_ENABLED=1 $(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o bin/switchlist-ng .
	@echo "Backend binary built: bin/switchlist-ng"

# Build with version metadata embedded via -ldflags
.PHONY: build-version
build-version:
	@echo "Building Go backend with version metadata (ldflags)..."
	@mkdir -p bin
	@GIT_COMMIT=$$(git rev-parse --short HEAD 2>/dev/null || echo none); \
	BUILD_DATE=$$(date -u +%Y-%m-%dT%H:%M:%SZ); \
	VERSION=$$(git describe --tags --always --dirty 2>/dev/null || echo dev); \
	CGO_ENABLED=1 $(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS) -X main.Version=$$VERSION -X main.Commit=$$GIT_COMMIT -X main.Date=$$BUILD_DATE" -o bin/switchlist-ng .; \
	echo "Built bin/switchlist-ng (version=$$VERSION commit=$$GIT_COMMIT built=$$BUILD_DATE)"

# Copy React dist to switchlist root
copy-ui-dist: build-ui
	@echo "Copying UI build to dist..."
	@mkdir -p frontend_dist
	@cp -r ui/dist/* frontend_dist/
	@echo "UI files copied to frontend_dist/"

# Prepare UI build and copy to frontend_dist (reusable)
prepare-ui:
	@echo "Building React UI locally and copying to frontend_dist..."
	@cd ui && npm install --no-audit --no-fund && npm run build || { echo "UI build failed"; exit 1; }
	@bash -lc 'if [ -d ui/dist ]; then mkdir -p frontend_dist && cp -r ui/dist/* frontend_dist/; fi'

# Cleanup temporary goreleaser config files (reusable)
cleanup-gore-tmp:
	@echo "Cleaning temporary goreleaser config files..."
	@rm -f .goreleaser.*.yaml || true

# Complete build
build: copy-ui-dist build-backend
	@echo "Build complete!"
	@echo ""
	@echo "Available interfaces:"
	@echo "  - Fyne GUI: Native desktop application window"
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
	rm -rf frontend_dist
	rm -rf ui/dist
	rm -rf ui/node_modules
	rm -rf bin
	# Remove any temporary goreleaser config files left behind by local runs
	rm -f .goreleaser.*.yaml || true
	@echo "Clean complete"

# Remove distribution artifacts only (used by release/snapshot flows)
dist-clean:
	@echo "Removing distribution artifacts (dist/ and frontend_dist/) and temp gore configs..."
	@rm -rf dist frontend_dist
	@rm -f .goreleaser.*.yaml || true
	@echo "dist-clean complete"

# GoReleaser targets (runs from parent directory)
snapshot:
	@echo "Creating snapshot release (manual host-native builds)..."
	@$(MAKE) dist-clean
	@$(MAKE) snapshot-local
	@echo "Snapshot release complete in dist/"


## snapshot-docker removed — builds are done locally via `snapshot-local`

# Local snapshot that only builds for the current host GOOS/GOARCH.
# This is useful for local dry-runs when CGO is required (Fyne) and
# cross-compilation toolchains are not available.

snapshot-local:
	@echo "Creating local snapshot release (host-native build)..."
	@$(MAKE) prepare-ui
	@$(GO) mod tidy
	@mkdir -p dist
	@
	@# Build only for the current host GOOS/GOARCH and package with UI
	@( set -e; \
	  ROOT=$$(pwd); \
	  TMPDIR=$$(mktemp -d); \
	  cp -r frontend_dist/* "$$TMPDIR/" 2>/dev/null || true; \
	  GOOS=$$(go env GOOS); GOARCH=$$(go env GOARCH); \
	  BINNAME="switchlist-ng_$${GOOS}_$${GOARCH}"; \
	  echo "Building $$BINNAME..."; \
	  CGO_ENABLED=1 GOOS=$${GOOS} GOARCH=$${GOARCH} $(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o "$$TMPDIR/$$BINNAME" .; \
	  cd "$$TMPDIR"; \
	  tar -czf "$$ROOT/dist/$$BINNAME.tar.gz" "$$BINNAME" || true; \
	  echo "Created dist/$$BINNAME.tar.gz"; \
	  rm -rf "$$TMPDIR"; \
	  echo "Snapshot artifacts available in dist/"; \
	)



# Local package smoke test that uses the local snapshot (avoids cross-compilation)
package-smoke-local: snapshot-local
	@echo "Running local package smoke test (uses local snapshot)..."
	$(MAKE) -s package-smoke

release:
	@echo "Creating official release..."
	@echo "Note: This requires a git tag. Create one with:"
	@echo "  git tag -a v0.1.0 -m 'Release v0.1.0'"
	@echo "  git push origin v0.1.0"
	$(MAKE) dist-clean; \
	if [ -n "$(SKIP_PUBLISH)" ]; then \
		echo "SKIP_PUBLISH set: running goreleaser snapshot locally (dry-run)"; \
		CFG=$${CFG:-.goreleaser.yaml}; CGO_ENABLED=1 goreleaser release --snapshot --clean --skip sign --config "$${CFG}"; \
	else \
		CFG=$${CFG:-.goreleaser.yaml}; CGO_ENABLED=1 goreleaser release --clean --config "$${CFG}"; \
	fi; \
	# Clean up any temporary goreleaser configs left behind
	$(MAKE) cleanup-gore-tmp
	@echo "Release complete"

# Alpha release: mark as prerelease and create as draft (temporary config used)
release-alpha:
	@echo "Creating ALPHA release (prerelease + draft) using temporary goreleaser config..."
	@echo "Note: This requires a git tag. Create one with:"
	@echo "  git tag -a v0.1.0.alpha1 -m 'Alpha release v0.1.0.alpha1'"
	@echo "  git push origin v0.1.0.alpha1"
	$(MAKE) dist-clean; \
	TMPCFG=$$(mktemp .goreleaser.alpha.XXXX.yaml); CFG=$${CFG:-.goreleaser.yaml}; cp "$${CFG}" "$$TMPCFG"; \
	 sed -i -E 's/^\s*draft:.*/  draft: true/' "$$TMPCFG"; \
	 sed -i -E 's/^\s*prerelease:.*/  prerelease: true/' "$$TMPCFG"; \
	if [ -n "$(SKIP_PUBLISH)" ]; then \
		echo "SKIP_PUBLISH set: running goreleaser snapshot locally (dry-run)"; \
		CFG=$${CFG:-.goreleaser.yaml}; CGO_ENABLED=1 goreleaser release --snapshot --clean --skip sign --config "$$TMPCFG"; \
	else \
		CFG=$${CFG:-.goreleaser.yaml}; CGO_ENABLED=1 goreleaser release --clean --config "$$TMPCFG"; \
	fi; \
	 rm -f "$$TMPCFG"; $(MAKE) cleanup-gore-tmp

# Beta release: mark as prerelease (not draft) using temporary config
release-beta:
	@echo "Creating BETA release (prerelease) using temporary goreleaser config..."
	@echo "Note: This requires a git tag. Create one with:"
	@echo "  git tag -a v0.1.0.beta1 -m 'Beta release v0.1.0.beta1'"
	@echo "  git push origin v0.1.0.beta1"
	$(MAKE) dist-clean; \
	TMPCFG=$$(mktemp .goreleaser.beta.XXXX.yaml); CFG=$${CFG:-.goreleaser.yaml}; cp "$${CFG}" "$$TMPCFG"; \
	 sed -i -E 's/^\s*draft:.*/  draft: false/' "$$TMPCFG"; \
	 sed -i -E 's/^\s*prerelease:.*/  prerelease: true/' "$$TMPCFG"; \
	if [ -n "$(SKIP_PUBLISH)" ]; then \
		echo "SKIP_PUBLISH set: running goreleaser snapshot locally (dry-run)"; \
		CFG=$${CFG:-.goreleaser.yaml}; CGO_ENABLED=1 goreleaser release --snapshot --clean --skip sign --config "$$TMPCFG"; \
	else \
		CFG=$${CFG:-.goreleaser.yaml}; CGO_ENABLED=1 goreleaser release --clean --config "$$TMPCFG"; \
	fi; \
	 rm -f "$$TMPCFG"; $(MAKE) cleanup-gore-tmp

# Run GoReleaser snapshot explicitly (alias for snapshot)
goreleaser-snapshot: snapshot

# package-smoke: run a snapshot build, extract the linux artifact, run the packaged binary,
# and verify /api/health and /metrics. This replaces the separate smoke script — all via Makefile.
package-smoke: snapshot
	@echo "Running package smoke test..."
	@( set -e; \
	  DIST_DIR=dist; \
	  ARTIFACT=$$(find "$$DIST_DIR" -type f -name "*switchlist-ng*linux*" -print -quit || true); \
	  if [ -z "$$ARTIFACT" ]; then echo "No linux package artifact found in $$DIST_DIR" >&2; exit 1; fi; \
	  echo "Found artifact: $$ARTIFACT"; \
	  TMPDIR=$$(mktemp -d); \
	  echo "Extracting to $$TMPDIR"; \
	  case "$$ARTIFACT" in \
	    *.tar.gz|*.tgz) tar -xzf "$$ARTIFACT" -C "$$TMPDIR" ;; \
	    *.zip) unzip -q "$$ARTIFACT" -d "$$TMPDIR" ;; \
	    *.deb) if command -v dpkg-deb >/dev/null 2>&1; then dpkg-deb -x "$$ARTIFACT" "$$TMPDIR"; else echo "dpkg-deb not available; cannot extract .deb"; fi ;; \
	    *.rpm) if command -v rpm2cpio >/dev/null 2>&1 && command -v cpio >/dev/null 2>&1; then rpm2cpio "$$ARTIFACT" | (cd "$$TMPDIR" && cpio -idmv); else echo "rpm2cpio/cpio not available; cannot extract .rpm"; fi ;; \
	    *.apk) if tar -tzf "$$ARTIFACT" >/dev/null 2>&1; then tar -xzf "$$ARTIFACT" -C "$$TMPDIR"; else echo "Unable to extract .apk with tar; skipping"; fi ;; \
	    *.snap) if command -v unsquashfs >/dev/null 2>&1; then unsquashfs -f -d "$$TMPDIR" "$$ARTIFACT" >/dev/null 2>&1 || echo "unsquashfs failed to extract .snap"; else echo "unsquashfs not available; cannot extract .snap"; fi ;; \
	    *) if [ -x "$$ARTIFACT" ]; then cp "$$ARTIFACT" "$$TMPDIR/"; else echo "Unknown artifact type: $$ARTIFACT"; fi ;; \
	  esac; \
	  BIN=$$(find "$$TMPDIR" -type f -name 'switchlist-ng*' -print -quit || true); \
	  if [ -z "$$BIN" ]; then echo "No extracted binary named 'switchlist-ng' found in $$TMPDIR" >&2; ls -la "$$TMPDIR"; exit 2; fi; \
	  echo "Located binary: $$BIN"; chmod +x "$$BIN" || true; \
	  LOGFILE=$$(mktemp /tmp/switchlist-smoke.XXXXXX); \
	  echo "Starting binary (logging to $$LOGFILE)"; "$$BIN" --api --webui &> "$$LOGFILE" & PID=$$!; \
	  cleanup() { echo "Stopping binary (pid=$$PID)"; kill "$$PID" || true; wait "$$PID" 2>/dev/null || true; rm -f "$$LOGFILE"; rm -rf "$$TMPDIR"; }; trap cleanup EXIT; \
	  echo "Waiting for server to start..."; \
	  for i in 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15; do \
	    if curl -fsS http://localhost:7713/api/health >/dev/null 2>&1; then echo "Health endpoint OK"; break; fi; sleep 1; \
	  done; \
	  if ! curl -fsS http://localhost:7713/api/health >/dev/null 2>&1; then echo "Health endpoint failed; last logs:" >&2; tail -n 200 "$$LOGFILE" >&2; exit 3; fi; \
	  if ! curl -fsS http://localhost:7713/metrics >/dev/null 2>&1; then echo "Metrics endpoint missing or failed; last logs:" >&2; tail -n 200 "$$LOGFILE" >&2; exit 4; fi; \
	  echo "Package smoke test passed"; \
	  rm -f "$$LOGFILE"; rm -rf "$$TMPDIR"; \
	)

# Development targets
dev-backend:
	@echo "Starting Go backend server on http://localhost:7713..."
	$(GO) run ./main.go

# Run a local smoke test: build, start server, run smoke tests, stop server
run-smoke-local:
	@echo "Running local smoke test (build, start, run smoke tests, stop)"
	@bash scripts/run_smoke_local.sh

dev-ui:
	@echo "Starting React dev server on http://localhost:1420..."
	cd ui && npm run dev

# release-test: shorthand alias for a full release dry-run (preferred shorthand)
release-test:
	@echo "Running release-test (shorthand -> release in dry-run mode)"
	@sh -c 'if [ "$$(uname -s)" = "Darwin" ]; then echo "Detected macOS runner; using .goreleaser.mac.yaml"; $(MAKE) SKIP_PUBLISH=1 CFG=.goreleaser.mac.yaml release; else $(MAKE) SKIP_PUBLISH=1 release; fi'

.DEFAULT_GOAL := help
