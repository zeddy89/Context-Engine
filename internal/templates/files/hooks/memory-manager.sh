#!/bin/bash
# Manages memory storage and retrieval

set -e

ACTION="${1:-help}"
CATEGORY="${2:-}"
DATA="${3:-}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
AGENT_DIR="$(dirname "$SCRIPT_DIR")"
MEMORY_DIR="$AGENT_DIR/memory"

mkdir -p "$MEMORY_DIR"

case "$ACTION" in
    store)
        if [ -z "$CATEGORY" ] || [ -z "$DATA" ]; then
            echo "Usage: memory-manager.sh store <category> <data>"
            exit 1
        fi
        echo "$DATA" >> "$MEMORY_DIR/$CATEGORY.md"
        echo "Stored to $CATEGORY"
        ;;
    retrieve)
        if [ -z "$CATEGORY" ]; then
            echo "Usage: memory-manager.sh retrieve <category>"
            exit 1
        fi
        if [ -f "$MEMORY_DIR/$CATEGORY.md" ]; then
            cat "$MEMORY_DIR/$CATEGORY.md"
        else
            echo "No memory found for $CATEGORY"
        fi
        ;;
    list)
        ls -1 "$MEMORY_DIR"/*.md 2>/dev/null || echo "No memories stored"
        ;;
    *)
        echo "Usage: memory-manager.sh <store|retrieve|list> [category] [data]"
        ;;
esac
