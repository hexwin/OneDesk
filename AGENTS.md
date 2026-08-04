# Agents Guide

## Project Overview

OneDesk is a file server with web UI and Claude CLI chat integration.

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    Browser (WebUI)                       │
└───────────────┬─────────────────────────┬───────────────┘
                │ HTTP                    │ WebSocket
┌───────────────▼─────────────────────────▼───────────────┐
│              Go File Server (port 9000)                  │
│  ┌─────────┐  ┌─────────┐  ┌─────────┐  ┌───────────┐  │
│  │ Web UI  │  │ REST API│  │ WS Proxy│  │ CLI Client│  │
│  └────┬────┘  └────┬────┘  └────┬────┘  └─────┬─────┘  │
│       │            │            │              │         │
│  ┌────▼────────────▼────────────▼──────────────▼─────┐  │
│  │              Core Manager (access control)         │  │
│  └───────────────────────────────────────────────────┘  │
└───────────────┬─────────────────────────────────────────┘
                │ spawn
┌───────────────▼─────────────────────────────────────────┐
│           Node Adapter (port 9200)                       │
│  ┌───────────────────────────────────────────────────┐  │
│  │           Claude CLI Process Manager               │  │
│  └───────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────┘
```

## Key Components

### Go Server (`src/`)
- **cmd/fs-web**: Main entry point, loads config, manages adapter lifecycle
- **core/manager.go**: File operations, session management, search, tree
- **core/access.go**: Access control (public/private/readonly/writeable)
- **web/server.go**: HTTP handlers, HTML templates (embedded), WebSocket proxy
- **cli/cli.go**: CLI client for API access

### Node Adapter (`node-adapter/`)
- **src/index.ts**: WebSocket server, message queue, session management
- **src/claude/process.ts**: Claude CLI subprocess wrapper
- **web/index.html**: Chat UI (standalone, not used when embedded in Go server)

## Configuration

### .hidden.cfg (git-ignored)
Actual credentials and port configuration:
```
FS_USERNAME="lyra"
FS_PASSWORD="2026"
FS_SECRET_KEY="..."
FS_PORT=9000
ADAPTER_PORT=9200
```

### access.cfg
Access control rules:
```
public /shared        # No login required
private /internal     # Completely hidden
writeable /uploads    # Allows upload/delete
# Default: readonly, requires login
```

## Build & Run

```bash
# Build
cd src && go build ./...

# Run (from scripts/)
scripts/start.bat         # Windows
scripts/start.ps1         # Windows (PowerShell)
scripts/stop.bat          # Stop (Windows)

# Manual (dev)
cd src
go build -o file-server ./cmd/fs-web
./file-server
```

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| FS_PORT | 9000 | Web server port |
| FS_USERNAME | admin | Login username |
| FS_PASSWORD | admin | Login password |
| FS_FILES_DIR | ../files | File storage directory |
| ADAPTER_PORT | 9200 | Node adapter port |

## API Endpoints

- `GET /` - File browser (requires auth)
- `GET /chat` - Chat page (requires auth)
- `GET /api/list-html` - File list HTML fragment (AJAX)
- `POST /api/login` - Login
- `POST /upload` - Upload files
- `GET /download` - Download file
- `WS /ws` - WebSocket to Node adapter

## Access Control

- **public**: No login, can browse/download
- **private**: Completely hidden
- **readonly**: Default, requires login, no modifications
- **writeable**: Allows upload/delete

## Chat Architecture

1. Browser connects to Go server via WebSocket
2. Go server proxies to Node adapter
3. Node adapter spawns `claude -p --output-format stream-json`
4. Responses filtered and streamed back

Session reuse via cookie `claude_session_id`.
