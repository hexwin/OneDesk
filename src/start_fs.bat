@echo off
setlocal

set FS_PORT=9000
set FS_FILES_DIR=%~dp0..\files
set FS_SESSION_DAYS=30
set FS_TOKEN_DAYS=30

REM Check Go
where go >nul 2>&1
if %errorlevel% neq 0 (
    echo Go is not installed. Please install Go first: https://go.dev/dl/
    exit /b 1
)

REM Check Node.js (for chat feature)
where node >nul 2>&1
if %errorlevel% equ 0 (
    echo Node.js detected, chat feature enabled.
    if not exist "%~dp0..\node-adapter\node_modules" (
        echo Installing chat dependencies...
        cd /d "%~dp0..\node-adapter"
        call npm install --silent
        cd /d "%~dp0"
    )
) else (
    echo Warning: Node.js not found, chat feature disabled.
)

echo Building Go file server...
cd /d "%~dp0"
go build -o file-server.exe ./cmd/fs-web
go build -o fs.exe ./cmd/fs-cli

echo Starting file server on http://0.0.0.0:%FS_PORT%
echo Files directory: %FS_FILES_DIR%
echo Username: admin
echo Chat page: http://0.0.0.0:%FS_PORT%/chat

file-server.exe
