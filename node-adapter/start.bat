@echo off
setlocal

cd /d "%~dp0"

REM Install deps if needed
if not exist node_modules (
    call npm install
)

REM Start the adapter
npx tsx src/index.ts %*
