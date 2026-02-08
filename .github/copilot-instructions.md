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
- Tests should be comprehensive and maintainable

## Git Practices
- Use conventional commit messages: `type: description`
- Types: `feat`, `fix`, `refactor`, `docs`, `test`, `chore`
- Keep commits atomic and logical
- Reference issues when applicable
- Never use `git add -A` or `git add .` unless specifically instructed to do so
- Never attempt to commit files when they, or their parent, are listed in .gitignore
- Always review `git status` and `git diff` before committing to ensure only intended changes are included
- Use `git add <specific-file>` to stage only the files you intend to commit, rather than staging all changes at once
- Avoid committing generated files or build artifacts
- If you need to update .gitignore, do so in a separate commit with a clear message explaining the change
- Always ensure that your commits do not include unintended files, especially those that are meant to be ignored by Git, to maintain a clean and manageable commit history
- If you accidentally stage files that should be ignored, use `git reset <file>` to unstage them before committing
- Prior to committing changes to go or ui files, `gofmt` and `eslint --fix` should be run to ensure code style consistency, but these should be done manually to allow for review of changes before they are staged and committed
- Prior to committing changes to go or ui files, run `make test` to ensure all tests pass (both Go and frontend), to maintain code quality and prevent breaking changes from being committed

## Before Generating Code
- Check existing patterns in the codebase
- Review related files for consistency
- Ensure changes don't break tests
- Consider cross-platform compatibility (Go runs on multiple OS)

## Documentation
- Update relevant docs when changing behavior
- Include code comments for non-obvious logic
- Keep READMEs and guides current
