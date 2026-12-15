# Creates a Desktop shortcut for mouse.exe
$ErrorActionPreference = "Stop"
$root = Split-Path -Parent $PSScriptRoot
$exe = Join-Path $root "mouse.exe"
$ico = Join-Path $root "app.ico"

if (-not (Test-Path $exe)) {
    Write-Host "Building mouse.exe..."
    Push-Location $root
    go build -ldflags="-H windowsgui" -o mouse.exe .
    Pop-Location
}

if (-not (Test-Path $exe)) {
    throw "mouse.exe not found at $exe"
}

$desktop = [Environment]::GetFolderPath("Desktop")
$lnkPath = Join-Path $desktop "鼠标区域点击器.lnk"

$w = New-Object -ComObject WScript.Shell
$s = $w.CreateShortcut($lnkPath)
$s.TargetPath = $exe
$s.WorkingDirectory = $root
$s.Description = "Mouse Clicker — Clash Verge 风格界面 / 模板点击 / 自动识别"
if (Test-Path $ico) {
    $s.IconLocation = "$ico,0"
} else {
    $s.IconLocation = "$exe,0"
}
$s.Save()

Write-Host "Desktop shortcut created: $lnkPath"
