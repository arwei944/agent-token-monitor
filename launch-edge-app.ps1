$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
$backend = Join-Path $root 'agent-token-monitor.exe'
$url = 'http://127.0.0.1:8092/charting.html'

if (-not (Test-Path $backend)) {
  Push-Location $root
  go build -o agent-token-monitor.exe .
  Pop-Location
}

if (-not (Get-Process -Name 'agent-token-monitor' -ErrorAction SilentlyContinue)) {
  Start-Process -FilePath $backend -WorkingDirectory $root -WindowStyle Hidden
  Start-Sleep -Seconds 6
}

$candidates = @(
  "${env:ProgramFiles}\Microsoft\Edge\Application\msedge.exe",
  "${env:ProgramFiles(x86)}\Microsoft\Edge\Application\msedge.exe",
  "${env:ProgramFiles}\Google\Chrome\Application\chrome.exe"
)
$browser = $candidates | Where-Object { Test-Path $_ } | Select-Object -First 1
if (-not $browser) {
  Start-Process $url
  exit 0
}
Start-Process -FilePath $browser -ArgumentList "--app=$url", '--window-size=1400,900'
Write-Host "Edge/Chrome app window: $url"
Write-Host 'For a real .exe shell, install VS Build Tools then run .\build-pake-desktop.ps1'