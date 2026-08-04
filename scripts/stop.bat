@echo off
setlocal
cd /d "%~dp0"
echo Stopping OneDesk file-server...
taskkill /F /IM file-server.exe >nul 2>&1
if %ERRORLEVEL% EQU 0 (
    echo Stopped file-server.exe
    goto :eof
)

REM Process not found or access denied — check which one
tasklist /FI "IMAGENAME eq file-server.exe" 2>nul | findstr /I "file-server" >nul 2>&1
if %ERRORLEVEL% NEQ 0 (
    echo file-server.exe is not running
    goto :eof
)

REM Process found but taskkill failed — elevate via PowerShell UAC
echo Requesting administrator privileges...
powershell -NoProfile -Command "Start-Process -FilePath 'taskkill' -ArgumentList '/F /IM file-server.exe' -Verb RunAs -Wait"
if %ERRORLEVEL% EQU 0 (
    echo Stopped file-server.exe
) else (
    echo Failed to stop file-server.exe
)
