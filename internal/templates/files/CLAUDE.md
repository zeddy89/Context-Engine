# Project Instructions

## Context Engineering
This project uses a four-layer memory architecture. Read `.agent/AGENT_RULES.md`.

## Before Each Step
```bash
.agent/hooks/compile-context.sh
cat .agent/working-context/current.md
.agent/commands.sh recall failures
```

## During Implementation
- Log events: `.agent/hooks/log-event.sh [type] [data]`
- Store large outputs: `.agent/hooks/artifact-manager.sh store [name]`
- Retrieve memory: `.agent/hooks/memory-manager.sh retrieve [category]`

## After Completing Work
```bash
.agent/commands.sh success "[feature-id]" "what worked"
git add -A
git commit -m "session: completed [feature-id]"
```

If something fails:
```bash
.agent/commands.sh failure "[feature-id]" "what failed and why"
```
