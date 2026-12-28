# DuckArrow Data Studio — Windows 11 -> WSL 2 Bootstrapper
# Checks if WSL 2 is installed; installs Ubuntu if missing, otherwise runs install.sh inside WSL.
# Usage: irm https://stephaneheckel.github.io/duckarrow-hub/install-wsl.ps1 | iex

$ErrorActionPreference = "Stop"

Write-Host ""
Write-Host "  DuckArrow Data Studio — WSL 2 Bootstrapper" -ForegroundColor Cyan
Write-Host "  ==========================================" -ForegroundColor DarkCyan

$wslCmd = Get-Command wsl.exe -ErrorAction SilentlyContinue
$hasDistro = $false
if ($wslCmd) {
    $list = & wsl.exe -l -q 2>$null
    if ($LASTEXITCODE -eq 0 -and ($list | Where-Object { $_.Trim() -ne "" }).Count -gt 0) {
        $hasDistro = $true
    }
}

if (-not $hasDistro) {
    Write-Host "WSL 2 (Ubuntu) is not installed yet. Installing via Windows built-in 'wsl --install -d Ubuntu'..." -ForegroundColor Yellow
    Write-Host "Note: Windows will prompt for elevation and require one reboot to finish enabling WSL 2." -ForegroundColor Gray
    & wsl.exe --install -d Ubuntu
    Write-Host ""
    Write-Host "After rebooting and creating your Ubuntu username, re-run this exact command:" -ForegroundColor Green
    Write-Host "  irm https://stephaneheckel.github.io/duckarrow-hub/install-wsl.ps1 | iex" -ForegroundColor White
    exit 0
}

Write-Host "WSL 2 detected — running DuckArrow Linux installer inside WSL..." -ForegroundColor Green
& wsl.exe bash -lc "curl -fsSL https://stephaneheckel.github.io/duckarrow-hub/install.sh | bash"
if ($LASTEXITCODE -eq 0) {
    Write-Host "Opening http://localhost:8080 in your browser..." -ForegroundColor Green
    Start-Process "http://localhost:8080"
}
