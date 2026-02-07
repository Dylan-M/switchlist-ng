# Developer Documentation - SwitchList NG

Welcome to the SwitchList NG developer documentation. This guide covers architecture, building from source, contributing, and API reference.

## Table of Contents

1. [Architecture Overview](#architecture-overview)
2. [Technology Stack](#technology-stack)
3. [Repository Structure](#repository-structure)
4. [Building from Source](#building-from-source)
5. [Development Workflow](#development-workflow)
6. [API Reference](#api-reference)
7. [Contributing](#contributing)
8. [Testing](#testing)
9. [Deployment](#deployment)

---

## Architecture Overview

SwitchList NG is a modern, cross-platform application with a clean separation between frontend UI and backend services.

### High-Level Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                     Desktop UI Layer                         │
├──────────────────────────────┬──────────────────────────────┤
│  Fyne (Native GUI)           │  React Web (Future/Optional) │
│  └─ Go/Fyne Framework        │  └─ React 18 + Redux Toolkit │
└──────────────┬───────────────┴──────────────┬───────────────┘
               │                              │
               └──────────────┬───────────────┘
                              │
                    HTTP REST API (Go)
                              │
        ┌─────────────────────┼─────────────────────┐
        │                     │                     │
        ▼                     ▼                     ▼
   ┌─────────┐         ┌─────────────┐      ┌──────────────┐
   │ Layout  │         │ Assignment  │      │   Reports    │
   │ Service │         │  Algorithm  │      │ Generation   │
   └────┬────┘         └─────┬───────┘      └──────┬───────┘
        │                     │                     │
        └─────────────────────┼─────────────────────┘
                              │
                    ┌─────────▼─────────┐
                    │   SQLite DB       │
                    │   layouts.db      │
                    └───────────────────┘
```

### Core Components

**Backend (Go)**
- **HTTP Server**: REST API endpoints for all operations
- **Database Layer**: SQLite persistence with CRUD operations
- **Algorithm Engine**: Car assignment, graph pathfinding, report generation
- **Services**: Business logic orchestration
- **Config Manager**: Configuration and secrets management
- **Observability**: Logging, tracing, metrics via OpenTelemetry

**Frontend (Fyne - Native GUI)**
- **Main Layout**: Sidebar navigation and content area
- **Pages**: Layouts, Trains, Cars, Industries, Dashboard
- **Dialogs**: Create/edit forms with validation
- **State Management**: Local state with service coordination
- **HTTP Client**: Async requests to backend API

**Frontend Alternative (React - Optional)**
- **Redux Store**: Centralized state management
- **Components**: Reusable UI components with Chakra UI
- **Pages**: Matches Fyne layout/functionality
- **API Integration**: Fetch wrapper for HTTP calls
- **Build System**: Vite for rapid development and production builds

---

## Technology Stack

### Backend

| Component | Technology | Version |
|-----------|-----------|---------|
| **Language** | Go | 1.22.4+ |
| **Web Framework** | Standard library (net/http) | Built-in |
| **Database** | SQLite 3 | Embedded |
| **ORM/Query** | Direct SQL | sqlite3 driver |
| **GUI Framework** | Fyne | v2.x |
| **Logging** | Custom structured logger | Internal |
| **Tracing** | OpenTelemetry | v1.39+ |
| **Metrics** | Prometheus client | v1.20+ |
| **Configuration** | YAML parsing | gopkg.in/yaml.v3 |

### Frontend (React)

| Component | Technology | Version |
|-----------|-----------|---------|
| **Framework** | React | 18.x |
| **Language** | TypeScript | 5.x |
| **State Mgmt** | Redux Toolkit | 1.x |
| **UI Library** | Chakra UI | 3.x |
| **Router** | React Router | 7.x |
| **Build Tool** | Vite | 7.x |
| **Testing** | Vitest + React Testing Library | Latest |
| **E2E Testing** | Playwright | Latest |

---

## Repository Structure

```
switchlist-ng/
├── main.go                          # Main entry point
├── ui.go                            # Fyne GUI setup
├── go.mod / go.sum                  # Go dependencies
├── Makefile                         # Build targets
├── .github/workflows/
│   └── ci.yml                       # GitHub Actions CI/CD
├── frontend_dist/                   # Built React UI (embedded)
│   ├── index.html
│   ├── assets/
│   └── ...
├── docs/
│   ├── README.md                    # Documentation index
│   ├── USER_GUIDE.md                # End-user guide
│   ├── INSTALLATION.md              # Install instructions
│   ├── TROUBLESHOOTING.md           # Troubleshooting
│   ├── prometheus-alerts.yml        # Alert rules
│   ├── grafana-dashboard.json       # Grafana dashboard
│   └── licenses/                    # License files
├── internal/
│   ├── algorithms/
│   │   ├── graph.go                 # Layout graph & pathfinding
│   │   ├── assigner.go              # Car assignment algorithm
│   │   ├── car_assigner.go          # Cargo-to-car matching
│   │   ├── algorithms_test.go       # Algorithm tests
│   │   └── ...
│   ├── config/
│   │   ├── config.go                # Configuration management
│   │   └── config_test.go           # Config tests
│   ├── db/
│   │   ├── db.go                    # Database operations
│   │   ├── db_test.go               # DB tests
│   │   └── ...
│   ├── logger/
│   │   ├── logger.go                # Structured logging
│   │   └── logger_test.go           # Logger tests
│   ├── metrics/
│   │   ├── metrics.go               # Prometheus metrics
│   │   └── metrics_test.go          # Metrics tests
│   ├── models/
│   │   ├── models.go                # Data types
│   │   └── models_test.go           # Model tests
│   ├── services/
│   │   ├── services.go              # Core services
│   │   ├── exporter.go              # Export to YAML
│   │   ├── importer.go              # Import from YAML
│   │   ├── report_generator.go      # Report generation
│   │   └── *_test.go                # Service tests
│   ├── telemetry/
│   │   ├── telemetry.go             # OpenTelemetry setup
│   │   └── telemetry_test.go        # Telemetry tests
│   └── ...
├── go-backend/
│   ├── main.go                      # Separate backend entry (if used)
│   └── ...
├── ui/
│   ├── src/
│   │   ├── components/              # React components
│   │   ├── pages/                   # Page components
│   │   ├── store/                   # Redux store
│   │   ├── types/                   # TypeScript types
│   │   └── App.tsx                  # Root component
│   ├── index.html                   # HTML template
│   ├── package.json                 # npm dependencies
│   ├── vite.config.ts               # Vite configuration
│   ├── vitest.config.ts             # Vitest configuration
│   ├── playwright.config.ts         # E2E test config
│   └── public/                      # Static assets
├── implementation/
│   ├── IMPLEMENTATION_STATUS.md     # Phase tracking
│   ├── PRODUCTION_RUNBOOK.md        # Operations guide
│   └── ...
└── scripts/
    ├── smoke_test.sh                # Smoke test script
    ├── ci_package_smoke.sh          # Package testing
    └── ...
```

---

## Building from Source

### Prerequisites

**All platforms:**
- Go 1.22.4 or later
- Git 2.40+
- 5 GB disk space

**GUI builds (Fyne):**

**Linux (Ubuntu/Debian):**
```bash
sudo apt update
sudo apt install -y pkg-config libx11-dev libxrandr-dev libxi-dev \
  libxcursor-dev libxinerama-dev libgl1-mesa-dev libglu1-mesa-dev \
  mesa-common-dev libasound2-dev libdbus-1-dev libxkbcommon-dev \
  libxxf86vm-dev
```

**macOS:**
```bash
xcode-select --install
```

**Windows:**
- Visual Studio Build Tools with "Desktop development with C++"

**React Frontend (Optional):**
- Node.js 20.x+
- npm 10.x+

### Clone Repository

```bash
git clone https://github.com/Dylan-M/switchlist-ng.git
cd switchlist-ng
```

### Build Commands

**Full application with GUI:**
```bash
make build
# Output: ./bin/switchlist-ng
```

**Backend only (no GUI):**
```bash
go build -o switchlist-ng ./main.go
```

**React UI only:**
```bash
cd ui
npm install
npm run build
# Output: ui/dist/
```

**Development mode (live reload):**
```bash
make dev
# Runs with auto-rebuild on source changes
```

**Release build (for distribution):**
```bash
make release
# Uses GoReleaser to build for all platforms
```

### Running

```bash
# With GUI
./bin/switchlist-ng

# Headless (API only)
switchlist-ng --headless

# With custom config
SWITCHLIST_CONFIG=./config.yml switchlist-ng

# With debug logging
RUST_LOG=debug switchlist-ng
```

---

## Development Workflow

### Setting Up Development Environment

1. **Clone and build:**
   ```bash
   git clone https://github.com/Dylan-M/switchlist-ng.git
   cd switchlist-ng
   make build
   ```

2. **Run tests:**
   ```bash
   go test ./...
   cd ui && npm test
   ```

3. **Start development server:**
   ```bash
   make dev
   ```

### Code Organization

**Backend code organization:**
- Place algorithm code in `internal/algorithms/`
- Place service logic in `internal/services/`
- Place data models in `internal/models/`
- Place database operations in `internal/db/`
- Keep HTTP handlers in `main.go` or `go-backend/main.go`

**Frontend code organization:**
- Components: `ui/src/components/`
- Pages: `ui/src/pages/`
- Redux store: `ui/src/store/`
- Types: `ui/src/types/`
- Styles: Chakra UI inline

### Running Tests

**Backend tests:**
```bash
# All tests
go test ./...

# With coverage
go test ./... -cover

# Specific package
go test ./internal/algorithms -v

# With verbose output
go test -v ./...
```

**Frontend tests:**
```bash
cd ui

# Run all tests
npm test

# Watch mode
npm test -- --watch

# With coverage
npm test -- --coverage
```

---

## API Reference

### REST Endpoints

All endpoints are under `/api/` prefix.

**Health & Status:**
- `GET /health` - Service health check
- `GET /ready` - Readiness probe
- `GET /metrics` - Prometheus metrics (if enabled)

**Layouts:**
- `GET /layouts` - List all layouts
- `POST /layouts` - Create new layout
- `GET /layouts/{id}` - Get layout details
- `PUT /layouts/{id}` - Update layout
- `DELETE /layouts/{id}` - Delete layout

**Trains:**
- `GET /layouts/{layout_id}/trains` - List trains
- `POST /layouts/{layout_id}/trains` - Create train
- `PUT /layouts/{layout_id}/trains/{id}` - Update train
- `DELETE /layouts/{layout_id}/trains/{id}` - Delete train

**Cars:**
- `GET /layouts/{layout_id}/cars` - List cars
- `POST /layouts/{layout_id}/cars` - Create car
- `PUT /layouts/{layout_id}/cars/{id}` - Update car
- `DELETE /layouts/{layout_id}/cars/{id}` - Delete car

**Industries:**
- `GET /layouts/{layout_id}/industries` - List industries
- `POST /layouts/{layout_id}/industries` - Create industry
- `PUT /layouts/{layout_id}/industries/{id}` - Update industry
- `DELETE /layouts/{layout_id}/industries/{id}` - Delete industry

**Assignments & Reports:**
- `POST /assignment/assign-to-trains` - Run assignment algorithm
- `POST /assignment/generate-cargos` - Generate loads
- `GET /assignment/validate-layout` - Validate layout
- `POST /reports/generate` - Generate report

**Export/Import:**
- `POST /export/layout` - Export to YAML
- `POST /import/layout` - Import from YAML
- `POST /export/stats` - Get export statistics

### Request/Response Format

**Layout Creation Example:**
```bash
curl -X POST http://localhost:8080/api/layouts \
  -H "Content-Type: application/json" \
  -d '{
    "name": "My Layout",
    "description": "HO scale railroad"
  }'
```

**Response:**
```json
{
  "id": "layout-123",
  "name": "My Layout",
  "description": "HO scale railroad",
  "created_at": "2026-02-07T12:00:00Z",
  "updated_at": "2026-02-07T12:00:00Z"
}
```

### Authentication

Currently, no authentication is implemented. For production deployment with multi-user access, implement:
- JWT tokens with bearer authentication
- Role-based access control (RBAC)
- API key management

---

## Contributing

### Getting Started

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/my-feature`
3. Make changes with tests
4. Push and create a pull request

### Code Style

**Go:**
- Follow `gofmt` style (automatic via `make fmt`)
- Use descriptive variable names
- Document public functions with comments
- Keep functions small and focused

**TypeScript/React:**
- Use strict mode and type safety
- Follow ESLint rules (configured in project)
- Use functional components and hooks
- Document complex logic

### Pull Request Process

1. **Update documentation** if behavior changes
2. **Add tests** for new functionality
3. **Run tests locally**: `make test`
4. **Verify build**: `make build`
5. **Update CHANGELOG.md** if applicable
6. **Create PR** with clear description

### Commit Message Format

```
type(scope): subject

body

footer
```

Types: `feat`, `fix`, `docs`, `style`, `refactor`, `test`, `chore`

Example:
```
feat(algorithms): improve car assignment performance

- Optimize graph pathfinding for large layouts
- Add caching for frequently accessed data
- Reduce average assignment time by 30%

Fixes #123
```

---

## Testing

### Test Coverage Goals

- **Unit tests**: 90%+ coverage for business logic
- **Integration tests**: Key workflows and APIs
- **E2E tests**: Critical user paths
- **Performance tests**: Algorithm efficiency

### Writing Tests

**Go tests:**
```go
func TestCarAssignment(t *testing.T) {
    layout := createTestLayout()
    result := AssignCars(layout)
    if len(result.Assignments) == 0 {
        t.Fatal("expected assignments but got none")
    }
}
```

**React tests:**
```typescript
import { render, screen } from '@testing-library/react'
import LayoutsTable from './LayoutsTable'

test('renders layouts list', () => {
  render(<LayoutsTable layouts={mockLayouts} />)
  expect(screen.getByText('My Layout')).toBeInTheDocument()
})
```

### Running Tests

```bash
# All tests
make test

# With coverage report
make test-coverage

# Watch mode (frontend)
cd ui && npm test -- --watch
```

---

## Deployment

### Docker (Optional)

Build Docker image:
```dockerfile
FROM golang:1.25.4 as builder
WORKDIR /build
COPY . .
RUN go build -o switchlist-ng ./main.go

FROM ubuntu:24.04
RUN apt-get update && apt-get install -y libx11-6 libgl1
COPY --from=builder /build/switchlist-ng /usr/local/bin/
CMD ["switchlist-ng"]
```

Build and run:
```bash
docker build -t switchlist-ng .
docker run -p 8080:8080 switchlist-ng
```

### Production Configuration

Create `config.yml`:
```yaml
server:
  port: 8080
  bind: "0.0.0.0"

database:
  path: "/data/layouts.db"

otel:
  enabled: true
  endpoint: "http://jaeger:4317"

logging:
  level: "info"
  format: "json"

backup:
  enabled: true
  interval_hours: 6
```

### Observability

**Prometheus scrape config:**
```yaml
scrape_configs:
  - job_name: 'switchlist-ng'
    static_configs:
      - targets: ['localhost:8080']
    metrics_path: '/metrics'
```

**OpenTelemetry collector:**
```yaml
receivers:
  otlp:
    protocols:
      grpc:
        endpoint: 0.0.0.0:4317

processors:
  batch:

exporters:
  jaeger:
    endpoint: "http://jaeger:14250"

service:
  pipelines:
    traces:
      receivers: [otlp]
      processors: [batch]
      exporters: [jaeger]
```

---

## Release Process

### Creating a Release

1. Update version in code
2. Update CHANGELOG.md
3. Commit changes: `git commit -m "chore: bump version to v0.0.2"`
4. Create tag: `git tag -a v0.0.2 -m "Release v0.0.2"`
5. Push: `git push origin master v0.0.2`

GitHub Actions will automatically build and publish artifacts.

### Release Artifacts

Generated automatically by GoReleaser:
- Windows: `.exe`, `.msi`
- macOS: `.dmg`
- Linux: `.deb`, `.rpm`, `.apk`, `.tar.gz`
- Checksums and signatures

---

## Troubleshooting Development

### Build failures

**"go: command not found"**
- Install Go: https://golang.org/doc/install

**CGO linking errors**
- Install development headers (see prerequisites)

**"No such file or directory" errors**
- Ensure you're in the project root directory

### Test failures

**"database is locked"**
- Tests use SQLite. Ensure no other instances are running
- Clear test databases: `rm -f *.db`

**Import errors**
- Run: `go mod tidy`
- Ensure GOPATH is set correctly

### Runtime issues

**Port already in use**
- Change port in config or kill conflicting process

**Database errors**
- Check file permissions: `chmod 666 layouts.db`
- Verify disk space

---

## Resources

- **Go Documentation**: https://golang.org/doc
- **Fyne Documentation**: https://fyne.io/
- **React Documentation**: https://react.dev/
- **SQLite**: https://www.sqlite.org/
- **OpenTelemetry**: https://opentelemetry.io/

---

**Version**: v0.0.1-alpha  
**Last Updated**: February 7, 2026
