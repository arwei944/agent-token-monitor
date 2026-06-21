$ErrorActionPreference = 'Stop'

function Test-MsvcLink {
  $paths = $env:PATH -split ';' | Where-Object { $_ -and ($_ -notmatch 'Git\\usr\\bin') }
  foreach ($dir in $paths) {
    $link = Join-Path $dir 'link.exe'
    if (Test-Path $link) {
      try {
        $o = & $link 2>&1 | Out-String
        if ($o -notmatch 'GNU coreutils') { return $link }
      } catch {}
    }
  }
  return $null
}

function Install-VsBuildToolsHint {
  Write-Host ''
  Write-Host '=== MSVC link.exe not found (and Git Bash link shadows MSVC) ===' -ForegroundColor Yellow
  Write-Host 'Install: Visual Studio 2022 Build Tools -> workload "Desktop development with C++"'
  Write-Host 'Or winget: winget install -e --id Microsoft.VisualStudio.2022.BuildTools'
  Write-Host 'Then re-run: .\build-pake-desktop.ps1'
  Write-Host ''
  Write-Host 'Quick fallback (no Rust): .\launch-edge-app.ps1'
}

$msvcLink = Test-MsvcLink
if (-not $msvcLink) {
  Install-VsBuildToolsHint
  exit 2
}

Write-Host "Using MSVC linker: $msvcLink"