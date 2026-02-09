# Copilot Instructions for switchlist-ng

## Project Overview
SwitchList-NG is a train layout management and operations application built with Go (backend) and TypeScript/React (frontend).

## Code Style and Conventions

### Go
- Follow standard Go conventions and idioms
- Use `gofmt` for formatting
- Keep functions focused and well-documented
- Error handling: explicit error returns, not panics
- Use interfaces for abstraction

### TypeScript/React
- Follow ESLint and Prettier configurations in the project
- Use functional components with hooks
- Props should be properly typed with TypeScript
- Keep component files focused on a single responsibility

## Project Structure
- `/internal/` - Go backend packages
- `/ui/` - React frontend source code (web interface)
- `cmd/` - Command-line utilities and Fyne desktop application
- `.github/workflows/` - CI/CD pipelines
- `go.mod` / `go.sum` - Go module dependencies
- `ui/package.json` - Node.js dependencies

## Testing
- Go: Write unit tests alongside implementation code (`*_test.go`)
- React: Use Vitest and Playwright for testing
- Run `make test` before committing code changes to verify both Go and frontend tests pass
- Tests should be comprehensive, maintainable, and not rely on external services

## Git Practices
- Use conventional commit messages: `type: description` (types: `feat`, `fix`, `refactor`, `docs`, `test`, `chore`)
- Commit messages should be short and concise; save implementation details for PR bodies
- Keep commits atomic and logical; reference issues when applicable
- Always review changes before committing: `git status` and `git diff` to ensure only intended files are staged
- Stage specific files: `git add <file>` (never use `git add -A` or `git add .` unless explicitly instructed)
- Respect .gitignore: never commit files listed in .gitignore or their parent directories
- If you accidentally stage ignored files, unstage with `git reset <file>` before committing
- Avoid committing generated files and build artifacts
- Code style: run `gofmt` for Go files and `eslint --fix` for TypeScript/React files before staging
- Testing: run `make test` and verify all tests pass before committing any code changes
- Push with: `git push` (without specifying branch name; git config handles remote tracking)

## Before Generating Code
- Check existing patterns in the codebase for consistency
- Review related files to understand context and conventions
- Verify changes won't break tests: run `make test`
- Consider cross-platform compatibility (Go runs on Linux, macOS, Windows)

## Documentation
- Update relevant docs when changing behavior
- Include code comments for non-obvious logic
- Keep READMEs and guides current
