# Build production mouse.exe (Wails requires -tags production)
$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
Set-Location $root

go build -tags production -ldflags "-H windowsgui -s -w" -o mouse.exe .
if ($LASTEXITCODE -ne 0) { throw "build failed" }
Write-Host "Built: $root\mouse.exe"
