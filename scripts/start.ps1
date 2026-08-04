#Requires -Version 5.1
$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot
Write-Host "Starting OneDesk from publish\" -ForegroundColor Cyan
Write-Host "Config: $(Join-Path $PSScriptRoot '.hidden.cfg')"
& .\file-server.exe
