# Context Engine v4 - Go Rewrite

## Overview

A complete rewrite of Context Engine in Go for reliability, portability, and zero-dependency deployment.

## Goals

1. **Single binary distribution** - No Python, no pip, no venv
2. **Cross-platform** - Linux, macOS, Windows from one codebase
3. **Reliability** - Strong typing catches bugs at compile time
4. **Performance** - Fast startup, efficient subprocess management
5. **Maintainability** - Clear structure, embedded assets, easy to extend

## Architecture

```
context-engine/
├── cmd/
│   └── ce/
│       └── main.go              # Single unified CLI entry point
├── internal/
│   ├── cli/                     # Cobra command definitions
│   │   ├── root.go              # Root command, global flags
│   │   ├── new.go               # ce new <path>
│   │   ├── loop.go              # ce loop [path]
│   │   ├── status.go            # ce status [path]
│   │   ├── scaffold.go          # ce scaffold <path>
│   │   └── mcp.go               # ce mcp add/list/preset
│   ├── config/
│   │   ├── config.go            # Viper config management
│   │   └── defaults.go          # Default values
│   ├── features/
│   │   ├── parser.go            # Parse feature_list.json
│   │   ├── validator.go         # Validate schema, deps, cycles
│   │   ├── selector.go          # Pick next feature (deps, priority)
│   │   └── types.go             # Feature struct definitions
│   ├── harness/
│   │   ├── setup.go             # Initialize .agent/ structure
│   │   ├── scaffold.go          # Agentic layer (.claude/)
│   │   ├── hooks.go             # Generate hook scripts
│   │   └── memory.go            # Memory layer management
│   ├── runner/
│   │   ├── session.go           # Run single Claude Code session
│   │   ├── loop.go              # Autonomous loop logic
│   │   ├── prompt.go            # Build prompts for features
│   │   └── verify.go            # Post-session verification
│   ├── skills/
│   │   ├── embed.go             # go:embed skill templates
│   │   ├── generator.go         # Generate skills from complexity
│   │   └── templates/           # Embedded .md files
│   ├── git/
│   │   ├── ops.go               # Git operations (init, commit, diff)
│   │   └── sync.go              # Sync features with git history
│   ├── mcp/
│   │   ├── presets.go           # MCP preset definitions
│   │   └── setup.go             # claude mcp add wrapper
│   └── ui/
│       ├── colors.go            # Terminal colors
│       ├── progress.go          # Progress bars, spinners
│       └── prompt.go            # Interactive prompts
├── templates/                   # Embedded via go:embed
│   ├── harness/
│   │   ├── CLAUDE.md
│   │   ├── compile-context.sh
│   │   ├── commands.sh
│   │   └── subagents/
│   └── skills/
│       ├── code-reviewer.md
│       ├── test-runner.md
│       ├── feature-verifier.md
│       ├── architect.md
│       └── debugger.md
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

## CLI Design

```bash
# Unified command: ce
ce new ~/projects/myapp              # Create new project
ce new ~/projects/myapp --scaffold   # With agentic layer
ce loop [path]                       # Run autonomous loop
ce loop --model opus --max 50        # With options
ce status [path]                     # Show progress
ce scaffold [path]                   # Add agentic layer to existing
ce mcp preset devops                 # Apply MCP preset
ce mcp add context7                  # Add single MCP
ce init                              # Initialize in current dir
ce version                           # Show version info
```

## Key Packages

### cobra (CLI)
```go
var rootCmd = &cobra.Command{
    Use:   "ce",
    Short: "Context Engine - Autonomous project builder",
}
```

### viper (Config)
```go
// ~/.config/ce/config.yaml or env vars
viper.SetDefault("model", "sonnet")
viper.SetDefault("max_sessions", 100)
viper.SetEnvPrefix("CE")
```

### go:embed (Templates)
```go
//go:embed templates/*
var templates embed.FS
```

## Data Types

```go
// internal/features/types.go

type Feature struct {
    ID           string   `json:"id"`
    Name         string   `json:"name"`
    Description  string   `json:"description"`
    Category     string   `json:"category,omitempty"`
    Priority     int      `json:"priority,omitempty"`
    Complexity   string   `json:"complexity,omitempty"`  // low, medium, high
    Dependencies []string `json:"dependencies,omitempty"`
    Tests        []string `json:"tests,omitempty"`
    Passes       bool     `json:"passes,omitempty"`
    Blocked      bool     `json:"blocked,omitempty"`
    BlockedBy    []string `json:"blocked_by,omitempty"`
    BlockedReason string  `json:"blocked_reason,omitempty"`
    NeedsReview  bool     `json:"needs_review,omitempty"`
}

type FeatureList struct {
    Features []Feature `json:"features"`
    Metadata Metadata  `json:"metadata,omitempty"`
}

type Metadata struct {
    ProjectName string `json:"project_name"`
    Version     string `json:"version"`
    CreatedAt   string `json:"created_at"`
}
```

## Session Runner

```go
// internal/runner/session.go

type SessionResult struct {
    Success     bool
    ExitCode    int
    Duration    time.Duration
    FeatureID   string
    Error       error
    TestsPassed bool
}

func RunSession(ctx context.Context, projectPath string, feature Feature, model string) (*SessionResult, error) {
    prompt := BuildPrompt(feature)
    
    cmd := exec.CommandContext(ctx, "claude",
        "--model", model,
        "--permission-mode", "bypassPermissions",
        "-p", prompt,
    )
    cmd.Dir = projectPath
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr
    
    start := time.Now()
    err := cmd.Run()
    
    return &SessionResult{
        Success:  err == nil,
        Duration: time.Since(start),
        FeatureID: feature.ID,
        Error:    err,
    }, nil
}
```

## Build & Distribution

```makefile
# Makefile

VERSION := $(shell git describe --tags --always --dirty)
LDFLAGS := -ldflags "-X main.version=$(VERSION)"

.PHONY: build
build:
	go build $(LDFLAGS) -o bin/ce ./cmd/ce

.PHONY: release
release:
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o bin/ce-linux-amd64 ./cmd/ce
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o bin/ce-darwin-amd64 ./cmd/ce
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o bin/ce-darwin-arm64 ./cmd/ce
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o bin/ce-windows-amd64.exe ./cmd/ce

.PHONY: install
install: build
	cp bin/ce ~/.local/bin/
```

## Installation (End User)

```bash
# One-liner install
curl -fsSL https://raw.githubusercontent.com/zeddy89/context-engine/main/install.sh | bash

# Or download binary
wget https://github.com/zeddy89/context-engine/releases/latest/download/ce-linux-amd64
chmod +x ce-linux-amd64
sudo mv ce-linux-amd64 /usr/local/bin/ce
```

## Migration Path

1. Keep Python version functional during Go development
2. Feature parity milestone (all Python features in Go)
3. Beta testing period (run both, compare results)
4. Cut over (deprecate Python, Go becomes main)

## Non-Goals (v4)

- GUI (stay CLI-focused)
- Language server protocol
- Plugin system (embed everything)
- Remote execution (local only)

## Success Criteria

- [ ] `ce new` creates project identical to Python version
- [ ] `ce loop` runs autonomously without crashes
- [ ] Single binary < 15MB
- [ ] Zero external dependencies at runtime
- [ ] Cross-compile works for Linux/macOS/Windows
- [ ] All existing tests pass
