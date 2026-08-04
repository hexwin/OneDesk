#Requires -Version 5.1
<#
.SYNOPSIS
    OneDesk / File Server development environment bootstrap for Windows.

.DESCRIPTION
    Checks and installs required developer tools. Skips tools that are
    already installed and meet version requirements.

    Required: Git, Go (>=1.21), Node.js (>=18), npm, Python 3
    Package managers: winget (preferred) or Chocolatey

.PARAMETER SkipOptional
    Skip optional steps such as node-adapter npm install.

.PARAMETER Force
    Reinstall/upgrade even when already present.

.EXAMPLE
    .\pre_dev_env.ps1
    .\pre_dev_env.ps1 -SkipOptional
    .\pre_dev_env.ps1 -Force
#>

[CmdletBinding()]
param(
    [switch]$SkipOptional,
    [switch]$Force
)

$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"

# Version requirements (docs/DEPLOYMENT.md, src/go.mod, node-adapter)
$RequiredGoMajorMinor = [version]"1.21"
$RequiredNodeMajor = 18
$PreferredGoWingetId = "GoLang.Go"
$PreferredNodeWingetId = "OpenJS.NodeJS.LTS"
$PreferredGitWingetId = "Git.Git"
$PreferredPythonWingetId = "Python.Python.3.12"

$ScriptRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
$Results = [System.Collections.Generic.List[object]]::new()

function Write-Step {
    param([string]$Message)
    Write-Host ""
    Write-Host "==> $Message" -ForegroundColor Cyan
}

function Write-Ok {
    param([string]$Message)
    Write-Host "    [OK] $Message" -ForegroundColor Green
}

function Write-Skip {
    param([string]$Message)
    Write-Host "    [SKIP] $Message" -ForegroundColor DarkYellow
}

function Write-Info {
    param([string]$Message)
    Write-Host "    $Message" -ForegroundColor Gray
}

function Write-Fail {
    param([string]$Message)
    Write-Host "    [FAIL] $Message" -ForegroundColor Red
}

function Add-Result {
    param(
        [string]$Name,
        [ValidateSet("Installed", "Skipped", "Failed", "Upgraded")]
        [string]$Status,
        [string]$Detail = ""
    )
    $Results.Add([pscustomobject]@{
        Name   = $Name
        Status = $Status
        Detail = $Detail
    }) | Out-Null
}

function Test-IsAdmin {
    $identity = [Security.Principal.WindowsIdentity]::GetCurrent()
    $principal = [Security.Principal.WindowsPrincipal]$identity
    return $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
}

function Update-SessionPath {
    $machine = [Environment]::GetEnvironmentVariable("Path", "Machine")
    $user = [Environment]::GetEnvironmentVariable("Path", "User")
    $env:Path = @($machine, $user) -join ";"
}

function Get-CommandPath {
    param([string]$Name)
    $cmd = Get-Command $Name -ErrorAction SilentlyContinue
    if ($null -eq $cmd) { return $null }
    return $cmd.Source
}

function Get-SemVerFromText {
    param([string]$Text)
    if ([string]::IsNullOrWhiteSpace($Text)) { return $null }
    if ($Text -match '(\d+\.\d+(?:\.\d+)?)') {
        try { return [version]$Matches[1] } catch { return $null }
    }
    return $null
}

function Test-WingetAvailable {
    return $null -ne (Get-CommandPath "winget")
}

function Test-ChocoAvailable {
    return $null -ne (Get-CommandPath "choco")
}

function Install-WithWinget {
    param(
        [Parameter(Mandatory)][string]$Id,
        [string]$DisplayName
    )
    if (-not (Test-WingetAvailable)) {
        throw "winget is unavailable; cannot install $DisplayName"
    }
    Write-Info "Installing $DisplayName via winget ($Id) ..."
    $wingetArgs = @(
        "install", "--id", $Id,
        "-e", "--source", "winget",
        "--accept-package-agreements", "--accept-source-agreements",
        "--disable-interactivity"
    )
    & winget @wingetArgs
    # -1978335189 = already installed on some winget versions
    # -1978334964 = install cancelled / failed (e.g. UAC denied, exit 1602)
    if ($LASTEXITCODE -ne 0 -and $LASTEXITCODE -ne -1978335189) {
        throw "winget failed to install $DisplayName (exit=$LASTEXITCODE). If UAC appeared, approve it or re-run elevated."
    }
    Update-SessionPath
}

