param(
    [string]$Version = "0.1.0"
)

$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent (Split-Path -Parent $PSScriptRoot)
$Dist = Join-Path $Root "dist"
$BuildDir = Join-Path $Root "build"
$WinRelease = Join-Path $BuildDir "windows-release"

New-Item -ItemType Directory -Force -Path $Dist, $BuildDir | Out-Null

Write-Host "1/4 Проверка автотестов Go-ядра (включая тесты миграции конфига)..."
Push-Location (Join-Path $Root "core")
go test -race -v ./...
Write-Host "2/4 Сборка onedisk-core.exe..."
go build -ldflags="-s -w" -o (Join-Path $BuildDir "onedisk-core.exe") ./cmd/onedisk
Pop-Location

Write-Host "3/4 Сборка Flutter Windows release..."
Push-Location (Join-Path $Root "flutter_app")
flutter build windows --release
Pop-Location

if (Test-Path $WinRelease) { Remove-Item -Recurse -Force $WinRelease }
Copy-Item -Recurse (Join-Path $Root "flutter_app\build\windows\x64\runner\Release") $WinRelease

Write-Host "4/4 Подготовка Portable-архива (папка data не затирается при обновлении)..."
$PortableDir = Join-Path $BuildDir "portable"
if (Test-Path $PortableDir) { Remove-Item -Recurse -Force $PortableDir }
Copy-Item -Recurse $WinRelease $PortableDir
Copy-Item (Join-Path $BuildDir "onedisk-core.exe") $PortableDir
New-Item -ItemType File -Force -Path (Join-Path $PortableDir "portable.flag") | Out-Null
$PortableZip = Join-Path $Dist "OneDisk-Portable-$Version-win64.zip"
Compress-Archive -Force -Path (Join-Path $PortableDir "*") -DestinationPath $PortableZip
Write-Host "Готово: $PortableZip"

# Если установлен Inno Setup (ISCC.exe) — собираем установщик OneDisk-Setup.exe
$isccPath = $null
$isccCmd = Get-Command "ISCC.exe" -ErrorAction SilentlyContinue
if ($isccCmd) {
    $isccPath = $isccCmd.Path
} else {
    foreach ($candidate in @(
        "C:\Program Files (x86)\Inno Setup 6\ISCC.exe",
        "C:\Program Files\Inno Setup 6\ISCC.exe"
    )) {
        if (Test-Path $candidate) {
            $isccPath = $candidate
            break
        }
    }
}
if ($isccPath) {
    Write-Host "Сборка установщика Inno Setup ($isccPath)..."
    & $isccPath "/DMyAppVersion=$Version" (Join-Path $PSScriptRoot "OneDisk.iss")
} else {
    Write-Host "Inno Setup не найден — для сборки .exe-установщика установите Inno Setup 6+ и запустите: ISCC.exe installers\windows\OneDisk.iss"
}
