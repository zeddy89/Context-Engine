#!/bin/bash
# Logs events to session log

set -e

EVENT_TYPE="${1:-info}"
EVENT_DATA="${2:-}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
AGENT_DIR="$(dirname "$SCRIPT_DIR")"
LOG_FILE="$AGENT_DIR/session.log"

echo "[$(date -Iseconds)] [$EVENT_TYPE] $EVENT_DATA" >> "$LOG_FILE"
