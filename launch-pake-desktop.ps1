$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$backend = Join-Path $root 'agent-token-monitor.exe'
$desktop = Join-Path $root 'Agent Token Monitor.exe'

if (-not (Test-Path $backend)) {
  Push-Location $root
  go build -o agent-token-monitor.exe .
  Pop-Location
}

$running = Get-Process -Name 'agent-token-monitor' -ErrorAction SilentlyContinue
if (-not $running) {
  Start-Process -FilePath $backend -WorkingDirectory $root -WindowStyle Hidden
  Start-Sleep -Seconds 8
}

if (Test-Path $desktop) {
  Start-Process -FilePath $desktop -WorkingDirectory $root
} else {
  Write-Host 'Pake app not built. Run: .\build-pake-desktop.ps1'
  Write-Host 'Opening browser fallback...'
  Start-Process 'http://127.0.0.1:8092/charting.html'
}