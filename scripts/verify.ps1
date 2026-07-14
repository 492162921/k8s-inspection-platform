# PowerShell 质量门禁脚本（Windows 本地验证）
# 用法: powershell -ExecutionPolicy Bypass -File scripts/verify.ps1

$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot

Write-Host "==> Backend: go test" -ForegroundColor Cyan
Push-Location (Join-Path $Root "backend")
go test ./... -count=1
if ($LASTEXITCODE -ne 0) { Pop-Location; exit 1 }
Pop-Location

Write-Host "==> Frontend: npm run build" -ForegroundColor Cyan
Push-Location (Join-Path $Root "frontend")
if (-not (Test-Path "node_modules")) {
    npm install
}
npm run build
if ($LASTEXITCODE -ne 0) { Pop-Location; exit 1 }
Pop-Location

Write-Host "`nAll quality gates passed." -ForegroundColor Green