function Upgrade-WithWinget {
    param(
        [Parameter(Mandatory)][string]$Id,
        [string]$DisplayName
    )
    if (-not (Test-WingetAvailable)) {
        throw "winget is unavailable; cannot upgrade $DisplayName"
    }
    Write-Info "Upgrading $DisplayName via winget ($Id) ..."
    & winget upgrade --id $Id -e --source winget --accept-package-agreements --accept-source-agreements --disable-interactivity
    Update-SessionPath
}

function Install-WithChoco {
    param(
        [Parameter(Mandatory)][string]$Package,
        [string]$DisplayName
    )
    if (-not (Test-ChocoAvailable)) {
        throw "Chocolatey is unavailable; cannot install $DisplayName"
    }
    Write-Info "Installing $DisplayName via Chocolatey ($Package) ..."
    & choco install $Package -y
    if ($LASTEXITCODE -ne 0) {
        throw "choco failed to install $DisplayName (exit=$LASTEXITCODE)"
    }
    Update-SessionPath
}

function Install-Package {
    param(
        [Parameter(Mandatory)][string]$DisplayName,
        [Parameter(Mandatory)][string]$WingetId,
        [Parameter(Mandatory)][string]$ChocoPackage
    )
    $errors = @()
    if (Test-WingetAvailable) {
        try {
            Install-WithWinget -Id $WingetId -DisplayName $DisplayName
            return
        } catch {
            $errors += $_.Exception.Message
            Write-Info "winget install failed; trying Chocolatey fallback if available..."
        }
    }
    if (Test-ChocoAvailable) {
        try {
            Install-WithChoco -Package $ChocoPackage -DisplayName $DisplayName
            return
        } catch {
            $errors += $_.Exception.Message
        }
    }
    if ($errors.Count -eq 0) {
        throw "Neither winget nor Chocolatey was found. Install one of them first."
    }
    throw ($errors -join " | ")
}

function Ensure-Git {
    Write-Step "Checking Git"
    $path = Get-CommandPath "git"
    if ($path -and -not $Force) {
        $verText = (& git --version 2>$null) | Out-String
        Write-Skip "Git already installed: $($verText.Trim()) ($path)"
        Add-Result -Name "Git" -Status "Skipped" -Detail $verText.Trim()
        return
    }
    try {
        if ($path -and $Force) {
            if (Test-WingetAvailable) {
                Upgrade-WithWinget -Id $PreferredGitWingetId -DisplayName "Git"
            } else {
                Install-Package -DisplayName "Git" -WingetId $PreferredGitWingetId -ChocoPackage "git"
            }
        } else {
            Install-Package -DisplayName "Git" -WingetId $PreferredGitWingetId -ChocoPackage "git"
        }
        Update-SessionPath
        if (-not (Get-CommandPath "git")) {
            throw "git not found after install. Open a new terminal and retry."
        }
        $verText = (& git --version 2>$null) | Out-String
        Write-Ok "Git ready: $($verText.Trim())"
        Add-Result -Name "Git" -Status "Installed" -Detail $verText.Trim()
    } catch {
        Write-Fail $_.Exception.Message
        Add-Result -Name "Git" -Status "Failed" -Detail $_.Exception.Message
    }
}

