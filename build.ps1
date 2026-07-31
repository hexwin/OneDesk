#Requires -Version 5.1
<#
.SYNOPSIS
    Build OneDesk binaries into build/, then assemble a runnable package in publish/.

.DESCRIPTION
    build/   Intermediate build outputs (Go binaries).
    publish/ Self-contained runnable package:
             - file-server.exe / fs.exe
             - node-adapter/ (sources + deps when available)
             - .hidden.cfg (copied from repo root if present)
             - start.bat

.PARAMETER SkipAdapter
    Do not copy/install node-adapter into publish/.

.PARAMETER SkipNpm
    Copy node-adapter sources but skip npm install.

.EXAMPLE
    .\build.ps1
    .\build.ps1 -SkipNpm
#>

[CmdletBinding()]
param(
    [switch]$SkipAdapter,
    [switch]$SkipNpm
)

$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"

$Root = Split-Path -Parent $MyInvocation.MyCommand.Path
$SrcDir = Join-Path $Root "src"
$BuildDir = Join-Path $Root "build"
$PublishDir = Join-Path $Root "publish"
$AdapterSrc = Join-Path $Root "node-adapter"
$CfgSrc = Join-Path $Root ".hidden.cfg"
$CfgExample = Join-Path $Root ".hidden.cfg.example"
$AccessCfgSrc = Join-Path $Root "access.cfg"
$AccessCfgExample = Join-Path $Root "access.cfg.example"

function Write-Step([string]$Message) {
    Write-Host ""
    Write-Host "==> $Message" -ForegroundColor Cyan
}

function Write-Ok([string]$Message) {
    Write-Host "    [OK] $Message" -ForegroundColor Green
}

function Write-Info([string]$Message) {
    Write-Host "    $Message" -ForegroundColor Gray
}

function Assert-Go {
    $go = Get-Command go -ErrorAction SilentlyContinue
    if (-not $go) {
        $env:Path = [Environment]::GetEnvironmentVariable("Path", "Machine") + ";" +
            [Environment]::GetEnvironmentVariable("Path", "User")
        if (Test-Path "C:\Program Files\Go\bin") {
            $env:Path = "C:\Program Files\Go\bin;$env:Path"
        }
        $go = Get-Command go -ErrorAction SilentlyContinue
    }
    if (-not $go) {
        throw "Go is not installed. Run .\pre_dev_env.ps1 first."
    }
    Write-Info (& go version)
}

function New-CleanDir([string]$Path) {
    if (Test-Path $Path) {
        Remove-Item -LiteralPath $Path -Recurse -Force
    }
    New-Item -ItemType Directory -Path $Path | Out-Null
}

function Copy-Adapter {
    param([string]$Dest)

    if (-not (Test-Path (Join-Path $AdapterSrc "package.json"))) {
        Write-Info "node-adapter not found; chat package skipped"
        return
    }

    New-Item -ItemType Directory -Path $Dest -Force | Out-Null

    $excludeDirs = @("node_modules", "dist", ".git")
    Get-ChildItem -LiteralPath $AdapterSrc -Force | ForEach-Object {
        if ($excludeDirs -contains $_.Name) { return }
        $target = Join-Path $Dest $_.Name
        if ($_.PSIsContainer) {
            Copy-Item -LiteralPath $_.FullName -Destination $target -Recurse -Force
        } else {
            Copy-Item -LiteralPath $_.FullName -Destination $target -Force
        }
    }
    Write-Ok "Copied node-adapter sources -> publish/node-adapter"

    if ($SkipNpm) {
        Write-Info "SkipNpm: leaving node_modules out"
        return
    }

    $npm = Get-Command npm -ErrorAction SilentlyContinue
    if (-not $npm) {
        Write-Info "npm not found; chat deps not installed"
        return
    }

    Write-Info "Installing node-adapter dependencies in publish/ ..."
    Push-Location $Dest
    try {
        & npm install --omit=dev
        if ($LASTEXITCODE -ne 0) {
            Write-Host "    [WARN] npm install failed (exit=$LASTEXITCODE); chat may be unavailable" -ForegroundColor DarkYellow
        } else {
            Write-Ok "node-adapter dependencies installed"
        }
    } finally {
        Pop-Location
    }
}

