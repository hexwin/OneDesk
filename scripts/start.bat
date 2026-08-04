@echo off
setlocal
cd /d "%~dp0"
echo Starting OneDesk from publish\
echo Config: %~dp0.hidden.cfg
echo.
file-server.exe
