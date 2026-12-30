# gzh-cli

## Development workflow

Agents follow `gzh-cli-devbox:AGENTS.md#development-workflow` for the shared
board, worktree lifecycle and verification rules. Use this repository's
`.ce/task-runtime.yaml` and keep cards and receipts in the DevBox.
For documentation edits, check the diff and relevant links or configuration.

- GitLab CI is not required to build, test, or contribute. GitHub Actions and
  server-side branch rules are separate and must still be respected where present.
- Preserve in-file locked regions. Do not change machine-global installed tools
  or unrelated repositories as part of this repository's workflow.

This file provides LLM-optimized guidance for Claude Code when working with this repository.

______________________________________________________________________

## Quick Start (30s scan)

**Binary**: `gz` (not `gzh-cli`)
**Architecture**: Integration Libraries Pattern (wrapper-based integration)
**Go Version**: Use the `go` and `toolchain` directives in [go.mod](go.mod).
**Main Branch**: `master`

Core principle: Interface-driven design with direct constructors. External libraries via thin wrappers.

______________________________________________________________________

## Development entry points

Use the [build targets](.make/build.mk) for bootstrap and installation.
For source changes, run the pre-commit `check` target in the
[development rules](.make/dev.mk). The [CI declaration](dva.yml) defines
the checks and their ordering. Its standard entrypoints are `dev` (fast Go
static analysis), `commit` (Go analysis and staged whitespace checks),
`integrate` (the integration candidate build and race checks), and `full` (the
explicit complete legacy and integration gate); none implicitly includes
another. The optional `check` and `github-test` profiles preserve existing
callers. `check` remains the pre-commit gate documented above. The optional
`context` profile runs strict DVA manifest context validation and requires `ce`
on `PATH`; it is not a remote CI prerequisite. Keep the documentation-only
exception above.

See [test targets](.make/test.mk) for coverage and [tooling](.make/tools.mk)
for mock generation after interface changes.

## CLI output v2

Declare each Cobra command at construction. Use the core `cli.AddOutputV2Flags`
for a single document, `cli.DeclareTextOutput` for help, text and interactive
commands, and `cli.DeclarePassthroughOutput` for raw child arguments. Keep
diagnostics on stderr and global diagnostic flags on the root. Embedded
libraries supply their own command declarations. A new hidden command also
needs a policy. The normal CI suite runs [the command tree check](cmd/output_policy_test.go)
and [the process checks](cmd/gz/main_test.go).

See the [output contract](docs/50-api-reference/50-command-reference.md#cli-output-v2)
for migration examples. Omit output flags for agent queries unless a specific
layout or full result is required. Use `--json` for full, indented JSON.

## Absolute Rules (DO/DON'T)

### DO

- ✅ Read `cmd/AGENTS_COMMON.md` before ANY modification
- ✅ Read `cmd/{module}/AGENTS.md` for module-specific rules
- ✅ Use Korean comments for new code
- ✅ Maintain 80%+ test coverage for core logic
- ✅ Check wrapper vs library decision (see Context Docs)

### DON'T

- ❌ Use binary name `gzh-cli` (correct: `gz`)
- ❌ Over-engineer (see `cmd/AGENTS_COMMON.md`)
- ❌ Skip reading AGENTS.md files
- ❌ Modify core logic in wrappers (use external libraries)

______________________________________________________________________

## Context Documentation

| Guide                                                            | Purpose                                    |
| ---------------------------------------------------------------- | ------------------------------------------ |
| [Architecture Guide](docs/.claude-context/architecture-guide.md) | Integration pattern, extensions, lifecycle |
| [Testing Guide](docs/.claude-context/testing-guide.md)           | Test organization, mocking, coverage       |
| [Build Guide](docs/.claude-context/build-guide.md)               | Build workflow, troubleshooting            |
| [Common Tasks](docs/.claude-context/common-tasks.md)             | Adding commands, modifying wrappers        |

**CRITICAL**: Read module-specific guides:

- `cmd/AGENTS_COMMON.md` - Project-wide conventions
- `cmd/{module}/AGENTS.md` - Module-specific rules (one in every `cmd/` module directory)

______________________________________________________________________

## Common Mistakes (Top 3)

1. **Not reading AGENTS.md before modifying code**

   - ⚠️ Will miss critical module-specific rules
   - ✅ Always check: `cmd/AGENTS_COMMON.md` + `cmd/{module}/AGENTS.md`

1. **Modifying core logic in wrapper files**

   - ⚠️ Breaks separation of concerns
   - ✅ Core logic → External library, Integration → Wrapper

1. **Skipping pre-commit verification**

   - Follow [development entry points](#development-entry-points) before committing.

______________________________________________________________________

## Integration Libraries

**IMPORTANT**: Core features live in external libraries. Wrappers provide CLI integration.

| Library                 | Wrapper                     | Purpose                    |
| ----------------------- | --------------------------- | -------------------------- |
| gzh-cli-gitforge        | `cmd/git/repo/*_wrapper.go` | Local Git operations       |
| gzh-cli-quality         | `cmd/quality_wrapper.go`    | Code quality tools         |
| gzh-cli-package-manager | `cmd/pm_wrapper.go`         | Package manager            |
| gzh-cli-shellforge      | `cmd/shellforge_wrapper.go` | Shell config builder       |
| gzh-cli-dev-env         | `cmd/dev_env_wrapper.go`    | Dev environment management |

### gzh-cli-dev-env Integration

The dev-env command uses a **hybrid integration** approach:

- **Current mode**: Old `cmd/dev-env/` provides most subcommands, library provides `status`, `tui`, `switch-all`
- **Future mode**: Build with `-tags devenv_external` for full wrapper mode

```bash
# Current (default) - hybrid mode
make build

# Future migration - full wrapper mode
go build -tags devenv_external
```

**Wrapper files**:

- `cmd/dev_env_wrapper.go` - Full wrapper (enabled with build tag)
- `cmd/dev_env_wrapper_stub.go` - Documentation for migration

**Decision**: Core logic change → External library. CLI integration → Wrapper.

______________________________________________________________________

## Git Commit Format

```
{type}({scope}): {description}

{body}
```

**Types**: feat, fix, docs, refactor, test, chore
**Scope**: REQUIRED (e.g., git, ide, quality, docs)

______________________________________________________________________

## Command Categories

### Repository Operations

- `gz git repo clone-or-update` - Smart single repo management
- `gz git repo pull-all` - Bulk recursive update
- `gz synclone` - Mass organization cloning

### Development Environment

- `gz dev-env` - Environment management
- `gz pm` - Package manager updates
- `gz ide` - IDE monitoring

### Code Quality

- `gz quality` - Multi-language quality tools
- `gz profile` - Go pprof performance profiling

### Network & Shell

- `gz net-env` - Network environment transitions
- `gz shellforge` - Modular shell config builder

______________________________________________________________________

## FAQ

**Q: Should I modify wrapper or external library?**
A: **Core logic** → External library. **CLI integration** → Wrapper.

**Q: Where to add new Git platform (e.g., Bitbucket)?**
A: `pkg/bitbucket/` for API, register in provider registry.

**Q: How to handle secrets in tests?**
A: Use environment variables, skip tests if not available.

**Q: Where are AGENTS.md files?**
A: `cmd/AGENTS_COMMON.md` + `cmd/{module}/AGENTS.md` in each module directory.

______________________________________________________________________

## Performance Targets

- **Startup time**: \<50ms
- **Binary size**: ~33MB
- **Command response**: \<100ms for most commands