function Write-StartScripts {
    $startBat = @"
@echo off
setlocal
cd /d "%~dp0"
echo Starting OneDesk from publish\
echo Config: %~dp0.hidden.cfg
echo.
file-server.exe
"@
    Set-Content -Path (Join-Path $PublishDir "start.bat") -Value $startBat -Encoding ASCII

    $startPs1 = @"
#Requires -Version 5.1
`$ErrorActionPreference = "Stop"
Set-Location `$PSScriptRoot
Write-Host "Starting OneDesk from publish\" -ForegroundColor Cyan
Write-Host "Config: `$(Join-Path `$PSScriptRoot '.hidden.cfg')"
& .\file-server.exe
"@
    $utf8 = New-Object System.Text.UTF8Encoding $true
    [System.IO.File]::WriteAllText((Join-Path $PublishDir "start.ps1"), $startPs1, $utf8)
    Write-Ok "Wrote publish/start.bat and publish/start.ps1"
}

# ---------------------------------------------------------------------------
Write-Host ""
Write-Host "OneDesk build -> publish" -ForegroundColor White
Write-Host "Root: $Root"

Assert-Go

Write-Step "Preparing build/ and publish/"
New-CleanDir $BuildDir
New-CleanDir $PublishDir
Write-Ok "Cleaned $BuildDir"
Write-Ok "Cleaned $PublishDir"

Write-Step "Building Go binaries into build/"
Push-Location $SrcDir
try {
    $serverOut = Join-Path $BuildDir "file-server.exe"
    $cliOut = Join-Path $BuildDir "fs.exe"
    & go build -o $serverOut ./cmd/fs-web
    if ($LASTEXITCODE -ne 0) { throw "go build fs-web failed" }
    & go build -o $cliOut ./cmd/fs-cli
    if ($LASTEXITCODE -ne 0) { throw "go build fs-cli failed" }
    Write-Ok "build/file-server.exe"
    Write-Ok "build/fs.exe"
} finally {
    Pop-Location
}

Write-Step "Assembling publish/"
Copy-Item -LiteralPath (Join-Path $BuildDir "file-server.exe") -Destination (Join-Path $PublishDir "file-server.exe") -Force
Copy-Item -LiteralPath (Join-Path $BuildDir "fs.exe") -Destination (Join-Path $PublishDir "fs.exe") -Force
Write-Ok "Copied binaries"

if (Test-Path $CfgSrc) {
    Copy-Item -LiteralPath $CfgSrc -Destination (Join-Path $PublishDir ".hidden.cfg") -Force
    Write-Ok "Copied .hidden.cfg"
} elseif (Test-Path $CfgExample) {
    Copy-Item -LiteralPath $CfgExample -Destination (Join-Path $PublishDir ".hidden.cfg") -Force
    Write-Ok "Copied .hidden.cfg.example as .hidden.cfg"
} else {
    Write-Info "No .hidden.cfg found; server will use defaults / env"
}

if (Test-Path $AccessCfgSrc) {
    Copy-Item -LiteralPath $AccessCfgSrc -Destination (Join-Path $PublishDir "access.cfg") -Force
    Write-Ok "Copied access.cfg"
} elseif (Test-Path $AccessCfgExample) {
    Copy-Item -LiteralPath $AccessCfgExample -Destination (Join-Path $PublishDir "access.cfg") -Force
    Write-Ok "Copied access.cfg.example as access.cfg"
} else {
    Write-Info "No access.cfg found; access control disabled"
}

if (-not $SkipAdapter) {
    Copy-Adapter -Dest (Join-Path $PublishDir "node-adapter")
}

Write-StartScripts

Write-Host ""
Write-Host "========== Done ==========" -ForegroundColor White
Write-Host "Build outputs : $BuildDir"
Write-Host "Publish package: $PublishDir"
Write-Host "Run:  cd publish; .\start.bat"
Write-Host "  or: cd publish; .\file-server.exe"
exit 0