param(
  [string]$Repo = "yardbirds0/new-api-pricemap",
  [string]$InstallDir = "$env:LOCALAPPDATA\PriceMap",
  [string]$Listen = "127.0.0.1:8787"
)

$ErrorActionPreference = "Stop"

$arch = if ($env:PROCESSOR_ARCHITECTURE -match "ARM64") { "arm64" } else { "amd64" }
$archive = "new-api-pricemap_windows_${arch}.zip"
$url = "https://github.com/$Repo/releases/latest/download/$archive"

$tmpDir = Join-Path ([System.IO.Path]::GetTempPath()) ("pricemap-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $tmpDir -Force | Out-Null

try {
  $zipPath = Join-Path $tmpDir $archive
  Write-Host "==> 正在下载 $url ..." -ForegroundColor Cyan
  Invoke-WebRequest -Uri $url -OutFile $zipPath

  Write-Host "==> 正在解压到 $InstallDir ..." -ForegroundColor Cyan
  Expand-Archive -Path $zipPath -DestinationPath $tmpDir -Force
  New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
  Copy-Item -Path (Join-Path $tmpDir "new-api-pricemap_windows_${arch}\*") -Destination $InstallDir -Recurse -Force

  $launcher = Join-Path $InstallDir "run-pricemap.bat"
  @"
@echo off
cd /d "%~dp0"
set GOMEMLIMIT=256MiB
pricemap.exe -listen $Listen -web web\dist -pi agent\node_modules\@earendil-works\pi-coding-agent\dist\bundle\cli.js
"@ | Set-Content -Path $launcher -Encoding ASCII

  Write-Host "`n✓ PriceMap 安装完成！" -ForegroundColor Green
  Write-Host "  启动脚本: $launcher"
  Write-Host "  访问地址: http://$Listen"
} finally {
  Remove-Item -Path $tmpDir -Recurse -Force -ErrorAction SilentlyContinue
}
