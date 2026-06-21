# 同步 Charting Library bundles 到 static/charting_library（离线可开 widget）
$ErrorActionPreference = 'Stop'
$Base = 'https://charting-library.tradingview-widget.com/charting_library'
$Dest = Join-Path $PSScriptRoot '..\static\charting_library'
New-Item -ItemType Directory -Force -Path (Join-Path $Dest 'bundles') | Out-Null

$files = @(
  'charting_library.standalone.js',
  'bundles/2116.700159b1d79897f33385.css',
  'bundles/8224.a47a4a1d886aaa664d1e.js',
  'bundles/library.f615dbeaa9fac48853ce.js',
  'bundles/runtime.5b6d75def6817e7edaaf.js',
  'bundles/zh.500.40eab369dd334e9c974e.js'
)
foreach ($f in $files) {
  $url = "$Base/$f"
  $out = Join-Path $Dest ($f -replace '/', [IO.Path]::DirectorySeparatorChar)
  Write-Host "GET $url"
  Invoke-WebRequest -Uri $url -OutFile $out -UseBasicParsing
}
$lang = Join-Path $Dest 'bundles\__LANG__.500.40eab369dd334e9c974e.js'
Copy-Item (Join-Path $Dest 'bundles\zh.500.40eab369dd334e9c974e.js') $lang -Force
Write-Host "OK -> $Dest"