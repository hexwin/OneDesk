#!/usr/bin/env bash
set -e

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$SCRIPT_DIR"

export FS_PORT=9000
export FS_FILES_DIR="$(cd "$SCRIPT_DIR/.." && pwd)/files"
export FS_SESSION_DAYS=30
export FS_TOKEN_DAYS=30

if ! command -v go >/dev/null 2>&1; then
    echo "Go is not installed. Please install Go first: https://go.dev/dl/" >&2
    exit 1
fi

# Check for Node.js (required for chat feature)
if command -v node >/dev/null 2>&1; then
    NODE_VERSION=$(node -v 2>/dev/null | sed 's/v//' | cut -d. -f1)
    if [ "$NODE_VERSION" -lt 18 ] 2>/dev/null; then
        echo "Warning: Node.js $NODE_VERSION detected, chat feature requires 18+. Chat will be disabled." >&2
    else
        echo "Node.js $(node -v) detected, chat feature enabled."
        # Install Node adapter dependencies if needed
        ADAPTER_DIR="$SCRIPT_DIR/../node-adapter"
        if [ -d "$ADAPTER_DIR" ] && [ ! -d "$ADAPTER_DIR/node_modules" ]; then
            echo "Installing chat dependencies..."
            (cd "$ADAPTER_DIR" && npm install --silent)
        fi
    fi
else
    echo "Warning: Node.js not found, chat feature disabled. Install Node.js 18+ to enable chat." >&2
fi

echo "Building Go file server..."
go build -o file-server ./cmd/fs-web
go build -o fs ./cmd/fs-cli

echo "Starting file server on http://0.0.0.0:${FS_PORT}"
echo "Files directory: ${FS_FILES_DIR}"
echo "Username: ${FS_USERNAME}"
echo "Chat page: http://0.0.0.0:${FS_PORT}/chat"
exec ./file-server