function Ensure-Go {
    Write-Step "Checking Go (>= $RequiredGoMajorMinor)"
    $path = Get-CommandPath "go"
    $current = $null
    if ($path) {
        $verText = (& go version 2>$null) | Out-String
        $current = Get-SemVerFromText $verText
        if ($current -and $current -ge $RequiredGoMajorMinor -and -not $Force) {
            Write-Skip "Go already installed and meets requirement: $($verText.Trim()) ($path)"
            Add-Result -Name "Go" -Status "Skipped" -Detail $verText.Trim()
            return
        }
        if ($current -and $current -lt $RequiredGoMajorMinor) {
            Write-Info "Go version too low: $($verText.Trim()); need >= $RequiredGoMajorMinor"
        }
    }

    try {
        if ($path -and ($Force -or ($current -and $current -lt $RequiredGoMajorMinor))) {
            if (Test-WingetAvailable) {
                Upgrade-WithWinget -Id $PreferredGoWingetId -DisplayName "Go"
            } else {
                Install-Package -DisplayName "Go" -WingetId $PreferredGoWingetId -ChocoPackage "golang"
            }
        } else {
            Install-Package -DisplayName "Go" -WingetId $PreferredGoWingetId -ChocoPackage "golang"
        }
        Update-SessionPath
        $goBinCandidates = @(
            "$env:ProgramFiles\Go\bin",
            "${env:ProgramFiles(x86)}\Go\bin",
            "$env:LOCALAPPDATA\Programs\Go\bin"
        )
        foreach ($bin in $goBinCandidates) {
            if ((Test-Path $bin) -and ($env:Path -notlike "*$bin*")) {
                $env:Path = "$bin;$env:Path"
            }
        }
        if (-not (Get-CommandPath "go")) {
            throw "go not found after install. Open a new terminal and retry."
        }
        $verText = (& go version 2>$null) | Out-String
        $current = Get-SemVerFromText $verText
        if (-not $current -or $current -lt $RequiredGoMajorMinor) {
            throw "Go still below required version: $($verText.Trim())"
        }
        Write-Ok "Go ready: $($verText.Trim())"
        Add-Result -Name "Go" -Status "Installed" -Detail $verText.Trim()
    } catch {
        Write-Fail $_.Exception.Message
        Write-Info "Manual install: https://go.dev/dl/"
        Add-Result -Name "Go" -Status "Failed" -Detail $_.Exception.Message
    }
}

function Ensure-Node {
    Write-Step "Checking Node.js (>= $RequiredNodeMajor) and npm"
    $nodePath = Get-CommandPath "node"
    $npmPath = Get-CommandPath "npm"
    $currentMajor = $null
    $nodeVerText = ""

    if ($nodePath) {
        $nodeVerText = (& node --version 2>$null) | Out-String
        $ver = Get-SemVerFromText $nodeVerText
        if ($ver) { $currentMajor = $ver.Major }
        if ($currentMajor -ge $RequiredNodeMajor -and $npmPath -and -not $Force) {
            $npmVer = (& npm --version 2>$null) | Out-String
            Write-Skip "Node.js already installed and meets requirement: $($nodeVerText.Trim()) (npm $($npmVer.Trim()))"
            Add-Result -Name "Node.js" -Status "Skipped" -Detail "$($nodeVerText.Trim()), npm $($npmVer.Trim())"
            return
        }
        if ($currentMajor -and $currentMajor -lt $RequiredNodeMajor) {
            Write-Info "Node.js version too low: $($nodeVerText.Trim()); need >= $RequiredNodeMajor"
        }
    }

    try {
        if ($nodePath -and ($Force -or ($currentMajor -and $currentMajor -lt $RequiredNodeMajor))) {
            if (Test-WingetAvailable) {
                Upgrade-WithWinget -Id $PreferredNodeWingetId -DisplayName "Node.js LTS"
            } else {
                Install-Package -DisplayName "Node.js" -WingetId $PreferredNodeWingetId -ChocoPackage "nodejs-lts"
            }
        } else {
            Install-Package -DisplayName "Node.js" -WingetId $PreferredNodeWingetId -ChocoPackage "nodejs-lts"
        }
        Update-SessionPath
        $nodeCandidates = @(
            "$env:ProgramFiles\nodejs",
            "${env:ProgramFiles(x86)}\nodejs"
        )
        foreach ($bin in $nodeCandidates) {
            if ((Test-Path $bin) -and ($env:Path -notlike "*$bin*")) {
                $env:Path = "$bin;$env:Path"
            }
        }
        if (-not (Get-CommandPath "node") -or -not (Get-CommandPath "npm")) {
            throw "node/npm not found after install. Open a new terminal and retry."
        }
        $nodeVerText = (& node --version 2>$null) | Out-String
        $npmVer = (& npm --version 2>$null) | Out-String
        $ver = Get-SemVerFromText $nodeVerText
        if (-not $ver -or $ver.Major -lt $RequiredNodeMajor) {
            throw "Node.js still below required version: $($nodeVerText.Trim())"
        }
        Write-Ok "Node.js ready: $($nodeVerText.Trim()) (npm $($npmVer.Trim()))"
        Add-Result -Name "Node.js" -Status "Installed" -Detail "$($nodeVerText.Trim()), npm $($npmVer.Trim())"
    } catch {
        Write-Fail $_.Exception.Message
        Write-Info "Manual install: https://nodejs.org/"
        Add-Result -Name "Node.js" -Status "Failed" -Detail $_.Exception.Message
    }
}

