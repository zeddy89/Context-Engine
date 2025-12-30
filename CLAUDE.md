# Context Engine v4 - Development Instructions

## Project Overview

This is a Go rewrite of Context Engine, an autonomous project builder using Claude Code.

## Tech Stack

- **Language**: Go 1.22+
- **CLI**: Cobra
- **Config**: Viper
- **UI**: Lipgloss/Bubbletea (optional, basic ANSI for now)

## Architecture

```
cmd/ce/main.go           # Entry point
internal/cli/            # Cobra commands
internal/features/       # Feature list handling
internal/harness/        # Project setup
internal/runner/         # Session execution
internal/skills/         # Embedded templates
internal/git/            # Git operations
internal/mcp/            # MCP management
```

## Critical Patterns

### 1. Embedded Templates
Use `go:embed` to bundle all templates:
```go
//go:embed templates/*
var templates embed.FS
```

### 2. Feature Selection
Always respect:
1. Dependencies (can't implement F005 before F003 if F005 depends on F003)
2. Blocked status (skip blocked features)
3. needs_review flag (skip unless --skip-review)
4. Priority (lower number = higher priority)

### 3. Session Execution
```go
cmd := exec.CommandContext(ctx, "claude",
    "--model", model,
    "--permission-mode", "bypassPermissions",
    "-p", prompt,
)
cmd.Dir = projectPath
cmd.Stdout = os.Stdout
cmd.Stderr = os.Stderr
```

### 4. Git Commits
After each successful feature:
```
git add -A
git commit -m "session: completed FXXX"
```

### 5. Error Handling
- Always return errors, don't panic
- Use `fmt.Errorf("context: %w", err)` for wrapping
- Log debug info when `--debug` is set

## Testing

Run tests with:
```bash
go test -v ./...
```

Each feature should have corresponding tests in `*_test.go` files.

## Build

```bash
make build      # Build for current platform
make release    # Cross-compile all platforms
make install    # Install to ~/.local/bin
```

## Feature Implementation Order

See `feature_list.json` for the complete list. Key dependencies:

1. Core CLI (F001-F003) - Foundation
2. Feature handling (F004-F008) - Core logic
3. Harness/Git (F009-F013) - Infrastructure
4. MCP (F014-F015) - Optional but useful
5. Runner (F016-F020) - Main functionality
6. CLI commands (F022-F029) - User interface

## Memory Notes

- This is a complete rewrite, not a port
- Keep it simple - no over-engineering
- Single binary, zero runtime dependencies
- Cross-platform from day one
