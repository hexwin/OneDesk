#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

# Install deps if needed
if [ ! -d node_modules ]; then
  npm install
fi

# Start the adapter with WebUI
exec npx tsx src/index.ts "$@"
