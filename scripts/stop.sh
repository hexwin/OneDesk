#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$SCRIPT_DIR"

echo "Stopping OneDesk file-server..."

stopped=0
found=0

# Windows (cmd/Git Bash): stop file-server.exe
if command -v taskkill >/dev/null 2>&1; then
    if tasklist 2>/dev/null | grep -qi 'file-server\.exe'; then
        found=1
        if taskkill //F //IM file-server.exe >/dev/null 2>&1; then
            stopped=1
        elif command -v powershell.exe >/dev/null 2>&1; then
            # Elevate via PowerShell UAC
            echo "Requesting administrator privileges..."
            if powershell.exe -NoProfile -Command \
                "Start-Process -FilePath 'taskkill' -ArgumentList '/F /IM file-server.exe' -Verb RunAs -Wait"; then
                stopped=1
            else
                echo "Failed to stop file-server.exe" >&2
            fi
        else
            echo "Failed to stop file-server.exe (access denied, cannot elevate)" >&2
        fi
    fi
fi

# Unix / WSL: stop ./file-server started from this directory
if [[ "$stopped" -eq 0 ]] && command -v pgrep >/dev/null 2>&1; then
    if pgrep -f "${SCRIPT_DIR}/file-server" >/dev/null 2>&1; then
        found=1
        pkill -f "${SCRIPT_DIR}/file-server" >/dev/null 2>&1 || true
        stopped=1
    elif pgrep -x file-server >/dev/null 2>&1; then
        found=1
        pkill -x file-server >/dev/null 2>&1 || true
        stopped=1
    fi
fi

if [[ "$stopped" -eq 1 ]]; then
    echo "Stopped"
elif [[ "$found" -eq 1 ]]; then
    echo "Could not stop file-server"
    exit 1
else
    echo "file-server is not running"
fi