function Ensure-Python {
    Write-Step "Checking Python 3"
    $pyCmd = $null
    foreach ($name in @("python", "python3", "py")) {
        $p = Get-CommandPath $name
        if ($p) {
            # Skip Windows Store stubs
            if ($p -like "*WindowsApps*") { continue }
            $pyCmd = $name
            break
        }
    }

    if ($pyCmd -and -not $Force) {
        $verText = (& $pyCmd --version 2>$null) | Out-String
        $ver = Get-SemVerFromText $verText
        if ($ver -and $ver.Major -ge 3) {
            Write-Skip "Python already installed: $($verText.Trim()) ($pyCmd)"
            Add-Result -Name "Python" -Status "Skipped" -Detail $verText.Trim()
            return
        }
    }

    try {
        if ($pyCmd -and $Force) {
            if (Test-WingetAvailable) {
                Upgrade-WithWinget -Id $PreferredPythonWingetId -DisplayName "Python 3"
            } else {
                Install-Package -DisplayName "Python 3" -WingetId $PreferredPythonWingetId -ChocoPackage "python"
            }
        } else {
            Install-Package -DisplayName "Python 3" -WingetId $PreferredPythonWingetId -ChocoPackage "python"
        }
        Update-SessionPath
        $pyCmd = $null
        foreach ($name in @("python", "python3", "py")) {
            $p = Get-CommandPath $name
            if ($p -and ($p -notlike "*WindowsApps*")) {
                $pyCmd = $name
                break
            }
        }
        if (-not $pyCmd) {
            throw "python not found after install. Open a new terminal and retry."
        }
        $verText = (& $pyCmd --version 2>$null) | Out-String
        Write-Ok "Python ready: $($verText.Trim())"
        Add-Result -Name "Python" -Status "Installed" -Detail $verText.Trim()
    } catch {
        Write-Fail $_.Exception.Message
        Write-Info "Manual install: https://www.python.org/downloads/"
        Add-Result -Name "Python" -Status "Failed" -Detail $_.Exception.Message
    }
}

function Ensure-NodeAdapterDeps {
    if ($SkipOptional) {
        Write-Step "Skipping node-adapter deps (-SkipOptional)"
        Add-Result -Name "node-adapter deps" -Status "Skipped" -Detail "SkipOptional"
        return
    }

    Write-Step "Checking node-adapter npm dependencies"
    $adapterDir = Join-Path $ScriptRoot "node-adapter"
    $modulesDir = Join-Path $adapterDir "node_modules"
    $pkgJson = Join-Path $adapterDir "package.json"

    if (-not (Test-Path $pkgJson)) {
        Write-Skip "node-adapter/package.json not found; skip"
        Add-Result -Name "node-adapter deps" -Status "Skipped" -Detail "package.json missing"
        return
    }

    if (-not (Get-CommandPath "npm")) {
        Write-Fail "npm unavailable; cannot install node-adapter deps"
        Add-Result -Name "node-adapter deps" -Status "Failed" -Detail "npm missing"
        return
    }

    if ((Test-Path $modulesDir) -and -not $Force) {
        Write-Skip "node_modules already exists; skip npm install"
        Add-Result -Name "node-adapter deps" -Status "Skipped" -Detail "node_modules exists"
        return
    }

    $pushed = $false
    try {
        Write-Info "Running npm install in $adapterDir ..."
        Push-Location $adapterDir
        $pushed = $true
        & npm install
        if ($LASTEXITCODE -ne 0) {
            throw "npm install failed (exit=$LASTEXITCODE)"
        }
        Write-Ok "node-adapter dependencies installed"
        Add-Result -Name "node-adapter deps" -Status "Installed" -Detail "npm install ok"
    } catch {
        Write-Fail $_.Exception.Message
        Add-Result -Name "node-adapter deps" -Status "Failed" -Detail $_.Exception.Message
    } finally {
        if ($pushed) { Pop-Location }
    }
}

