# Build Guide - gzh-cli

## Build & Development

Follow [source installation](../../README.md#%EC%84%A4%EC%B9%98) for the initial checkout
and bootstrap. In an existing checkout, `make build` builds the CLI locally.
See [Build Output](#build-output) for installation options.

## Development Workflow

```bash
# Quick development cycle
make dev          # format + lint + test
make dev-fast     # format + test only

# Before every commit (CRITICAL)
make fmt && make lint && make test

# Watch mode (if available)
make watch
```

## Code Quality

```bash
# Format code
make fmt          # gofumpt + gci

# Lint code
make lint         # golangci-lint with auto-fix
make lint-all     # format + lint + pre-commit

# All quality checks
make quality      # fmt + lint + test
```

## Testing

See [Running Tests](testing-guide.md#running-tests) for package selection,
race detection and coverage.

## Mocking

Use [mock generation](testing-guide.md#mocking) after changing interfaces.

## Build Output

- **Binary name**: `gz`
- **Install location**: `~/.local/share/ce/bin/gz` (override with `make install BINDIR=...`)
- `make install` preserves the source version and build output; use `make bump-version` explicitly when changing the release version.

## Troubleshooting

### Build Issues

```bash
make clean
make bootstrap
make build
```

### Lint Failures

```bash
make fmt        # Fix formatting
make lint       # Auto-fix linting issues
```

### Test Failures

```bash
# Run specific test with verbose
go test ./cmd/{module} -run "TestName" -v

# Check for race conditions
go test ./cmd/{module} -race
```

### Import Cycle

- **Cause**: Circular dependencies between packages
- **Fix**: Move shared types to `internal/` or `pkg/`

## Dependencies

### Adding new dependencies

```bash
# Add dependency
go get github.com/example/package

# Clean up
go mod tidy
```

**Prefer**:

- Standard library when possible
- Well-maintained third-party libraries
- Avoid heavy dependencies

## Local Development with External Libraries

### Using replace directives

```go
// go.mod
replace github.com/gizzahub/gzh-cli-git => ../gzh-cli-git
replace github.com/gizzahub/gzh-cli-quality => ../gzh-cli-quality
```

**IMPORTANT**: Remove replace directives before committing to main branch.

### Testing changes across repositories

1. Make changes in external library
1. Add replace directive in gzh-cli
1. Test integration
1. Commit library changes first
1. Update gzh-cli dependency version
1. Remove replace directive
1. Commit gzh-cli changes
