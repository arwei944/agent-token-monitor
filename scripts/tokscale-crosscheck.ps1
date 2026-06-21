# 交叉核对本机十位智能体数据源（需先安装 tokscale）
# 安装: npm install -g tokscale  或  npx tokscale@latest --help
$ErrorActionPreference = 'Continue'
$out = Join-Path $PSScriptRoot 'tokscale-crosscheck.txt'
$ts = Get-Date -Format 'yyyy-MM-dd HH:mm:ss'
"=== tokscale cross-check $ts ===" | Out-File $out -Encoding utf8
$cmd = Get-Command tokscale -ErrorAction SilentlyContinue
if (-not $cmd) {
  "tokscale not in PATH. Try: npm install -g tokscale" | Out-File $out -Append -Encoding utf8
  npx --yes tokscale@latest --version 2>&1 | Out-File $out -Append -Encoding utf8
  $cmd = Get-Command npx -ErrorAction SilentlyContinue
}
if ($cmd) {
  if ($cmd.Name -eq 'npx') {
    npx --yes tokscale@latest 2>&1 | Out-File $out -Append -Encoding utf8
  } else {
    tokscale 2>&1 | Out-File $out -Append -Encoding utf8
  }
}
Write-Host "Wrote $out"