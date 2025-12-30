# Context Engine v4

Autonomous project builder using Claude Code. Rewritten in Go for reliability and portability.

## Installation

### From Binary

```bash
# Linux
curl -fsSL https://github.com/zeddy89/context-engine/releases/latest/download/ce-linux-amd64 -o ce
chmod +x ce
sudo mv ce /usr/local/bin/

# macOS (Apple Silicon)
curl -fsSL https://github.com/zeddy89/context-engine/releases/latest/download/ce-darwin-arm64 -o ce
chmod +x ce
sudo mv ce /usr/local/bin/

# Windows (PowerShell)
Invoke-WebRequest -Uri https://github.com/zeddy89/context-engine/releases/latest/download/ce-windows-amd64.exe -OutFile ce.exe
```

### From Source

```bash
git clone https://github.com/zeddy89/context-engine.git
cd context-engine
make install
```

## Quick Start

```bash
# Create a new project
ce new ~/projects/myapp

# Create with agentic layer (skills, commands)
ce new ~/projects/myapp --scaffold

# Run autonomous loop
ce loop ~/projects/myapp

# Check status
ce status ~/projects/myapp
```

## Commands

| Command | Description |
|---------|-------------|
| `ce new [path]` | Create new project with harness |
| `ce loop [path]` | Run autonomous implementation loop |
| `ce status [path]` | Show feature completion status |
| `ce scaffold [path]` | Add agentic layer to existing project |
| `ce mcp preset <n>` | Apply MCP preset |
| `ce mcp add <server>` | Add MCP server |
| `ce version` | Show version |

## Flags

| Flag | Description |
|------|-------------|
| `--model, -m` | Model to use (sonnet/opus) |
| `--debug, -d` | Enable debug output |
| `--config` | Config file path |
| `--scaffold` | Add agentic layer (with `new`) |
| `--mcp-preset` | MCP preset (with `new`) |
| `--max-sessions` | Max loop sessions (with `loop`) |

## Configuration

Config file: `~/.config/ce/config.yaml`

```yaml
model: sonnet
max_sessions: 100
session_timeout: 3600
```

Environment variables (prefix `CE_`):
- `CE_MODEL`
- `CE_MAX_SESSIONS`
- `CE_DEBUG`

## MCP Presets

| Preset | Servers |
|--------|---------|
| `web` | browser, fetch |
| `fullstack` | browser, database, fetch |
| `data` | pandas-mcp, jupyter |
| `devops` | kubernetes, docker, aws |
| `rust` | cargo, rustdoc |
| `python` | pypi, pytest |
| `node` | npm, node |
| `docs` | context7, fetch |

## Project Structure

After `ce new`:

```
myapp/
├── .agent/
│   ├── memory/           # Persistent learnings
│   ├── context/          # Compiled context
│   ├── hooks/            # Lifecycle scripts
│   └── subagents/        # Subagent definitions
├── feature_list.json     # Feature specifications
├── app_spec.md           # Project specification
├── CLAUDE.md             # Instructions for Claude
└── init.sh               # Verification script
```

With `--scaffold`:

```
myapp/
├── .claude/
│   ├── commands/         # Slash commands
│   │   ├── prime.md
│   │   ├── plan.md
│   │   ├── build.md
│   │   ├── review.md
│   │   └── fix.md
│   └── skills/           # Skill templates
│       ├── code-reviewer/
│       ├── test-runner/
│       ├── feature-verifier/
│       ├── architect/
│       └── debugger/
├── specs/                # Planning artifacts
├── ai-docs/              # Documentation cache
└── ...
```

## Development

```bash
# Build
make build

# Test
make test

# Cross-compile releases
make release

# Install locally
make install
```

## License

MIT
