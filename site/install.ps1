# DuckArrow Data Studio — 1-Line Windows 11 Installer (Zero Docker, Zero Admin)
# Usage: irm https://stephaneheckel.github.io/duckarrow-hub/install.ps1 | iex

$ErrorActionPreference = "Stop"
$Repo = "stephaneheckel/duckarrow-hub"
$BaseUrl = "https://github.com/$Repo/releases/latest/download"
$InstallDir = Join-Path $env:LOCALAPPDATA "DuckArrow"
$TmpDir = Join-Path $env:TEMP ("duckarrow_install_" + [Guid]::NewGuid().ToString("N"))

Write-Host ""
Write-Host "  DuckArrow Data Studio — Windows 11 Installer" -ForegroundColor Cyan
Write-Host "  ============================================" -ForegroundColor DarkCyan

New-Item -ItemType Directory -Force -Path $TmpDir | Out-Null
try {
    $ZipPath = Join-Path $TmpDir "duckarrow-windows-amd64.zip"
    $SumsPath = Join-Path $TmpDir "SHA256SUMS.txt"

    Write-Host "[1/4] Downloading latest release from $Repo..."
    Invoke-WebRequest -Uri "$BaseUrl/duckarrow-windows-amd64.zip" -OutFile $ZipPath -UseBasicParsing
    Invoke-WebRequest -Uri "$BaseUrl/SHA256SUMS.txt" -OutFile $SumsPath -UseBasicParsing

    Write-Host "[2/4] Verifying SHA-256 checksum..."
    $ExpectedLine = Get-Content $SumsPath | Where-Object { $_ -match "duckarrow-windows-amd64\.zip$" } | Select-Object -First 1
    if ($ExpectedLine) {
        $ExpectedHash = ($ExpectedLine -split "\s+")[0].Trim().ToLower()
        $ActualHash = (Get-FileHash -Path $ZipPath -Algorithm SHA256).Hash.ToLower()
        if ($ActualHash -ne $ExpectedHash) {
            throw "SHA-256 mismatch! Expected $ExpectedHash, got $ActualHash"
        }
        Write-Host "      SHA-256 verified ($($ActualHash.Substring(0,12))...)" -ForegroundColor Green
    }

    Write-Host "[3/4] Installing to $InstallDir..."
    if (Test-Path $InstallDir) {
        Get-Process -Name "duckarrow-studio" -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue
        Start-Sleep -Milliseconds 400
    }
    New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
    Expand-Archive -Path $ZipPath -DestinationPath $InstallDir -Force

    # Add to User PATH if missing
    $UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
    if ($UserPath -notlike "*$InstallDir*") {
        $NewPath = if ([string]::IsNullOrWhiteSpace($UserPath)) { $InstallDir } else { "$UserPath;$InstallDir" }
        [Environment]::SetEnvironmentVariable("Path", $NewPath, "User")
    }

    # Create Desktop shortcut
    Write-Host "[4/4] Creating Desktop shortcut & launching DuckArrow Data Studio..."
    $WshShell = New-Object -ComObject WScript.Shell
    $ShortcutPath = Join-Path ([Environment]::GetFolderPath("Desktop")) "DuckArrow Data Studio.lnk"
    $Shortcut = $WshShell.CreateShortcut($ShortcutPath)
    $Shortcut.TargetPath = Join-Path $InstallDir "duckarrow-studio.exe"
    $Shortcut.WorkingDirectory = $InstallDir
    $Shortcut.Description = "DuckArrow Data Studio"
    $Shortcut.Save()

    Write-Host ""
    Write-Host "  Installed successfully! Launching DuckArrow Data Studio..." -ForegroundColor Green
    Write-Host "  CLI available in new terminals: duckarrow --version" -ForegroundColor Gray
    Write-Host ""
    Start-Process -FilePath (Join-Path $InstallDir "duckarrow-studio.exe") -WorkingDirectory $InstallDir
}
finally {
    Remove-Item -Recurse -Force $TmpDir -ErrorAction SilentlyContinue
}
