$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location $root

$exe = Join-Path $root 'agent-token-monitor.exe'
if (-not (Test-Path $exe)) {
  Write-Host 'Building agent-token-monitor.exe...'
  go build -o agent-token-monitor.exe .
}

$health = $null
try {
  $health = Invoke-WebRequest -Uri 'http://127.0.0.1:8092/api/health' -UseBasicParsing -TimeoutSec 3
} catch {}

if (-not $health) {
  Write-Host 'Starting backend on :8092...'
  Start-Process -FilePath $exe -WorkingDirectory $root -WindowStyle Hidden
  $deadline = (Get-Date).AddSeconds(90)
  do {
    Start-Sleep -Seconds 2
    try {
      $h = Invoke-WebRequest -Uri 'http://127.0.0.1:8092/api/health' -UseBasicParsing -TimeoutSec 2
      if ($h.StatusCode -eq 200) { break }
    } catch {}
  } while ((Get-Date) -lt $deadline)
}

$chart = Invoke-WebRequest -Uri 'http://127.0.0.1:8092/charting.html' -UseBasicParsing -TimeoutSec 5
if ($chart.StatusCode -ne 200) {
  throw 'charting.html not reachable — run restart-monitor.ps1 first'
}

$version = '5.9.4'
$vf = Join-Path $root 'versions.json'
if (Test-Path $vf) {
  try {
    $j = Get-Content $vf -Raw | ConvertFrom-Json
    if ($j.Count -gt 0 -and $j[0].version) { $version = $j[0].version }
  } catch {}
}

$pake = Get-Command pake -ErrorAction SilentlyContinue
if (-not $pake) {
  throw 'pake CLI not found. Run: pnpm install -g pake-cli'
}

# Git Bash "link" (GNU coreutils) shadows MSVC link.exe — breaks Tauri/Rust on Windows.
$env:PATH = ($env:PATH -split ';' | Where-Object { $_ -and ($_ -notmatch '\\Git\\usr\\bin') }) -join ';'

$lld = Join-Path $env:USERPROFILE '.rustup\toolchains\stable-x86_64-pc-windows-msvc\lib\rustlib\x86_64-pc-windows-msvc\bin\gcc-ld\lld-link.exe'
if (Test-Path $lld) {
  Write-Host "Linker: rust lld-link (no full VS required if build succeeds)"
  $env:CARGO_TARGET_X86_64_PC_WINDOWS_MSVC_LINKER = $lld
} else {
  Write-Host "Linker: expect MSVC link.exe on PATH (install VS Build Tools if build fails)"
}

Write-Host "Running pake (first run may take 10-20 min)..."
Write-Host "URL: http://127.0.0.1:8092/charting.html"

$args = @(
  'http://127.0.0.1:8092/charting.html',
  '--name', 'Agent Token Monitor',
  '--width', '1400',
  '--height', '900',
  '--app-version', $version,
  '--keep-binary',
  '--iterative-build'
)

if ($env:PAKE_FULL_INSTALLER -eq '1') {
  $args = $args | Where-Object { $_ -ne '--iterative-build' }
}

& pake @args
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host ''
Write-Host 'Done. Look for Agent Token Monitor.exe in:' $root
Write-Host 'Set PAKE_FULL_INSTALLER=1 for MSI build (slower).'