# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

OneDesk - File server with web UI and Claude CLI chat integration.

See [AGENTS.md](AGENTS.md) for architecture details.

## Quick Start

```bash
cd src && go build ./...    # Build
cd scripts && ./start.bat   # Run (Windows)
cd scripts && ./start.sh    # Run (Unix, published build)
```

## Build Commands

```bash
# Go server
cd src && go build ./...

# Node adapter
cd node-adapter && npm install && npx tsc --noEmit

# Type check only
cd node-adapter && npx tsc --noEmit
```

## Key Files

- `src/web/server.go` - HTTP handlers, embedded HTML templates
- `src/core/manager.go` - File operations, session management
- `src/core/access.go` - Access control (public/private/readonly/writeable)
- `src/cmd/fs-web/main.go` - Main entry point
- `node-adapter/src/index.ts` - WebSocket server for Claude CLI

## Configuration

Credentials in `scripts/.hidden.cfg` (git-ignored, copy from `scripts/.hidden.cfg.example`):
```
FS_USERNAME="lyra"
FS_PASSWORD="2026"
```

Access rules in `scripts/access.cfg`:
```
public /shared
private /internal
writeable /uploads
```

## Common Patterns

### HTML Templates
Templates are embedded as Go string constants in `src/web/server.go`:
- `loginHTML`, `mainHTML`, `textHTML`, `helpHTML`, `chatHTML`

### CSS Variables
Theme tokens in `sharedCSS` constant, injected via `{{css}}` template function.

### Signal Handling
Platform-specific: `signal_unix.go` (SIGTERM) and `signal_windows.go` (Interrupt).

### Access Control
Check before operations:
```go
if !m.Access.IsWriteable(dir) {
    return fmt.Errorf("upload denied: directory is read-only")
}
```

## Testing

```bash
# Start server
./src/start_fs.sh

# Run access control verification
./verify_access.sh
```

## Deployment

See [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md).