function Ensure-HiddenCfg {
    Write-Step "Checking .hidden.cfg"
    $example = Join-Path $ScriptRoot "scripts" ".hidden.cfg.example"
    $cfg = Join-Path $ScriptRoot ".hidden.cfg"
    if (Test-Path $cfg) {
        Write-Skip ".hidden.cfg already exists"
        Add-Result -Name ".hidden.cfg" -Status "Skipped" -Detail "exists"
        return
    }
    if (-not (Test-Path $example)) {
        Write-Skip ".hidden.cfg.example not found"
        Add-Result -Name ".hidden.cfg" -Status "Skipped" -Detail "example missing"
        return
    }
    Copy-Item -Path $example -Destination $cfg
    Write-Ok "Created .hidden.cfg from example (edit credentials as needed)"
    Add-Result -Name ".hidden.cfg" -Status "Installed" -Detail "copied from example"
}

function Ensure-FilesDir {
    Write-Step "Checking files directory"
    $filesDir = Join-Path $ScriptRoot "files"
    if (Test-Path $filesDir) {
        Write-Skip "files/ already exists"
        Add-Result -Name "files/" -Status "Skipped" -Detail "exists"
        return
    }
    New-Item -ItemType Directory -Path $filesDir | Out-Null
    Write-Ok "Created files/ directory"
    Add-Result -Name "files/" -Status "Installed" -Detail "created"
}

# ---------------------------------------------------------------------------
# Main
# ---------------------------------------------------------------------------

Write-Host ""
Write-Host "OneDesk pre_dev_env.ps1" -ForegroundColor White
Write-Host "Project root: $ScriptRoot"
Write-Host "Admin: $(if (Test-IsAdmin) { 'yes' } else { 'no (some installs may require elevation)' })"
Write-Host "Package manager: winget=$(Test-WingetAvailable)  choco=$(Test-ChocoAvailable)"

if (-not (Test-WingetAvailable) -and -not (Test-ChocoAvailable)) {
    Write-Host ""
    Write-Fail "Neither winget nor Chocolatey was detected."
    Write-Info "Install App Installer (winget) or Chocolatey, then retry."
    Write-Info "winget: https://aka.ms/getwinget"
    Write-Info "Chocolatey: https://chocolatey.org/install"
    exit 1
}

Ensure-Git
Ensure-Go
Ensure-Node
Ensure-Python
Ensure-NodeAdapterDeps
Ensure-HiddenCfg
Ensure-FilesDir

Write-Host ""
Write-Host "========== Summary ==========" -ForegroundColor White
$Results | Format-Table -AutoSize Name, Status, Detail | Out-String | Write-Host

$failed = @($Results | Where-Object { $_.Status -eq "Failed" })
if ($failed.Count -gt 0) {
    Write-Fail "$($failed.Count) item(s) failed. Fix the issues above and re-run."
    Write-Info "After install, open a new terminal, then: cd src; .\start_fs.bat"
    exit 1
}

Write-Ok "Development environment check completed."
Write-Info "Start server:  cd src; .\start_fs.bat"
Write-Info "Chat adapter:  cd node-adapter; .\start.bat"
exit 0