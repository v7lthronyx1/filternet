$ErrorActionPreference = "Stop"

$RepoZip = "https://github.com/v7lthronyx1/filternet/archive/refs/heads/main.zip"
$BaseDir = Join-Path $env:LOCALAPPDATA "FilterNet"
$VenvDir = Join-Path $BaseDir "venv"
$ScriptsDir = Join-Path $VenvDir "Scripts"

Write-Host ""
Write-Host "  FilterNet v3.0.1 - V7lthronyx Windows Installer" -ForegroundColor Cyan
Write-Host ""

$PyCmd = $null
if (Get-Command py -ErrorAction SilentlyContinue) {
    try {
        & py -3 --version | Out-Null
        if ($LASTEXITCODE -eq 0) { $PyCmd = @("py", "-3") }
    } catch {}
}
if (-not $PyCmd -and (Get-Command python -ErrorAction SilentlyContinue)) {
    $PyCmd = @("python")
}
if (-not $PyCmd) {
    Write-Host "  Error: Python 3.9+ not found. Install Python from https://python.org or Microsoft Store." -ForegroundColor Red
    exit 1
}

New-Item -ItemType Directory -Force -Path $BaseDir | Out-Null

if ($PyCmd.Length -eq 2) {
    & $PyCmd[0] $PyCmd[1] -m venv $VenvDir
} else {
    & $PyCmd[0] -m venv $VenvDir
}

$VenvPy = Join-Path $ScriptsDir "python.exe"
$VenvPip = Join-Path $ScriptsDir "pip.exe"

& $VenvPy -m pip install --upgrade pip | Out-Null

if (Get-Command git -ErrorAction SilentlyContinue) {
    & $VenvPip install --upgrade "git+https://github.com/v7lthronyx1/filternet.git"
} else {
    & $VenvPip install --upgrade $RepoZip
}

$DesktopExe = Join-Path $ScriptsDir "filternet-desktop.exe"
$DesktopOk = $false
$ArchTag = "amd64"
if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") { $ArchTag = "arm64" }
$DesktopUrl = "https://github.com/v7lthronyx1/filternet/releases/latest/download/filternet-desktop-windows-$ArchTag.exe"
try {
    Invoke-WebRequest -Uri $DesktopUrl -OutFile $DesktopExe -UseBasicParsing -TimeoutSec 60
    $DesktopOk = $true
} catch {
    Write-Host "  Note: Could not download Desktop Studio binary; CLI installed cleanly." -ForegroundColor DarkYellow
}

$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if (-not $UserPath) { $UserPath = "" }
if ($UserPath -notlike "*$ScriptsDir*") {
    $NewPath = if ($UserPath.EndsWith(";")) { "$UserPath$ScriptsDir" } elseif ($UserPath -eq "") { $ScriptsDir } else { "$UserPath;$ScriptsDir" }
    [Environment]::SetEnvironmentVariable("Path", $NewPath, "User")
    $env:Path = "$env:Path;$ScriptsDir"
}

Write-Host ""
Write-Host "  Installed FilterNet CLI to $ScriptsDir\filternet.exe" -ForegroundColor Green
if ($DesktopOk) {
    Write-Host "  Installed Desktop Studio GUI to $DesktopExe" -ForegroundColor Green
}
Write-Host "  Open a new PowerShell/Terminal window and run:" -ForegroundColor Yellow
Write-Host "    filternet-desktop   (Desktop Studio GUI)" -ForegroundColor Cyan
Write-Host "    filternet           (Interactive CLI / filternet gui)" -ForegroundColor Cyan
Write-Host ""
