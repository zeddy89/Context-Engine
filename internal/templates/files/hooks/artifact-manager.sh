#!/bin/bash
# Manages artifact storage for large outputs

set -e

ACTION="${1:-help}"
NAME="${2:-}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
AGENT_DIR="$(dirname "$SCRIPT_DIR")"
ARTIFACTS_DIR="$AGENT_DIR/artifacts"

mkdir -p "$ARTIFACTS_DIR"

case "$ACTION" in
    store)
        if [ -z "$NAME" ]; then
            echo "Usage: artifact-manager.sh store <name>"
            echo "Reads from stdin"
            exit 1
        fi
        cat > "$ARTIFACTS_DIR/$NAME"
        echo "Stored artifact: $NAME"
        ;;
    retrieve)
        if [ -z "$NAME" ]; then
            echo "Usage: artifact-manager.sh retrieve <name>"
            exit 1
        fi
        if [ -f "$ARTIFACTS_DIR/$NAME" ]; then
            cat "$ARTIFACTS_DIR/$NAME"
        else
            echo "Artifact not found: $NAME"
            exit 1
        fi
        ;;
    list)
        ls -1 "$ARTIFACTS_DIR" 2>/dev/null || echo "No artifacts stored"
        ;;
    *)
        echo "Usage: artifact-manager.sh <store|retrieve|list> [name]"
        ;;
esac
