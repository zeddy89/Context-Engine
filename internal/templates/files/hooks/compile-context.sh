#!/bin/bash
# Compiles context from all memory layers into working-context/current.md

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
AGENT_DIR="$(dirname "$SCRIPT_DIR")"
WORKING_CONTEXT="$AGENT_DIR/working-context"

mkdir -p "$WORKING_CONTEXT"

# Compile context from all layers
{
    echo "# Current Working Context"
    echo ""
    echo "## Active Session"
    echo "Generated: $(date -Iseconds)"
    echo ""

    # Include memory if exists
    if [ -d "$AGENT_DIR/memory" ]; then
        echo "## Memory"
        for f in "$AGENT_DIR/memory"/*.md; do
            [ -f "$f" ] && cat "$f"
        done
    fi

} > "$WORKING_CONTEXT/current.md"

echo "Context compiled to $WORKING_CONTEXT/current.md"
